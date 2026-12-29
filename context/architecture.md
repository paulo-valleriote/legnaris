# Architecture

## Purpose

Legnaris is one Go module that builds four long-running processes from the
same code — the HTTP API, a relay that publishes mail and sweeps pending work,
a worker that sends mail and, when enabled, runs generation, and an analytics
consumer that persists product events — plus one-off migration commands. The backend is a modular monolith: domain packages under
`backend/internal/`, reusable primitives under `backend/shared/`, and every
adapter built in one composition root. This file describes the layering, the
wiring, the shared primitives and the cross-cutting middleware that every area
inherits.

## Why

- **Modular monolith over services** because one repository, one database and
  one deployable image keep the operational surface small for a small team; the
  cost is that the import direction is held by review and this map, not by the
  network.
- **Composition in code over package globals** because `app.NewModules` takes
  its collaborators and returns modules, so a binary picks its adapters and a
  test picks doubles; the cost is one large constructor and module options when
  a binary needs different wiring.
- **Separate API, relay, worker and analytics over one process** because a
  broker outage, a mail provider incident, a slow language model or a busy
  consumer must not reach HTTP, and each loop needs its own lifecycle; the cost
  is four deployments from one image and a metrics endpoint per loop.
- **Templates in code with a boot registry over template documents** because
  the DAGs are compiled once at startup and a sheet update reads no template
  collection; the cost is that changing a rule means a new template ID, and
  every old ID must stay readable while a sheet still references it.
- **A single-member replica set with transactions over standalone MongoDB and
  sagas** because flows write several documents and standalone cannot make them
  atomic, while three members on one host would share its failure domain; the
  cost is oplog disk, a replica set in every environment and integration tests,
  plus the rule that transactions on one aggregate bump its version.
- **Pending work on the entity plus one sweeper over events used as jobs**
  because the pending status is inspectable, retries and leases live next to
  the data, and a relay restart loses nothing; the cost is status, lease and
  attempt fields on each owning entity and a queue per workflow.
- **UUID v7 over v4 or ObjectId** because the time prefix makes lexicographic
  order equal creation order, so listings sort by `_id` and the index stays
  append-mostly; the cost is that ordering across instances depends on clock
  sync, and validation must reject every non-canonical encoding.
- **Typed errors translated at the boundary over HTTP-aware services**
  because services stay transport-agnostic and one handler serializes every
  failure; the cost is that a new lower-layer sentinel must be translated or it
  silently becomes a 500.
- **Redis counters over MongoDB counters, or accepting an N-times cap**
  because several API replicas need one exact sliding window per key and one
  round trip per guarded request; the cost is one stateless dependency whose
  counters vanish on restart.
- **Fail-open over fail-closed when the counter store is down** because a cache
  outage must not lock every player out of login; the cost is that during the
  outage the effective cap is the per-replica one.
- **Strict JSON decoding over permissive decoding** because unknown fields and
  oversized bodies fail where the mistake is; the cost is that every accepted
  field must be declared and clients must follow the contract.

## Flows

### HTTP request

```mermaid
flowchart LR
    Client[Client] --> RID[RequestID]
    RID --> CORS[CORS]
    CORS --> Metrics[HTTP metrics]
    Metrics --> Logger[Request logger]
    Logger --> Recover[Recover]
    Recover --> Guard{Route guard}
    Guard -->|401 / 403 / 429| Err[HTTPErrorHandler]
    Guard --> Ctl[Controller]
    Ctl --> Svc[Domain service]
    Svc --> Ports[repository / template DAG / engine]
    Ports --> Mongo[(MongoDB)]
    Svc --> Pub[event publisher]
    Ctl --> OK[response envelope]
    Err --> OK
```

The process-wide chain is installed once in `app.NewRouter`, in that order.
Route groups then add `auth.Middleware`, `auth.RejectDeleting` and the
per-user limiter; a route can add an address or account limiter of its own.
Guards return typed `apperr` values, which `HTTPErrorHandler` turns into the
single error envelope and sets `Retry-After` on any error that carries one.

`PATCH /sheets/:id` is the representative write: the controller decodes the
body with `shared/json`, takes the owner from the auth context and calls
`sheet.Service.PartialUpdate`. The service validates the id, loads the owned
sheet, asks the DAG to validate and recalculate the delta, validates the dice
block against the Template, then writes the merged data and the block in one
compare-and-swap update. The response carries only the cascade; a lost race is
a 409 the client resends as a new request.

`POST /sheets/:id/resets/:actionId` is the owner-only action write: the
controller decodes `{"request_id"}` and passes the path ids to
`sheet.Service.Reset`. The service checks ownership (a foreign or missing sheet
is 404), then the Template's declared action (unknown, 404), then the request
id (missing or not canonical, 400), all before the one compare-and-swap save.
A lost race is the usual 409; replaying the last applied id is a 200 carrying
the stored assigned and derived values with no write and no event.

`GET /sheets/:id/export` and `POST /sheets/import` sit in the same service: the export is owner-only and
drops every identifier and campaign link; the import revalidates the versioned envelope, Template, kind,
name, data, layout and dice before reserving a slot, so a refused file writes nothing.

`GET /sheets/owned` answers `OwnedSheetDTO`: the Sheet fields plus a server-computed `summary`, which no
other Sheet response carries. `sheet.Service.ListMine` resolves each distinct Template once per call from
the in-memory registry; a failed lookup leaves the `summary` empty instead of failing the list.

### Transaction with pending work

```mermaid
sequenceDiagram
    participant C as Client
    participant API as API service
    participant DB as MongoDB
    participant Relay as Relay sweeper
    C->>API: DELETE /campaigns/{id}
    API->>DB: WithTransaction: check owner, set status deleting, version + 1
    DB-->>API: commit
    API-->>C: 200
    Relay->>DB: Claim one batch of deleting campaigns (lease 5 min)
    loop until no links remain
        Relay->>DB: WithTransaction: unlink a batch, version + 1
    end
    Relay->>DB: WithTransaction: remove the campaign
    Relay-->>Relay: publish campaign.deleted
```

A campaign deletion request only records the intent and releases the owner's
owned-campaign slot. The relay's `Sweeper` claims due work with a lease, runs
the queue handler, and either marks the item done, reschedules it for the next
pass, or marks it dead after the attempt cap.
The same shape covers account deletion, campaign deletion, generation
republish and reaping, refunds and the event outbox. `oldest_pending_seconds`
and `failed_total`, labelled by queue, are the operational contract.

## Contracts

- **Import direction** — `backend/cmd/*` imports `internal/app`, domain
  packages, `internal/platform/*` and `shared/*`. `internal/app` imports domain
  packages, platform and shared. A domain package imports the sibling domain
  packages it builds on (campaign uses sheet, generation uses sheet, template,
  llm and plan) plus shared primitives; `sheet/template` imports `engine`;
  `engine`, `dice` and `plan` are leaves. `shared/*` imports no domain package,
  and `platform` imports a domain package only to implement an interface that
  domain declares (metrics implements the auth, billing, sweeper and generation
  observers).
  No production code under `internal/` imports `internal/app` or `cmd`.
- **Composition root** — each command builds its infrastructure and adapters in
  `main`/`run`: the API through `app.NewModules` and `app.NewRouter`, the relay
  and worker through their own dependency tables. It closes what it opened.
  There is no package-level singleton and no wiring in `init`. The domain-event
  publisher passed to `app.NewModules` reaches the Sheet, campaign and
  generation services; the generation worker builds the same `eventsamqp`
  publisher in `cmd/worker`, and the relay reuses its campaign publisher for
  the generation sweeper failures.
- **Environment policy enters at the composition root** — an environment value
  that changes domain behaviour (`APP_ENV` today) is resolved in `cmd/api.go`
  into one registry flag (`template.WithDraftsAllowed`), and `app.NewModules`
  derives the Sheet and generation options from `registry.DraftsAllowed()`
  (`sheet.WithDraftTemplates`, `generation.Config.DraftTemplates`), so there is
  a single source of truth. The template, sheet and generation packages never
  read the process environment, and a missing or unknown value takes the closed
  default.
- **Browser boundary** — CORS uses an explicit origin allowlist with
  credentials, allows `X-CSRF-Token`, exposes `X-Request-ID` and `ETag`, and
  names every accepted method. The API and the web client are separate origins,
  so cookie-bearing requests need an exact origin and an explicit preflight;
  the cost is that a new verb or header is a deliberate edit on both sides.
- **HTTP shape** — success is `{"data": ...}`; failure is
  `{"error": {"code", "message", "details?"}}`. Request bodies are capped at
  1 MiB, unknown fields and trailing data are rejected, and malformed JSON is
  `INVALID_JSON` rather than a controller-specific error. Linked-sheet reads
  expose the sheet version as `ETag` and answer `If-None-Match` with `304`.
  Generations queue with `202 {id}` and accept idempotently: `201` when it
  creates the sheet, `200` when that generation was already accepted.
  `DELETE /generations/{id}` discards a finished draft (`204`), and `GET /me/plan` names the
  unsaved one in `pending_generation_id`; see [generation](generation/api.md).
  The generation request takes an optional `partyLevel` (integer 1 to 20, used
  for NPC and enemy stat blocks only); outside that range it is `INVALID_REQUEST`.
  The optional `threat` (`civilian`, `standard`, `strong` or `legendary`) is the
  same for NPC and enemy; any other value is `INVALID_REQUEST`.
  `GET /me/plan` is the single account projection (plan, quota, sheet and
  campaign usage, consent and billing), and `GET /licenses` is public. Admin
  reads and writes return the same account views and result statuses as the
  service; the comp request uses `planId`/`expiresAt`, and unknown admin paths
  answer the masked 404. `POST /realtime/ticket` returns a one-time ticket and
  its expiry; the WebSocket handshake consumes it. `POST /funnel/home` is the
  public landing beacon for `visit` and `cta_click`, with no auth and only an IP
  limiter.
- **API versioning** — every product and operator route is registered twice:
  canonical `/v1/...` and a 90-day unversioned alias. The aliases carry
  `Deprecation: true` and `Sunset: Sun, 28 Feb 2027 00:00:00 GMT`, and increment
  `legnaris_http_deprecated_requests_total{route}`; the limiter keys stay
  path-independent, so an alias and `/v1` share one bucket. `GET
  /health`, `/ready`, `/metrics`, `POST /csp-report`, `GET /realtime/ws` and
  `POST /billing/webhook` stay unversioned (the WebSocket already versions its
  protocol and the Stripe URL is external). `api/openapi.yaml` is the
  hand-written OpenAPI 3.1 contract, version `1.0.0`, also served at
  `GET /v1/openapi.yaml`; a CI test enumerates the router and fails on a route
  without an operation or an operation without a route, except the explicit
  exception list. Each operation declares its real success payload and the
  error statuses its handler returns; the contract test requires typed fields,
  a per-operation error set and a unique `operationId`, so a new route starts
  on an explicit pending list instead of the generic `Success` envelope.
  Responses that are maps by nature, such as the recalculated sheet fields,
  use a named schema whose `additionalProperties` is itself a schema; the
  generic `FreeForm` still does not count as typed.
- **Errors** — services and controllers produce `apperr.Error` with a settled
  `Code`, a user-facing message and either no cause or a lower-layer typed
  error. Template lookup errors share one mapping (`internal/sheet/templateerr`):
  a malformed slug is 400 `INVALID_REQUEST`, an unknown slug is 404
  `NOT_FOUND`, and any other lookup failure stays 500 `INTERNAL_ERROR`. The handler maps the code to the status, defaults an unmapped code to
  500, and keeps `RetryAfter` on the response. A new code joins the status
  switch in `shared/apperr` and the generated `testdata/apperr/codes.json`
  artifact; 422 examples are `TEMPLATE_MISMATCH`, `SHEET_KIND_MISMATCH`, `SHEET_NAME_INVALID`,
  `SHEET_NAME_TOO_LONG` and `PASSWORD_TOO_LONG`. Repositories, engine, json, db and idgen declare their
  own sentinels and do not import `apperr`.
- **IDs** — every server-generated ID is a canonical lowercase UUID v7 from
  `shared/idgen`. Client-provided ids pass `idgen.Validate` before the first
  repository call and map to a 400. Client-supplied request ids pass
  `idgen.ValidateRequestID` (canonical form, any RFC 4122 version) and map to a
  400. Template IDs are code-defined slugs and have their own validator.
- **Transactions** — a service receives a transactor (the `db.Transactor` or a
  small local interface), never opens a session. Every repository call inside
  the callback uses the callback context; the callback has no side effects
  outside the database because the driver may re-run it. Commitment is
  `w: majority` on the primary, one call is capped at 10 s, and
  `ErrTransactionAborted`/`ErrTransactionFailed` are translated at the service
  boundary.
- **Rate limiting** — guards depend on `ratelimit.Allower`, are attached per
  route, and refuse with 429 `RATE_LIMITED` plus `Retry-After`. With
  `REDIS_URL` set the allower uses an atomic Lua sliding window and the Redis
  clock; without it, or on a store error, it falls back to the per-process
  limiter. Liveness, readiness and metrics never take a limiter.
  `POST /auth/step-up` and `/auth/step-up/verify` sit behind the bearer and
  active-account gates, and `/billing/cancel` and `/billing/refund` run a local
  grant guard between the active-account gate and the billing rule. The
  `STEPUP_ENABLED` flag is parsed with the environment and refuses to boot in
  production or staging when off; `step_up_grants` adds a unique token hash and
  an expiry TTL, and `STEP_UP_REQUIRED`/`STEP_UP_INVALID` are settled 403 codes.
  Admin writes consume the `admin_write` grant in the controller after request
  and target validation, so a 400, 404 or deterministic 409 does not burn it.
  Checkout and portal return the hosted URL with its expiry; cancel and refund
  answer 202 with the queued status.
  limiter. `POST /auth/password/forgot` adds a one-per-cooldown bucket keyed by
  canonical email beside the auth IP bucket, and `/auth/password/reset` uses the
  auth IP bucket; liveness, readiness and metrics never take a limiter.
- **Observability** — domain logs go through one structured JSON logger with
  secret-key redaction, and HTTP access lines carry the request id. Each
  process has its own Prometheus registry: the API serves `/metrics`, and the
  relay and worker serve separate metrics listeners. Health is a static
  `/health`; readiness is a Mongo ping with a timeout.
- **Startup** — environment parsing is shared and warns on a missing or
  malformed optional value; the deployment marks `DATABASE_URI`, `JWT_SECRET`
  and `EMAIL_CODE_SECRET` required, and the API refuses to build without the
  last two. Mongo refuses a URI without a replica set or credentials. The API
  and the relay ensure indexes before they serve.

## Code map

| Path | Role |
| --- | --- |
| `backend/cmd/api.go` | API process: Mongo, indexes, registry, publishers, modules, router, graceful shutdown, and the `healthcheck` subcommand used by container probes. |
| `backend/cmd/relay/main.go` | Relay process: email outbox publisher, event outbox relay, sweeper queues and billing reconciliation. |
| `backend/cmd/worker/main.go` | Worker process: mail delivery consumer and, when enabled, the generation consumer. |
| `backend/cmd/analytics/main.go` | Analytics process: Mongo indexes, product-event consumer, metrics listener and graceful shutdown. |
| `backend/internal/analytics` | Envelope validation, `analytics_events` sink, indexes and the `user.deleted` anonymisation transaction. |
| `backend/cmd/canonicalize-emails/main.go` | One-off migration that reports and optionally applies email canonicalisation. |
| `backend/cmd/migrate-sheet-kinds/main.go` | One-off migration for sheet kinds, pending event payloads and counters. |
| `backend/cmd/markdown-check/main.go` | Markdown allow-list and context/design size limit (CI, 20 KB; exceptions in `context/size-allowlist.txt`); the Claude Code `Write` hook checks the list only. |
| `backend/internal/app/bootstrap.go` | Composition root that builds repositories, services, controllers, limiters and closers; it wires no email-verification hook since the Free trial was removed. |
| `backend/internal/app/versioning.go` | `/v1` and unversioned alias registration, deprecation headers and metric. |
| `backend/internal/app/openapi.go` | serves the embedded OpenAPI document at `GET /v1/openapi.yaml` without the admin paths or the components only they use. |
| `api/openapi.yaml` | hand-written OpenAPI 3.1 contract, version 1.0.0. |
| `backend/internal/app/openapi.yaml` | embedded copy of `api/openapi.yaml`; a test keeps the bytes identical. |
| `backend/internal/app/router.go` | Process-wide middleware, route groups, guards and the HTTP error handler; the public `POST /funnel/home` and `POST /csp-report` routes sit behind address-keyed `PublicLimiter` guards. |
| `backend/internal/app/funnel.go` | Public home funnel handler: validates the `visit` or `cta_click` event and increments the aggregated counter, with no cookie, identifier or stored record. |
| `backend/internal/app/ratelimit.go` | Per-route guard middleware: address, account and user keys, refusal and metric hook. |
| `backend/internal/app/limiters.go` | Builds an in-process or Redis-backed limiter and the throttled store-failure warning; the Campaign chat uses the `chat_message` 10-per-30-seconds bucket. |
| `backend/internal/app/errors.go` | Decode and template errors mapped to typed application errors. |
| `backend/internal/app/campaign_scope.go` | Campaign scope resolution over the Template registry: creation refusals, Game system `template_ids` and the tolerant stored-scope read. |
| `backend/internal/app/campaign.go` | Campaign HTTP handlers; invite preview and join share the join IP and per-user guards; leave and removal disconnect the member's realtime subscription; it also serves `GET /sheets/:id/campaigns` over the Campaign service. |
| `backend/internal/app/realtime.go` | One-time ticket endpoint, WebSocket upgrade with Origin/subprotocol checks and the Campaign membership adapter. |
| `backend/internal/app/chat.go` | Campaign chat history endpoint, membership/user adapters with the `Ex-member` fallback and the chat module wiring. |
| `backend/internal/app/admin.go` | Operator routes: the two account reads, the daily quota reset, the comp grant/revoke and the refund request, all behind the `ADMIN_USER_IDS` gate and the `admin_write` step-up. |
| `backend/internal/app/licenses.go` | Public `GET /licenses`: the CC-BY-4.0 and ORC sections from the single Go source. |
| `backend/internal/admin` | Operator service: account view composition, quota reset, comp grant/revoke, the refund request, the plan sync call and the insert-only `admin_audit` store. |
| `backend/internal/chat` | Message and history service, Mongo store, entry milestone, cursor pagination/resume and the WebSocket chat handler. |
| `backend/internal/realtime` | Ticket store, connection manager, protocol envelopes, subscription routing, heartbeat and session expiry. |
| `backend/internal/platform/cors` | Origin allowlist, credentials, allowed methods and exposed headers. |
| `backend/internal/platform/health` | `/health`, `/ready` and the container probe helper. |
| `backend/internal/platform/metrics` | Prometheus registry, HTTP middleware and domain observer implementations. |
| `backend/internal/platform/ratelimit` | `Allower`, in-process sliding window, Redis store and fail-open wrapper. |
| `backend/internal/platform/clientip` | Resolves the real client address through trusted proxy ranges. |
| `backend/internal/platform/breaker` | Provider circuit breaker used by generation and email delivery. |
| `backend/internal/sweeper/sweeper.go` | Queue contract, lease-based claim loop, attempt cap and `dead` transition. |
| `backend/shared/apperr` | Typed error codes, status mapping and retry metadata. |
| `backend/shared/idgen` | UUID v7 generation and canonical validation. |
| `backend/shared/json` | Bounded, strict request and authored-byte decoding, with a permissive byte decoder for provider payloads. |
| `backend/shared/logger` | Structured logger, attributes, redaction and truncation. |
| `backend/shared/response` | Success and error envelopes. |
| `backend/shared/db` | Mongo connection, indexes, transactions, step hooks and the test fixture. |
| `backend/shared/env` | Environment parsing, defaults and validation. |
| `backend/shared/maputils` | Nested map access, flattening and numeric equality. |
| `backend/shared/requestcache` | Per-request memo scope, opened by the auth middleware and used by the cached user repository. |
| `backend/internal/contextdocs` | Test-enforced context file template, path map and markdown allow-list. A change under `context/<feature>/` counts as updating `context/<feature>.md`. |

## Tools & dependencies

- Go and the standard library, with Echo v5 for routing, middleware and
  request binding, and `log/slog` for JSON logging.
- MongoDB driver v2 for persistence, transactions and TTL indexes.
- `go-redis/v9` for the optional shared rate-limit store.
- `github.com/coder/websocket` for the API-side WebSocket upgrade and control frames.
- `prometheus/client_golang` for the per-process registries and HTTP metrics.
- `google/uuid` for UUID v7, wrapped by `shared/idgen`.
- `rabbitmq/amqp091-go` for confirmed publishing and consumption; Resend for
  email; Stripe for billing; expr-lang behind `internal/engine` for formulas.
- `testify`, mockery and miniredis in tests; `yaml.v3` for the context map.

## Known limits

- The realtime hub is in the API process; multiple API instances need the LGN-519 Redis pub/sub for cross-instance delivery. One-time tickets are process-local.
- MongoDB is a single-node replica set on one host. Transactions give
  multi-document atomicity, not high availability; losing the host loses the
  primary, the oplog and the data.
- Snapshot isolation does not prevent write skew. An aggregate whose invariants
  span documents must bump its version in every such transaction; a missed bump
  is a correctness bug that tests, not the database, catch.
- A transaction is capped at 10 s and must not call an external provider. Work
  that needs an external effect is recorded on the entity and finished by the
  sweeper, so some flows are eventually consistent and refunds are asynchronous.
- Without `REDIS_URL`, rate limits are per process; with a Redis outage the same
  degraded cap applies and the warning is throttled, so the configured cap is
  not globally enforced during that window.
- Readiness checks MongoDB only. A missing broker, Redis, Stripe or language
  model does not fail `/ready`; those failures surface through features and
  metrics instead.
- There is no distributed tracing: correlation stops at the request id, and
  background work is followed through queue metrics and logs.
- Storage is schemaless. Changes to persisted shapes rely on tolerant readers
  and one-off commands, not on a migration runner; a migration that must touch
  every document is manual and has no rollback.
- The worker and relay share one image but not one lifecycle. A stuck relay
  queue shows as a growing oldest-pending age; the worker has no readiness
  probe and shows only in its send counters.
- Template IDs are permanent. Removing a template would strand sheets that
  still reference it, so the catalog only grows.
