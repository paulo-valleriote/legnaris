# shellcheck shell=bash
# Sourced by dev.sh and dev-paid.sh: names and default ports of the development
# stack of one working copy. The main checkout has no suffix and the usual ports.
# A linked git worktree gets its own, derived from its path. DEV_INSTANCE names a
# copy by hand (a second clone, for example); DEV_INSTANCE=main forces the usual
# ones. An explicit PORT, WEB_PORT, MONGO_PORT, RABBITMQ_PORT or metrics address
# wins over the derived value.

# shellcheck disable=SC2034 # read by the scripts that source this file
dev_env() {
	local root="$1" instance="${DEV_INSTANCE:-}" offset=0 name
	if [ -z "$instance" ] && [ -f "$root/.git" ]; then
		name=$(basename "$root" | tr '[:upper:]' '[:lower:]' | tr -c 'a-z0-9\n' '-' | cut -c1-20)
		instance="$name-$(printf '%s' "$root" | cksum | cut -d' ' -f1)"
	fi
	if [ -n "$instance" ] && ! [[ "$instance" =~ ^[a-z0-9-]{1,40}$ ]]; then
		printf '[dev] error: DEV_INSTANCE must be 1 to 40 characters of a-z, 0-9 and "-"\n' >&2
		return 1
	fi
	[ "$instance" = main ] && instance=""
	if [ -n "$instance" ]; then
		offset=$(($(printf '%s' "$instance" | cksum | cut -d' ' -f1) % 89 + 1))
		export EMAIL_RELAY_METRICS_ADDR="${EMAIL_RELAY_METRICS_ADDR:-:$((19100 + offset))}"
		export EMAIL_WORKER_METRICS_ADDR="${EMAIL_WORKER_METRICS_ADDR:-:$((19200 + offset))}"
	fi
	DEV_SUFFIX="${instance:+-$instance}"
	MONGO_CONTAINER="legnaris-mongo$DEV_SUFFIX"
	RABBIT_CONTAINER="legnaris-rabbitmq$DEV_SUFFIX"
	MONGO_KEYFILE_VOLUME="legnaris-dev-mongo-keyfile$DEV_SUFFIX"
	API_PORT="${PORT:-$((8080 + offset))}"
	WEB_PORT="${WEB_PORT:-$((5173 + offset))}"
	MONGO_PORT="${MONGO_PORT:-$((27017 + offset))}"
	RABBIT_PORT="${RABBITMQ_PORT:-$((5672 + offset))}"
}
