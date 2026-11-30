# Analytics events

## Purpose

Publish the product facts the analytics consumer needs without adding a second
event contract. The four events in this catalog use `events.Event`, the same
buffered publisher as `sheet.*` and `campaign.*`, and the `legnaris.events`
exchange. This page owns the event names, payloads, emission points, the
`cmd/analytics` consumer and the `analytics_events` sink. The product questions,
definitions and dashboards built on these events are in
[product-metrics](product-metrics.md).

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
aggregation is the dashboards' job. The consumer writes with the application
MongoDB user, not the read-only Grafana account.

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
| `backend/internal/analytics/amqp/` | `analytics.events` and `analytics.dead` topology, consumer, retry and dead-letter |
| `backend/internal/analytics/views.go` | four filtered read-only views for the Grafana analytics datasource |
| `backend/cmd/analytics/` | process boot, index setup, metrics listener and graceful shutdown |

## Tools & dependencies

The shared `events` package and its `eventsamqp.Publisher` (RabbitMQ exchange
`legnaris.events`), the durable `analytics.events` and `analytics.dead` quorum
queues, MongoDB (`analytics_events`, plus the generation documents behind the
publisher), the `cmd/analytics` process in the shared image, and Prometheus for
the consumer counters. The exchange and publisher are the existing ones; the
consumer adds no exchange.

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
- The four Grafana views are live: a deleted account disappears from their plan
  join, and a view reads only the last 12 months of raw events. They expose
  internal ids, plan, dates and template/status flags, never e-mail, username,
  names, message text or Sheet values.
- The global daily cap (`GENERATION_CAP_REACHED`) and the per-kind Sheet limit
  (`SHEET_LIMIT_REACHED`) are not `quota.exhausted` and have no analytics event.
- The raw events expire after 12 months; dashboards must aggregate before the
  TTL removes the rows. The `day` of `quota.exhausted` comes from the document
  creation time and can lag the quota day across a UTC midnight (LGN-551).
