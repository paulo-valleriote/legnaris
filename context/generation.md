# Generation

## Purpose

Generation turns a short free-text concept into a draft of values for a Template using an external LLM. The player reviews and edits the draft; a Sheet exists only after an accept with a name. The area also owns consent, quotas, the global daily job cap and the kill switch. When the kind is an NPC or an enemy, the concept screen asks for the party level (1–20, default 1) and the threat (Civilian, Standard, Strong or Legendary, Standard by default) and sends them as `partyLevel` and `threat`. The server sets the challenge rating in this order: an explicit CR, then a strong or legendary word in the concept, then a Civilian, Strong or Legendary choice, then a weak word, then Standard; a weak word gives the weak rating for the party level and never overrides a Civilian, Strong or Legendary choice, Civilian always makes a weak creature (CR 1/4) whatever the level, and Legendary is the Strong rating plus two, capped at 17. The screen remembers the last chosen party level in the browser, one value shared by NPC and enemy, and falls back to 1 when the stored value is missing, out of range or unreadable; the threat always opens on Standard. A character generation carries neither field. Under the concept field each kind offers three or four fixed suggestions (a `Try:` row of pills, one suggestion per label and full text, none for an unknown kind); a click fills an empty or whitespace-only field, or one still holding a suggestion's text, and otherwise asks inline before replacing what the player typed. The counter shows `N/1000` with the text "N of 1000 characters" for assistive tech and is not a live region; the too-short reason appears only as Generate's disabled reason.

## Why

- **An asynchronous draft over a synchronous request:** reasoning takes 10–40 s, too long to hold a mobile request through proxies; the cost is a job state machine, a lease reaper, a republish sweep and a polling client.
- **A draft over creating the Sheet immediately:** discarding or regenerating must not spend a Sheet slot or leave an unwanted Sheet; the cost is an accept step and an idempotent repeat accept.
- **RabbitMQ over polling Mongo for work:** the broker is already deployed, confirms publishes and routes by kind; the cost is a second job mechanism, a dead-letter queue and a sweeper for lost publishes.
- **OpenRouter over calling DeepSeek directly:** one OpenAI-compatible adapter, provider fallbacks and per-request routing without several integrations; the cost is an extra processor in the data path and a disclosure that names it.
- **The paid, pinned model over a `:free` variant:** free endpoints may log or train on prompts; the cost is a higher price, and boot refuses a `:free` model.
- **Default routing over a strict zero-retention filter:** the concept is free text the player chooses to send, not sensitive personal data; the cost is that each provider's retention and training terms apply and the request may be processed outside Brazil, including China. Consent discloses this, and a gateway, model or routing change is a consent change.
- **A strict JSON Schema plus Go validation over trusting the prompt:** prompt injection cannot change the answer's shape, only its content; the cost is retries and an occasional terminal `invalid_output`.
- **Versioned explicit consent over burying it in the terms:** a transfer abroad needs a specific basis and separate revocation; the cost is one modal before the first generation and again when a bump changes what generation sends (version 5 does not).
- **Excluding the player name over asking the model for it:** the model cannot know it, so it never enters the prompt or schema; the field stays editable and seeds empty, and the Sheet name is suggested only from the character name.
- **Keeping concept and output out of logs over rich debugging:** both may hold the player's text; the cost is logs limited to identifiers, counters, timing and classified errors.
- **One open job plus a global daily cap over per-user limits alone:** both bound provider spend and keep the UI unambiguous; the cost is that a second request conflicts and a shared cap can refuse everyone for a day.
- **Paid-only generation over a Free allowance:** every call costs money; the cost is that a Free account sees an upgrade modal instead of a draft.

## Flows

```mermaid
sequenceDiagram
    participant W as Web
    participant A as API
    participant M as MongoDB
    participant Q as RabbitMQ
    participant K as Worker
    participant L as OpenRouter
    W->>A: GET /me/plan
    A-->>W: consent required?, paid quota, active generation
    opt consent missing or outdated
        W->>A: PUT /me/llm-consent {version}
        A->>M: set llm_consent_at, llm_consent_version
    end
    W->>A: POST /generations {template_id, kind, concept, partyLevel?}
    A->>A: kill switch, shape, template/kind, consent, Sheet room, one job
    A->>M: transaction: reserve daily cap, reserve quota, insert queued job
    A->>Q: publish generation.<kind>.requested (confirm)
    A-->>W: 202 {id}
    Q->>K: deliver job
    K->>M: claim queued -> running (derived lease)
    K->>L: system prompt, concept, strict JSON Schema
    L-->>K: JSON values, usage, finish reason
    K->>K: validate, expand exclusive groups, seed and recalculate
    alt valid
        K->>M: running -> succeeded with values
    else invalid after 2 retries or provider failure
        K->>M: transaction: running -> failed, refund quota
    end
    loop every 5 s, up to 120 s
        W->>A: GET /generations/{id}
        A->>M: find owned job
        A-->>W: status, kind, template_id, values/error_code, suggested_name
    end
    W->>W: edit locally; preview recalculates through the Template
    W->>A: POST /generations/{id}/accept {sheet_name, values}
    A->>M: transaction: reserve Sheet slot, create Sheet, mark accepted
    A-->>W: 201 {sheet_id} (200 with the same id on repeat)
```

`DELETE /me/llm-consent` clears both consent fields, refunds every queued or running reservation and deletes all generation documents for the user in one transaction, which also removes the [level-up jobs](generation/api.md). A worker whose document disappeared acks and writes nothing. The worker also reads consent before every provider call (first call, transport retry, repair and tool round) and fails closed with `provider_failed`, refunding when the document is still there.

```mermaid
stateDiagram-v2
    [*] --> queued
    queued --> running: claim, derived lease
    queued --> failed: publish gave up (publish_failed)
    running --> succeeded: valid output stored
    running --> failed: provider, template or output failure
    running --> failed: lease expired (lease_expired)
    succeeded --> accepted: accept creates the Sheet
    succeeded --> discarded: DELETE hides the draft
    failed --> [*]
    accepted --> [*]
```

## Contracts

The contracts live in one file per subject. Read the one that covers the change, and update it there.

| File | Covers |
| --- | --- |
| [api](generation/api.md) | Endpoints, Template lifecycle, statuses and errors, analytics events, persisted shapes, quotas, consent, configuration |
| [prompt](generation/prompt.md) | Prompt layers, build schema, catalog choices |
| [validation](generation/validation.md) | Legal build schema, output schema and parsing, validation and repair, Template metadata |
| [rules](generation/rules.md) | Challenge rating, initiative, armor and stat block normalization |
| [provider](generation/provider.md) | Tool loop and character tools, delivered-sheet checkers, call budget and recovery, provider metrics, circuit breaker, prompt measurement, shared eval loop, concept gear, card fixes |
| [evals](generation/evals.md) | Prompt and repetition evals, C7 harness comparison, judge calibration |

## Code map

See [code-map](generation/code-map.md).

## Tools & dependencies

- **OpenRouter** chat completions with strict `json_schema` response format; every request carries `provider.require_parameters` and `allow_fallbacks`, with no retention or provider filter. A plain `http.Client` applies `LLM_TIMEOUT`. The eval bridge and production both send temperature 1.0 from `generation.Temperature`.
- **Ollama** (development only, `make dev-ai`): the `openrouter` adapter pointed at `http://localhost:11434/v1`, whose chat endpoint honours the same strict `json_schema` and `reasoning.effort: none` and ignores the `provider` block. `LLM_TIMEOUT` is 9 m there, so three attempts stay below RabbitMQ's 30 m consumer acknowledgement limit. It reports no cost, so `legnaris_gen_ai_cost_unknown_total` grows. `geneval` accepts the missing cost only for this model (`legnaris-local` on a loopback `LLM_BASE_URL`) and aborts on it for any other.
- **promptfoo** 0.126.0 via `npx`, only in the manual/monthly eval workflow and the local wrapper.
- **DeepSeek V4.1 Flash** (`deepseek/deepseek-v4.1-flash-1017`), the pinned paid model.
- **RabbitMQ** topic exchange `generation`, key `generation.<kind>.requested`, quorum queue `generation.requests`, dead-letter queue `generation.dead`, publisher confirms and unroutable detection.
- **MongoDB** transactions for cap, quota and insert and for terminal failure plus refund; sparse unique and TTL indexes.
- **Prometheus/Grafana** for `legnaris_generation_cap_used`, `..._cap_limit` and `..._cap_used_ratio`, feeding the 80% alert, and for the `legnaris_gen_ai_*` latency, token, cost, invalid-output, schema-retry and breaker series on the `llm-generation` dashboard.
- **Web**: React Query for plan invalidation, the shared API client and the Field/Dialog/Notice primitives; consent copy is a bundled JSON import.

## Known limits

- There is no moderation call and no output filter beyond the fifth-edition denylist check, which
  is a literal whole-word match and not a classifier; the published-works rule is enforced by the
  prompt and that check only.
- Prompt-injection defense is the schema plus validation, not content filtering; the model can still produce inaccurate or unwanted text.
- There is no streaming and no cancel endpoint; regenerate is a new paid job.
- Only one generation may be open per user, so a second request conflicts even when the first is nearly done.
- No Campaign data reaches the prompt, because it may hold other users' data that the consent does not cover.
- Generation is paid-only; a Free account sees an upgrade modal and every request is refused with `PLAN_UPGRADE_REQUIRED`.
- The cap and quota are shared across kinds; there is no per-kind budget, and the cap is not refunded for failed jobs.
- Provider availability and routing are outside Legnaris' control; there is no zero-retention guarantee, and an outage or refusal ends the job with a refund.
- Generation documents disappear only when Mongo's TTL monitor runs, so 24 h is a floor rather than an exact deadline; deletion and revocation remove them explicitly.
- If the publish fails, recovery depends on the relay sweeper (queued jobs older than 10 s, up to 5 attempts), not on the API response.
- Cap gauges refresh only when a reservation is attempted, so they can be stale after UTC midnight until the first generation of the day.
