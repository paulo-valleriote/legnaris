# Analytics events

## Purpose

Publish the product facts the analytics consumer needs without adding a second
event contract. The four events in this catalog use `events.Event`, the same
buffered publisher as `sheet.*` and `campaign.*`, and the `legnaris.events`
exchange. This page owns the event names, payloads and emission points; the
consumer and the `analytics_events` collection belong to LGN-459.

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

## Tools & dependencies

The shared `events` package and its `eventsamqp.Publisher` (RabbitMQ exchange
`legnaris.events`), the existing relay/consumer topology, MongoDB for the
generation documents, and the generation worker's LLM/quota dependencies. No new
service, queue or exchange is introduced.

## Known limits

- Persistence in `analytics_events`, anonymisation of `user.deleted` and the
  product dashboards are LGN-459/457/460, not this catalog. Until the LGN-459
  consumer binds its queue, the exchange routes these events to the shared
  `events.unrouted` queue.
- The publisher is buffered and best effort: a broker outage or full buffer
  drops events and counts them in `legnaris_events_dropped_total`.
- `generation.failed` from the reaper and the republisher has no `latency_ms`;
  absence means "not measured by a worker", not zero.
- The global daily cap (`GENERATION_CAP_REACHED`) and the per-kind Sheet limit
  (`SHEET_LIMIT_REACHED`) are not `quota.exhausted` and have no analytics event
  in this card; if needed they become their own events.
