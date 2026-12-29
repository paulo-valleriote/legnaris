#!/usr/bin/env bash
# Runs the whole development stack with one command: a clean MongoDB, a clean
# RabbitMQ with the email relay and worker, the API and the web client, all
# reachable on http://localhost:<port>. No Traefik, no OAuth. The email worker
# runs the dev sender, which logs each message body (OTP codes included) so a
# sign-up can be completed locally. Containers are recreated on every run and
# removed on exit. LOCAL_AI=1 (`make dev-ai`) also turns sheet generation on,
# answered by a model running on this machine through Ollama.
set -euo pipefail

cd "$(dirname "$0")/.."
# shellcheck source=scripts/dev-env.sh
. scripts/dev-env.sh
copy_dir=$(pwd -P)
readonly copy_dir
dev_env "$copy_dir" || exit 1

readonly MONGO_CONTAINER MONGO_KEYFILE_VOLUME MONGO_PORT RABBIT_CONTAINER RABBIT_PORT API_PORT WEB_PORT
readonly MONGO_IMAGE="mongo:7.0"
# Development-only root account; the database is published on localhost only.
readonly MONGO_ROOT_USER="root"
readonly MONGO_ROOT_PASSWORD="legnaris-dev-only"
# The pinned broker release of deploy/rabbitmq/Dockerfile, so dev matches prod.
readonly RABBIT_IMAGE="rabbitmq:4.4.0"
readonly RABBIT_VHOST="legnaris"
readonly RABBIT_USER="legnaris"
# Development-only broker password; the broker is published on localhost only.
readonly RABBIT_PASSWORD="legnaris-dev-only"
readonly BROKER_READY_TIMEOUT=60

# Development-only fallbacks so the stack boots without a .env. Real values in
# the environment or in the root .env win. EMAIL_CODE_SECRET must be >= 32 bytes
# and differ from JWT_SECRET.
readonly DEV_JWT_SECRET="dev-only-jwt-secret-do-not-use-in-production-0123456789"
readonly DEV_EMAIL_CODE_SECRET="dev-only-email-code-secret-do-not-use-in-production-9876543210"

pids=()
workdir=""

log() { printf '[dev] %s\n' "$*"; }

die() {
	printf '[dev] error: %s\n' "$*" >&2
	exit 1
}

require() {
	command -v "$1" >/dev/null 2>&1 || die "'$1' is required but not installed"
}

# refuse_foreign_stack stops before anything is removed when a running container
# of this name was started from another folder, a second clone for example. It
# runs before the EXIT trap, which would remove that stack.
refuse_foreign_stack() {
	local container owner
	for container in "$MONGO_CONTAINER" "$RABBIT_CONTAINER"; do
		owner=$(docker inspect -f '{{index .Config.Labels "legnaris.dev.dir"}}' "$container" 2>/dev/null || true)
		[ -z "$owner" ] || [ "$owner" = "$copy_dir" ] \
			|| die "$container belongs to the stack of $owner; set DEV_INSTANCE=<name> to run both, or remove it: docker rm -fv $container"
	done
}

# shellcheck disable=SC2329 # invoked through the EXIT trap
cleanup() {
	trap - EXIT
	log "shutting down"
	for pid in "${pids[@]:-}"; do
		[ -n "$pid" ] && kill "$pid" 2>/dev/null || true
	done
	wait 2>/dev/null || true
	docker rm -fv "$MONGO_CONTAINER" "$RABBIT_CONTAINER" >/dev/null 2>&1 || true
	docker volume rm -f "$MONGO_KEYFILE_VOLUME" >/dev/null 2>&1 || true
	[ -n "$workdir" ] && rm -rf "$workdir"
}

load_dotenv() {
	[ -f .env ] || return 0
	local key
	for key in JWT_SECRET EMAIL_CODE_SECRET; do
		[ -n "${!key:-}" ] && continue
		local value
		value=$(sed -nE "s/^${key}=//p" .env | head -n1 | tr -d '"')
		[ -n "$value" ] && export "$key=$value"
	done
}

# start_mongo runs a clean replica set rs0 with a keyfile, which turns authorization
# on, then bootstraps it with the development root account (deploy/mongodb/bootstrap.sh),
# the same first-run path as production.
start_mongo() {
	docker rm -fv "$MONGO_CONTAINER" >/dev/null 2>&1 || true
	docker volume rm -f "$MONGO_KEYFILE_VOLUME" >/dev/null 2>&1 || true
	docker volume create "$MONGO_KEYFILE_VOLUME" >/dev/null
	docker run --rm --entrypoint sh -v "$MONGO_KEYFILE_VOLUME:/etc/mongo-keyfile" \
		-v "$PWD/deploy/mongodb:/provision:ro" "$MONGO_IMAGE" \
		/provision/keyfile.sh /etc/mongo-keyfile >/dev/null || die "could not provision the MongoDB keyfile"

	log "starting a clean MongoDB replica set on :$MONGO_PORT"
	docker run -d --rm --name "$MONGO_CONTAINER" --label "legnaris.dev.dir=$copy_dir" -p "$MONGO_PORT:$MONGO_PORT" \
		-v "$MONGO_KEYFILE_VOLUME:/etc/mongo-keyfile:ro" \
		-v "$PWD/deploy/mongodb:/provision:ro" \
		"$MONGO_IMAGE" --replSet rs0 --keyFile /etc/mongo-keyfile/keyfile --port "$MONGO_PORT" >/dev/null

	for _ in $(seq 1 60); do
		if docker exec "$MONGO_CONTAINER" mongosh --quiet --port "$MONGO_PORT" --eval 'db.adminCommand({ping: 1}).ok' >/dev/null 2>&1; then
			MONGO_INITDB_ROOT_USERNAME="$MONGO_ROOT_USER" MONGO_INITDB_ROOT_PASSWORD="$MONGO_ROOT_PASSWORD" \
				docker exec -e MONGO_INITDB_ROOT_USERNAME -e MONGO_INITDB_ROOT_PASSWORD \
				-e "MONGO_RS_MEMBER=localhost:$MONGO_PORT" -e "MONGO_PORT=$MONGO_PORT" \
				"$MONGO_CONTAINER" sh /provision/bootstrap.sh /provision/init/00-replset.js >/dev/null \
				|| die "could not bootstrap the rs0 replica set"
			return 0
		fi
		sleep 1
	done
	die "MongoDB did not become ready within 60s"
}

# start_broker runs a clean RabbitMQ, provisions the delivery vhost and the
# application account, and fails with a clear message if the broker does not
# answer within BROKER_READY_TIMEOUT seconds. Every exec runs as the broker's own
# user: a root exec during boot creates /var/lib/rabbitmq/.erlang.cookie owned by
# root, the broker cannot read it and exits.
start_broker() {
	docker rm -fv "$RABBIT_CONTAINER" >/dev/null 2>&1 || true
	log "starting a clean RabbitMQ on :$RABBIT_PORT"
	docker run -d --rm --name "$RABBIT_CONTAINER" --label "legnaris.dev.dir=$copy_dir" \
		-e "RABBITMQ_DEFAULT_USER=$RABBIT_USER" \
		-e "RABBITMQ_DEFAULT_PASS=$RABBIT_PASSWORD" \
		-p "$RABBIT_PORT:5672" "$RABBIT_IMAGE" >/dev/null

	for _ in $(seq 1 "$BROKER_READY_TIMEOUT"); do
		if docker exec -u rabbitmq "$RABBIT_CONTAINER" rabbitmq-diagnostics -q ping >/dev/null 2>&1; then
			provision_broker
			return 0
		fi
		sleep 1
	done
	die "RabbitMQ did not become ready within ${BROKER_READY_TIMEOUT}s; check: docker logs $RABBIT_CONTAINER"
}

provision_broker() {
	docker exec -u rabbitmq "$RABBIT_CONTAINER" rabbitmqctl -q await_startup >/dev/null
	docker exec -u rabbitmq "$RABBIT_CONTAINER" rabbitmqctl -q add_vhost "$RABBIT_VHOST" >/dev/null 2>&1 || true
	docker exec -u rabbitmq "$RABBIT_CONTAINER" rabbitmqctl -q set_permissions -p "$RABBIT_VHOST" "$RABBIT_USER" ".*" ".*" ".*" >/dev/null \
		|| die "could not grant $RABBIT_USER its rights on the $RABBIT_VHOST vhost"
}

# enable_local_ai prepares the model and points the worker at it. Ollama speaks
# the protocol of the openrouter adapter, whose API key is mandatory but which
# Ollama ignores. A CPU needs minutes per sheet; three attempts at 9m stay below
# the 30m RabbitMQ gives a consumer to acknowledge the job.
enable_local_ai() {
	local timeout="${LOCAL_AI_TIMEOUT:-9m}" seconds=0
	if [[ "$timeout" =~ ^([1-9][0-9]{0,2})([sm])$ ]]; then
		seconds="${BASH_REMATCH[1]}"
		[ "${BASH_REMATCH[2]}" = m ] && seconds=$((seconds * 60))
	fi
	[ "$seconds" -ge 1 ] && [ "$seconds" -le 540 ] \
		|| die "LOCAL_AI_TIMEOUT must be seconds or minutes up to 9m, such as 300s or 5m"
	scripts/local-ai.sh || die "the local model is not ready"
	export GENERATION_ENABLED=true
	export GENERATION_TOOLS_ENABLED=false
	export LLM_PROVIDER=openrouter
	local url="${LOCAL_AI_URL:-http://localhost:11434}"
	export LLM_BASE_URL="${url%/}/v1"
	export LLM_API_KEY=local
	export LLM_MODEL=legnaris-local
	export LLM_REASONING_EFFORT=none
	export LLM_TIMEOUT="$timeout"
}

# prefixed runs a command with its output labelled, in the background, and
# records the PID of the command itself (not of the labelling filter). The API
# logs one warning per unset optional variable; they are dropped as noise.
prefixed() {
	local label="$1"
	shift
	"$@" > >(sed -u -e '/environment variable not set; using default/d' -e "s/^/[$label] /") 2>&1 &
	pids+=("$!")
}

require docker
require go
require node
require npm

if [ "${LOCAL_AI:-0}" = 1 ]; then enable_local_ai; fi
refuse_foreign_stack

trap cleanup EXIT
trap 'exit 130' INT TERM
workdir=$(mktemp -d)

load_dotenv
start_mongo
start_broker

export PORT="$API_PORT"
export DATABASE_URI="mongodb://$MONGO_ROOT_USER:$MONGO_ROOT_PASSWORD@localhost:$MONGO_PORT/?replicaSet=rs0&retryWrites=true&authSource=admin"
export CORS_ALLOWED_ORIGINS="http://localhost:$WEB_PORT"
export JWT_SECRET="${JWT_SECRET:-$DEV_JWT_SECRET}"
export EMAIL_CODE_SECRET="${EMAIL_CODE_SECRET:-$DEV_EMAIL_CODE_SECRET}"
export VITE_API_BASE_URL="http://localhost:$API_PORT"
export RABBITMQ_URL="amqp://$RABBIT_USER:$RABBIT_PASSWORD@localhost:$RABBIT_PORT/$RABBIT_VHOST"
export EMAIL_PROVIDER=dev
export APP_ENV=development
# The disposable-domain check and the register limits would reject the
# throwaway addresses and repeated sign-ups a developer makes by hand.
export AUTH_DISPOSABLE_EMAIL_CHECK=false
export AUTH_REGISTER_IP_RATE_LIMIT_ATTEMPTS=100000
export AUTH_REGISTER_EMAIL_RATE_LIMIT_ATTEMPTS=100000
export AUTH_REGISTER_EMAIL_GLOBAL_RATE_LIMIT_ATTEMPTS=100000

log "building the API, the relay and the worker"
go build -o "$workdir/api" ./backend/cmd/api.go
go build -o "$workdir/relay" ./backend/cmd/relay
go build -o "$workdir/worker" ./backend/cmd/worker

[ -d web/node_modules ] || (log "installing web dependencies" && npm --prefix web ci)

prefixed api "$workdir/api"
prefixed relay "$workdir/relay"
prefixed worker "$workdir/worker"
# shellcheck disable=SC2016 # $1 is expanded by the inner bash, not here
prefixed web bash -c 'cd web && exec node_modules/.bin/vite --host localhost --port "$1" --strictPort' _ "$WEB_PORT"

log "web  http://localhost:$WEB_PORT"
log "api  http://localhost:$API_PORT"
log "mail codes are printed by the [worker] lines (dev sender)"
if [ "${LOCAL_AI:-0}" = 1 ]; then
	log "ai   $LLM_BASE_URL; after signing up: ${DEV_INSTANCE:+DEV_INSTANCE=$DEV_INSTANCE }make dev-paid EMAIL=<your e-mail>"
fi
log "db   localhost:$MONGO_PORT replica set rs0, authenticated, retryable writes (wiped on exit; Ctrl-C to stop)"

wait -n || true
die "a process exited; stopping the stack"
