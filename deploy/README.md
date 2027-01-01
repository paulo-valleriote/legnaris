# Legnaris — Production stack (Docker Compose + Traefik)

Self-contained stack for a single VPS: the Go app (Echo v5) + the React PWA
client (nginx) + MongoDB + observability (Prometheus, Grafana, Loki, Alloy) + a
database UI (Mongo Express), with admin access protected by **GitHub OAuth**
(oauth2-proxy) and **Traefik** at the edge.

---

## 1. Architecture and domains

```
api-legnaris.paulovalleriote.io      → Docker/Traefik              [public, no OAuth]
   └─ /                  → app API (health, templates, sheets)
legnaris.paulovalleriote.io      → Docker/Traefik              [public, no OAuth]
   └─ /                  → web client (service `web`, nginx)
ops-legnaris.paulovalleriote.io      → Docker/Traefik              [GitHub OAuth]
   ├─ /oauth2/callback   → GitHub OAuth callback
   ├─ /grafana           → Grafana
   ├─ /prometheus        → Prometheus
   ├─ /mongo             → Mongo Express
   └─ /rabbitmq          → RabbitMQ console
```

Why split into three subdomains? Each surface has its own security rule: `api.`
and `app.` are public, `ops.` requires a GitHub login. Keeping the client on its
own origin (`app.`) is what lets the API stay a pure JSON service with a CORS
allowlist instead of serving two kinds of traffic from one host and one route
table.

**Threat model:** the `ops.` subdomain is the only administrative surface. It is
gated by GitHub OAuth at the Traefik edge; Grafana, Prometheus, Mongo
Express and the RabbitMQ console run on the `internal` Docker network only (not published, not on
`edge`), so they are reachable solely through Traefik, which enforces that
login. Their own credentials (Grafana admin, Mongo Express basic auth) are
defense-in-depth for a trusted internal network — not a substitute for the
OAuth gate. Anything that can reach those containers directly on the `internal`
network is already trusted.

---

## 2. Understanding each layer (no jargon)

### DNS — the "address book"
DNS translates names (`api-legnaris.paulovalleriote.io`) into IPs. Inside your domain you
create **records** that point subdomains to destinations:

| Record | Meaning |
|---|---|
| `A` | "this name → this IP" (e.g. `api` → `203.0.113.10`). |
| `CNAME` | "this name → another name" (e.g. `www` → `example.com`). |
| `@` or empty | the apex domain (`paulovalleriote.io`). |

The apex `paulovalleriote.io` is hosted elsewhere (GitHub Pages). You only **add** three new
records (`api`, `app` and `ops`) — leave what already exists untouched.

### Traefik — the "doorman" (reverse proxy)
Traefik sits in front of everything, listening on ports 80/443. It is **not**
your web server — it decides, for each request, which service should handle it,
based on the **Host** (requested domain) and the **path**:

- Requests `api-legnaris.paulovalleriote.io/...` → forwards to the app.
- Requests `legnaris.paulovalleriote.io/...` → forwards to the web client.
- Requests `ops-legnaris.paulovalleriote.io/grafana` → forwards to Grafana, but first asks
  oauth2-proxy ("is this person logged in?").

It also handles **TLS/HTTPS**: it issues and renews certificates via Let's
Encrypt.

### Routing — Host vs path
- **By Host** (`api.` vs `app.` vs `ops.`): different domains → different services.
- **By path** (`/grafana` vs `/prometheus` on the same `ops.`): same domain,
  different paths.

Here we use both: **Host** to separate public/admin, and **path** to split the
tools inside `ops.`.

### OAuth (oauth2-proxy) — the login
When someone hits an `ops.` route, Traefik asks oauth2-proxy whether there is a
valid session cookie. If not, it redirects to GitHub; after login, GitHub
returns to `ops-legnaris.paulovalleriote.io/oauth2/callback` and oauth2-proxy checks that
the user is in the allowlist (`GITHUB_USER`) before letting them through.

---

## 3. Prerequisites

1. **Domain** `paulovalleriote.io` — already exists.
2. **GitHub OAuth App** (see §4).
3. **DNS records** for the three subdomains (see §5).
4. **oauth2-proxy cookie secret** (see §6).
5. **Docker Compose >= 2.24** — `docker-compose.vps.yml` uses the `!reset`
   tag; older clients fail to parse it.

## 4. Create the GitHub OAuth App

1. GitHub → Settings → Developer settings → OAuth Apps → **New OAuth App**.
2. Fill in:
   - **Application name**: `Legnaris`.
   - **Homepage URL**: `https://api-legnaris.paulovalleriote.io`.
   - **Authorization callback URL**: `https://ops-legnaris.paulovalleriote.io/oauth2/callback` ⚠️ exact.
3. **Register application**.
4. Copy the **Client ID** and generate the **Client secret**.

> The callback requires HTTPS (GitHub only accepts `http://` for `localhost`).

## 5. DNS records

Create three **A** records in the DNS zone of `paulovalleriote.io` (wherever it is
managed), all pointing at the VPS IP. Leave every existing record untouched.

| Name | Type | Value | Proxy |
|---|---|---|---|
| `api-legnaris` | A | VPS IP | off (no CDN/proxy in front) |
| `legnaris` | A | VPS IP | off |
| `ops-legnaris` | A | VPS IP | off |

Traefik obtains the Let's Encrypt certificates over HTTP-01, so the names must
resolve to the VPS before the first start.

## 6. Configure `.env`

```bash
cd deploy
cp .env.example .env
# fill in: API_DOMAIN, WEB_DOMAIN, WEB_API_BASE_URL, OPS_DOMAIN, ACME_EMAIL,
# GITHUB_CLIENT_ID, GITHUB_CLIENT_SECRET, GITHUB_USER, CORS_ALLOWED_ORIGINS,
# JWT_SECRET, EMAIL_CODE_SECRET, MONGO_ROOT_PASSWORD, MONGO_APP_PASSWORD,
# MONGO_EXPORTER_PASSWORD,
# MONGO_VIEW_PASSWORD, ME_CONFIG_BASICAUTH_USERNAME/PASSWORD,
# GRAFANA_ADMIN_USER/PASSWORD
openssl rand -base64 32 | tr '+/' '-_'   # use as OAUTH2_PROXY_COOKIE_SECRET
openssl rand -base64 48                  # use as JWT_SECRET
openssl rand -base64 48                  # use as EMAIL_CODE_SECRET (distinct!)
```

MongoDB runs as replica set `rs0` with a keyfile, so authorization is on. The
`mongodb-bootstrap` one-shot initiates the set, creates the root user and then
provisions the least-privileged users (`mongodb/init/01-create-users.js`) on every
start, idempotently: `legnaris_app` (read/write),
`legnaris_exporter` (server metrics), and `legnaris_view` (read-only, used by
Mongo Express). Services never connect as `root`.

`TRUSTED_PROXY_CIDRS` is optional. Left unset, the API trusts loopback, private
and link-local peers, which covers the proxy on the same host or Docker network
without configuration. A comma-separated CIDR set replaces the non-loopback
portion:

```bash
TRUSTED_PROXY_CIDRS=172.18.0.0/16,10.0.0.0/8
```

Loopback stays trusted in every case, and an invalid value fails the API boot
instead of silently trusting nothing. Only the direct peer decides whether the
forwarding header is read; a forged chain from any other address is ignored.

### Multiple replicas

The rate limiters count attempts in the Redis named by `REDIS_URL`
(`redis://redis:6379/0` in the compose stack), so the configured caps
(`AUTH_RATE_LIMIT_*`, `AUTH_ACCOUNT_RATE_LIMIT_*`,
`AUTH_ACCOUNT_GLOBAL_RATE_LIMIT_ATTEMPTS`, `SESSION_RATE_LIMIT_*`,
`USER_RATE_LIMIT_*`, `CSP_REPORT_RATE_LIMIT_*`) hold across
every replica. Without `REDIS_URL` each replica counts alone and the effective
cap is N times the configured one. If Redis is unreachable the API keeps serving
and falls back to that per-replica cap until it recovers (fail-open, warned in
the log at most once a minute per limiter).

## 7. Deploy (production)

Take the backup described in "Maintenance" before the first deploy of a release
that can change stored data: a rollback restores code, not data.

```bash
cd deploy
docker compose up -d --build
docker compose ps        # mongodb "healthy" and the rest "Up"
```

## 7.1 Automated deploy (GitHub Actions → VPS)

`ci-images.yml` publishes scanned images to GHCR tagged `sha-<commit>`. Then
`.github/workflows/cd-vps.yml` deploys that commit and stops before the VPS is
touched if any check fails:

1. The SHA must be an ancestor of `main` (`deploy/cd/check-ancestry.sh`), so a
   manual redeploy cannot reach production with an unreviewed commit.
2. The `app`, `web` and `rabbitmq` images for the SHA must exist in GHCR
   (`deploy/cd/check-images.sh`). The packages are public, so the VPS needs no
   registry login. A failed lookup is retried (5 tries per image, 10 s apart,
   30 s each at most) and the registry's error is printed.
3. The `PRODUCTION_ENV` secret must have the same keys as `deploy/.env.example`
   (`deploy/cd/check-env-keys.sh`). Missing or unknown keys fail the run.
4. The job runs `deploy <sha> env` over SSH with the file on stdin. The CI key
   is locked on the VPS by `restrict,command=` to `deploy/vps/ssh-entry.sh`,
   which accepts only that request shape (a 40-hex SHA, optionally followed by
   `env`). With `env` it writes `deploy/.env` atomically at mode 600, then
   `deploy/vps/deploy.sh` checks out the commit, pulls the images
   (`docker-compose.vps.yml`, no build on the VPS) and starts the stack with
   `--wait`. A failed start rolls back to the previous commit.
5. `deploy/cd/probe.sh` checks `https://api-legnaris.paulovalleriote.io/health`
   and the web root, with bounded retries, so a green run means the site answers.

Manual redeploy or rollback: run the workflow with `workflow_dispatch` and a SHA
that is on `main`. Rotating a production value: edit the `PRODUCTION_ENV` secret
and run the deploy for the current SHA.

Repository secrets (Settings → Environments → `production`): `VPS_HOST`,
`VPS_USER` (`deploy`), `VPS_SSH_KEY` (private key of the CI key pair),
`VPS_KNOWN_HOSTS` (output of `ssh-keyscan -t ed25519 <host>`) and
`PRODUCTION_ENV` (the whole `deploy/.env`). The `production` environment has no
manual approval gate by design.

### VPS bootstrap (already-running host)

`deploy/vps/bootstrap.sh` brings an existing VPS to this baseline. It is
idempotent: each step checks the current state first, and it never recreates the
deploy user, the clone, volumes or containers. Run it as root from the checkout
on the host. The CI public key is read from `deploy/vps/ci_key.pub` on the host (gitignored:
create it once with the public half of the `VPS_SSH_KEY` pair); `DEPLOY_PUBLIC_KEY`
overrides it when set:

```bash
cd /opt/legnaris && git pull
sudo /opt/legnaris/deploy/vps/bootstrap.sh --dry-run
sudo /opt/legnaris/deploy/vps/bootstrap.sh
```

Without `--key-login-verified` the script leaves password login enabled. Rerun it
with that flag only after logging in with the key from a second session; it then
disables password and root SSH login, validating the daemon config before the
reload. The firewall allows SSH, HTTP and HTTPS before it is enabled, and
automatic security updates are turned on.

### Manual operator steps (not automated)

- Branch protection on `main`: require a pull request and forbid force-pushes
  (Settings → Branches, or the branch protection API).
- In the `main` ruleset, require the status checks `gate` and `policy-gate`
  from GitHub Actions.
- Revoke the old registry PAT and run `docker logout ghcr.io` on the VPS.
- Delete the leftover wizard environment file from the deploy user's home once
  its values are in `PRODUCTION_ENV`.
- Set owner-only permissions (`chmod 600`) on every local `.env` file.
- Rotate other secrets only if a value was pasted into chat, a ticket or a log.

## 7.2 Staging (same VPS)

Staging runs a pull request before it merges, as the compose project
`legnaris-staging` beside production (`docker-compose.staging.yml`). The
production Traefik serves it and the production Prometheus scrapes it.

| Domain | Service | Access |
|---|---|---|
| `staging-legnaris.paulovalleriote.io` | web | GitHub sign-in (staging OAuth App), `noindex` |
| `staging-api-legnaris.paulovalleriote.io` | API | public, `noindex` |

One-time setup:

1. DNS A records for both domains point at the VPS.
2. A second GitHub OAuth App, `Legnaris Staging`: homepage
   `https://staging-legnaris.paulovalleriote.io`, callback
   `https://staging-legnaris.paulovalleriote.io/oauth2/callback`.
3. A GitHub Environment `staging` with `VPS_SSH_KEY`, `VPS_KNOWN_HOSTS`,
   `VPS_USER`, `VPS_HOST` (the same values as `production`) and `STAGING_ENV`:
   a full `.env` with its **own** passwords and secrets, the staging OAuth App's
   `GITHUB_CLIENT_ID`/`GITHUB_CLIENT_SECRET`,
   `CORS_ALLOWED_ORIGINS=https://staging-legnaris.paulovalleriote.io`,
   `WEB_API_BASE_URL=https://staging-api-legnaris.paulovalleriote.io`,
   `EMAIL_PROVIDER=log`, no live billing keys, AdSense empty, and a low
   `GENERATION_DAILY_CAP` with its own LLM key. Never reuse a production secret.
4. A repository label `deploy-staging`.

To try a pull request, add the `deploy-staging` label; every push to it
redeploys. Staging holds one pull request at a time. The label lets that
branch's compose files run on the host, so add it only to trusted pull requests.
Stop staging with
`docker compose -p legnaris-staging down` (add `-v` to drop its data).

## 8. Run locally

Use `make dev` (MongoDB + API + web, no TLS or edge proxy). The Compose stack
is production-only: it needs real DNS and Let's Encrypt, and the CD workflow
deploys it (§7).

## 9. Access

| URL | What it is | Protection |
|---|---|---|
| `https://legnaris.paulovalleriote.io/` | Web client (PWA) | public |
| `https://api-legnaris.paulovalleriote.io/` | Public API | public |
| `https://ops-legnaris.paulovalleriote.io/grafana` | Grafana | GitHub OAuth |
| `https://ops-legnaris.paulovalleriote.io/prometheus` | Prometheus UI | GitHub OAuth |
| `https://ops-legnaris.paulovalleriote.io/mongo` | Mongo Express | GitHub OAuth + basic auth |
| `https://ops-legnaris.paulovalleriote.io/rabbitmq/` | RabbitMQ console | GitHub OAuth + the operator's broker account |

The RabbitMQ console lists the queued messages and their contents, so it shows
the one-time codes in the clear. It is the operator's window into a stuck
queue and nothing else: it has no host port and no other route, and the
application's broker account cannot sign in to it (see "RabbitMQ provisioning").

## 10. Observability

- **P50/P95/P99 per route**: Grafana → `legnaris_http_request_duration_seconds`
  (labels method/path/status).
- **Structured logs**: Grafana → Explore (Loki), `{service="app"} | json`.
  Correlation via `X-Request-Id`.
- **Edge/DB metrics**: Prometheus scrapes Traefik and MongoDB Exporter.
- **App metrics**: Prometheus scrapes the app's `/metrics` directly on the
  internal network; the endpoint is not routed on the public `api.` domain.
- **Relay metrics**: Prometheus scrapes the relay's own listener (`relay:9100`)
  for the outbox backlog and the publication outcomes by result.
- **Worker metrics**: Prometheus scrapes the worker's own listener
  (`worker:9101`) for the send outcomes, the dead letters and the expired
  codes.
- **Broker metrics**: Prometheus scrapes the broker's Prometheus plugin
  (`rabbitmq:15692`) for the queue depth, the unacknowledged messages and the
  consumer count, per queue. The plugin is enabled when the broker image is built
  (`deploy/rabbitmq/Dockerfile`) and serves per-object metrics
  (`deploy/rabbitmq/rabbitmq.conf`); neither port is published on the host.
- **Pipeline alerts and dashboard**: Prometheus evaluates
  `prometheus/rules.yml` and `prometheus/rules-f1a.yml`; the **Email pipeline**
  and **F1a generation** dashboards in Grafana show the same series, and
  **Product overview** is the ADR 0014 dashboard for activation, the generation
  cap, LLM outcome mix and the 429 refusal upper bound (see
  `context/product-metrics.md`). Each pipeline alert's action is in "Pipeline
  alerts and runbook"; each sweeper and generation-cap alert's action is in
  "Dead sweeper items".
- **Grafana version (LGN-552)**: both the production and dev compose pin
  `grafana/grafana:12.4.16`. The Infinity datasource needs Grafana >=11.6, and
  12.4 is the fixed line still receiving security patches. Provisioning,
  dashboards and alerts are unchanged; the Infinity plugin is added through
  `GF_PLUGINS_PREINSTALL` by LGN-553.
  **Rollback is not a tag flip**: stop Grafana, restore the `grafana_data`
  volume (SQLite `grafana.db`) from the backup taken before the upgrade, then
  start the previous `11.4.0` tag. A downgrade against a database migrated by
  12.x can fail or lose settings.
- **Query the database**: Mongo Express at `/mongo`.

## API versioning and endpoint table

All product and operator endpoints are canonical under `/v1` and keep an
unversioned alias for 90 days from the deploy. Aliases answer the same payload
with `Deprecation: true` and `Sunset: Sun, 28 Feb 2027 00:00:00 GMT`; they share
the same rate-limit bucket. The OpenAPI 3.1 contract is `api/openapi.yaml` and
is served at `GET /v1/openapi.yaml`; the served copy omits every `/admin` path,
while the repository file keeps them for the route coverage test. `GET /health`, `GET /ready`,
`GET /metrics`, `POST /csp-report`, `GET /realtime/ws` and
`POST /billing/webhook` are not versioned.

| Path | Methods |
| --- | --- |
| `/v1/admin/users` | GET |
| `/v1/admin/users/{id}` | GET |
| `/v1/admin/users/{id}/comp` | POST |
| `/v1/admin/users/{id}/comp/revoke` | POST |
| `/v1/admin/users/{id}/quota/reset` | POST |
| `/v1/admin/users/{id}/refund` | POST |
| `/v1/auth/challenge/resend` | POST |
| `/v1/auth/challenge/verify` | POST |
| `/v1/auth/csrf` | GET |
| `/v1/auth/login` | POST |
| `/v1/auth/logout` | POST |
| `/v1/auth/me` | DELETE, GET |
| `/v1/auth/me/deletion` | POST |
| `/v1/auth/password/forgot` | POST |
| `/v1/auth/password/reset` | POST |
| `/v1/auth/refresh` | POST |
| `/v1/auth/register` | POST |
| `/v1/auth/step-up` | POST |
| `/v1/auth/step-up/verify` | POST |
| `/v1/billing/cancel` | POST |
| `/v1/billing/checkout` | POST |
| `/v1/billing/portal` | POST |
| `/v1/billing/refund` | POST |
| `/v1/campaigns` | GET, POST |
| `/v1/campaigns/invite/{code}` | GET |
| `/v1/campaigns/invite/{code}/preview` | POST |
| `/v1/campaigns/join` | POST |
| `/v1/campaigns/{id}` | DELETE, GET |
| `/v1/campaigns/{id}/character` | DELETE, PUT |
| `/v1/campaigns/{id}/chat/messages` | GET |
| `/v1/campaigns/{id}/invite/rotate` | POST |
| `/v1/campaigns/{id}/leave` | POST |
| `/v1/campaigns/{id}/members/{userId}/demote` | POST |
| `/v1/campaigns/{id}/members/{userId}/promote` | POST |
| `/v1/campaigns/{id}/members/{userId}/remove` | POST |
| `/v1/campaigns/{id}/npcs` | GET, PUT |
| `/v1/campaigns/{id}/npcs/{sheetId}` | DELETE, GET |
| `/v1/campaigns/{id}/npcs/{sheetId}/reveal` | DELETE, PUT |
| `/v1/campaigns/{id}/password` | DELETE, PUT |
| `/v1/campaigns/{id}/sheets` | GET |
| `/v1/campaigns/{id}/sheets/{sheetId}` | GET |
| `/v1/funnel/home` | POST |
| `/v1/generations` | POST |
| `/v1/generations/{id}` | GET |
| `/v1/generations/{id}/accept` | POST |
| `/v1/licenses` | GET |
| `/v1/me/llm-consent` | DELETE, PUT |
| `/v1/me/plan` | GET |
| `/v1/realtime/ticket` | POST |
| `/v1/sheets` | GET, POST |
| `/v1/sheets/import` | POST |
| `/v1/sheets/owned` | GET |
| `/v1/sheets/{id}` | DELETE, GET, PATCH |
| `/v1/sheets/{id}/campaigns` | GET |
| `/v1/sheets/{id}/duplicate` | POST |
| `/v1/sheets/{id}/export` | GET |
| `/v1/sheets/{id}/layout` | PUT |
| `/v1/sheets/{id}/preview` | POST |
| `/v1/sheets/{id}/resets/{actionId}` | POST |
| `/v1/templates` | GET |
| `/v1/templates/{id}` | GET |
| `/v1/templates/{id}/preview` | POST |

The web client calls only the `/v1` routes (LGN-555), so it never touches the
aliases and `legnaris_http_deprecated_requests_total` stays at zero for its
traffic. The aliases stay for other consumers until the Sunset date.
## 11. CORS (web client → API)

The app allows origins from `CORS_ALLOWED_ORIGINS` (default in `.env.example`:
`https://legnaris.paulovalleriote.io`). Without it, the browser blocks every call from
the web client to the API. The origin must match exactly — scheme, host, and
port — or the preflight fails.

`make deploy-up` strips the local-development variables the
root `Makefile` exports for `make run`, so this file's values win. A shell
variable outranks a compose environment file: a leaked empty
`CORS_ALLOWED_ORIGINS` would fall through to the compose default
(`http://localhost:3000`) and silently block the real frontend origin. Run the
deploy through `make`, or pass `env -u CORS_ALLOWED_ORIGINS …` yourself.

## 12. Day-to-day operation

```bash
docker compose ps
docker compose logs -f app traefik oauth2-proxy
docker compose restart app
docker compose down          # stop without deleting data
docker compose down -v       # stop AND delete volumes (destroys data)
```

### MongoDB connection pool

`DATABASE_MAX_POOL_SIZE` (default `20`) and `DATABASE_MIN_POOL_SIZE` (default
`0`) size the driver pool of each process that talks to MongoDB (`app` and
`relay`). The driver's own default of 100 per process can saturate MongoDB once
there are several replicas. Invalid values (zero or negative max, non-numeric,
min greater than max) abort the boot with a clear error.

Sizing rule: `(app replicas + relay replicas) × DATABASE_MAX_POOL_SIZE` must
stay below MongoDB's connection limit (`net.maxIncomingConnections`, default
65536 but capped by the host's file-descriptor limit), leaving headroom for the
exporter, Mongo Express and admin shells. Example: 5 app + 1 relay at 20 →
120 connections.

### Email canonicalization (one-shot)

```bash
docker compose run --rm --entrypoint /canonicalize-emails app           # dry run
docker compose run --rm --entrypoint /canonicalize-emails app -apply    # write
```

The report lists `scanned`, `change`, `collision`, `invalid` and `written` (or
`dry run`) lines. A collision or an unparseable row aborts the run with exit 1
and writes nothing; resolve the duplicate manually, since the command never
merges accounts. Only `email` and `updated_at` change, and a second run over
repaired data is a no-op. The command is a separate binary and is never part of
the API boot path.

### Email relay (publisher, optional)

The relay is a separate process (`backend/cmd/relay`, shipped as `/relay` in the same
image) that drains the durable `email_outbox` collection to RabbitMQ. It is
optional: the API boots and serves without it and without any email or broker
variable. Turn it on by setting `RABBITMQ_OPS_PASSWORD` (see "RabbitMQ provisioning")
and bringing the `relay` service up; `RABBITMQ_URL` defaults to the delivery
vhost and only needs setting to override it.

```bash
docker compose up -d rabbitmq relay      # start the broker and the publisher
docker compose logs -f relay             # publication outcomes
```

- **Fail-fast**: a blank or unparseable `RABBITMQ_URL` stops the relay with
  `ErrBrokerUnavailable` before it opens the database or polls; it never runs
  "with no broker". The API never reads `RABBITMQ_URL` and never depends on the
  broker to start.
- **Topology**: on startup the relay declares the exchange, the work queue, the
  three delay-tier retry queues and the dead-letter queue, idempotently — no
  broker plugin is required. The broker publishes no host port.
- **Optional variables** (with the app's defaults): `EMAIL_PROVIDER` (`log`),
  `RESEND_API_KEY` (empty), `EMAIL_FROM` (empty), `EMAIL_SEND_TIMEOUT` (`10s`),
  `RABBITMQ_URL` (the `legnaris` vhost on the stack's broker), `EMAIL_RELAY_POLL_INTERVAL`
  (`1s`), `EMAIL_RELAY_LEASE` (`30s`), `EMAIL_RELAY_BATCH` (`25`),
  `EMAIL_RELAY_CONFIRM_TIMEOUT` (`5s`), `EMAIL_RELAY_MAX_ATTEMPTS` (`5`),
  `EMAIL_OUTBOX_RETENTION` (`168h`), `EMAIL_RELAY_METRICS_ADDR` (`:9100`).

### Email worker (delivery)

The worker is a separate process (`backend/cmd/worker`, shipped as `/worker` in
the same image) that takes the queued messages out of RabbitMQ and sends each
through the configured provider. It needs no database. The API depends on
neither the worker nor the broker, so an outage of either only delays codes.

```bash
docker compose up -d rabbitmq relay worker   # the broker provisions itself first (see below)
docker compose logs -f worker                # send outcomes
```

- **Restart and waiting**: the service restarts unless stopped and starts after
  the broker's health check passes. The distroless image has no shell or HTTP
  probe to run a health check with, so a worker that is up but stuck shows in
  its counters (`legnaris_email_send_total`) and not in `docker compose ps`.
- **Variables** (all optional, defaults shown): `RABBITMQ_URL` (the delivery
  vhost, built from `RABBITMQ_PASSWORD`), `EMAIL_PROVIDER` (`log`),
  `RESEND_API_KEY`, `EMAIL_FROM`, `EMAIL_SEND_TIMEOUT` (`10s`),
  `EMAIL_WORKER_PREFETCH` (`10`), `EMAIL_WORKER_MAX_ATTEMPTS` (`5`) and
  `EMAIL_WORKER_METRICS_ADDR` (`:9101`). With `EMAIL_PROVIDER=resend` the key
  and the sender are required and the worker refuses to start without them. The
  API's required-variable list does not change.
- **When the pipeline stalls** (codes never arrive): open the console at
  `/rabbitmq/` and look at the queues. Messages piling up in `email.otp` with
  no consumer mean the worker is down or cannot reach the broker
  (`docker compose logs worker`); messages cycling through `email.retry.*` mean
  the provider is refusing; messages in `email.dead` were abandoned and need a
  look at their cause. The same numbers are in Prometheus
  (`rabbitmq_queue_messages_ready`, `rabbitmq_queue_consumers`) and the worker's
  `legnaris_email_send_total{result}`.

### Analytics consumer (product events)

The analytics consumer is a separate process (`backend/cmd/analytics`, shipped
as `/analytics` in the same image). It binds the durable `analytics.events`
queue to `generation.*`, `quota.exhausted` and `user.deleted` on
`legnaris.events`, stores each envelope in the `analytics_events` collection
with a 12-month TTL on `occurred_at`, and moves malformed, unknown or
repeatedly failing messages to `analytics.dead`. It writes with the application
MongoDB user; there is no separate read-only analytics Mongo account and no
Grafana raw-collection datasource (LGN-460).

```bash
docker compose up -d analytics
docker compose logs -f analytics
```

- **Variables** (all optional, defaults shown): `DATABASE_URI` and
  `DATABASE_NAME` (the application database), `RABBITMQ_URL` (`legnaris`
  vhost), `ANALYTICS_PREFETCH` (`10`), `ANALYTICS_METRICS_ADDR` (`:9102`) and
  `ANALYTICS_AGGREGATES_TOKEN` (empty, which disables the aggregate endpoint).
  The queue is declared by this process; it is safe to start it before the API
  publishes the first event.
- **Sink**: `analytics_events` keeps the flattened envelope (`_id`, `type`,
  `version`, `occurred_at`, `actor_id`, `aggregate`, `data`, `received_at`).
  The envelope id is the `_id`, so a redelivery is a counted duplicate and
  never changes a stored row. `user.deleted` clears the user ids in the
  existing rows in one transaction and stores a tombstone with null ids.
- **Metrics** (`ANALYTICS_METRICS_ADDR`): `analytics_events_total{type,result}`,
  `analytics_duplicate_total`, `analytics_dead_total{reason}` and
  `analytics_anonymized_total`. Prometheus scrapes
  `legnaris-prod-analytics-1:9102` (staging uses the matching name).
- **Internal aggregate endpoint (LGN-460)**: the same listener serves
  `GET /internal/analytics/<activation|adoption|generation|quota|retention|campaign>`
  with the fixed `window`/`plan` contract in `context/analytics.md`. It is
  internal-only: the compose service publishes no port and the public API does
  not route it. Send `X-Analytics-Token`; a missing or wrong token is 404, an
  empty `ANALYTICS_AGGREGATES_TOKEN` disables every route with a boot warning,
  and the limiter answers 429 with `Retry-After` after 60 requests/minute.
  After 10 refused tokens in a minute, every request from that address is 429,
  correct token included: if Grafana shows 429, check that it holds the same
  token as the service and wait a minute.
  Successful answers are cached for 60 seconds. Grouped cells below 5 accounts
  are suppressed (plan, template, error code, cohort, quota day and
  campaign/chat week). An activation plan or template cell is also omitted when
  its activated count is below 5; activation day rows are omitted when the day
  has fewer than 5 accounts or activations. A retention cohort is omitted only
  when it has fewer than 5 accounts, so D1/D7/D28 can show small returnee
  counts; a campaign/chat rate is shown only when both weekly sides are visible.
  Totals for Q1-Q4 and Q6 plus the generation daily succeeded/failed/rate
  remain. The consumer is the operator-only internal Grafana and the account
  base is small, so the totals stay visible; the limitation is that a
  suppressed grouped cell can be inferred by subtracting the visible groups
  from the total. The endpoint reads `analytics_events`,
  `users`, `sheets`, `campaigns` and `campaign_chat_messages` with the
  application Mongo user; it adds no Grafana MongoDB datasource, no raw
  collection access and no Mongo role. The Grafana Infinity datasource reads
  this endpoint with `X-Analytics-Token`. To enable it, add
  `ANALYTICS_AGGREGATES_TOKEN` to `PRODUCTION_ENV`; the commented key in
  `deploy/.env.example` is already accepted by the config check and does not
  need to be uncommented. The token is never a Mongo password.
- **Grafana Infinity (LGN-553)**: Grafana installs
  `yesoreyeram-infinity-datasource 4.1.8` from the catalog with
  `GF_PLUGINS_PREINSTALL` (signed, no unsigned allow-list) and provisions
  `legnaris-analytics` from `grafana/provisioning/datasources/infinity.yml`,
  base URL `http://analytics:9102/internal/analytics`, allowed host
  `http://analytics:9102`, header `X-Analytics-Token` from
  `ANALYTICS_AGGREGATES_TOKEN`. `product-questions` covers Q1, Q1b, Q2, Q3, Q4
  and Q6; `product-retention` covers Q5. The dev observability stack installs
  the same plugin and points the datasource at `host.docker.internal:9102`; run
  the analytics process with the same token to see data there. Add the token to
  `PRODUCTION_ENV` and deploy; an empty token makes the datasource return 404
  and the panels stay empty. Rollback is the previous Grafana image plus
  removing the two dashboards and the datasource file; all are provisioned from
  the repository.
- **When the queue grows**: check `analytics.events` consumers in the RabbitMQ
  console and `docker compose logs analytics`. Messages in `analytics.dead`
  carry the original body and the reason is in `analytics_dead_total`; the
  consumer never logs the payload. A Mongo outage retries three times in process
  and then dead-letters, because the queue is not meant to block the API.

## RabbitMQ provisioning

The delivery queues live in their own vhost, `legnaris`, and the broker has two
accounts with different powers: `legnaris` (the application's, created by the
image from `RABBITMQ_PASSWORD`) moves codes in and out of that vhost and can
never open the console; `operator` (the maintainer's) can open the console.
Vhosts, accounts and permissions are broker state, not configuration, so the
broker's own container provisions them: `rabbitmq/entrypoint.sh` starts the
broker and then runs `rabbitmq/provision.sh` beside it. There is nothing for
the operator to run.

```bash
# deploy/.env
RABBITMQ_OPS_PASSWORD=<a password for the console's operator account>

make deploy-up
```

- **Idempotent, on every start**: the script creates what is missing and
  repeats what is already right, so a restart, a new image or a replaced
  container leaves the same end state.
- **The pipeline waits for it**: the broker reports healthy only once the
  application's account has its rights on the delivery vhost, and the relay and
  the worker start when the broker is healthy. An unprovisioned broker keeps
  them waiting instead of failing against it.
- **A failed provisioning** stops the broker so the restart policy retries it;
  read `docker compose logs rabbitmq`.
- **`RABBITMQ_OPS_PASSWORD`** is read only by the broker's container. It is the
  one broker credential stored in `deploy/.env` (gitignored, like the others);
  it is never committed and no other service receives it. Changing it and
  restarting the broker rotates the operator's password. When it is empty the
  operator account is left as it is (not created, not removed): the vhost and
  the application's rights are still provisioned and only the console login is
  missing. `rabbitmqctl` receives the value as an argument, so it is visible in
  the broker container's process list while the script runs; anyone who can
  exec into that container already controls the broker.
- **What the application's account ends with**: no tag, so the console refuses
  its login, and permissions on `legnaris` only, so it sees no other vhost. The
  image creates that account with the administrator tag and rights on `/`; the
  last steps remove both.
- **Migrating an existing broker**: a `.env` that sets `RABBITMQ_URL` ending in
  `/` still targets the default vhost, and the provisioning removes the
  application account's rights there. Point it at `.../legnaris` (or unset it)
  before the deploy. Queues already declared in the default vhost are not moved
  and can be deleted from the console once nothing reads them.
- **The broker's volume**: `rabbitmq_data` keeps the queues and the accounts.
  The broker names its data after its node name, which defaults to the
  container's hostname; a container recreated under a new hostname starts an
  empty node. The provisioning recreates the vhost and the accounts on it, and
  the messages stay with the old node's data in the volume.
- **Check**: sign in at `/rabbitmq/` as `operator` (after the GitHub login);
  the same page must refuse the `legnaris` account.

### Broker image

`rabbitmq/Dockerfile` derives the stack's broker from the pinned
`rabbitmq:4.x.y-management` release and enables the `rabbitmq_prometheus` plugin
while the image is built.

- **Why at build time:** enabling the plugin in the service's command would make
  the broker's first start mutate itself while the health check is already
  racing it. Built in, the plugin is on before the broker starts.
- **Why an exact tag:** the image defines the queue format and the plugin set. A
  floating tag lets a deploy silently replace the broker holding every queued
  code, so `go test ./deploy/...` fails on one.
- **`rabbitmq.conf`:** mounted by the stack as `conf.d/20-legnaris.conf`. It
  moves the console under `/rabbitmq` and states the metrics port.
- **`entrypoint.sh` and `provision.sh`:** the image starts the broker through the
  wrapper, which runs the provisioning beside it on every start (the delivery
  vhost, the operator's console account, the application's rights). They run in
  the broker's container because `rabbitmqctl` reaches the broker by its node
  name, which no other container knows.

## One-time-code challenges

The API gates sign-in and registration behind a six-digit code emailed to the
account. Codes are generated with `crypto/rand`, stored only as an HMAC-SHA256
digest, consumed at most once and never logged.

- **Required**: `EMAIL_CODE_SECRET` keys the code digest and must be at least 32
  bytes and distinct from `JWT_SECRET`. An absent, blank or short value stops the
  API at boot (`EMAIL_CODE_SECRET:?` in the compose file), because a weak key
  would silently weaken every code.
- **Optional** (with the app's defaults): `AUTH_OTP_TTL` (`10m`, the code's
  lifetime), `AUTH_OTP_CEILING` (`30m`, the absolute limit a resend can never
  pass), `AUTH_OTP_RESEND_COOLDOWN` (`60s`), `AUTH_OTP_MAX_ATTEMPTS` (`5`),
  `AUTH_OTP_DAILY_SEND_CAP` (`80`, deliberately below the provider's free-tier
  allowance of 100), `AUTH_OTP_RESEND_CAP_RATIO` (`0.30`, the share of that cap
  resends may use so first sends always keep the rest), `AUTH_OTP_USER_WINDOW` (`1h`)
  and `AUTH_OTP_USER_LIMIT`
  (`10` challenges per account per window).
- **Registration** (optional, app defaults): `AUTH_REGISTER_IP_RATE_LIMIT_ATTEMPTS`
  (`5`) and `AUTH_REGISTER_EMAIL_RATE_LIMIT_ATTEMPTS` (`3`, per e-mail and
  address) per `..._WINDOW` (`1h`),
  `AUTH_REGISTER_EMAIL_GLOBAL_RATE_LIMIT_ATTEMPTS` (`15`, per e-mail across all
  addresses), and `AUTH_DISPOSABLE_EMAIL_CHECK` (`true`). Production
  always keeps the disposable-domain check on, whatever the value says; a
  `false` outside production boots with a warning. Dev (`make dev`), the CI
  stack and the load-test overlays turn the check off and lift the register
  limits so they do not distort tests or load.
- **Verification failures** answer one uniform `OTP_INVALID` (401), so an
  unknown, expired, consumed, wrong or exhausted code is indistinguishable. The
  daily send cap answers `EMAIL_UNAVAILABLE` (503) with `Retry-After`, and the
  per-address and per-account bounds answer `RATE_LIMITED` (429).

## Email verification at registration

Registration always answers `201` with a `verify_email` challenge: no cookie,
no access credential, no session. The session is established only when the
emailed code is verified, so the broker, relay and worker must be running.
There is no flag to disable this step.

- **Metrics**: the relay serves its own listener on `EMAIL_RELAY_METRICS_ADDR`
  (`:9100`), scraped by Prometheus on the internal network:
  `legnaris_email_outbox_backlog` (pending gauge) and
  `legnaris_email_publish_total{result}` (`published`/`retried`/`failed`).
- **Stuck emails**: a send intention is marked published only after the broker
  confirms it; a failed publication is retried with backoff and, once the cap
  (`EMAIL_RELAY_MAX_ATTEMPTS`) is reached, marked `failed` for operator
  attention. Inspect the `email_outbox` collection for pending/failed rows.

## Pipeline alerts and runbook

Prometheus evaluates the delivery pipeline's alert rules (`prometheus/rules.yml`)
and the **Email pipeline** dashboard in Grafana (`/grafana`, behind the
operator's sign-in) shows the same series; firing alerts are listed at
`/prometheus/alerts`. Alerts clear on their own when the pipeline recovers;
nothing has to be dismissed. Severities: `critical` (no code is being delivered
or a code is lost), `high` (codes are late or not leaving), `medium` (the
pipeline works but something needs a decision).

Thresholds live in one block at the top of `prometheus/rules.yml` (the
`legnaris:email_pipeline:threshold_*` recording rules): the backlog (100
codes), the verification failures (30 in ten minutes), the register refusals
(30 in 24 hours) and the early cap days (2 in a week). Each alert's own
patience is its `for:`; the work queue's is its one-minute lookback plus
`for:`. Restart Prometheus after
editing; validate first with `promtool check rules` (see the feature's
quickstart).

### EmailDeadLetterQueueHoldsMessages

- **Means:** `email.dead` holds messages the worker abandoned, so each one is a code that never reached its owner.
- **Do:** open the console at `/rabbitmq/`, read the message in `email.dead` (it shows the code in the clear, so do not share a screenshot) and find the cause in `docker compose logs worker`; fix a rejected provider key or sender, then purge the queue and let the affected people request a new code.
- **Escalate when:** the queue keeps growing after the cause is fixed, the provider rejects the key or sender, or the cause is not understood within 30 minutes.

### EmailWorkQueueHasNoConsumer

- **Means:** `email.otp` has no consumer, so no code is being delivered at all.
- **Do:** run `docker compose ps worker` and `docker compose logs worker`; start it with `docker compose up -d worker`; if it cannot connect, check that the broker is healthy and that the `legnaris` vhost is provisioned (see "RabbitMQ provisioning").
- **Escalate when:** the worker is not consuming within 10 minutes (a code expires in `AUTH_OTP_TTL`) or the broker itself is unhealthy.

### EmailOldestMessageTooOld

- **Means:** `email.otp` has had ready messages for the whole of the last three minutes although a consumer is attached, so the oldest code has been waiting at least that long and codes are expiring in the queue; the alert watches that the queue drains, because the broker cannot report the head message's age for a quorum queue.
- **Do:** open the dashboard's provider answer time, work-queue and consumers panels; a slow provider means waiting it out, a stuck worker means `docker compose restart worker`; also check `EmailProviderRefusingSends`, because a refusing provider keeps messages cycling.
- **Escalate when:** the queue is still not draining after `AUTH_OTP_TTL` (10 minutes), because every queued code is already useless; sustained high volume can also keep the queue non-empty without being a fault, which at the allowance's volume should not happen.

### EmailPublicationBacklogTooLarge

- **Means:** more codes than the threshold are waiting in the outbox for the relay to publish them.
- **Do:** check `docker compose logs relay` and that the broker accepts connections; restart the relay with `docker compose up -d relay` if it is down; the backlog is read from the relay, never from the site.
- **Escalate when:** the backlog still grows 10 minutes after the relay is healthy, or outbox rows show `failed` in the `email_outbox` collection.

### EmailPublicationFailing

- **Means:** the relay has been failing or retrying publications for five minutes, so codes are not reaching the broker.
- **Do:** check the broker's health and its disk and memory alarms in the console, then `docker compose logs relay` for the broker's answer; restore the broker first, the relay recovers by itself.
- **Escalate when:** it lasts more than 15 minutes or `failed` outcomes appear, because those rows are parked for an operator.

### EmailProviderRefusingSends

- **Means:** the worker has been retrying sends for five minutes: the provider is rate-limiting, failing or unreachable, and the codes are not leaving the building.
- **Do:** read `docker compose logs worker` for the provider's answer and check the provider's status page; a 429 may mean its own limits, which is separate from the site's daily cap (see "The provider's daily allowance"); the worker retries on its own at 30 s, 2 min and 5 min.
- **Escalate when:** it lasts more than 30 minutes, the key or sender is rejected, or dead-lettered sends start to appear.

### EmailDailyAllowanceReached

- **Means:** the site is refusing code requests because the daily send cap is spent; the pipeline works and the ceiling is what stops it.
- **Do:** confirm on the dashboard that the volume is real people and not abuse; the cap resets on its own the next day; do not raise it past the provider's limit.
- **Escalate when:** it fires 3 days in a row, or before a public launch or a campaign: that is the trigger to buy more (see "The provider's daily allowance").

### EmailVerificationFailuresClimbing

- **Means:** many codes are being refused, so either delivery is broken and people retype stale codes, or somebody is guessing codes.
- **Do:** first check that no delivery alert is firing; then read the dashboard's codes verified panel by result: `expired` points at late delivery, `invalid` and `exhausted` at guessing.
- **Escalate when:** `invalid` stays high while delivery is healthy, which is an attack to rate-limit at the edge.

### EmailPipelineSeriesMissing

- **Means:** a series the other alerts read has stopped arriving, so the broker, the relay, the worker or the site is not being scraped and the pipeline is unwatched; this alert exists so a rule never goes silently inert.
- **Do:** open `/prometheus/targets` and look at `legnaris-app`, `legnaris-rabbitmq`, `legnaris-relay` and `legnaris-worker`; start the service that is down; if the broker is up but its series are absent, see "Broker series".
- **Escalate when:** the pipeline stays unwatched for more than 10 minutes.

### EmailRegisterBurstTooLarge

- **Means:** `POST /auth/register` was refused with 429 more than 30 times in 24 hours; registration is being hammered, which is the case the captcha (Turnstile, deferred by D14) exists for.
- **Do:** check the dashboard's register rate-limit panel and the top client IPs in the logs; if it is one source, leave the rate limit to handle it; if it spreads across many sources, decide whether to turn the captcha on (a manual switch).
- **Escalate when:** it fires on two or more days in a week, or sign-ups from real people start failing; that is the trigger to enable the captcha.

### EmailCapReachedEarly

- **Means:** the daily send cap was spent before 12:00 UTC on two or more days this week, so later sign-ups of real people find the cap closed; this is the second captcha trigger (D14).
- **Do:** confirm on the dashboard that the volume is real people and not abuse; the cap resets at 00:00 UTC on its own; do not raise it past the provider's limit.
- **Escalate when:** it keeps firing for a second week, or the cap is hit again before noon on a day with a public campaign; then turn the captcha on, as in `EmailRegisterBurstTooLarge`.

### The provider's daily allowance

The provider's free tier allows 100 emails per day (3,000 per month), and with a code on every sign-in that is the number that decides how the product is used. The site's cap (`AUTH_OTP_DAILY_SEND_CAP`, default 80) sits below it on purpose. When the cap is spent the site queues nothing new and answers `EMAIL_UNAVAILABLE` (503) with `Retry-After`, and `EmailDailyAllowanceReached` fires; nobody's code is lost, new requests wait for the next day. A 429 from the provider itself is a different thing and shows as `EmailProviderRefusingSends`.

The trigger for buying more: sustained use above 60 emails a day for 3 days in a row, a public launch, or any campaign. Then move to the provider's paid plan (50k a month) or SES, which is a configuration change (`EMAIL_PROVIDER`, `RESEND_API_KEY`, `EMAIL_FROM`), and raise `AUTH_OTP_DAILY_SEND_CAP` to match. Never use the free tier for a load test; tests and QA use the `log` sender.

### Notification channel

No notification channel is configured by default. The alerts are evaluated and visible at `/prometheus/alerts` and on the dashboard, and the stack has no notification service because choosing one depends on an account the project does not own. To be told by phone or email, add an Alertmanager service (or a Grafana contact point) with the account of your choice, point `prometheus.yml` at it under `alerting.alertmanagers`, and route on the `severity` label (`critical`, `high`, `medium`). Keep its credentials in `deploy/.env`, never in the repository.

### Which process owns which counter

The site, the relay and the worker share one metrics package, so the site's `/metrics` also publishes the relay's and the worker's series names at zero. Every rule and panel names the job that owns the counter, so a zero from the wrong process is never read as the truth:

| Series | Owner (`job`) |
|---|---|
| `legnaris_email_outbox_backlog`, `legnaris_email_publish_total` | `legnaris-relay` |
| `legnaris_email_send_total`, `legnaris_email_dead_total`, `legnaris_email_expired_total`, `legnaris_email_send_duration_seconds` | `legnaris-worker` |
| `legnaris_auth_otp_issued_total`, `legnaris_auth_otp_verify_total`, `legnaris_auth_otp_cap_blocked_total` | `legnaris-app` |
| `rabbitmq_queue_messages_ready`, `rabbitmq_queue_consumers` | `legnaris-rabbitmq` |

### Broker series

The alerts read two broker series: `rabbitmq_queue_messages_ready` and `rabbitmq_queue_consumers`. They were checked against the RabbitMQ 4.4.0 source (the `rabbitmq_prometheus` collector), not against a running broker: with `prometheus.return_per_object_metrics` the `/metrics` endpoint serves them with the `queue` and `vhost` labels. The broker's head-message timestamp (`rabbitmq_detailed_queue_head_message_timestamp`) is deliberately not used: the broker computes it only for classic queues, and `email.otp` is a quorum queue, so it would never be reported. Verify the names after any broker upgrade:

```bash
docker compose exec prometheus wget -qO- http://rabbitmq:15692/metrics | grep -E '^rabbitmq_queue_(messages_ready|consumers)\{'
```

Switching the broker to per-object mode resets the queue series once, so the queue panels start fresh after the first deploy.

## Dead sweeper items

The relay's sweeper drives every pending-work queue. When an item fails its
attempt cap it becomes **dead**: the sweeper never claims it again, and an
operator decides what happens next. The alerts in `prometheus/rules-f1a.yml`
carry the queue in their `queue` label; start with that queue.

`LegnarisGenerationCapAt80Percent` is not a dead-item alert: its description
covers the value that stays stale after UTC midnight until the first generation
of the new day.

### Shared triage

1. Read the queue's `last_error` on a dead item (each queue entry says where).
   It is the reason of the final failed attempt.
2. Check the dependency the queue publishes to or calls (broker, provider,
   MongoDB). Fix the cause before requeueing; otherwise the items go dead again.
3. Requeue only what is safe to repeat. Every handler is idempotent for the item
   it works on; `event_outbox` consumers deduplicate by the envelope `id`.

Requeue sets the item back to pending, eligible now, with a fresh attempt count:

```js
db.<collection>.updateMany(
  { _id: { $in: [ "<id>" ] }, status: "dead" },
  { $set: { status: "pending", next_attempt_at: new Date(), attempts: 0, locked_until: null, locked_by: "" } }
)
```

Never requeue an item whose root cause is still unfixed: it returns to dead
after another full attempt cap and only adds noise to
`legnaris_sweeper_failed_total`.

### Queue: `event_outbox`

- **Collection:** `event_outbox` (database `DATABASE_NAME`).
- **Interval and lease:** claimed every 30 seconds with a 5-minute lease. The
  interval is also the retry step, so a broker outage longer than
  `EMAIL_RELAY_MAX_ATTEMPTS` × 30 s sends entries to dead.
- **Dead state:** `status: "dead"`, set after `EMAIL_RELAY_MAX_ATTEMPTS` failed
  publishes. A non-canonical `_id` is dead at once.
- **Find:**

  ```js
  db.event_outbox.find(
    { status: "dead" },
    { event_type: 1, attempts: 1, last_error: 1, created_at: 1 }
  ).sort({ created_at: 1 })
  ```

- **Triage:** `last_error` is the broker's nack or the confirm timeout. Check
  the RabbitMQ `legnaris.events` exchange and its bindings. An event with no
  bound queue lands in `legnaris.events.unrouted`, which is an alert of its own
  (`LegnarisEventsUnroutedNotEmpty`).
- **Requeue:** after the broker is healthy, apply the requeue statement above
  with the ids found above. The envelope `id` is unchanged, so a consumer that
  already applied the event skips the duplicate.
- **Discard:** a dead event no consumer needs can be deleted, but record the
  `event_type`, `aggregate_id` and `created_at` in the incident note first.

### Queue: `users_deleting`

- **Collection:** `users` (database `DATABASE_NAME`), the accounts with
  `status: "deleting"`.
- **Interval and lease:** claimed every minute with a 5-minute lease.
- **Dead state:** `status: "deletion_dead"`, set after
  `EMAIL_RELAY_MAX_ATTEMPTS` failed attempts. A dead account stays blocked (403
  on every authenticated route), so the user cannot use it while its deletion
  is stuck.
- **Find:**

  ```js
  db.users.find(
    { status: "deletion_dead" },
    { deleting_at: 1, deletion_attempts: 1, deletion_last_error: 1 }
  ).sort({ deleting_at: 1 })
  ```

- **Triage:** `deletion_last_error` names the failing step of the removal. The
  removal runs in one transaction, so check the MongoDB replica set first
  (primary elected, transactions allowed). A `user.deleted` outbox write
  failure points at the `event_outbox` collection and the relay.
- **Requeue:** after the cause is fixed, return the accounts to the queue. A
  failed attempt rolls back, so the removal starts again from the same state:

  ```js
  db.users.updateMany(
    { _id: { $in: [ "<id>" ] }, status: "deletion_dead" },
    { $set: { status: "deleting", deletion_attempts: 0, deletion_next_attempt_at: null, deletion_locked_until: null } }
  )
  ```

  Repeating it is safe: an account already removed has no record, so the
  removal writes nothing and emits no second `user.deleted`.
- **Discard:** never discard. The account's Sheets and generations stay stored
  until the removal runs, and the user asked for them to go. Fix the cause and
  requeue.

> **Personal data outside the account's own rows.** The removal also erases, in
> the same transaction, the rows that carry the account's address or identity
> but are not keyed by the user id: `auth_challenges` (by `user_id`),
> `email_outbox` (by `to`) and `email_notices` (identity
> `<purpose>:<address>`). It reads the address from the user record as it
> deletes it, so a record without an address erases no address rows.

### Queue: `campaigns_deleting`

- **Collection:** `campaigns`. Deleting Campaigns have `status: "deleting"`;
  dead ones have `status: "deletion_dead"`.
- **Dead state:** `status: "deletion_dead"` with `deletion_last_error` set.
  Campaign reads already treat it as not found.
- **Find:**
  `db.campaigns.find({status: "deletion_dead"}, {name: 1, deletion_attempts: 1, deletion_last_error: 1, deleting_at: 1})`
- **Alert:** `legnaris_sweeper_oldest_pending_seconds{queue="campaigns_deleting"}`
  above its threshold means a deletion has been pending for over an hour.
- **Triage:** read `deletion_last_error`. Each unlink batch is one Campaign
  transaction, so a rerun is safe.
- **Requeue:**
  `db.campaigns.updateOne({_id: <id>, status: "deletion_dead"}, {$set: {status: "deleting", deletion_attempts: 0, deletion_next_attempt_at: null, deletion_locked_until: null, deletion_last_error: ""}})`
- **Discard:** not applicable. The Campaign and its links must eventually be
  removed, so requeue instead of deleting by hand.

## Maintenance

### Backup before a deploy

Take two copies before any deploy that can touch data or schema: a logical dump
taken while the stack runs, and a cold copy of the data volume. Record the
commit running now (`deploy/.deployed_sha`) as the rollback target.

```bash
ROOT=/opt/legnaris
BACKUP_DIR=/var/backups/legnaris
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
ROOT_PW="$(sed -n 's/^MONGO_ROOT_PASSWORD=//p' "$ROOT/deploy/.env")"
dc() { docker compose --project-directory "$ROOT/deploy" \
  -f "$ROOT/deploy/docker-compose.yml" -f "$ROOT/deploy/docker-compose.vps.yml" "$@"; }

mkdir -p "$BACKUP_DIR"
dc exec -T -e MONGO_ROOT_PASSWORD="$ROOT_PW" mongodb sh -c \
  'mongodump --quiet -u root -p "$MONGO_ROOT_PASSWORD" --authenticationDatabase admin --archive --gzip' \
  > "$BACKUP_DIR/mongo-logical-$STAMP.archive.gz"
gzip -t "$BACKUP_DIR/mongo-logical-$STAMP.archive.gz"

dc stop app relay worker mongodb-exporter mongo-express
dc stop mongodb
docker run --rm -v legnaris-prod_mongo_data:/data:ro -v "$BACKUP_DIR":/backup alpine:3 \
  tar -C /data -czf "/backup/mongo-data-$STAMP.tgz" .
tar -tzf "$BACKUP_DIR/mongo-data-$STAMP.tgz" | head -20

dc up -d --wait
```

- The logical dump must pass `gzip -t`; the volume archive must list
  `WiredTiger` and `collection-*` entries.
- Restore both into a scratch Compose project (never production) and start the
  stack against it before relying on them.
- If a backup fails, bring the stack back with `dc up -d --wait` and stop:
  nothing on the data changed.
- The other data volumes follow the same routine:
  `legnaris-prod_mongo_keyfile` (never delete it), `..._prometheus_data`,
  `..._loki_data` and `..._grafana_data`.

### Bootstrapping rs0 on a fresh volume

A fresh `mongo_data` volume needs no manual step. The `mongodb-keyfile` one-shot
writes the keyfile once, `mongodb-bootstrap` initiates `rs0` and creates the root
user, then provisions the least-privileged users idempotently, and every service
that reads MongoDB waits for that one-shot to finish successfully.

Verify the result:

```bash
dc() { docker compose --project-directory /opt/legnaris/deploy \
  -f /opt/legnaris/deploy/docker-compose.yml -f /opt/legnaris/deploy/docker-compose.vps.yml "$@"; }

dc exec -T mongodb mongosh --quiet --eval 'print(db.hello().setName, db.hello().isWritablePrimary)'
# rs0 true

docker inspect --format '{{json .Config.Cmd}}' legnaris-prod-mongodb-1
# ["--replSet","rs0","--keyFile","/etc/mongo-keyfile/keyfile"]

dc exec -T mongodb stat -c '%a %u:%g' /etc/mongo-keyfile/keyfile
# 400 999:999

docker inspect --format '{{.State.ExitCode}}' legnaris-prod-mongodb-keyfile-1 legnaris-prod-mongodb-bootstrap-1
# 0 and 0
```

- The bootstrap waits up to 60 seconds for a primary and then fails with "has
  no primary"; read `docker compose logs mongodb mongodb-bootstrap`.
- The root password in `deploy/.env` must be the one the volume was initialized
  with. If the root login fails, fix the `.env` value; never rotate the root
  password by rerunning the bootstrap.
- A restored volume that already holds users but no replica-set configuration is
  initiated through the authenticated path, provided the root login works. The
  bootstrap fails loudly instead of guessing when it does not.
- Never delete `legnaris-prod_mongo_keyfile`: a new keyfile changes the set's
  key, and recovery never needs one.
- A reboot needs no re-initiation: the data, keyfile and replica-set
  configuration live in the volumes, and `restart: unless-stopped` brings the
  member back as PRIMARY. If a container is stopped, reconcile at the deployed
  commit with `IMAGE_TAG="sha-$(cat /opt/legnaris/deploy/.deployed_sha)" dc up -d --wait --wait-timeout 180`;
  the one-shots are idempotent.

### Before enabling character generation

`GENERATION_ENABLED` is the kill-switch and defaults to `false`. Before turning
it on:

- Keep a spending limit on the OpenRouter dashboard, turn prompt logging off,
  and confirm no workspace guardrail blocks the endpoints of `LLM_MODEL`.
- `LLM_API_KEY` is the OpenRouter key and reaches only the worker.
- `LLM_MODEL` must never be a `:free` variant; the app refuses to boot on one.
- The default is `deepseek/deepseek-v4.1-flash-1017`. Rollback: set
  `LLM_MODEL=deepseek/deepseek-v4.1-flash` in `PRODUCTION_ENV` and redeploy the
  worker; no code change is needed.
- `LLM_REASONING_EFFORT` defaults to `none`; leave it unset or set `none` unless
  a deliberate override is needed.
- Set `GENERATION_ENABLED=true`, redeploy the env, run one generation with a
  test account and watch `legnaris_generation_cap_used` and the F1a alerts.

## 13. Gotchas (learned in testing)

1. **oauth2-proxy `cookie_secret`** requires **URL-safe** base64 (`tr '+/' '-_'`).
2. **Project name** of the deploy is `legnaris-prod` (scopes this stack's
   volumes/networks, avoiding collisions with other projects).
3. **Traefik `/metrics`** needs `metrics.prometheus.entryPoint: metrics`.
4. **The OAuth callback** lives on `ops.` (not `api.`), because that's where the
   login happens.
5. **One unsupported key in `traefik/dynamic.yml` disables every route**: the
   file provider rejects the whole configuration (`field not found, node: ...`
   in `docker logs traefik`), so all routers vanish and requests get a plain 404
   with no CORS headers — which the browser reports as a CORS error on login or
   registration. Traefik v3.3 has no `crossOriginOpenerPolicy` /
   `crossOriginResourcePolicy` header options; COOP/CORP are set through
   `customResponseHeaders`. `go test ./deploy/...` fails on any headers option
   the pinned version does not support.
6. **Accepted risk: the log collector mounts the Docker socket read-only.**
   Alloy reads container logs through `/var/run/docker.sock`. A read-only mount
   does not stop the Docker API from being driven through the socket, so a
   compromise of Alloy is a compromise of the host's Docker API. The edge proxy
   does not mount the socket. Replacing it with a socket proxy is out of scope.
