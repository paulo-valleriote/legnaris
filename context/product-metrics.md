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
  or account joins are specified here and answered by the LGN-460 internal
  aggregate endpoint, which reads MongoDB with the application user. Grafana
  never reads a raw collection.
- **No new metric just to fill a panel.** If a question has no existing series,
  it is marked pending and stays out of the 457 dashboard. LGN-459 already
  supplies `generation.*` and `quota.exhausted`; adding a second counter would
  duplicate the event and create two definitions.
- **No individual row.** Every panel is an aggregate. A grouped cell with fewer
  than 5 accounts is shown empty, never as a number, and no panel groups by user,
  e-mail, username, IP, Sheet name or any `data` field not named here.
- **UTC and fixed windows.** Days and cohorts are UTC, windows are 7 and 28
  days, and aggregation is daily; a dashboard and a notebook cannot disagree
  because one used local midnight.
- **Current plan is a known approximation.** `users.plan` has no history, so
  historical cohorts use the account's plan at query time. The 460 contract
  documents that caveat; a future plan-history table would remove it.

## Flows

`product-overview` (457) reads Prometheus through the `prometheus` datasource
uid and answers the global questions:

| Panel | Question | Query source |
| --- | --- | --- |
| 24h activation | share of accounts whose first Sheet arrived within 24 h of creation | `legnaris_funnel_first_sheet_within_24h_ratio` and the numerator/denominator gauges |
| Generations per day versus cap | how much of the global daily generation cap is used | `legnaris_generation_cap_used`, `legnaris_generation_cap_limit` |
| Generation failure mix (LLM attempts) | success, provider error and invalid-output attempts | `legnaris_gen_ai_client_operation_duration_seconds_count{result}`, `legnaris_gen_ai_invalid_output_total` |
| Generation refusals (429) | requests refused before a generation job, an upper bound for quota plus rate limit | `legnaris_http_requests_total{method="POST",path="/generations",status="429"}` |

The questions below that are not in 457 are served by the LGN-460 internal
endpoint (`/internal/analytics/<question>`, see
[analytics](analytics.md)); the endpoint reads `users`, `sheets`,
`analytics_events`, `campaigns` and `campaign_chat_messages` with the
application MongoDB user. No Grafana datasource or Mongo role is added.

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
- **Suppression**: grouped cells with fewer than 5 accounts return no value
  (empty), never the number: plan, template, error code, cohort, quota day and
  campaign/chat week. An activation plan or template cell is also omitted when
  its activated count is below 5. Activation day rows are omitted when the day
  has fewer than 5 accounts or fewer than 5 activations. A retention cohort is
  omitted only when it has fewer than 5 accounts, so its D1/D7/D28 rates can
  show small returnee counts; a campaign/chat rate is shown only when both
  weekly sides are visible. Totals for Q1-Q4 and Q6 and the generation daily
  succeeded/failed/rate stay visible. The consumer is the operator-only
  internal Grafana and the account base is small, so masking a total would hide
  the product signal; the cost is that a suppressed grouped cell can be
  inferred by subtracting the visible groups from the total.
- **Retention**: raw `analytics_events` expire 12 months after `occurred_at`;
  no panel may require older data. `users`, `sheets`, `campaigns` and
  `campaign_chat_messages` are read in place and are not copied by this ADR.

### Q1 — Activation within 24 h, by plan

- **Question**: of the accounts created on a UTC day, how many created their
  first Sheet within 24 hours, split by current plan?
- **Formula**: numerator = accounts with `min(sheets.created_at)` in
  `[users.created_at, users.created_at + 24h]`; denominator = accounts with
  `users.created_at` in the day; rate = numerator / denominator.
- **Window**: daily cohort, 24-hour conversion window.
- **Source**: MongoDB `users` and `sheets` (460). The 457 panel reads the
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
- **Window/source**: Q1's window; MongoDB `users` and `sheets` (460).
- **Exclusions**: Q1's exclusions apply; a first Sheet from another template is
  not in the numerator for T, while the denominator remains all accounts
  created that day.
- **Panel**: 460 `Activation 24h by template` (rate by `template_id`).
- **Status**: specified for 460; no 457 panel because the event stream does not
  carry account creation.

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
- **Source**: `analytics_events`, joined to `users.plan` (460).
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
- **Source**: `analytics_events` (460). The 457 `Generation failure mix`
  panel is an LLM-attempt proxy: `client_operation_duration_seconds_count` by
  `result` plus `invalid_output_total`; it is not the terminal generation
  outcome and is labelled as a proxy in the panel.
- **Exclusions**: retries do not emit `generation.failed`; only the settled
  failure with `error_code` counts. Provider error messages and output are never
  in the event.
- **Panel**: 457 `Generation failure mix (LLM attempts)`; 460 `Generation
  success and failure types`.

### Q4 — Quota exhausted by plan and day

- **Question**: per UTC day, how many accounts hit the per-user daily
  generation quota, split by current plan?
- **Formula**: numerator = distinct `actor_id` with `type = quota.exhausted` and
  `data.quota_kind = generation_daily` that day; denominator = distinct
  `actor_id` with at least one `generation.*` event in the same 7-day window;
  rate = numerator / denominator. The global cap and the per-kind Sheet limit
  are not this question and have no `quota.exhausted` event.
- **Window**: daily numerator; 7- and 28-day rolling denominator.
- **Source**: `analytics_events` joined to `users.plan` (460).
- **Exclusions**: the global cap (`GENERATION_CAP_REACHED`), the per-kind Sheet
  limit (`SHEET_LIMIT_REACHED`) and HTTP 429 rate-limit refusals are not
  `quota.exhausted`; anonymized rows (null `actor_id`) are excluded.
- **Panel**: 460 `Quota exhausted by plan/day`.
- **Status**: exact quota is pending until 460. The 457
  `Generation refusals (429)` panel is an upper bound: HTTP 429 also includes
  the generation rate limiter, so it is not the quota count.

### Q5 — Retention D1/D7/D28 by weekly cohort

- **Question**: of the accounts whose first analytics action was in cohort week
  W, how many returned on day 1, day 7 and day 28?
- **Formula**: cohort = accounts with `min(occurred_at)` in W; retained Dn =
  accounts in the cohort with at least one `analytics_events` row on the UTC day
  exactly n days after the day of that member's first action; rate = retained Dn
  / cohort size.
- **Window**: weekly cohort by the Monday of the first action; D1, D7 and D28
  exact days after each member's first-action day; a cohort appears only after
  its last member's D28 day has closed (`cohort start + 35 days`).
- **Source**: `analytics_events` (460). "Action" is any event with an
  `actor_id`; there is no separate session event.
- **Exclusions**: anonymized rows (null `actor_id`) are excluded from both
  sides; a cohort with fewer than 5 accounts is suppressed.
- **Panel**: 460 `Retention D1/D7/D28 by cohort`.

### Q6 — Campaign and chat usage, weekly

- **Question**: per UTC week, how many accounts are in an active Campaign, and
  how many of those wrote at least one chat message?
- **Formula**: campaign users = distinct `campaigns.members.user_id` where
  `status = active` during the week; chat users = distinct
  `campaign_chat_messages.author_id` where `deleted = false` and `created_at`
  in the week; share = chat users / campaign users.
- **Window**: weekly, 7-day buckets; 28-day view uses four buckets.
- **Source**: MongoDB `campaigns` and `campaign_chat_messages` (460).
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

## Tools & dependencies

Prometheus scrapes the app (`legnaris-app`), the worker (`legnaris-worker`) and
the relay; Grafana provisions the `prometheus` datasource, the
`legnaris-analytics` Infinity datasource and every dashboard in
`deploy/grafana/dashboards/`. The questions above are exposed by
`backend/internal/analytics/aggregates` on the analytics process listener;
Grafana reads Prometheus and that endpoint through Infinity, and no raw
collection. `product-questions` covers Q1, Q1b, Q2, Q3, Q4 and Q6;
`product-retention` covers Q5. The Infinity plugin is installed from the
catalog at `4.1.8` and sends `X-Analytics-Token` from
`ANALYTICS_AGGREGATES_TOKEN`. The ADR itself is a Markdown context file checked
by `backend/internal/contextdocs`.

## Known limits

- Activation by template and Q1 plan split are specified for 460; 457 only has
  the global funnel gauge.
- The 457 failure panel is an LLM-attempt proxy, not terminal generation
  outcomes; Q3's exact formula waits for 460.
- The 457 refusal panel is an upper bound (quota plus rate limit); the exact
  quota count waits for 460.
- `users.plan` has no history; cohorts use the current plan.
- Campaign/chat and retention are answered by the 460 aggregate endpoint and
  are not in the 457 dashboard.
- No new Prometheus series, event or backfill is introduced; a question that
  cannot be answered with the listed source remains pending.
