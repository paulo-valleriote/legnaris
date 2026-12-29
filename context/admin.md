# Admin

## Purpose

The backoffice is the operator-only, API-only surface under `/admin/*`: read an
account's plan, subscription and quotas, grant or revoke a comp, reset today's
generation counter, queue a refund. Every write appends an `admin_audit` row.

## Why

- **API versioning (LGN-486).** The operator surface is canonical at
  `/v1/admin/*`; `/admin/*` remains a 90-day alias with `Deprecation: true`,
  `Sunset: Sun, 28 Feb 2027 00:00:00 GMT` and the shared limiter bucket. Those
  alias headers and the deprecated-request metric are applied only after the
  gate accepts the request, so an anonymous probe of `/admin/*` gets the same
  status, body and headers as an unknown path. The web client calls only the
  `/v1` routes (LGN-555), so its traffic never reaches an alias and never raises
  that metric, while the aliases remain for other consumers until the Sunset.
  The OpenAPI contract is `api/openapi.yaml`; its public copy at
  `GET /v1/openapi.yaml` omits every `/admin` path and every component used only
  by them, while the repository file keeps both for the route coverage test.
- **API only** over a UI because the surface is small and rarely used, and a UI
  would duplicate session handling and drift; cost: curl and database access.
- **A boot-time allow-list** over a role model because users carry no roles; cost:
  every admin is all-powerful, and a change needs a restart.
- **404 for every identity or routing failure** over 403/405 because anything else
  confirms the routes exist and the caller is not allowed; cost: a stale token
  looks like a wrong path.
- **The audit inside the mutation transaction** over a follow-up write because the
  row is the only record of who moved a paying account, and a crash between the
  two writes would lie either way; cost: MongoDB transactions, and a failing audit
  aborts the operation.
- **The refund queue** over a synchronous provider call because refunds already
  retry and dead-letter; cost: `202 requested` is all the operator sees.

## Flows

The gate is the same for every route: an unmatched method or path, a missing or
invalid bearer token, an id outside `ADMIN_USER_IDS` and a missing or deleting
admin all answer `404 NOT_FOUND`. Only a store failure (500) and the per-user
limiter (429) answer differently. Reads write no audit row.

```mermaid
sequenceDiagram
    Controller->>Service: action, reason, request id, client ip
    Service->>Service: validate id, reason, plan, expiry
    Service->>Transaction: WithTransaction
    Transaction->>Transaction: re-read target, refuse a deleting account
    Transaction->>Transaction: entity write, then Step(after_entity_write)
    Transaction->>Transaction: SyncPlan, plan.changed in the outbox on comp flows
    Transaction->>admin_audit: insert the audit row
    alt commit
        Transaction-->>Controller: 201, 200 or 202
    else failure
        Transaction-->>Controller: rollback, no entity change and no audit row
    end
```

## Contracts

- **The apex domain is not served here.** `paulovalleriote.io` and `www` point at GitHub Pages, so Traefik defines no router for them and requests no certificate for them. AdSense reads `ads.txt` from the apex, so that file belongs to the apex site and must list the same publisher id as `ADSENSE_CLIENT`; AdSense also reviews whatever the apex serves. A commented `ROOT_DOMAIN` stays in `deploy/.env.example` so an environment that still sets it passes the CD key check.

- **The API runs as production (LGN-720).** `deploy/docker-compose.yml` sets `APP_ENV=production` on `app`, and staging inherits it, so both refuse `STEPUP_ENABLED=false` and force the disposable e-mail check on. The load-test overlay sets `APP_ENV=loadtest` so it can turn that check off.

- **Deploy health gate excludes Prometheus.** `deploy/vps/deploy.sh` runs `up --wait --wait-timeout 180` on every service except `prometheus`, then starts `prometheus` without waiting: its WAL replay can outlast the gate, and monitoring must not roll back a healthy release.
- **Resource ceilings on every service.** Each service in `deploy/docker-compose.yml` declares `mem_limit` and `cpus`, sized from the observed peaks with headroom (Go processes under 60 MB RSS, broker about 170 MB); MongoDB pins `--wiredTigerCacheSizeGB` below its limit and RabbitMQ sets an absolute `vm_memory_high_watermark`, because both size themselves from the host RAM otherwise. `deploy/staging_test.go` fails when a service lacks them.
- **Staging shares the production VPS.** `deploy/docker-compose.staging.yml` runs the application again as the compose project `legnaris-staging` (own volumes, internal network, `.env` and checkout) with lower ceilings. Traefik, Prometheus, Loki, Alloy, Grafana, Mongo Express and the exporter are production-only: the production Traefik routes `staging-legnaris` (web, behind staging's own oauth2-proxy and GitHub OAuth App) and `staging-api-legnaris` (API), both `noindex`, and the production Prometheus scrapes staging with `env="staging"`. They meet on the network `legnaris-staging-edge`, which the production compose project creates on `up` and staging declares external (a network created by hand or by a script lacks compose's labels and breaks the production `up`); only app, web, relay, worker and the staging oauth2-proxy join it, never a data store. As staging reuses the short names, production routes and scrape targets use full container names (`legnaris-prod-app-1`).
- **Staging deploys a pull request before it merges.** The `deploy-staging` label on a same-repository pull request runs `.github/workflows/cd-staging.yml`: it builds and publishes the head commit's three images as `sha-<head>`, then sends `deploy-staging <sha> env` over the same restricted SSH key, with the `staging` GitHub Environment's `STAGING_ENV`. `ssh-entry.sh` writes that to `deploy/.env.staging` (mode 600, ignored by git) and hands over to `deploy/vps/deploy-staging.sh`, which keeps its own checkout at `<prod root>-staging`, skips the on-`main` check and has no rollback. One pull request holds staging at a time (newest run wins); production still promotes `main` through Images and Deploy VPS. Staging's compose files come from the pull request, so the label is the trust decision: only add it to a pull request you would run on the host.
- **Deploy checkout stays world-readable (LGN-520).** `deploy/vps/deploy.sh` runs under `umask 022` and runs `chmod a+rX` on the tracked `deploy/` files after checkout, because containers read the mounted configs as non-root users (Prometheus as `nobody`). `ssh-entry.sh` applies its 077 umask only while writing `deploy/.env`, then restores the previous one. Since Prometheus is outside the health gate, a config it cannot read leaves it crash-looping, with every Grafana dashboard empty, and the deploy still passes.

- **Traefik dynamic config is a directory mount.** `deploy/traefik/` is mounted read-only at `/etc/traefik/dynamic` and watched by the file provider, so a deploy that replaces `dynamic.yml` (new inode) reaches the running proxy without a restart; a single-file bind mount would keep serving the old file.

- **AdSense settings (LGN-335).** `ADSENSE_CLIENT` and `ADSENSE_SLOT_{CATALOG,CAMPAIGNS,LANDING}` are optional deploy env keys (commented in `deploy/.env.example`, so the CD key check never requires them) passed to the web container, which writes them into `/config.json` and publishes `/ads.txt`; empty or invalid values turn ads off. The Traefik `web-security-headers` CSP admits the Google ad and CMP origins (`script-src`, `connect-src`, `frame-src`, `img-src https:`), the API's `wss:` origin for the Campaign chat, and must stay identical to `web/config/security_headers.ts`. The chat pings every 30 s and allows 10 s for the pong; any proxy idle/read timeout must stay above that heartbeat.

- **Each environment's CSP names its own API (LGN-541).** The Traefik `web-security-headers` (production) and `staging-web-security-headers` (staging) policies each admit only their own API host in `connect-src`, over `https` and `wss`, and never the other environment's; production's policy stays identical to `web/config/security_headers.ts`. `TestCSPConnectSrcNamesItsOwnAPI` checks both environments in both directions, so copying one block into the other fails the build instead of leaving the staging Campaign chat unable to open its socket.

- **Generation timeout and lease (LGN-384).** `LLM_TIMEOUT` is an optional deploy key, commented in `deploy/.env.example` and defaulted to `120s` in `deploy/docker-compose.yml`. The worker refuses a non-positive value and derives the job budget and the claim lease from it — 391 s at the default (632 s with `GENERATION_TOOLS_ENABLED=true`) — so the setting must cover the slowest accepted model's schema and transport retries.

- **Generation breaker keys (LGN-448).** `LLM_BREAKER_THRESHOLD` (default 5) and `LLM_BREAKER_PROBE_INTERVAL` (default 60 s) are optional deploy keys, commented in `deploy/.env.example` and passed only to the worker. The environment check refuses non-positive values; the breaker opens after that many consecutive provider outages, admits one probe after the interval, closes on its success and fails a job fast as `provider_unavailable` while open.
- **Global e-mail caps (LGN-716).** The load-test and dev overlays lift them.
- **Generation tools flag (LGN-624).** `GENERATION_TOOLS_ENABLED` (default false) is an optional deploy key: commented in `deploy/.env.example`, so a `PRODUCTION_ENV` without it passes the CD key check, and passed to the worker in `deploy/docker-compose.yml` with default false. It stays off in production; turning it on needs the user's approval.

- **Default generation model (LGN-556).** `LLM_MODEL` defaults to `deepseek/deepseek-v4.1-flash-1017` in `backend/shared/env` and `deploy/docker-compose.yml`; an explicit `LLM_MODEL` in `PRODUCTION_ENV` still wins. Rollback is setting `LLM_MODEL=deepseek/deepseek-v4.1-flash` and redeploying the worker; the app refuses a `:free` variant.
- **Default reasoning effort (LGN-562).** `LLM_REASONING_EFFORT` defaults to `none` in `backend/shared/env` and `deploy/docker-compose.yml`; an explicit value still wins. The worker reads an empty value as `none`, never the provider's budget.

- **Grafana 12.4.16 (LGN-552).** Both `deploy/docker-compose.yml` and
  `deploy/docker-compose.dev-observability.yml` pin `grafana/grafana:12.4.16`,
  the fixed version that supports the signed Infinity datasource (>=11.6) and
  remains in security support. Provisioning, dashboards and alerts do not
  change; the Infinity plugin is added through `GF_PLUGINS_PREINSTALL` by
  LGN-553. Before the upgrade, stop Grafana and back
  up `grafana_data` (SQLite `grafana.db`); a downgrade is not a tag flip: stop
  the new container, restore the backup, then start the previous `11.4.0` tag.
  The production deploy has no automatic rollback for this volume.
- **Analytics consumer deploy (LGN-459).** The `analytics` compose service runs `/analytics` from the shared image on the internal network only, after MongoDB and RabbitMQ are healthy; it owns `analytics.events` and `analytics.dead` and writes `analytics_events` with the application user. `ANALYTICS_PREFETCH` (default 10) and `ANALYTICS_METRICS_ADDR` (default `:9102`) are optional keys, commented in `deploy/.env.example`; production Prometheus scrapes `legnaris-prod-analytics-1:9102` and staging `legnaris-staging-analytics-1:9102`. A missing or broken service only grows `analytics.events`; it does not block the API or the relay.
- **Analytics aggregate endpoint (LGN-460).** The same internal listener serves `GET /internal/analytics/<question>` for ADR 0014 Q1-Q6. `ANALYTICS_AGGREGATES_TOKEN` is an optional commented key in `deploy/.env.example`; set it in `PRODUCTION_ENV` only when a consumer exists, without uncommenting the example. Empty disables the routes with a boot warning, and the service sends it as `X-Analytics-Token` (missing/wrong is 404, 60 requests/minute then 429, 60-second cache, grouped cells below 5 accounts suppressed; totals and generation daily counts stay visible). It uses the application Mongo user and existing collections/indexes; there is no separate read-only analytics Mongo user or password, no Grafana MongoDB datasource and no new Mongo role. The Grafana Infinity datasource `legnaris-analytics` reads this endpoint with `X-Analytics-Token`; `product-questions` (Q1, Q1b, Q2, Q3, Q4, Q6) and `product-retention` (Q5) are provisioned from the repository; retention measures D1/D7/D28 from each member's first action and waits until cohort start + 35 days. The plugin is `yesoreyeram-infinity-datasource 4.1.8`, installed from the catalog with `GF_PLUGINS_PREINSTALL`, signed and with no unsigned allow-list. Contract and windows are in `context/analytics.md`.

| Method | Path | Body | Success |
| --- | --- | --- | --- |
| GET | `/admin/users/{id}` | — | 200 consolidated view |
| GET | `/admin/users?email=` | — | 200 consolidated view |
| POST | `/admin/users/{id}/comp` | `planId`, optional `expiresAt`, `reason` | 201 subscription |
| POST | `/admin/users/{id}/comp/revoke` | `reason` | 200 `{"status":"canceled"}` |
| POST | `/admin/users/{id}/quota/reset` | `reason` | 200 `{"status":"reset"}` |
| POST | `/admin/users/{id}/refund` | `override`, `reason` | 202 `{"status":"requested"}` |

**Allow-list.** `ADMIN_USER_IDS` is comma-separated canonical user ids (the
`users._id` value), trimmed with blanks dropped; unset or empty disables every
route. Each id is validated at boot and a malformed, uppercase or non-v7 value
makes the API refuse to start, naming the value. Requests authenticate with a
normal access token in `Authorization: Bearer`, not the cookie session.

**Errors.**

| Status | Code | When |
| --- | --- | --- |
| 400 | `INVALID_REQUEST` | malformed id, blank reason, reason over 500 runes or with control/format characters, free or unknown plan, expiry under an hour ahead, missing or malformed e-mail |
| 400 | `INVALID_JSON` / `UNKNOWN_FIELD` | unreadable body or unknown body field |
| 404 | `NOT_FOUND` | bad or missing token, id outside the allow-list, missing or deleting admin, unknown user, no live comp, unknown `/admin` path, wrong method, any `OPTIONS` |
| 409 | `CONFLICT` | target deleting, live subscription in `pending`/`active`/`past_due`, live subscription not a comp, comp changed concurrently |
| 409 | `REFUND_NOT_ELIGIBLE` | `details.reason` is `window_expired`, `already_used`, `not_subscribed` or `comp_not_refundable` |
| 429 | `RATE_LIMITED` | `/admin/*` shares the other user routes' per-user budget |
| 500 | `INTERNAL_ERROR` | store, plan-sync or transaction failure; nothing committed |

**Reason.** Mandatory on every write, trimmed, one to 500 runes, no control or
format characters, stored verbatim.

**View.** `user{id,email}`, `plan` from `users.plan` (the single source of truth),
`subscription` (null when none) and
`daily_quota{limit,used,remaining,resets_at}`. A Free account reports zero
remaining; AI generation is paid-only. The e-mail lookup tries the canonical
lowercase address, then the parsed spelling.

**Operations.** `planId` must be a real non-free plan and `expiresAt` at least one
hour ahead; an expired comp is CAS-canceled before the new one is inserted.
Revoke cancels the live comp immediately, and repeating it after a concurrent
cancel still answers 200 with a fresh audit row. Quota reset deletes today's
counter (idempotent). `override` skips only the refund window,
never a second refund, a missing paid subscription or a comp.

**Audit.** `_id` (UUID v7), `actor_user_id`, `action` (`comp.grant`,
`comp.revoke`, `quota.reset`, `refund.request`), `target_user_id`, `payload`,
`reason`, `request_id`, `client_ip`, `created_at`. `request_id` is the
server-generated `X-Request-ID` (a client value is ignored) and `client_ip` the
resolved client address. There is no update or delete path; boot indexes
`created_at`, target plus `created_at` and actor plus `created_at`.

## Code map

- `backend/internal/admin` — types, ports and messages in `admin.go`, reads and
  `quota/reset` in `service.go`, the insert-only audit store in `store.go`.
- `backend/internal/app` — `admin.go` routes, `router.go` group and 404 masks,
  `bootstrap.go` assembly; `backend/internal/auth/admin.go` the gate and the
  step-up middleware.
- `backend/shared/env/env.go` for `ADMIN_USER_IDS`, `backend/shared/db/indexes.go`
  for the `admin_audit` indexes.
- `backend/internal/billing` — `comp.go` (comp store and expiry claim/cancel),
  `comp_expiry.go` (hourly queue and handler), `plan_sync.go` (shared Free/Paid
  sync and `plan.changed`), `refund.go` (`RefundDenial`, the queue and
  `comp_not_refundable`) and `store_refund.go`.
- `deploy/grafana/dashboards/` — the provisioned API, load-test, email, funnel, `llm-generation`, `product-overview`, `product-questions` and `product-retention` dashboards; the funnel one covers home visits, hero CTA clicks and the 24-hour first-Sheet activation baseline, `llm-generation` covers provider latency, tokens, cost, invalid output, schema retries and the breaker, `product-overview` is the ADR 0014 Prometheus dashboard for activation, the daily cap, LLM outcome mix and the 429 refusal upper bound, and `product-questions`/`product-retention` read the internal aggregates endpoint through the `legnaris-analytics` Infinity datasource.
- `.github/workflows/ci.yml` — the code suites and the `gate` job, which
  judges the suite results through `scripts/ci/cmd/gate-check`, runs the
  whole-tree checks (context map, MongoDB URIs, English, gitleaks) and
  `backend/cmd/markdown-check`: `context/markdown-allowlist.txt`, and 20 KB per
  context or design doc (`context/size-allowlist.txt`, exact sizes). It backs the
  `Write`/`Edit`/`MultiEdit` hook (list only). Its `go-lint` job also runs every hook test suite under
  `scripts/hooks/`, including the session check that reports missing local
  tools. Its path filters
  include the files each suite reads from outside its own tree. That covers `proof.yml`
  and `risk.yml`, whose permission tests live under `scripts/ci/gate`, and
  `DESIGN.md` with `docs/design/`, which the web design test reads.
- `.github/workflows/pr-policy.yml` — the `context docs updated`,
  `PR title carries a Jira key` and `changed code ships tests` jobs, aggregated
  by `policy-gate`. Pull requests authored by `dependabot[bot]` skip only the
  first two; both gates still run, and a human PR missing either check still
  fails.
- `.github/workflows/proof.yml` — report only, outside both required checks:
  `scripts/ci/cmd/proof-report` runs each new or changed Go test on the merge
  base (with the branch's test files) and on the branch, and posts one comment
  on the pull request. Only the job that comments can write, and it checks out
  nothing. A test that uses a new symbol is `inconclusive`.
- `.github/workflows/risk.yml` — labels each pull request `risk:high` or
  `risk:low` through `scripts/ci/cmd/risk-label`; `scripts/ci/risk` holds the
  sensitive areas. It runs on `pull_request_target`, so the base branch decides,
  and it never checks out pull request code. Label only.
- `.github/workflows/prompt-evals.yml` — the generation prompt eval, manual and
  monthly only, never on a pull request; it pins `LLM_REASONING_EFFORT=none`,
  refuses an empty `LLM_EVAL_MODEL`, reads the `OPENROUTER_API_KEY` secret, and
  fails when a suite misses the 90% gate or the US$ 1.00 per-suite cost cap.
  The workflow uploads the suite results, traces and reports from
  `evals/generation/.artifacts/` as the `generation-eval-<run_id>` artifact.
- `.github/workflows/repetition-evals.yml` — the on-demand repetition eval,
  `workflow_dispatch` only and never scheduled or triggered by a pull request;
  it pins `LLM_REASONING_EFFORT=none`, refuses an empty `LLM_EVAL_MODEL`, reads
  the `OPENROUTER_API_KEY` secret, caps each block at US$ 1.00 and uploads
  `evals/generation/.artifacts` as `repetition-evals-<run_id>`.

## Tools & dependencies

- MongoDB with replica-set transactions; one `db.Transactor` guards the entity
  write, the plan sync and the audit row.
- The billing ledger and plan sync, quota store, plan source, events outbox, the
  relay queues `billing_refunds` and `billing_comp_expiry`, `idgen`, `apperr`,
  `json` and the per-user limiter; no admin UI or external backoffice SDK.

## Known limits

- The six routes are now live: the gate, the two reads, `quota/reset`, `comp`,
  `comp/revoke` and `refund`; `refund` accepts `override` and `reason`, writes
  `refund.request` and never overrides a used refund, a missing paid
  subscription or a comp.
- Production exposure still relies on the operator network; the per-admin
  step-up is implemented for every write with the single `admin_write` action.
  The controller consumes the grant only after the admin gate, request
  validation (reason, plan, expiry, target) and the deterministic target
  pre-check: a 400, 404 or deterministic 409 never burns it. A 500 or the
  comp-changed race after the consume may still burn the grant, because the
  consume stays before the mutation; the transaction re-checks the target
  optimistically. The route middleware no longer consumes the grant.
- No role model, per-action permission or read auditing; the allow-list is
  all-or-nothing and only changes on restart.
- Raw database reads go through Mongo Express at `ops/mongo`, read-only on
  `legnaris` as `legnaris_view` with admin mode off: no server stats and no
  other databases (LGN-321).
- The audit has no retention or rotation; it grows forever and is queryable only
  through the database.
- The limiter can answer 429, the one gate failure not masked as 404.
- Refunds are asynchronous: 202 means queued on `billing_refunds`; re-read the
  account to confirm the provider refund and cancellation.
- Comp expiry is a system transition: `billing_comp_expiry` cancels expired comps
  hourly without an audit row, so a plan change can have no `admin_audit` entry.
  If the queue exhausts its five attempts, the comp stays live and the Plan stays
  paid until a manual `comp/revoke`; there is no expiry alert.
- One account per call; no bulk operation and no search beyond an exact e-mail.

The CI race job writes `coverage.out` and `scripts/coverage-gate.sh` enforces at least 80% of real
backend statements, excluding generated `mocks/` packages and `billingtest/` helpers;
`scripts/coverage_test.sh` covers the gate itself. The same `go-lint` job runs `scripts/local-ai_test.sh`, which covers the local model setup of `make dev-ai` with stubbed hardware probes and a stub Ollama server, plus the `LOCAL_AI=1` wiring of `dev.sh` and `dev-paid.sh` against a stubbed docker. The November 2026 baseline was 87.5% real; after #325/#329 the gate measures 87.1%
(60.6% counting generated mocks naively in either tree); `make coverage` reproduces it with `DATABASE_URI`.
Before a suite touches MongoDB, `dbtest.Client` waits up to 60 s for `hello().isWritablePrimary`; the
race job raises the ping, server-selection and connect timeouts, so a transient election or a loaded
runner fails explicitly instead of a flaky package. It and the no-service job pass `-timeout 20m` to `go test`
because the generation suites can exceed the ten-minute package default on a loaded runner.
