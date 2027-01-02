-include .env
# .env may quote values; make would export them verbatim (quotes included),
# which breaks both the Mongo connection string and dev-db's credential
# parsing — strip double quotes once, at include time.
DATABASE_URI := $(subst ",,$(DATABASE_URI))
# The runtime configuration the Go server reads, resolved from the root .env.
APP_ENV_KEYS = PORT APP_NAME DATABASE_URI DATABASE_NAME CORS_ALLOWED_ORIGINS DATABASE_PING_TIMEOUT DATABASE_SERVER_SELECTION_TIMEOUT DATABASE_CONNECT_TIMEOUT DATABASE_CLOSE_TIMEOUT JWT_SECRET JWT_ACCESS_TTL AUTH_REFRESH_TTL AUTH_BCRYPT_COST AUTH_RATE_LIMIT_ATTEMPTS AUTH_RATE_LIMIT_WINDOW AUTH_ACCOUNT_RATE_LIMIT_ATTEMPTS AUTH_ACCOUNT_RATE_LIMIT_WINDOW SESSION_RATE_LIMIT_ATTEMPTS SESSION_RATE_LIMIT_WINDOW EMAIL_CODE_SECRET AUTH_OTP_TTL AUTH_OTP_CEILING AUTH_OTP_RESEND_COOLDOWN AUTH_OTP_MAX_ATTEMPTS AUTH_OTP_DAILY_SEND_CAP AUTH_OTP_RESEND_CAP_RATIO AUTH_OTP_USER_WINDOW AUTH_OTP_USER_LIMIT AUTH_REGISTER_IP_RATE_LIMIT_ATTEMPTS AUTH_REGISTER_IP_RATE_LIMIT_WINDOW AUTH_REGISTER_EMAIL_RATE_LIMIT_ATTEMPTS AUTH_REGISTER_EMAIL_RATE_LIMIT_WINDOW AUTH_DISPOSABLE_EMAIL_CHECK CSP_REPORT_RATE_LIMIT_ATTEMPTS CSP_REPORT_RATE_LIMIT_WINDOW TRUSTED_PROXY_CIDRS APP_ENV EMAIL_PROVIDER RESEND_API_KEY EMAIL_FROM EMAIL_SEND_TIMEOUT RABBITMQ_URL EMAIL_RELAY_POLL_INTERVAL EMAIL_RELAY_LEASE EMAIL_RELAY_BATCH EMAIL_RELAY_CONFIRM_TIMEOUT EMAIL_RELAY_MAX_ATTEMPTS EMAIL_OUTBOX_RETENTION EMAIL_RELAY_METRICS_ADDR EMAIL_RETRY_DELAY_FIRST EMAIL_RETRY_DELAY_SECOND EMAIL_RETRY_DELAY_LATER EMAIL_WORKER_PREFETCH EMAIL_WORKER_MAX_ATTEMPTS EMAIL_WORKER_METRICS_ADDR GENERATION_ENABLED GENERATION_DAILY_CAP GENERATION_CREATE_RATE_LIMIT_ATTEMPTS GENERATION_CREATE_RATE_LIMIT_WINDOW GENERATION_READ_RATE_LIMIT_ATTEMPTS GENERATION_READ_RATE_LIMIT_WINDOW GENERATION_TOOLS_ENABLED LEVEL_UP_ENABLED LEVEL_UP_DAILY_CAP
export $(APP_ENV_KEYS)

# A shell variable outranks a compose environment file, so the local-dev values
# exported above (read from the root .env for `make run`) must be stripped from
# the deploy recipes or they silently override deploy/.env — an unset
# CORS_ALLOWED_ORIGINS, for example, fell through to the compose default
# `http://localhost:3000` and made the deployed API refuse the real frontend
# origin. `env -u` on every key leaves deploy/.env authoritative.
COMPOSE_ENV_UNSET = $(foreach k,$(APP_ENV_KEYS),-u $(k))

.PHONY: setup dev dev-ai local-ai local-ai-test dev-paid run relay worker build test test-race eval-generation eval-level-up eval-retrieval eval-embeddings vet lint fmt mod-check mocks dev-db deploy-up deploy-down lint-web test-web sec-scan migrate-emails bench-dag loadtest loadtest-seed dev-observability dev-observability-down loadtest-dev apperr-codes testnames nocomments mocks-check english hooks-test

## --- Development ------------------------------------------------------------

setup:          ## Enable the versioned git hooks (gitleaks required: go install github.com/zricethezav/gitleaks/v8@v8.30.1)
	@git config core.hooksPath .githooks

dev:            ## Run a clean MongoDB, the API and the web client with one command (http://localhost:5173)
	@scripts/dev.sh

dev-ai:         ## `make dev` with sheet generation answered by a local model (needs Ollama; LOCAL_AI_MODEL, LOCAL_AI_TIMEOUT)
	@LOCAL_AI=1 scripts/dev.sh

local-ai:       ## Only pick, download and check the local model `make dev-ai` uses
	@scripts/local-ai.sh

local-ai-test:  ## Test the local model setup script (no Ollama or GPU needed)
	@scripts/local-ai_test.sh

dev-paid:       ## Put an account of the running dev stack on the paid plan, which generation needs (EMAIL=you@example.com)
	@scripts/dev-paid.sh "$(EMAIL)"

run:            ## Run the API locally
	@go run ./backend/cmd/api.go

relay:          ## Run the email relay publisher locally (needs DATABASE_URI and RABBITMQ_URL)
	@go run ./backend/cmd/relay

worker:         ## Run the email delivery worker locally (needs RABBITMQ_URL; EMAIL_PROVIDER defaults to log)
	@go run ./backend/cmd/worker

build:          ## Build the API binary
	@go build ./backend/cmd/api.go

test:           ## Run tests (integration tests self-skip without MongoDB)
	@go test ./...

coverage:       ## Run backend coverage and enforce the 80% gate (needs DATABASE_URI)
	@: "$${DATABASE_URI:?DATABASE_URI is required for integration coverage}"
	@go test ./... -coverprofile=coverage.out
	@scripts/coverage-gate.sh coverage.out 80

apperr-codes:   ## Regenerate testdata/apperr/codes.json from the declared apperr.Code constants
	@UPDATE=1 go test ./backend/shared/apperr -run TestCodesArtifactIsCurrent -count=1

test-race:      ## Run tests with the race detector
	@go test -race ./...

eval-generation: ## Run the generation prompt evals (needs LLM_API_KEY; costs up to US$ 1.00)
	@./evals/generation/run.sh

eval-level-up: export LLM_API_KEY := $(subst ",,$(LLM_API_KEY))
eval-level-up: export LLM_BASE_URL := $(subst ",,$(LLM_BASE_URL))
eval-level-up: export LLM_MODEL := $(subst ",,$(LLM_MODEL))
eval-level-up: export LLM_REASONING_EFFORT := $(subst ",,$(LLM_REASONING_EFFORT))
eval-level-up: export LLM_TIMEOUT := $(subst ",,$(LLM_TIMEOUT))
eval-level-up:  ## Run the level-up eval (needs LLM_API_KEY; costs up to US$ 1.00; OLLAMA=<url> for embeddings)
	@go run ./backend/cmd/levelupeval -ollama "$(OLLAMA)"

eval-retrieval: ## Print how often the rules search finds the expected entry (no model call, no cost)
	@go run ./backend/cmd/retrievaleval

eval-embeddings: ## Compare text search, local embeddings and both (needs Ollama with embeddinggemma:300m)
	@go run ./backend/cmd/retrievaleval -build
	@go run ./backend/cmd/retrievaleval -embeddings

testnames:      ## Verify table-driven test case names start with Happy path:, Edge: or Error:
	@go run ./backend/cmd/testnames

vet:            ## Run go vet
	@go vet ./...

lint:           ## Run golangci-lint
	@golangci-lint run

nocomments:     ## Fail when non-generated Go or TS/TSX sources carry comments
	@go run ./backend/cmd/nocomments

fmt:            ## Format code
	@go fmt ./...

english:        ## Fail when a Go, TS/TSX or web/src/l10n source holds non-English text
	@go run ./backend/cmd/english-check

hooks-test:     ## Exercise the versioned Claude Code hooks (session check, guards, pre-commit, stop verification, context and capture reminders)
	@scripts/hooks/session-check_test.sh
	@scripts/hooks/guard-secrets_test.sh
	@scripts/hooks/guard-mocks_test.sh
	@scripts/hooks/post-edit_test.sh
	@scripts/hooks/pre-commit_test.sh
	@scripts/hooks/stop-verify_test.sh
	@scripts/hooks/context-reminder_test.sh
	@scripts/hooks/capture-reminder_test.sh

mod-check:      ## Verify go.mod/go.sum are tidy
	@go mod tidy -diff

bench-dag:      ## Benchmark the DAG recalculation (LGN-33: p95 < 50ms at 200 fields)
	@go test ./backend/internal/sheet/template -run 'P95' -bench 'NormalizeAndRecalculate' -benchmem

# The API of this working copy unless BASE_URL says otherwise; a bad DEV_INSTANCE stops the recipe.
LOADTEST_URL = url=$${BASE_URL:-}; [ -n "$$url" ] || url=http://localhost:$$(bash -c '. scripts/dev-env.sh && dev_env "$$(pwd -P)" && echo "$$API_PORT"') || exit 1

loadtest:       ## k6 load test against a running API (SCRIPT=patch-sheet.js|capacity.js|concurrency.js|onboarding.js|soak.js|stress.js|auth-storm.js; BASE_URL, RATE, DURATION, USERS, STAGES, STEP_SECONDS; K6_OUT=experimental-prometheus-rw streams to dev-observability)
	@$(LOADTEST_URL); \
	docker run --rm -i --network host -v $(CURDIR)/loadtest/k6:/scripts:ro \
		-e BASE_URL=$$url -e RATE -e DURATION -e USERS -e STAGES -e STEP_SECONDS -e MAX_VUS -e P95_BUDGET_MS -e VARIANT -e CONCURRENCY -e ITERATIONS -e ONBOARDING_RATE -e SOAK_RATE -e SOAK_SECONDS -e STRESS_STAGES -e LOGIN_STAGES -e BACKGROUND_RATE \
		-e K6_PROMETHEUS_RW_SERVER_URL=$${K6_PROMETHEUS_RW_SERVER_URL:-http://localhost:9090/api/v1/write} \
		-e K6_PROMETHEUS_RW_TREND_STATS=p\(95\),p\(99\),avg,max -e K6_PROMETHEUS_RW_PUSH_INTERVAL=5s \
		grafana/k6:0.57.0 run $${K6_OUT:+--out $$K6_OUT} /scripts/$${SCRIPT:-patch-sheet.js}

loadtest-seed:  ## Seed USERS accounts (1 sheet each) so load tests start on a populated DB; idempotent (BASE_URL, USERS)
	@$(LOADTEST_URL); \
	docker run --rm -i --network host -v $(CURDIR)/loadtest/k6:/scripts:ro \
		-e BASE_URL=$$url -e USERS=$${USERS:-1000} -e ACCOUNT_PREFIX -e SEED_PARALLELISM \
		grafana/k6:0.57.0 run /scripts/seed.js

loadtest-dev:   ## EVERYTHING in one command, all in containers: DB + API + Grafana + k6 PATCH run, torn down after (SCRIPT=capacity.js|concurrency.js|onboarding.js|soak.js|stress.js|auth-storm.js; KEEP_UP=1 keeps Grafana; RATE/DURATION/USERS/STAGES)
	@scripts/loadtest-dev.sh

dev-observability: ## Prometheus + Grafana for `make dev` (Grafana: http://localhost:3000, dev only)
	@docker compose -f deploy/docker-compose.dev-observability.yml up -d

dev-observability-down: ## Stop the dev Prometheus + Grafana
	@docker compose -f deploy/docker-compose.dev-observability.yml down

mocks:          ## Generate mocks (after interface changes)
	@go tool mockery

mocks-check:    ## Verify the generated mocks are current and live only under mocks/
	@go run ./scripts/ci/cmd/mocks-check
	@$(MAKE) --no-print-directory mocks
	@git diff --exit-code -- ':(glob)**/mocks/**'

migrate-emails: ## Repair legacy email addresses (dry run; ARGS="-apply" writes)
	@go run ./backend/cmd/canonicalize-emails $(ARGS)

# dev-db starts a clean MongoDB replica set rs0 with a keyfile, so authorization is
# on and DATABASE_URI must carry the root credentials: the app, `make run` and
# `make test-race` connect with the same ones. Credentials are used verbatim, do
# not percent-encode them. The keyfile volume persists between runs; the data does not.
dev-db:         ## Run only MongoDB locally as replica set rs0 with the root credentials from DATABASE_URI; stop with: docker stop legnaris-mongo
	@creds=$$(printf '%s' "$$DATABASE_URI" | sed -nE 's#^mongodb://([^/@]+)@.*#\1#p'); \
	[ -n "$$creds" ] || { echo "DATABASE_URI must carry the root credentials, e.g. mongodb://root:legnaris-dev-only@localhost:27017/?replicaSet=rs0&retryWrites=true&authSource=admin (see .env.example)" >&2; exit 1; }; \
	docker volume create legnaris-mongo-keyfile >/dev/null && \
	docker run --rm --entrypoint sh -v legnaris-mongo-keyfile:/etc/mongo-keyfile \
		-v "$(CURDIR)/deploy/mongodb:/provision:ro" \
		mongo:7.0 /provision/keyfile.sh /etc/mongo-keyfile && \
	docker run --rm --name legnaris-mongo -p 27017:27017 \
		-v legnaris-mongo-keyfile:/etc/mongo-keyfile:ro \
		-v "$(CURDIR)/deploy/mongodb:/provision:ro" \
		-d mongo:7.0 --replSet rs0 --keyFile /etc/mongo-keyfile/keyfile >/dev/null && \
	i=0; until docker exec legnaris-mongo mongosh --quiet --eval 'db.adminCommand({ping: 1}).ok' >/dev/null 2>&1; do \
		i=$$((i+1)); [ $$i -lt 60 ] || { echo "MongoDB did not become ready within 60s" >&2; exit 1; }; sleep 1; \
	done && \
	MONGO_INITDB_ROOT_USERNAME="$${creds%%:*}" MONGO_INITDB_ROOT_PASSWORD="$${creds#*:}" \
		docker exec -e MONGO_INITDB_ROOT_USERNAME -e MONGO_INITDB_ROOT_PASSWORD \
		-e MONGO_RS_MEMBER=localhost:27017 legnaris-mongo sh /provision/bootstrap.sh /provision/init/00-replset.js >/dev/null

## --- Web client (React/Vite/TypeScript PWA) ---------------------------------
## Local parity with the ci-web.yml pipeline (sec-scan is local only); run after any change under web/.

lint-web:       ## Client format-check, ESLint (anti-XSS) and type-check
	@cd web && npm run format:check && npm run lint && npm run typecheck

test-web:       ## Client unit and rendering tests (Vitest)
	@cd web && npm test

sec-scan:       ## Client security checks (local only): SCA, secret scan, lockfile integrity
	@cd web && npm audit --audit-level=high
	@cd web && npm audit signatures
	@cd web && npx lockfile-lint --path package-lock.json --type npm --validate-https --allowed-hosts npm
	@if command -v gitleaks >/dev/null 2>&1; then \
		gitleaks dir --no-banner --redact --config .gitleaks.toml . ; \
	else \
		echo "sec-scan: gitleaks not installed locally; skipping secret scan" ; \
	fi

## --- Deploy (deploy/ stack) -------------------------------------------------

deploy-up:      ## Start the production stack
	@env $(COMPOSE_ENV_UNSET) docker compose -f deploy/docker-compose.yml up -d --build

deploy-down:    ## Stop the production stack
	@env $(COMPOSE_ENV_UNSET) docker compose -f deploy/docker-compose.yml down
