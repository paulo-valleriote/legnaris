# Analytics events

## Purpose

Publish the product facts the analytics consumer needs without adding a second
event contract. The four events in this catalog use `events.Event`, the same
buffered publisher as `sheet.*` and `campaign.*`, and the `legnaris.events`
exchange. This page owns the event names, payloads, emission points, the
`cmd/analytics` consumer, the `analytics_events` sink and the internal
aggregate endpoint. The product questions, definitions and dashboards built on
these events are in [product-metrics](product-metrics.md).

## Why

- **One contract.** The envelope already carries `id`, `type`, `occurred_at`,
  `actor_id` and the aggregate, so analytics does not get a parallel JSON shape.
  The cost is that `aggregate.version` is `0` for generation events: a
  generation document has no version counter, and `0` means "no version".
- **Facts, not measurements.** The payload names identifiers and small counters;
  it never carries the concept, prompt, model output, Sheet values or name,
  e-mail, username, IP or the provider message. `error_code` is the only failure
  detail. The cost is that a consumer that needs more reads the API or the
  document, and cannot reconstruct content from the event.
- **Approximate, like the other buffered events.** `generation.*` and
  `quota.exhausted` use the in-process publisher. A broker outage drops and
  counts them in `legnaris_events_dropped_total`; they are not in the outbox,
  because no domain rule depends on them. The cost is that analytics is a lower
  bound when the broker or buffer is unhealthy.
- **One quota signal.** `quota.exhausted` is only the per-user daily generation
  quota. The global daily generation cap and the per-kind Sheet limit keep their
  own metrics/errors and do not emit this event. If analytics needs them, they
  become their own events, not extra fields.

## Flows

| Event | Aggregate | Emitted when | Payload |
| --- | --- | --- | --- |
| `generation.accepted` | `generation`, id = generation | `POST /generations/:id/accept` committed a new Sheet (`created = true`); a repeat accept emits nothing | `generation_id`, `template_id`, `kind`, `sheet_id` |
| `generation.succeeded` | `generation`, id = generation | Worker `Complete` returned `landed = true`; a discarded job emits nothing | `generation_id`, `template_id`, `kind`, `attempts`, `latency_ms` |
| `generation.failed` | `generation`, id = generation | Worker terminal failure after `FailRunning` settled and the quota refund committed; the reaper (`lease_expired`) and the republisher (`publish_failed`) after their terminal write | `generation_id`, `template_id`, `kind`, `attempts`, `error_code`, and `latency_ms` only when a worker measured it |
| `quota.exhausted` | `quota`, id = user | `quota.ReserveDaily` returned `QUOTA_EXCEEDED` in create, after the transaction rolled back | `quota_kind = generation_daily`, `day` (`YYYY-MM-DD`, UTC) |

`actor_id` is the user id in every event. `occurred_at` is the envelope time.

### Latency and attempts

`latency_ms` is the worker's wall time from claiming the job to settling it. The
reaper and the republisher have no claim instant, so their `generation.failed`
omits the field instead of writing a fake `0`; absent means "not measured by a
worker". `attempts` is the generation document's worker attempt counter, not the
sweeper's reap or publish attempts. A queued job that never reached the worker
therefore reports `attempts = 0` with `publish_failed`.

### Retry

A transient provider or schema retry is not a terminal failure and emits no
`generation.failed`; only the final settled failure does. Retries are visible in
`attempts` and in the Prometheus generation metrics, not as extra events.

### Consumption and sink

`cmd/analytics` declares the durable quorum queue `analytics.events` and binds
it to `generation.*`, `quota.exhausted` and `user.deleted` on
`legnaris.events`. The bindings are explicit: the topic exchange also carries
campaign and billing events, and a `#` binding would ingest payloads outside
the no-PII rule. Prefetch is 10 with manual ack.

For each delivery the consumer decodes the envelope, inserts it in
`analytics_events` with `_id` equal to the envelope id, and acks. A duplicate
key is a counted duplicate and still acks. Malformed JSON and unknown types go
straight to `analytics.dead` with the raw body. Other errors retry three times
in process with backoff; after the third failure the raw body goes to
`analytics.dead` and the message is acked, so the queue never loops. If the
dead-letter publish itself fails, the message is requeued instead of acked.

`user.deleted` runs one transaction: it clears `actor_id` on every row of that
user, clears `aggregate.id` on rows whose aggregate type is `user` or `quota`,
and stores the `user.deleted` envelope itself as a tombstone with null actor and
aggregate id. No hash or pseudonym replaces the ids. A repeat runs the same
updates (zero rows) and sees the tombstone id as a duplicate.

Retention is 12 months of raw events through a TTL index on `occurred_at`;
the aggregate endpoint below does the aggregation. The consumer and the
aggregate endpoint use the application MongoDB user; no read-only Grafana
account or new Mongo role exists for analytics.

Emission path:

```mermaid
sequenceDiagram
    API->>API: create reserves quota
    alt QUOTA_EXCEEDED after rollback
        API->>Broker: quota.exhausted (quota, user)
    end
    Worker->>Broker: generation.succeeded or generation.failed (generation)
    API->>Broker: generation.accepted (generation, sheet_id)
    Relay->>Broker: generation.failed for lease_expired / publish_failed
    Broker-->>Consumer: analytics_events (LGN-459)
```

The API, worker and relay all publish through `events.Publisher`; the worker
builds the same `eventsamqp.Publisher` as the API, and the relay reuses its
campaign publisher for the two sweeper failures. No process opens a second
AMQP publication path for analytics.

### Internal aggregate endpoint

`backend/internal/analytics/aggregates` answers ADR 0014 Q1-Q6 from fixed
queries, on the analytics process's existing internal listener
`ANALYTICS_METRICS_ADDR` (`:9102`), next to `/metrics`. It is not mounted on the
public API router and the compose service publishes no port.

| Question | Path | `window` (UTC) | Rows |
| --- | --- | --- | --- |
| Q1 activation | `/internal/analytics/activation` | `24h` (default), `7d`, `28d` | `total`, `plans`, `templates`, `days` |
| Q2 adoption | `/internal/analytics/adoption` | `7d` (default), `28d` | `total`, `plans` |
| Q3 generation | `/internal/analytics/generation` | `7d` (default), `28d` | `total`, `errors`, `days` |
| Q4 quota | `/internal/analytics/quota` | `7d` (default), `28d` | `total`, `days` |
| Q5 retention | `/internal/analytics/retention` | fixed 12 months | `cohorts` |
| Q6 campaign | `/internal/analytics/campaign` | `7d` (default), `28d` | `total`, `weeks` |

`activation`, `adoption` and `quota` also accept `plan=free|paid`, filtering
the rows and the total. No other query parameter, collection name or free-form
filter is accepted. An unknown question is 404; an unsupported `window`, a
`plan` on another question, an empty or repeated value, or any unknown
parameter is 400 and no Mongo query runs. Retention accepts `window` (`12mo`,
`24h`, `7d` or `28d`) for client symmetry but ignores its value.

The provisioned Grafana `product-questions` dashboard covers Q1, Q1b, Q2, Q3,
Q4 and Q6, and `product-retention` covers Q5, both through the
`legnaris-analytics` Infinity datasource on this listener; the token is sent as
`X-Analytics-Token`.

**Authentication.** The service sends `X-Analytics-Token: <token>`; there is no
bearer option. `ANALYTICS_AGGREGATES_TOKEN` is an optional environment key
(commented in `deploy/.env.example`). The comparison is constant time. A
missing or wrong token is 404, identical to an unknown question, and an empty
configuration disables every route (404) with a boot warning. The token is not
a Mongo credential. The service process reads it from its own environment; the
Grafana Infinity datasource holds the same value as a secure header and is the
only consumer.

**Limits.** The endpoint has its own in-process limiter: 60 requests per minute
for the whole `aggregates` key, independent of the API limits. The 61st request
is 429 with `Retry-After`. Successful responses are cached in memory for 60
seconds, keyed by question + normalized window + plan; a cached response is
reused even if rows changed, and the cache is not shared between processes.
Every query is bounded by the table window (12 months for retention); there is
no offset, arbitrary aggregation or proxy parameter.

Refused tokens (missing or wrong) have a second limit: 10 per minute for each
source address. Past it, every request from that address is 429 with
`Retry-After` until the window frees, the correct token included, so the
answer then reveals that the endpoint exists. The address is the TCP peer;
forwarding headers are ignored. With no configured token every route stays 404
and nothing is counted. The counters are per process.

**Suppression and fields.** Grouped cells with fewer than 5 accounts are
omitted (or their optional field is absent): plan, template, error code, cohort,
quota day and campaign/chat week. An activation plan or template cell is also
omitted when its activated count is below 5. The total row is always returned
for Q1-Q4 and Q6 and is not suppressed. Q5 omits the whole small cohort and has
no total; it suppresses on accounts only, so D1/D7/D28 can show rates from
fewer than 5 returnees. Activation day rows are omitted when the day has fewer
than 5 accounts or fewer than 5 activations, and each day keeps its own plan and
template splits. A campaign/chat rate is shown only when both weekly sides are
visible. Generation day rows always carry succeeded, failed and rate; the
per-day error rows are suppressed below 5 accounts. The consumer is the
operator-only internal Grafana and the account base is small, so the totals stay
visible; the limitation is that a suppressed grouped cell can be inferred by
subtracting the visible groups from the total.
Responses contain only aggregate numbers
and fixed labels: `question`, `window`, `plan`, `template_id`, `error_code`,
`day`, `week`, `accounts`, `activated`, `succeeded`, `failed`,
`generation_accounts`, `campaign_accounts`, `chat_accounts`, `rate`, `d1`,
`d7` and `d28`. `template_id` and `error_code` are fixed catalog labels;
user/account/actor/sheet/campaign ids, e-mail, username, names and message text
never leave the store. Content type is `application/json`; an internal error
is a generic 500 and never includes the Mongo error.

**Definitions.** Plan is the current `users.plan` (missing means `free`); there
is no plan history. Activation uses only UTC days whose 24-hour conversion
window has closed, so the newest cohort is the day before yesterday; the
account is counted when `users.created_at` is in the day (deleting/deletion-dead
excluded) and `min(sheets.created_at)` is in
`[created_at, created_at+24h]`, with one row per day, plan and template; the
template denominator is every account created that day, as ADR Q1b says.
Adoption counts distinct non-null `actor_id` with
`generation.accepted`. Generation counts terminal `generation.succeeded` and
`generation.failed` events; the error rows count distinct actors and the rate
uses all terminal events, and the `days` rows split the same outcomes by UTC
day. Quota counts distinct actors with
`quota.exhausted` and `data.quota_kind = generation_daily` by UTC day and plan;
its denominator is the distinct actors with a `generation.*` event in the same
window. Retention takes the first action per actor in the last 12 months,
buckets it into Monday UTC cohort weeks, and measures D1/D7/D28 on the exact
days after each member's first-action day; a cohort appears only after the last
member's D28 day has closed, which is cohort start + 35 days (the Sunday of the
cohort week plus 28 days and one closing day). Campaign uses trailing 7-day buckets ending at query time (four for
`28d`), labels each bucket by its start date, counts distinct current members
of `status = active` campaigns and distinct non-deleted chat authors, and keeps
the total across the window. Current membership and plan are the approximations
named in ADR 0014.

## Contracts

`events.Event` fields: `Type`, `ActorID` (the user), `AggregateType`,
`AggregateID`, `AggregateVersion` and `Data`. `Type` must match
`domain.action`; `AggregateVersion` is `0` because the generation document has no
version counter. The envelope adds `id` (UUID v7), `version`, `occurred_at` and
the aggregate object. Consumers deduplicate by envelope id and must tolerate
duplicates and out-of-order delivery, like every buffered domain event.

Payload fields are exactly the columns above. `template_id` and `kind` are
always present; `kind` defaults to `character` when an old document has an empty
kind. Identifiers are UUID v7 strings, `attempts` is an integer, `latency_ms` is
a non-negative integer, `day` is a UTC `YYYY-MM-DD` and `sheet_id` is the
created Sheet id. `quota_kind` is the constant `generation_daily`.

Prohibited in the payload and in any log derived from it: concept, prompt,
output, Sheet values, Sheet name, e-mail, username, IP and the provider error
message. `error_code` is the only failure detail.

### Sink schema and indexes

An `analytics_events` document flattens the envelope:

| Field | Type | Rule |
| --- | --- | --- |
| `_id` | string | the envelope id; the dedupe key |
| `type` | string | the event type |
| `version` | int | the envelope contract version |
| `occurred_at` | date (UTC) | envelope time; the TTL field |
| `actor_id` | string or null | the user; null after `user.deleted` |
| `aggregate.type` | string | `generation`, `quota` or `user` |
| `aggregate.id` | string or null | null after `user.deleted` for user/quota rows |
| `aggregate.version` | int64 | `0` for generation events |
| `data` | object | the raw event payload |
| `received_at` | date (UTC) | consumer time |

Indexes: `_id` (default unique), `{type, occurred_at}`,
`{occurred_at}` with `expireAfterSeconds: 31536000` (365 days),
`{actor_id, occurred_at}` and
`{aggregate.type, aggregate.id, occurred_at}`. The consumer creates them at
startup through `analytics.EnsureIndexes`.

### Metrics

`analytics_events_total{type,result}` (`result` = `stored` or `duplicate`),
`analytics_duplicate_total`, `analytics_dead_total{reason}` (`invalid_event`,
`unknown_type` or `retry_exhausted`) and `analytics_anonymized_total` (rows whose
user id was cleared). The listener is `ANALYTICS_METRICS_ADDR` (`:9102`). The
consumer never logs the payload; a dead letter is counted in
`analytics_dead_total` and the raw body stays in `analytics.dead`.

## Code map

| Path | Role |
| --- | --- |
| `backend/internal/generation/events.go` | event names, payload structs and the publish helpers |
| `backend/internal/generation/service.go` | `generation.accepted` after the accept commit and `quota.exhausted` after the quota rollback |
| `backend/internal/generation/worker.go` | `generation.succeeded` / `generation.failed` at settlement; retries are not events |
| `backend/internal/generation/reaper.go` | `generation.failed` with `lease_expired` after the reaper transaction |
| `backend/internal/generation/republish.go` | `generation.failed` with `publish_failed` after the republish transaction |
| `backend/cmd/worker/generation.go` | builds the `eventsamqp.Publisher` for the worker |
| `backend/cmd/relay/main.go` | reuses the campaign publisher for the reaper and the republisher |
| `backend/internal/analytics/` | envelope validation, sink store, indexes, span metrics and the `user.deleted` transaction |
| `backend/internal/analytics/aggregates/` | fixed Q1-Q6 Mongo aggregates, token check, rate limit, 60 s cache and the `/internal/analytics/` handler |
| `backend/internal/analytics/amqp/` | `analytics.events` and `analytics.dead` topology, consumer, retry and dead-letter |
| `backend/cmd/analytics/` | process boot, index setup, metrics and aggregate listener and graceful shutdown |

## Tools & dependencies

The shared `events` package and its `eventsamqp.Publisher` (RabbitMQ exchange
`legnaris.events`), the durable `analytics.events` and `analytics.dead` quorum
queues, MongoDB (`analytics_events`, plus `users`, `sheets`, `campaigns` and
`campaign_chat_messages` for the aggregates), the `cmd/analytics` process in the
shared image, and Prometheus for the consumer counters. The exchange and
publisher are the existing ones; the consumer adds no exchange. The aggregate
endpoint uses the application Mongo connection and existing indexes; it adds no
Grafana datasource, no Mongo role and no raw-collection access.

## Known limits

- The publisher is buffered and best effort: a broker outage or full buffer
  drops events and counts them in `legnaris_events_dropped_total`. The consumer
  is durable only for events that reached the exchange.
- There is no backfill: events emitted before the consumer's queue existed are
  not replayed from the API or the outbox.
- `user.deleted` anonymizes the rows that already exist. Ordering is not
  promised, so a generation event for the same user that arrives after the
  tombstone would store the user id again; closing that window needs a deleted
  user tombstone check or an ordered stream, neither of which is in LGN-459.
- `generation.failed` from the reaper and the republisher has no `latency_ms`;
  absence means "not measured by a worker", not zero.
- The global daily cap (`GENERATION_CAP_REACHED`) and the per-kind Sheet limit
  (`SHEET_LIMIT_REACHED`) are not `quota.exhausted` and have no analytics event.
- The raw events expire after 12 months; dashboards must aggregate before the
  TTL removes the rows. The `day` of `quota.exhausted` comes from the document
  creation time and can lag the quota day across a UTC midnight (LGN-551).
- The aggregate endpoint is per process: its 60-second cache and 60/minute
  limiter are not shared, and a restart starts both empty.
- Activation shows only cohorts whose 24-hour window has closed, so the newest
  day is the day before yesterday and today/yesterday are intentionally absent.
- `users.plan` and campaign membership have no history; both are read at query
  time.
- Retention shows a cohort only after the last possible D28 day has closed
  (`cohort start + 35 days`), so the newest week is intentionally absent.
- There is no raw MongoDB datasource, plugin or dashboard in LGN-460; a future
  dashboard must consume this endpoint, not the collections.
