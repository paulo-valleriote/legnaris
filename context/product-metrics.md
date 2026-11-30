# ADR 0014 - Product metrics catalog

## Purpose

This is the product metrics catalog and the source-of-truth definition for
activation, generation, quota, retention and campaign/chat dashboards. It exists
because a dashboard without a written question and formula answers a different
question in every panel. The ADR names the question, definition, formula,
window, source, filters, exclusions and the panel that answers it.

## Why

- **The source follows the data, not the tool.** The 457 dashboard uses the
  Prometheus series that already exist today. Panels that need per-user events
  or account joins are specified here and implemented in LGN-460 with the
  MongoDB read-only datasource; no Mongo panel is shipped before that datasource
  exists.
- **No new metric just to fill a panel.** If a question has no existing series,
  it is marked pending and stays out of the 457 dashboard. LGN-459 already
  supplies `generation.*` and `quota.exhausted`; adding a second counter would
  duplicate the event and create two definitions.
- **No individual row.** Every panel is an aggregate. A cell with fewer than 5
  accounts is shown empty, never as a number, and no panel groups by user,
  e-mail, username, IP, Sheet name or any `data` field not named here.
- **UTC and fixed windows.** Days and cohorts are UTC, windows are 7 and 28
  days, and aggregation is daily; a dashboard and a notebook cannot disagree
  because one used local midnight.
- **Current plan is a known approximation.** `users.plan` has no history, so
  historical cohorts use the account's plan at query time. The 460 query must
  label that explicitly; a future plan-history table would remove the caveat.

## Flows

`product-overview` (457) reads Prometheus through the `prometheus` datasource
uid and answers the global questions:

| Panel | Question | Query source |
| --- | --- | --- |
| 24h activation | share of accounts whose first Sheet arrived within 24 h of creation | `legnaris_funnel_first_sheet_within_24h_ratio` and the numerator/denominator gauges |
| Generations per day versus cap | how much of the global daily generation cap is used | `legnaris_generation_cap_used`, `legnaris_generation_cap_limit` |
| Generation failure mix (LLM attempts) | success, provider error and invalid-output attempts | `legnaris_gen_ai_client_operation_duration_seconds_count{result}`, `legnaris_gen_ai_invalid_output_total` |
| Generation refusals (429) | requests refused before a generation job, an upper bound for quota plus rate limit | `legnaris_http_requests_total{method="POST",path="/generations",status="429"}` |

The 460 dashboard, `product-analytics`, reads the MongoDB datasource through
the read-only views `analytics_generation_events`,
`analytics_activation`, `analytics_campaign_members` and
`analytics_chat_messages`; they never read the raw account, Sheet, Campaign or
chat collections.

## Contracts

### Common definitions

- **Day**: 00:00:00–23:59:59 UTC. **Cohort week**: Monday 00:00 UTC.
- **Window**: 7 or 28 days as named. Rolling adoption uses the trailing 7 days;
  retention uses the cohort week and the exact Dn day.
- **Account count**: `count(distinct account_id)`, where `account_id` is
  `users._id` or `analytics_events.actor_id`.
- **Active account** for a denominator: an account with at least one
  `analytics_events` row in the window, or the account-created denominator when
  the question says so. The denominator is stated per question.
- **Plan**: current `users.plan` (`free` or `paid`). No plan history exists; this
  is a known approximation for old cohorts.
- **Kind/template filters**: `generation.*` payload `kind` and `template_id`.
- **Suppression**: if a grouped cell has fewer than 5 accounts, return no value
  (empty), not the number. This applies to every count and rate.
- **Retention**: raw `analytics_events` expire 12 months after `occurred_at`;
  no panel may require older data. The dashboards read the filtered views below,
  not the raw account, Sheet, Campaign or chat collections.

### Read-only views and role

The analytics process creates four MongoDB views owned by the application user.
Each view projects only the fields the catalog needs:

| View | Source | Exposed fields | Deliberately absent |
| --- | --- | --- | --- |
| `analytics_generation_events` | `analytics_events` + `users.plan` | `type`, `occurred_at`, `actor_id`, `plan`, `data` | `_id`, e-mail, username, password, Sheet values |
| `analytics_activation` | `users` + first `sheets` | `user_id`, `created_at`, `plan`, `first_sheet_at`, `template_id` | e-mail, username, Sheet name, values |
| `analytics_campaign_members` | active `campaigns` | `campaign_id`, `user_id`, `joined_at` | campaign name, password hash, invite code, member role |
| `analytics_chat_messages` | `campaign_chat_messages` | `campaign_id`, `author_id`, `created_at` | message text, author username/role, deleted metadata |

The manual `analyticsReader` role grants `find` only on these four views and
`analytics_events`; a `find` on `users`, `sheets`, `campaigns` or
`campaign_chat_messages` is refused. The role is created by the user with
`passwordPrompt`; the password lives only in `PRODUCTION_ENV` after
`MONGO_ANALYTICS_PASSWORD` is documented as an optional key in
`deploy/.env.example`. The Grafana datasource reads the password from the
container environment, never from a UI edit.

### Q1 — Activation within 24 h, by plan

- **Question**: of the accounts created on a UTC day, how many created their
  first Sheet within 24 hours, split by current plan?
- **Formula**: numerator = accounts with `min(sheets.created_at)` in
  `[users.created_at, users.created_at + 24h]`; denominator = accounts with
  `users.created_at` in the day; rate = numerator / denominator.
- **Window**: daily cohort, 24-hour conversion window.
- **Source**: `analytics_activation` view (460). The 457 panel reads the
  global `legnaris_funnel_first_sheet_within_24h_ratio` gauge, which has no plan
  split.
- **Exclusions**: deleted accounts and accounts whose first Sheet was deleted
  before the query are not in the denominator/numerator; a Sheet created by
  import counts as the first Sheet, because the user has the asset.
- **Panel**: 457 `24h activation` (global); 460 `Activation 24h by plan`
  (stacked rate by `users.plan`).

### Q1b — Activation within 24 h, by template

- **Question**: of the accounts created on a UTC day, how many created their
  first Sheet from template T within 24 hours?
- **Formula**: same as Q1, grouped by the first Sheet's `template_id`; the
  denominator is the accounts created that day (all templates), so the shares
  do not sum to 100% when some first Sheets use another template.
- **Window/source**: Q1's window; `analytics_activation` view (460).
- **Exclusions**: Q1's exclusions apply; a first Sheet from another template is
  not in the numerator for T, while the denominator remains all accounts
  created that day.
- **Panel**: 460 `Activation 24h by template` (rate by `template_id`).
- **Status**: implemented in the 460 `product-analytics` dashboard; 457 has no
  panel because the Prometheus stream does not carry account creation.

### Q2 — Generation adoption in 7 days, by plan

- **Question**: how many accounts accepted at least one generated Sheet in the
  last 7 days, split by current plan?
- **Formula**: metric = distinct `actor_id` with `type =
  generation.accepted` in the window, grouped by `users.plan`. A companion
  share may divide that count by the distinct `actor_id` with at least one
  `generation.*` event in the same window, labelled "share of
  generation-active accounts"; it is not a share of all accounts.
- **Window**: trailing 7 days, evaluated daily; a 28-day view is the same
  formula with a 28-day window.
- **Source**: `analytics_generation_events` view (460).
- **Exclusions**: accepted events without `actor_id` (anonymized) are excluded;
  a repeat accept does not emit, so it cannot inflate the count.
- **Panel**: 460 `Generation adoption 7d by plan` (count, with the optional
  generation-active share).

### Q3 — Generation success and failure types

- **Question**: per UTC day, what share of terminal generations succeeded, and
  how are failures distributed by `error_code`?
- **Formula**: success rate = `count(generation.succeeded) /
  (count(generation.succeeded) + count(generation.failed))`; failure mix =
  `count(generation.failed)` grouped by `data.error_code`, divided by all
  terminal events that day.
- **Window**: daily, with 7- and 28-day rolling views.
- **Source**: `analytics_generation_events` view (460). The 457
  `Generation failure mix` panel is an LLM-attempt proxy:
  `client_operation_duration_seconds_count` by `result` plus
  `invalid_output_total`; it is not the terminal generation outcome and is
  labelled as a proxy in the panel.
- **Exclusions**: retries do not emit `generation.failed`; only the settled
  failure with `error_code` counts. Provider error messages and output are never
  in the event.
- **Panel**: 457 `Generation failure mix (LLM attempts)`; 460 `Generation
  success and failure` and `Generation failures by error_code`.

### Q4 — Quota exhausted by plan and day

- **Question**: per UTC day, how many accounts hit the per-user daily
  generation quota, split by current plan?
- **Formula**: numerator = distinct `actor_id` with `type = quota.exhausted` and
  `data.quota_kind = generation_daily` that day; denominator = distinct
  `actor_id` with at least one `generation.*` event in the same 7-day window;
  rate = numerator / denominator. The global cap and the per-kind Sheet limit
  are not this question and have no `quota.exhausted` event.
- **Window**: daily numerator; 7- and 28-day rolling denominator.
- **Source**: `analytics_generation_events` view (460).
- **Exclusions**: the global cap (`GENERATION_CAP_REACHED`), the per-kind Sheet
  limit (`SHEET_LIMIT_REACHED`) and HTTP 429 rate-limit refusals are not
  `quota.exhausted`; anonymized rows (null `actor_id`) are excluded.
- **Panel**: 460 `Quota exhausted by plan/day`.
- **Status**: implemented in the 460 `Quota exhausted by plan/day` panel. The
  457 `Generation refusals (429)` panel is an upper bound: HTTP 429 also
  includes the generation rate limiter, so it is not the quota count.

### Q5 — Retention D1/D7/D28 by weekly cohort

- **Question**: of the accounts whose first analytics action was in cohort week
  W, how many returned on day 1, day 7 and day 28?
- **Formula**: cohort = accounts with `min(occurred_at)` in W; retained Dn =
  accounts in the cohort with at least one `analytics_generation_events` row on
  the UTC day exactly n days after the cohort start; rate = retained Dn /
  cohort size.
- **Window**: weekly cohort; D1, D7 and D28 exact days. The first action is
  computed over the whole view (up to the 12-month TTL), not from the dashboard
  lookback; the panel only selects cohorts whose start is in the dashboard range
  and whose 28th day has already closed. Cohorts with fewer than 5 accounts are
  suppressed.
- **Source**: `analytics_generation_events` view (460). "Action" is any
  generation or quota event with an `actor_id`; there is no separate session
  event.
- **Exclusions**: anonymized rows (null `actor_id`) are excluded from both
  sides; a cohort with fewer than 5 accounts is suppressed.
- **Panel**: 460 `Retention D1/D7/D28 by weekly cohort`.

### Q6 — Campaign and chat usage, weekly

- **Question**: per UTC week, how many accounts are in an active Campaign, and
  how many of those wrote at least one chat message?
- **Formula**: campaign users = distinct `campaigns.members.user_id` where
  `status = active` during the week; chat users = distinct
  `campaign_chat_messages.author_id` where `deleted = false` and `created_at`
  in the week; share = chat users / campaign users.
- **Window**: weekly, 7-day buckets; 28-day view uses four buckets.
- **Source**: `analytics_campaign_members` and `analytics_chat_messages` views
  (460).
- **Exclusions**: deleted campaigns and deleted messages are excluded; no
  message text, username or campaign name is read, only ids and counts.
- **Panel**: 460 `Campaign and chat usage weekly`.

## Code map

| Path | Role |
| --- | --- |
| `context/product-metrics.md` | this ADR and the catalog |
| `deploy/grafana/dashboards/product-overview.json` | the 457 Prometheus dashboard |
| `deploy/grafana/provisioning/datasources/datasources.yml` | the `prometheus` datasource uid used by the panels |
| `deploy/grafana/provisioning/dashboards/dashboards.yml` | loads every JSON in `deploy/grafana/dashboards/` |
| `deploy/grafana/dashboards/legnaris-funnel.json` | existing activation series reviewed against Q1 |
| `deploy/grafana/dashboards/f1a-generation.json` | existing cap series reviewed against the generation question |
| `deploy/grafana/dashboards/llm-generation.json` | existing LLM outcome series used by the 457 proxy panel |
| `deploy/grafana/dashboards/product-analytics.json` | the 460 MongoDB views dashboard |
| `backend/internal/analytics/views.go` | creates the four filtered views and is called by `cmd/analytics` |
| `deploy/grafana/provisioning/datasources/datasources.yml` | the `mongodb-analytics` datasource and the `prometheus` uid |
| `deploy/docker-compose.yml` | the `grafana-plugins` one-shot that installs the pinned community MongoDB plugin |

## Tools & dependencies

Prometheus scrapes the app (`legnaris-app`), the worker (`legnaris-worker`) and
the relay; Grafana provisions the `prometheus` datasource and every dashboard in
`deploy/grafana/dashboards/`. The 460 dashboards use the `mongodb-analytics`
datasource backed by the community `haohanyang-mongodb-datasource` plugin
(Apache-2.0, pinned 0.5.0, installed by the `grafana-plugins` one-shot) and the
four views above; the password comes from `MONGO_ANALYTICS_PASSWORD`. The ADR
itself is a Markdown context file checked by `backend/internal/contextdocs`.

## Known limits

- The 457 dashboard only has the global activation gauge; the plan/template
  splits and the exact terminal/quota panels are in the 460 dashboard.
- The 457 failure panel is an LLM-attempt proxy, not terminal generation
  outcomes.
- The 457 refusal panel is an upper bound (quota plus rate limit).
- `users.plan` has no history; cohorts use the current plan.
- The views are live, not materialized; a query reads the current accounts and
  the last 12 months of events, so a deleted account disappears from the plan
  join and retention history.
- `analytics_campaign_members` reflects the Campaign status at query time; a
  Campaign that was active during the week but was deleted or canceled later
  is missing. Chat messages deleted before the query are excluded by design.
- No new Prometheus series, event or backfill is introduced; a question that
  cannot be answered with the listed source remains pending.
