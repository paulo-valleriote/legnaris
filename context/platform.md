# Platform

## Purpose

Legnaris runs on one VPS as a Docker Compose stack behind Traefik, and every
change reaches it through a pull request that passes one CI gate and a deploy
that pins an immutable image. This file explains that machine, the pipeline that
feeds it, the observability that watches it, and the tools that build and check
the code. It is the place to record a tool change: a new linter, a replaced
scanner or a new CI job is documented here in the same pull request.

## Why

- **One VPS with Compose over a k3s cluster with Argo CD.** A single host, one
  database volume and one operator do not earn a control plane, sync controller,
  sealed secrets and a second deploy path. Compose files are reviewable, and a
  deploy is a checkout plus an image pull, so failures are visible in
  `docker compose ps` and logs. Cost: no scheduler, no self-healing across nodes
  and no rolling update beyond recreating a container; host loss is total
  downtime and the volumes stay tied to it. The earlier GitOps setup was built,
  then removed.
- **Images built once in CI, never on the host.** The API, web and broker images
  are published to GHCR under the commit SHA, and the VPS only pulls them.
  Building on the host would tie production to its toolchain and make a rollback
  a rebuild. Cost: a failed publish blocks every deploy, and the stack is only
  as reproducible as the registry.
- **One application image, several binaries.** `/app`, `/relay`, `/worker`,
  `/analytics`, `/canonicalize-emails` and `/migrate-sheet-kinds` share a build
  and version because they share domain code; `/analytics` owns the product
  event consumer and its `ANALYTICS_METRICS_ADDR` (`:9102`),
  `ANALYTICS_PREFETCH` (`10`) and optional `ANALYTICS_AGGREGATES_TOKEN` knobs;
  the same listener serves the internal aggregate endpoint; cost: a bump
  rebuilds all and the image is larger.
- **A single-member MongoDB replica set with a keyfile.** Transactions and
  change streams require a replica set, so production runs `rs0` even on one
  host, and the keyfile turns authorization on. Cost: no failover; the replica
  set buys consistency features, not availability.
- **Traefik with a file provider and no Docker socket.** Routing is a committed
  file that can be reviewed and tested, and the edge proxy never receives the
  Docker API. TLS comes from Let's Encrypt over HTTP-01. Cost: adding a service
  means editing and reloading the file, and one unsupported option disables
  every route.
- **Path-filtered CI on a metered plan.** A `changes` job decides whether the
  Go, web or image suites are needed, and an always-running `gate` accepts a
  skip only for a suite whose filter is false, so a docs-only pull request
  spends almost nothing. Cost: a filter that misses a dependency can skip a
  suite, so the list is reviewed like code.
- **Title and label checks live apart from the suites (LGN-697).** GitHub reads
  a required check from the latest run of its workflow on the head commit, so
  every run of `ci.yml` must report the suites' verdict, and it listens only to
  events that change code. Cost: a second required check, `policy-gate`.
- **Actions pinned by commit, Dependabot monthly.** A retagged action cannot
  execute in the pipeline, and Dependabot proposes the bumps instead of a
  floating major tag doing it silently. Cost: bumps are manual and batched.
- **Deploy only after the artifact and configuration are proven.** The pipeline
  refuses a commit that is not on `main`, images that were not published, and a
  production environment whose keys do not match the example. The SSH key is a
  forced command, the environment file travels on standard input, and the host
  writes it at mode 600. There is no approval gate because there is one
  maintainer; cost: merging to `main` is the production action.

## Flows

### Pull request to production

```mermaid
flowchart LR
  PR[Pull request] --> CH[changes: path filters]
  CH --> L[go-lint and go-race]
  CH --> W[web-quality and web-e2e]
  CH --> I[images-build]
  PR --> POL[pr-title, context-docs, tests-required] --> PG[policy-gate]
  L --> GATE[gate]
  W --> GATE
  I --> GATE
  PG --> IMG
  GATE --> IMG[Merge to main, then Images: publish sha tags]
  IMG --> CD[Deploy VPS: checks, SSH, up --wait, probe]
  CD -->|startup fails| R[Rollback previous sha]
```

A pull request runs only the suites its diff needs, plus the two gates; the merge runs
no new tests because the tree already passed it. The merge publishes the images,
and that is what triggers the deploy.

A failed deploy rolls back to the SHA recorded on the VPS and exits non-zero. A
manual redeploy or forward rollback is a `Deploy VPS` run with a SHA already on
`main` and published, with the same checks; runs are serialized, never cancelled
midway.

### Local development

```mermaid
flowchart LR
  D[make dev] --> S[scripts/dev.sh]
  S --> M[Clean MongoDB rs0 and RabbitMQ]
  S --> P[Build api, relay and worker]
  P --> A[API on 8080 and Vite on 5173]
  S --> C[Ctrl-C: remove containers and volumes]
```

No Traefik, OAuth or observability. Codes are printed and data starts empty.
A linked worktree has its own names and ports (`scripts/dev-env.sh`).
`scripts/dev.sh` exports `APP_ENV=development`, which is what makes Draft
Templates visible and creatable there; production sets `production`,
so Drafts stay hidden.

`make dev-ai` runs the same script with `LOCAL_AI=1`: `scripts/local-ai.sh` picks a
Qwen model for this machine's memory, downloads it through Ollama and derives
`legnaris-local` with a 16384-token context, and `scripts/dev.sh` enables
generation against it. `make dev-paid EMAIL=...` writes a comp subscription into
the development container, because generation is paid-only.

## Contracts

- **E-mail caps.** Two global keys: see [auth](auth.md).
- **Generation tools flag (LGN-624).** `shared/env` reads `GENERATION_TOOLS_ENABLED` with default false, next to `GENERATION_ENABLED`; a non-boolean value keeps the default, and the worker alone uses it.
- **Level-up keys (LGN-749).** `shared/env` reads `LEVEL_UP_ENABLED` (default false) and `LEVEL_UP_DAILY_CAP` (default 100). The cap has its own reader: unlike the other integer keys, `0` is kept and a negative value fails the boot check; only a non-number falls back to the default.
- **Required checks.** The `main` ruleset must require exactly `gate`
  (`ci.yml`) and `policy-gate` (`pr-policy.yml`). `gate` passes only when every
  suite the diff needs ran and passed; a skip is accepted only for a suite whose
  path filter is false. Both names are reported only for a pull request into
  `main`; other bases report `gate (stacked)` and `policy-gate (stacked)`.
  `ci.yml` ignores title, body, label and base edits. After retargeting a pull
  request to `main`, push or close and reopen it, or `gate` stays missing.
  `policy-gate` covers the title, context and tests-required checks and re-runs
  on titles, labels and base changes.
- **Whole-tree checks.** The context map and context files, tracked MongoDB
  URIs, the markdown allow-list, English-only sources and the secret scan run
  inside `gate` for every diff.
- **Path filters.** The `changes` job classifies the diff as `go`, `web` or
  `images`; the lists live in `ci.yml`. Each includes the files its suites read
  from outside their own trees, and `scripts/ci/gate` guards the known ones. A
  new outside read goes into both.
- **Image identity.** Published images are `ghcr.io/<owner>/legnaris-app`,
  `legnaris-web` and `legnaris-rabbitmq`. The immutable tag is
  `sha-<full 40-hex commit>`; `v*` tags add a version. The VPS override requires
  `IMAGE_TAG` and drops every `build:` section, so an unset tag fails rather
  than falling back to `latest`.
- **Deploy trigger and checks.** `Deploy VPS` runs when `Images` completes
  successfully for a push to `main`, or by manual dispatch with a SHA. It uses the `production` environment and
  the secrets `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`, `VPS_KNOWN_HOSTS` and
  `PRODUCTION_ENV`, and proves before SSH that the SHA is an ancestor of `main`,
  that the three image manifests exist for `sha-<SHA>`, and that `PRODUCTION_ENV`
  has exactly the active keys of `deploy/.env.example` (comment-only keys are
  optional). A failure stops with the VPS untouched.
- **Restricted channel.** The CI key's authorized line runs
  `deploy/vps/ssh-entry.sh` under `restrict` and a forced command. It accepts
  only `deploy <40-hex sha>` or `deploy <40-hex sha> env`; the second form writes
  the environment file from standard input atomically at mode 600 before handing
  over to `deploy/vps/deploy.sh`. The key cannot open a shell.
- **Host deploy.** `deploy.sh` refuses a SHA that is not on `origin/main`, checks
  it out detached under `umask 022` and makes the tracked `deploy/` files
  world-readable, because the containers (Prometheus runs as `nobody`) read the
  mounted configs as non-root users; `ssh-entry.sh` keeps its 077 umask to the
  environment file only. It then pulls the images, runs
  `docker compose up -d --remove-orphans --wait --wait-timeout 180`, and records
  the SHA in `deploy/.deployed_sha` only on success; on failure it redeploys the
  previous SHA.
- **Post-deploy probe.** The run checks
  `https://api-legnaris.paulovalleriote.io/health` and the web root with 12
  attempts, 10 seconds apart and a 10-second timeout each.
- **Edge and topology.** `legnaris.paulovalleriote.io` serves the web client and
  `api-legnaris.paulovalleriote.io` the API, both public.
  `ops-legnaris.paulovalleriote.io` serves `/grafana`, `/prometheus`, `/mongo`,
  `/rabbitmq` and the OAuth callback behind oauth2-proxy's GitHub login and the
  `GITHUB_USER` allowlist. The project is `legnaris-prod`; only ports 80 and 443
  are published, `web` joins `edge` alone, and the database, Redis, broker,
  relay, worker, analytics, exporter and observability sit on `internal` only. `/health`
  is public and rate limited; `/ready` and `/metrics` are not publicly routed.
- **Data services.** MongoDB provisions three least-privileged accounts on every
  start (`legnaris_app` read/write, `legnaris_exporter` server metrics,
  `legnaris_view` read-only, used by Mongo Express with admin mode off needing
  no server-wide privileges); no service connects as root. RabbitMQ keeps
  delivery queues in the `legnaris` vhost with an application account that
  cannot open the console and a separate operator account that can. Redis is
  memory-only with `noeviction` and limiters fall back to per-process
  counting when it is unreachable. `backend/shared/db` ensures the indexes at
  boot, including `generations_user_id_newest` for the pending draft in `GET /me/plan` and the
  sparse `generations {sheet_id, created_at}` index for
  per-sheet generation queries, the `level_up*` indexes ([generation](generation/api.md)), the `sheets {owner_id, updated_at, _id}` and
  `{owner_id, kind, updated_at, _id}` indexes for the library, the `campaign_chat_messages {campaign_id, created_at, _id}` chat history/resume index, the partial `campaign_chat_messages {campaign_id, deleted_at}` index (`deleted: true`) for offline tombstones, and insert-only `admin_audit` indexes (`created_at`, `target_user_id + created_at`, `actor_user_id + created_at`).
- **Runtime configuration.** Processes read the environment through
  `backend/shared/env`; keys and defaults are in `.env.example`,
  `deploy/.env.example` and the owning context files. Production receives the
  whole file as one GitHub environment secret; rotation is editing it and
  redeploying. `LLM_MODEL` defaults to `deepseek/deepseek-v4.1-flash-1017`; an
  explicit value wins, and rollback is setting the previous id
  `deepseek/deepseek-v4.1-flash` before a worker redeploy. `LLM_REASONING_EFFORT`
  defaults to `none`; an explicit value overrides it. `APP_ENV` is the one key that changes a domain rule: the API
  passes it as an explicit option into the Template registry and the Sheet and
  Generation services, and only a trimmed, case-insensitive `development` lets
  Draft Templates through. Deployed API and worker set `production`, and `scripts/dev.sh` exports
  `development`; a bare `go run` hides Drafts. `LLM_TIMEOUT` defaults to 120 s in
  `backend/shared/env/env.go`, and the worker derives its job budget and claim
  lease from it. `LLM_BREAKER_THRESHOLD` (default 5) and
  `LLM_BREAKER_PROBE_INTERVAL` (default 60 s) must be positive and configure the
  generation provider circuit breaker.
- **Home funnel metrics (LGN-346).** `POST /funnel/home` takes
  `{"event":"visit"}` or `{"event":"cta_click"}` and answers 204; it is public
  and IP rate limited through the same public limiter settings as
  `/csp-report`, stores no cookie, identifier or per-user record, and only
  increments `legnaris_funnel_home_visits_total` or
  `legnaris_funnel_home_cta_clicks_total` in the API process. A browser
  `sendBeacon` may attach same-origin cookies on the wire; the endpoint neither
  reads nor stores them. The API refreshes `legnaris_funnel_accounts`,
  `legnaris_funnel_first_sheet_within_24h` and its `_ratio` every 15 minutes
  from the existing timestamps: an active account counts when its earliest
  Sheet `created_at` is at most 24 hours after the account `created_at`, and an
  account in `deleting` or `deletion_dead` is excluded. Those three are gauges
  of the current database, so deleting an account lowers them. The dashboard is
  `deploy/grafana/dashboards/legnaris-funnel.json`.
- **API alias deprecation (LGN-486).** Every unversioned alias increments
  `legnaris_http_deprecated_requests_total{route}` after the response; the label
  is the registered route pattern, never the raw path. The request also carries
  `Deprecation: true` and `Sunset: Sun, 28 Feb 2027 00:00:00 GMT`, and the
  alias/`/v1` pair shares the existing path-independent limiter key.
- **Generation metrics (LGN-448).** `backend/internal/platform/metrics` implements `generation.WorkerObserver`: each `llm.Client.Generate` call records `legnaris_gen_ai_client_operation_duration_seconds` and, on success, `legnaris_gen_ai_client_token_usage`; the provider-reported cost feeds `legnaris_gen_ai_cost_usd_total`, and a missing or negative cost increments `legnaris_gen_ai_cost_unknown_total` instead of adding zero. Invalid outputs and scheduled schema retries have their own counters, and the worker's breaker exports `legnaris_gen_ai_breaker_open` and `..._breaker_opened_total`. Labels are the response model, prompt version, result and token type only, never a sheet or user id. The worker serves them on its own listener; the dashboard is `deploy/grafana/dashboards/llm-generation.json`, and the dev Prometheus scrapes the local worker on port 9101.
- **No credential in the repository.** The only repository secret is none: the
  pipeline uses the automatic `GITHUB_TOKEN` (`packages: write` on the image
  job, push events only) plus the deploy environment secrets above, and a job
  that needs anything else documents it in its own workflow header.

`step_up_grants` stores the SHA-256 of the opaque step-up token with the user, action, expiry and
consumption time; the unique token-hash index and the expiry TTL live beside the auth challenge
indexes. Metrics `step_up_issue_total`, `step_up_verify_total{result}` and
`step_up_denied_total{action,reason}` cover issuance, verification and refusal. The operator
allow-list is `ADMIN_USER_IDS` (comma-separated canonical user ids); unset disables `/admin/*` and a
malformed value refuses to boot. `STEPUP_ENABLED`
defaults to true; `Validate` fails the boot when it is off while `APP_ENV` is production or staging.

## Code map

| Path | What it owns |
| --- | --- |
| `.github/workflows/` | The pull-request pipeline and gate, the image publish and the VPS deploy. |
| `.github/dependabot.yml` | Monthly update pull requests. |
| `deploy/docker-compose.yml` | The production stack, networks, volumes and health checks. |
| `deploy/docker-compose.vps.yml` | Override that swaps local builds for SHA-tagged GHCR images. |
| `deploy/docker-compose.dev-observability.yml`, `deploy/docker-compose.loadtest.yml` | Dev Prometheus and Grafana, plus the throwaway load-test overlay. |
| `deploy/traefik/` | Static flags, routes, middlewares, headers and the OAuth gate. |
| `deploy/mongodb/` | Keyfile, `rs0` initiation and user provisioning. |
| `deploy/rabbitmq/` | Pinned broker image, Prometheus plugin, vhost and accounts. |
| `deploy/prometheus/`, `deploy/grafana/`, `deploy/loki/`, `deploy/alloy/` | Scrape targets, alerts, dashboards, log store and Docker-log collector. |
| `deploy/vps/` | Bootstrap, forced-command entry and deploy/rollback scripts. |
| `deploy/cd/` | Ancestry, image, environment-key and probe helpers. |
| `deploy/.env.example` | The key contract checked against the production environment. |
| `Dockerfile`, `web/Dockerfile` | The application image (five binaries, distroless) and the nginx web image. |
| `Makefile`, `scripts/dev*.sh`, `scripts/local-ai.sh`, `scripts/loadtest-dev.sh`, `loadtest/k6/`, `orca.yaml`, `scripts/orca-setup.sh` | Local entry points, k6, Orca worktree setup. |
| `.golangci.yml`, `.mockery.yaml`, `.githooks/pre-commit` | Linter set, mock targets and the local format hook. |
| `web/vite.config.ts`, `web/playwright.config.ts`, `web/e2e/` | Vitest coverage gates and the browser suite. |
| `scripts/capture-flow.sh`, `web/e2e/capture/` | Flow recordings, never in CI. |
| `backend/shared/env`, `backend/internal/platform`, `backend/internal/sweeper` | Configuration, health, metrics, HTTP and realtime limits, CORS (allows `X-Step-Up-Token`, exposes `X-Request-ID`, `ETag` and `Content-Disposition`), client IPs, Ollama client and background clean-up. |
| `backend/internal/funnel` | Mongo milestone store and the 15-minute refresher behind the home funnel gauges. |
| `.claude/settings.json`, `scripts/hooks/`, `.claude/skills/`, `.claude/agents/` | The dotenv read denials, the authoring hooks, the skills and the read-only `reviewer` agent run before a pull request. |

## Tools & dependencies

- **Go 1.26.12** (`go.mod`, also the image builder) and **Node 24**
  (`web/.nvmrc`). Both are pinned so a local run and CI compile the same code.
- **github.com/coder/websocket v1.8.15** for the API-side WebSocket upgrade and
  control frames; the only runtime dependency added for the Campaign chat.
- **@tanstack/react-query 5.108.4** for the client data layer, pinned in
  `web/package.json` and `web/dependency-allowlist.json`; when a screen mounts
  with an entry it cannot reuse as fresh, it refetches the Template and the
  Sheet's Campaign list, so the action bar can repaint one fetch later (LGN-569).
- **golangci-lint v2.13** with the error, vet, static analysis, unused code,
  complexity (15), duplication (150 tokens) and repeated-literal linters, plus
  **gofmt** and **`go mod tidy -diff`**. Tests are exempt from the size linters
  and the module files must stay canonical.
- **shellcheck** over the deploy, script and hook shell files. They run as
  root-equivalent on the host or gate local work, where quoting bugs are costly.
- **mockery v2**, a Go tool in `go.mod` configured by `.mockery.yaml` that
  generates the `mocks/` packages used with `NewMockX(t)`; hand-written mocks
  drift, while generated ones fail to compile when the interface changes.
- **ESLint 9, Prettier 3, TypeScript 6 and Vite 8**, with the React, hooks,
  accessibility, `no-unsanitized` and security plugins. The anti-XSS and a11y
  rules are why web lint blocks, and Prettier removes formatting debate. The web
  tooling pins live in `web/package.json` and `web/dependency-allowlist.json`:
  Prettier 3.10.2, typescript-eslint 8.74.0, eslint-config-prettier 10.1.9,
  `@testing-library/user-event` 14.6.13 and `@types/react` 19.3.3 (LGN-567).
  `react-router-dom` is pinned at 7.18.7 (LGN-651, GHSA fixes in 7.18.5–7.18.7).
  `web/package.json` also has an `overrides` entry pinning the transitive `glob` to
  14.0.9 for the PWA build chain (`workbox-build`, dev-only, not in the browser bundle):
  it clears the `glob` and `minimatch` advisories that the parent ranges could not
  reach. `minimatch` is not overridden globally because `eslint-plugin-jsx-a11y` needs
  minimatch 3.x as a function. `cross-spawn` and `terser` moved to their patched
  non-major versions through the lockfile.
- **Vitest 5** with jsdom 31, Testing Library and `@vitest/coverage-v8`; coverage
  thresholds (about 90% of lines and statements) fail on a regression. jsdom 31
  applies the stylesheets to its accessibility computation, so a unit test that
  needs the phone-only sticky bar visible sets that width-dependent style itself,
  and the browser suite proves the real widths.
- **Playwright 1.65** with Chromium and `@axe-core/playwright`, covering
  accessibility, PWA, security headers, responsive layout and auth. Screenshot
  comparison was removed: baselines failed on noise, not regressions.
- **k6 0.57.0** from the `grafana/k6` image, for the PATCH, capacity, stress,
  soak, concurrency, onboarding and auth-storm scenarios with optional
  Prometheus remote write; the pinned image keeps results comparable.
- **Docker Compose 2.24 or newer**, because the VPS override uses the `!reset`
  tag. CI also runs `docker compose config` against `deploy/.env.example`,
  proving every required variable is wired into a service.
- **GitHub Actions, GHCR and Dependabot.** Actions are pinned by commit with the
  human version in a comment; Dependabot proposes npm and action updates
  monthly. GHCR stores the immutable images and the package is public.
- **The pre-commit hook** (`.githooks/pre-commit`, enabled by `make setup`)
  scans the staged changes with gitleaks, then formats staged Go and web files
  and re-stages them. Without gitleaks the commit fails, printing the
  pinned install command.
- **Claude tooling.** The repository commits the Jira skill and the Claude Code
  hooks: the session check that reports missing local tools, the secret guard
  over Bash, Read and Grep, the generated-mock guard, the markdown allow-list
  guard, the post-edit formatter and comment check, the stop verification of
  touched packages with its success cache, and the context reminder. The stop
  verification blocks up to three times per turn, then lets go and warns the
  user; the context reminder blocks once per distinct set of missing updates.
  The secret guard only catches accidents: `permissions.deny` in
  `.claude/settings.json` blocks file-tool reads of dotenv files, and the Bash
  sandbox, enabled per machine, extends that to every sandboxed command.
- **Local security scan.** `make sec-scan` runs `npm audit`, signature and
  lockfile integrity checks and, when installed, gitleaks. It is a developer
  command, not CI: the metered plan runs no SCA, SAST, DAST, Lighthouse or image
  scan.
- **Pinned runtime images.** Traefik v3.3, oauth2-proxy v7.8.0, MongoDB 7.0,
  Redis 7.4-alpine, RabbitMQ 4.4.0, Prometheus v3.1.0, Grafana 12.4.16, Loki
  3.3.2, Alloy v1.17.1 and the Percona MongoDB exporter 0.40.0. Grafana 12.4.16
  is the fixed version required by the Infinity datasource (>=11.6) and is
  still in security support; both the production and dev compose use it. The broker tag is
  bumped in its Dockerfile and nowhere else.

## Known limits

- **A newer run hides an older one.** A second pull request from the same head
  into another base can leave the required check waiting on the `main` pull
  request until its run is re-run.
- **The filter guard lists known reads.** A new test that reads outside its
  filter is not detected on its own.
- One host and one database member: no failover, no horizontal scaling and no
  maintenance window without downtime, so a host failure takes the site,
  observability and data together.
- Backups are manual volume copies; there is no scheduled backup, restore drill
  or off-host copy of `mongo_data`, `prometheus_data`, `loki_data`, `grafana_data`
  and `rabbitmq_data`.
- There is no staging environment. Every merge to `main` publishes images and
  deploys them, and the only pre-production signal is the pull-request gate.
- Images are not scanned, signed or pinned by digest. A compromised registry tag
  would be pulled as-is, and the scanning of earlier pipelines is not enforced.
- `go.mod` and the Docker base images are not covered by Dependabot, and no
  scheduled CI run exists, so drift in either is found only when someone looks.
- Alerts have no notification channel: nothing pages the operator. Adding
  Alertmanager or a Grafana contact point is an explicit, unconfigured step.
- Alloy mounts the Docker socket read-only to collect container logs. A
  read-only mount still allows driving the Docker API, so compromising Alloy
  compromises the host's Docker API; the edge proxy does not mount it.
- Redis is memory-only and the rate limiters fail open when it is unreachable;
  in that window each process enforces its own cap and the effective limit is
  higher than configured.
- The deploy recreates containers with `up -d --wait`; there is no blue-green
  deploy or draining beyond the stop grace period, and a rollback restores code
  and images, not data.
- The load-test acceptance for PATCH at 100 req/s with p95 under 200 ms and
  under 0.1% errors has no recorded pass. The DAG benchmark is the measured
  baseline: a 200-field full cascade at about 0.12 ms per operation sequentially
  and 0.055 ms in parallel, a `fantasy_v1` edit at about 0.069 ms, and p95 far
  below the 50 ms budget, roughly 400 times of headroom. The stress and auth
  runs are laptop numbers showing the shape of degradation (flat until
  saturation, then a sharp climb, with recovery and no errors at the top
  steps), not deployment capacity.
- The ops surface trusts one GitHub account allowlist and a shared operator
  broker account, with no further role separation.
- The funnel beacon is unauthenticated, so a client can inflate the visit and
  CTA counters within the per-address limit; they are a directional baseline,
  not an audited ledger. The activation gauges follow the current database,
  exclude deleting accounts and fall when an account is deleted.

Coverage is measured on the race CI job with `-coverprofile`; `scripts/coverage-gate.sh` sums statements
excluding the generated `mocks/` packages and the `billingtest/` helpers and fails below 80%. The
November 2026 baseline was 87.5% of real statements; after #325/#329 the gate measures 87.1%
(60.6% if generated mocks are naively counted in either tree); `make coverage` reproduces it with `DATABASE_URI`.
Before a suite touches MongoDB, `dbtest.Client` establishes one client and waits up to 60 s for
`hello().isWritablePrimary` per test process; every later `Client`/`Database` reuses that client.
A real failure is memoized, so later tests fail fast with the same message; a caller cancellation
(for example `t.Context()` ending) interrupts the establishment without poisoning the process, and
the next caller retries. `Adopt` and the cleanup drop keep `context.Background()` with their own
timeout. The race job also raises the ping, server-selection and connect timeouts, so a transient
election or a loaded runner fails with an explicit error instead of a flaky package.

The shared sweeper's `QueueSpec` takes an optional `RetryDelay(attempt)` that moves
`next_attempt_at` forward; nil keeps the immediate next pass. `event_outbox` uses its own
three-attempt cap with 5 minutes after the first failure and 30 minutes after the second;
the other queues keep their current immediate retry.
