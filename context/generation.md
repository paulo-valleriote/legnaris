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
- **Versioned explicit consent over burying it in the terms:** a transfer abroad needs a specific basis and separate revocation; the cost is one modal before the first generation and again after a version bump.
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

`DELETE /me/llm-consent` clears both consent fields, refunds every queued or running reservation and deletes all generation documents for the user in one transaction. A worker whose document disappeared acks and writes nothing.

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

- **Upgrade dialog lists No ads.** The Free upgrade dialog (`upgrade_dialog.tsx`) lists "No ads" next to the paid limits; generation screens never show ads. It takes an optional focus: the default leads with AI generation, and the `sheets` mode leads with the sheet limit (title, body and the sheets block highlighted) when another surface, such as the import's `409 SHEET_LIMIT_REACHED`, needs the same plan box without the AI framing.

### Endpoints

| Endpoint | Success | Contract |
| --- | --- | --- |
| `POST /generations` | `202 {id}` | Body `{template_id, kind, concept}`; `kind` is `character`, `npc` or `enemy` and `concept` is 10–1000 runes after sanitizing. Gates: kill switch, shape, Template state (a Draft only in development, a Retired Template never), Template accepts the kind, paid Plan, consent, read-only Sheet limit, no open job, then one transaction for cap, quota and the `queued` insert. The publish follows the commit; a failed publish still answers 202. A Free account is refused with 403 `PLAN_UPGRADE_REQUIRED` before any reservation. |
| `GET /generations/{id}` | `200` | `{id, status, kind, template_id, concept, party_level?, threat?, values?, error_code?, sheet_id?, suggested_name, created_at, finished_at?}`. `concept` is the owner's stored concept. `party_level` and `threat` appear only when stored (NPC and enemy). `values` appears on `succeeded`/`accepted`, `error_code` on `failed`, `sheet_id` only on `accepted`, and `suggested_name` is always present, `null` when absent. `finished_at` is set when the job reaches `succeeded` or `failed` and is omitted for older documents. A missing, foreign or discarded id is 404. |
| `DELETE /generations/{id}` | `204` | The owner discards a `succeeded` draft. Soft discard in one atomic update: `discarded_at` is set and `values` and `concept` are removed; the row stays until the 24 h TTL. It stays the user's newest document, so an older draft never becomes pending again. A missing, foreign or discarded id is 404; `queued`, `running`, `failed` and `accepted` are 409 `CONFLICT` and nothing changes. Invalid id is `INVALID_REQUEST` 400. No quota or daily cap is refunded. Shares the accept route's auth, active gate and per-user rate limit. |
| `POST /generations/{id}/accept` | `201 {sheet_id}`, `200` on repeat | Body `{sheet_name, values}`. `sheet_name` is required and stored trimmed; an empty or whitespace-only name is 422 `SHEET_NAME_INVALID`. When the Template has a `NameLeaf`, a non-empty `values.identity.name` becomes the Sheet name and `sheet_name` is only the fallback; an absent name seeds `identity.name` from `sheet_name`, and a name above the leaf's `max_length` is 422 `SHEET_NAME_TOO_LONG`. Values go through the normal DAG path used by a Sheet create; derived (non-editable) leaves sent back from the preview are dropped and recalculated, while unknown keys are still refused, then the slot is reserved and the Sheet created in one transaction. A job that is not `succeeded` is 409. |
| `PUT`/`DELETE /me/llm-consent` | `204` | `PUT {version}` records consent idempotently; a missing or empty version is 400 `INVALID_REQUEST`, another version is 400 `VALIDATION` and a Free Plan is 403 `PLAN_UPGRADE_REQUIRED`. `DELETE` clears consent, refunds open reservations and deletes the user's generation documents. |
| `GET /me/plan` | `200` | Adds `llm_consent_required`, `llm_consent_at`, `llm_consent_version`, `active_generation_id` and `pending_generation_id` beside the paid daily counter. A Free account returns only `plan: "free"`: no counter and no `llm_consent_required`. `active_generation_id` lets the screen resume polling and covers only `queued` and `running` jobs, because the store releases `active_user_id` when a job succeeds. `pending_generation_id` is the id of the user's newest generation that is not `failed`, when it is `succeeded`, not discarded and not past `expires_at`, and is `null` otherwise, so a finished draft the user left can be found again. Only that newest non-failed document counts: a failed attempt is skipped, so a draft survives a later failed Regenerate; queued, running, accepted or discarded newer jobs still mean `null`, and accepting or starting a newer job never brings an older draft back. Paid accounts only, like the consent fields. |

Create and accept share 5 requests/min per user (`GENERATION_CREATE_RATE_LIMIT_*`); reads allow 30/min (`GENERATION_READ_RATE_LIMIT_*`); refusals are 429 `RATE_LIMITED` with `Retry-After`.

### Template lifecycle

The 5E Character and 5E Stat Block are Active Templates, so a generation against them is gated
only by the provider and the kill switch. A Draft Template can start a generation only when
`APP_ENV`, trimmed and case-insensitive, is `development`; an empty or any other value is 400
`INVALID_REQUEST` before consent, plan, Sheet room, the daily cap and the quota, so a refused
request reserves nothing. A Retired Template, including `fantasy_v1`, is 400 too, before any
reservation, with its own message saying it is retired and cannot start new generations. Accepting
a succeeded job runs the same Sheet-create gate: a Draft job is accepted only in development,
while a job whose Template was retired after it succeeded still accepts, so the player can turn
that draft into a Sheet. The state is not exposed to the client; see [sheets](sheets/templates.md).

### Statuses and errors

Statuses are `queued`, `running`, `succeeded`, `failed` and `accepted`. Failure codes stored on the document are `publish_failed`, `provider_unavailable`, `provider_failed`, `invalid_output`, `template_unavailable` and `lease_expired`.

API errors: `INVALID_REQUEST` and `INVALID_JSON` 400; a malformed template slug is `INVALID_REQUEST` 400 before any reservation; `UNAUTHORIZED` 401; `LLM_CONSENT_REQUIRED` 403; `PLAN_UPGRADE_REQUIRED` 403 for a Free account requesting a generation or accepting consent; `NOT_FOUND` 404, including a well-formed but unknown template slug (`template not found`); `SHEET_LIMIT_REACHED` 409 with `{kind, limit}`; `SHEET_NAME_INVALID` 422 for a blank accept name; `GENERATION_IN_PROGRESS` 409; `CONFLICT` 409 for an accept that is not ready; `QUOTA_EXCEEDED` 429 and `GENERATION_CAP_REACHED` 503 with `Retry-After` until the next UTC midnight; `PROVIDER_UNAVAILABLE` 503 for the kill switch or no eligible provider; `VALIDATION` 400 for a consent version mismatch.

### Analytics events

Create, accept, the worker and the two sweeper terminal paths publish
`generation.accepted`, `generation.succeeded`, `generation.failed` and
`quota.exhausted` through the shared domain-event publisher. The payloads are
identifiers and counters only; see [analytics](analytics.md) for the catalog,
the exact timings and the missing `latency_ms` on sweeper failures.

### Persisted shapes and indexes

- `generations` — UUID v7 id, `user_id`, `template_id`, `kind`, sanitized `concept`, `status`, `active_user_id`, `attempts`, `lease_until`, `publish_lease_until`, `publish_attempts`, `reap_attempts`, `values`, `error_code`, `sheet_id`, `prompt_version`, `catalog_version`, `model`, `quota {kind, day_utc}`, `created_at`, `expires_at`. `prompt_version` is `vN+<12 hex of sha256(system prompt)>`; `catalog_version` is the Content catalog version (`srd-5.2.1+N`); `model` is the model reported by the provider for the settling attempt. All are internal and never appear in the user view; `concept` and `finished_at` are the only job metadata the owner's view adds, and the prompt, model, seed and quota fields stay out of it. A sparse unique index on `active_user_id` enforces one open job per user; a TTL index on `expires_at` removes the document 24 h after creation; the sparse compound `{sheet_id, created_at}` index supports `MongoStore.ListBySheet(sheetID, from, to)`, the internal per-sheet/per-period query. A compound `{user_id, created_at, _id}` index (descending on the last two) serves `MongoStore.NewestNotFailed(userID)` (the newest document whose `status` is not `failed`), which the plan's `pending_generation_id` reads. `finished_at` and `discarded_at` are set on terminal and discard transitions. Documents written before these fields read with empty strings or without the timestamp.
- `generation_cap` — one row per UTC day with `count`, expiring after 48 h; the cap is reserved atomically before the insert and is never refunded.
- `generation_usage` — `{user_id, day_utc, count}` for the paid daily quota, unique per user and day, expiring after 48 h. `users` carries `llm_consent_at` and `llm_consent_version`. The admin `quota/reset` deletes today's row through `DeleteDaily` inside the same transaction as its `admin_audit` row; that is the only manual reset, and a Free account still reports zero remaining.

### Quotas

Paid accounts spend 30 per UTC day. Only a paid Plan may generate: a Free request is refused before any reservation with 403 `PLAN_UPGRADE_REQUIRED`. The quota is reserved in the job's insert transaction and refunded when a job ends `failed` (provider, invalid output, expired lease or exhausted publish). Schema and transport retries are free, republishing is free, and regenerating is a new job that spends one. The global cap defaults to 200 jobs per UTC day (`GENERATION_DAILY_CAP`) and is shared by every kind and Plan. Cap, quota reservation and the `quota.exhausted` event derive the UTC day from the instant captured at the start of `Create` (the same instant stored in `created_at`): the quota reservation receives that instant instead of reading its own clock, so a request that crosses midnight cannot be counted by the cap on one day and charged by the quota on another. The reservation returns the UTC day it checked even when the quota is exhausted; the event publishes that day (from `quota.day_utc`).

### Consent and legal copies

The consent version is the constant `4`. `docs/legal/llm-consent.json` is the source of truth for the version and wording (English and pt-BR). The dialog shows a four-line `summary` (what is sent, who receives it, where, how long) and a ghost `Show all details` toggle that expands the six `points` blocks, collapsed again each time it opens; the revoke point names the Account screen only. Version 4 added the summary (LGN-677), so every user who consented to version 3 must consent again: OpenRouter as gateway, DeepSeek V4.1 Flash as model, transfer outside Brazil including China, 24 h retention in Legnaris, each provider's own retention and training terms, and how to revoke. Consent is offered and accepted only on a paid Plan: a Free account cannot record it and is never asked, because `llm_consent_required` is set only when the Plan can generate. A copy lives in `backend/internal/llmconsent/llm-consent.json` beside the version constant, and the web imports `web/src/generate/llm_consent.json`. Both copies must match the source: `TestVersionMatchesDisclosure` compares the backend copy byte-for-byte and the constant's version, while `llm_consent_sync.test.ts` compares the web copy's parsed JSON. Bump the version and all three copies whenever provider, model, region, retention, revocation or the summary changes. `docs/legal/privacy-policy.en.md` and `privacy-policy.pt-BR.md` are equally authoritative, with web copies pinned by `privacy_policy_sync.test.ts`.

### Prompt, schema and validation

The system prompt is assembled from three layers. The first is a Template-agnostic preamble: it
names what the kind represents, forbids published works and says the concept is a description,
not instructions, and it explains the keep-default hint. The second is the Game system brief,
read from `GameSystems.Brief` through the Template's `GameSystemID`; the fifth edition brief is
"The game system is fifth edition, as written in SRD 5.2.1." The third is per-Template guidance:
`Template.GuidanceFor(kind)` picks the kind-specific text from `PromptGuidanceByKind` and falls
back to the shared `PromptGuidance`. The 5E Character guidance is keyed to the character kind and
names its subject; it sends an out-of-SRD concept to the closest SRD option, turns a multiclass
concept into its dominant class, names the character with an original name, starts a character
with no stated numeric level at level 1 with 0 experience points and asks for feature text as a short
paraphrase of at most about 300 runes. It also says that experience, mastery, a title or flavor
never raises the level, that the subclass stays empty below level 3, that exactly two save
proficiencies are set to 1 from the class's two saving throws (listed per class), that the
proficiency bonus follows the level, and that the sheet stays compact. The 5E Character text is
generated by `Template.CharacterGuidance` from the declared `ClassSubclass.SubclassLevel`, the
`SaveProficiencies.Required` count, the `ProficiencyBonus` rule and the Game system's class saving
throws, so a rule change changes the guidance; a test pins the generated prompt version. The 5E
Stat Block guidance is keyed to NPC and enemy; it
sends an out-of-SRD concept to the closest SRD option, turns a monster outside the SRD into an
original creature, names a creature with an SRD or an original name, leans NPCs on SRD non-player
character stat blocks and enemies on SRD monsters, leaves the challenge rating to the code (LGN-640 part 2) and
asks for trait and action text as a short paraphrase of at most about 300 runes. `fantasy_v1`
keeps its guidance in the shared layer, with the level and experience rules, so its assembled
prompt stays byte-identical, pinned by snapshot tests for each kind. The
generatable fields follow the guidance and list every leaf with label, type and bounds (with
`prefer_default` rendered as "keep <default> unless the concept states otherwise") and turn each
exclusive group into a single-choice list. It never asks for `identity.playerName`. The
fifth-edition Game system carries the SRD 5.2.1 allowed names
(12 classes, 12 subclasses, 9 species, 4 backgrounds, 15 conditions) and the denylist as data,
exposed through `GameSystems.AllowedNames` and `GameSystems.Denylist` and cloned on read. The
fifth-edition Character identity uses those names as generation-only enums: 12 classes,
12 subclasses, 9 species and 4 backgrounds. The enums constrain the generated JSON Schema and Go
validation only; the Fields stay editable free text for the player. The subclass enum also accepts
an empty value, and the class/subclass pair is checked in Go: one class, the class's SRD subclass
from level 3 and an empty subclass below it. A class accepted by the enum but absent from the
game system is an output problem, so a mismatch is retried instead of skipping the pairing check.
The Character also generates its hit point inputs: the base and the per-level value are
generatable, with the guidance asking for the Hit Die size as the base and half the die size plus
one as the per-level value; the maximum is derived as `max(1, base + CON mod * level + perLevel *
(level - 1) + misc)`, so a level-1 character with CON 14 and a d10 Hit Die has 12 hit points and
poor inputs still leave at least one. Every generated text value is checked against the
fifth-edition denylist as a case-insensitive, whole-word match, so a term like "beholder" or
"official" is an output problem unless it is part of a longer word; substrings ("beholders",
"unofficial") pass. The same check covers Record text. The user message wraps the sanitized
concept in `<concept>` tags (angle brackets replaced) and labels
it with the kind; before the call, `ReadSelection` resolves the concept in pt-BR or English:
class, species, background and level, ignoring negated mentions, using indirect hints only when
there is no explicit class, defaulting the level to 1 and clamping it to 1-20, and deriving the
class's subclass from level 3. An explicit class locks the branch. Two or more class mentions, or
one class mention with a transition phrase, leave `Selection.Class` empty and put the legal
suggestions in `Selection.Classes`; a vague concept lists every class. A transition is a current
marker (`now`, `hoje`, `agora`, `became`, `se tornou`, `virou`, `depois`, `tornou`, ...) in the
concept. A class locks when it comes right after a current marker, with only an article between
them (`virou um`, `became a`, `is now a`, `hoje e uma`; `e` only after `hoje` or `agora`), or when
it is joined to the current class by `or`, `ou`, `and`, `e` or a comma with articles only. When
exactly one class is current and the mention is not negated, that class locks (`ClassSource`
`transition`, a `class transition: current` doubt). Two current classes (`became a wizard or a
rogue`), or a verb between the marker and the class (`now teaches wizards`, `depois lutou contra um
mago`, `agora caca com um patrulheiro`), keep the class open as before. Negated mentions are
ignored, so `never became a wizard` does not lock Wizard. geneval trace records
`class` and `class_source` for character drafts. The model picks one class
from that list, and the sheet still has one class at a time (multiclass is out of scope). Species
and background stay as before; a missing background is drawn from the catalog with a seeded RNG.
The `conceptNotes` free text preserves the concept's role, history and items that do not fit the
fixed equipment package; it complements class, subclass, species and background and never changes
the package. The same lexicon
reads specific theme tags for C6; `common` is never a concept theme. Accent-sensitive aliases match
only the accented form (for example "sábia" but not the verb "sabia", and "anã" but not the name
"Ana"); common words and one-word subclass names are deliberately left out or require their full
phrase. The resolved values are added to
the user message as values to use exactly and override the parsed identity before `Expand`; the
selection is per concept, so it is not part of the system-prompt version. The review sample is
`review/lexicon.txt`. The dedicated build schema for an open class has one `anyOf` branch per
suggested class, and every branch accepts `build.conceptNotes` (600 runes); the builder writes it
to `identity.conceptNotes`, which is stored and round-trips through export/import. The build
prompt revision 4 asks the model to use that field for the role, history and cited items outside
the package. For the fifth-edition Character, the worker uses a dedicated small schema:
name, class/species (only when the concept leaves them open) and the six-ability order. The code
applies the standard array, the background increase and the Ability Score Improvements, then fills
saves, proficiency bonus, HP/Hit Die, spellcasting ability, slots/pact, prepared limit, features by
level with source, always-prepared spells, starting equipment, attacks and resources from the
catalog; the model does not fill those fields. The code applies the numeric species and class
effects it can derive: Dwarven Toughness (+1 HP per level), Draconic Resilience (HP and 10 + DEX +
CHA AC), Unarmored Defense (Barbarian and Monk), Fast Movement and Unarmored Movement (speed),
Martial Arts (DEX and the martial die on Monk weapons), Alert initiative proficiency (Criminal), Stonecunning, Breath Weapon, Giant Ancestry,
Adrenaline Rush, Relentless Endurance, Draconic Flight, Large Form, Divine Intervention, Arcane Recovery, Magical Cunning, Stroke of Luck and Uncanny Metabolism, plus the Monk Unarmed Strike attack; Relentless Rage (Barbarian 11) stays a feature with its rising DC, not a limited-use resource. It
creates one attack for every weapon in the starting package, with range and properties. Fighting
Style, Expertise, Weapon Mastery, Metamagic, invocations, lineage/ancestry/legacy, terrain,
prepared spells, cantrips, spellbook contents, languages, size, class skills, tool choices and the
Magic Initiate and Human Versatile Magic Initiate spells/ability are left to player choices. Each assembled sheet carries identity
details (`size`, `creatureType`, `languages`, `tools`, `training`) and a `pendingChoices` text with
the per-feature choices, so the sheet document keeps the choices and the details. The text
is user-facing: `TestCharacterGeneratedTextIsUserFacing` rejects internal markers such as C5/C6,
Pending, catalog only, not enabled and first legal. The model cannot fill these fields because the
character path uses `CharacterOrderSchema` (name, class/species and ability order only), and the
builder overwrites the identity map; `TestCharacterOrderSchemaExcludesSheetDetails` guards it. The
generation-to-accept path and old sheets without the fields are covered by `CreateWithValues` and
`PartialUpdate` tests. Every generation draws a random seed when it starts, records it as
`spell_seed` on the generation document and as `seed` in the eval trace, and uses it only for the
class spell crop; the seed is not written to the sheet and is not exported or imported. Old
documents without `spell_seed` keep the previous behavior, with no migration or backfill. The
repetition runner passes a fresh per-sample seed and writes it beside the sample, so the same seed
plus the same concept reproduces the crop. The fixed equipment package and the deterministic
features are unaffected by the seed. C5 adds the legal build schema: no top-level class, `species` at the top,
and `build` as an `anyOf` branch for the resolved class. Each branch uses exact arrays and enums
from the catalog for skills, cantrips, prepared spells, Weapon Mastery, Expertise, Metamagic,
Eldritch Invocations, ASI/feat, class and background equipment, species choices, Divine Order,
Primal Order, Circle terrain, languages, tools and Magic Initiate. Invocation prerequisites are
validated against the selected build, including spell attack-roll and range metadata; repeatable
invocations are out of scope. Scholar and Deft Explorer use the class/background
proficient skill pool. Skilled is out of scope. Human Versatile Magic Initiate has its own list,
cantrip, spell and ability fields, required once that feat is chosen. Prepared and cantrip enums
exclude spells already granted as always prepared by the species, subclass or background feat;
the builder also rejects and replenishes duplicates across class, Magic Initiate, lineage, terrain
and invocations, and counts duplicate skills, languages, tools and feats; a Druid also gets
Druidic in the identity languages. An invariant test walks
all classes, subclasses and representative levels to check no spell is duplicated and the spell
total matches the expected grants plus choices. A matrix test exercises every build choice field
across all classes and species at levels 1, 5 and 20 in missing, invalid, duplicate and
out-of-scope cases, through both the counting and the filling paths. The prompt lists the same options as the schema. `BuildCharacterWithChoices` applies valid choices, corrects illegal or
missing ones, clears choices that belong to another class, species or level, and returns the
violation count before/while correcting. The worker retries while
violations remain; on the last attempt it fills any missing choices and assembles the corrected
sheet with the violation count in metadata and the log, or reuses the last corrected build if the
final output is unusable. It fails only when no sheet can be assembled.
Choices that the request does not constrain (size, Skillful, Origin feat, ancestry or lineage,
Magic Initiate, Deft Explorer skill) are filled before validation from the same recorded seed used
for the spell crop, so the same seed repeats the fill and a different seed varies it; they do not
count as model error and do not trigger a retry. The retry path stays for choices that change the
meaning of the sheet (class, species, background, concept gear or role, spells and text). The
build prompt tells the model it may omit those choices, and the schema marks them optional so an
omission stays valid; `CharacterBuildPromptRevision` is 3 for this change. `character_build_test.go` covers valid, invalid and exact-count cases.
`review/character_build_coverage.txt` maps every C4
`Choices to make` entry to resolved or explicitly out of scope; `review/character_build_sheets.txt`
has five legal build samples with their choices and resulting sheet values, including the attack
bonus needed to check Archery (spellbook contents and Evocation Savant are out of scope; C5
prepares spells without the full spellbook). The eval is not run with
paid OpenRouter in this task. C6 reads the specific theme tags selected by C3 (never `common`)
and builds the class cantrip and prepared-spell crop from the class/level list, after removing
only the fixed always-prepared spells (species and subclass). Optional Magic Initiate, lineage,
terrain and Human Versatile choices do not block the class pool; duplicates are resolved after
the choices, adjusting the optional side. Every theme match is kept; the rest is filled round-robin across the
catalog function tags until `max(8, 3 x required)` or the whole list. Without a theme it uses only
the balanced draw. The crop comes from the same options for schema and prompt, and the builder
corrects choices inside that crop; the same seed gives the same crop. The seed is stored on the
generation document as `spell_seed` and shown in `review/spell_choice_samples.txt`, which also
records the crop by spell level, counts and schema/prompt bytes before and after the filter, with
theme-picked spells marked. A matrix test
checks every class and level with and without themes after always-prepared spells are removed.
Weapon Mastery notes say whether a weapon's property requires the Weapon Mastery feature, the
class's chosen weapon types, or is unavailable for the class (for example, Barbarian Weapon
Mastery requires melee weapons); the feature text gives the class/level limit. Non-casters export
`Spellcasting: none` instead of the placeholder ability modifier, attack and save DC; Kai's Magic
Initiate spellcasting ability is a choice. Features and spells respect the 50/100 capacity and
only always-prepared spells are listed. The review sample is `review/character_sheets.txt`, with
PB, Initiative, save and skill totals, size/creature type, languages, training, passive Perception
and per-sheet choices;
`review/character_coverage.txt` classifies every class feature, subclass feature, species/lineage
trait and feat, and `character_coverage_test.go` fails when one is unclassified or when a choice
has no choice text. Retries
append validation problems. The schema is nested like the Template, covers only leaves
generatable for the kind, requires every property, forbids additional properties and represents
exclusive groups as enums.

Every Record list with a `MaxRecords` cap is offered as an array of objects: `maxItems` is the cap,
each item carries only the non-derived shape Fields that the kind may generate (derived Record Fields and Fields scoped to another kind stay out), requires all
of them, forbids unknown ones and represents a Record-level exclusive group as one enum. A list
without a cap is not generated, so `fantasy_v1`, which has no capped lists and no generation
enums, keeps its object-only schema. Output is parsed as strict JSON (1 MiB bound), rejected on
unknown keys, checked for type, finiteness, range, flag 0/1, rune length, generation enums,
numeric value sets, the save-proficiency count and the denylist, expanded into 0/1 exclusive
flags, then seeded and recalculated as a preview would. Feature, trait and action Record text is
capped at 300 runes, so 301 is an output problem. The 5E Character has exactly two save
proficiencies, a Hit Die of 6, 8, 10 or 12 and non-negative spell slots (pact slots included).
State Fields (current and temporary hit points, spent spell slots, used hit dice, conditions,
death saves, resource usage) are not generatable: they stay out of the schema and prompt and seed
at their Template defaults, with no invented combat state. Generated
arrays are assigned Record ids and positions and assembled through the normal Record path, so a
draft Sheet carries them in its list maps and their derived shape Fields recalculate. An empty
array assembles as an empty list `{}`. A class/subclass or invariant mismatch is an output
problem like any other; invalid output is retried twice with the problems sent back. Transient
transport failures get one retry after 500 ms, and an open circuit breaker fails fast. A terminal
failure stores its code and refunds the quota.

The worker records a `prompt_version`, the Content `catalog_version` and the actual `model` on
every settled generation. The prompt version is `v<N>+<first 12 hex of sha256(system prompt)>`,
where `N` is `PromptVersionNumber` in `prompt.go` and the hash covers the assembled system prompt
(preamble, Game system brief, guidance
and field list), never the player's concept. A text change therefore changes the hash even when
`N` was not bumped; bump `N` deliberately when the change is semantic. The model comes from the
provider response of the settling attempt (the successful one, or the last invalid one), not from
configuration, so a gateway fallback is visible. The catalog version comes from the embedded
`srd-5.2.1+N` constant, so a catalog bump is visible without changing the prompt hash.
Queued/publish-failed and old documents may have empty values.

Every provider call records `legnaris_gen_ai_client_operation_duration_seconds`,
`legnaris_gen_ai_client_token_usage` and, on success, the provider-reported cost.
The worker labels them by the response model and prompt version, never by sheet,
user or generation, so the series stay bounded.
Tokens come from the provider's `usage.prompt_tokens` and `usage.completion_tokens`;
cost is the `usage.cost` the provider returns, and a response without it increments
`legnaris_gen_ai_cost_unknown_total` instead of adding zero. Invalid outputs and the
schema retries scheduled after them have their own counters, so their share is
readable against the successful calls. The circuit breaker opens after
`LLM_BREAKER_THRESHOLD` consecutive outages (default 5), admits one probe after
`LLM_BREAKER_PROBE_INTERVAL` (default 60 s) and closes on its success; while open,
generation fails fast with `provider_unavailable`. It exports
`legnaris_gen_ai_breaker_open` and `legnaris_gen_ai_breaker_opened_total`. The
dashboard is `deploy/grafana/dashboards/llm-generation.json`, provisioned by both the
production stack and the dev observability stack.

`MongoStore.ListBySheet(sheetID, from, to)` returns the non-user-facing documents for
a Sheet and period; the compound sparse index `{sheet_id, created_at}` backs it. `GET
/generations/{id}` and the rest of the user surface never expose either field.

### Prompt evals

`evals/generation` holds the prompt evals. Each active Template with generatable fields has at
least one suite under `evals/generation/suites/<suite>/`: `suite.json` names the template, the
sheet kind and the assertion file, and `dataset.json` holds the concepts. The 5E Character suite
keeps the synthetic dataset of 79 concepts across classes, species, backgrounds, levels,
multiclass, out-of-SRD, non-English and edge cases; the 5E Stat Block suite has its own NPC
dataset and assertion, and the 5E Enemy suite reuses the Stat Block template with kind `enemy`
and 12 concepts split evenly across SRD, out-of-SRD and original creatures, each with an expected
challenge rating or range. Every suite keeps about 25% of its concepts in pt-BR with translated
game terms; the other language cases stay in English, Spanish, French and German.
`backend/cmd/geneval` is the bridge: `--template` and `--kind` select the Template and
sheet kind, and it builds the same system prompt, output schema, validation and assembly as the
worker, sends temperature 1.0 (`generation.Temperature`) and prints the assembled sheet. It retries an invalid output twice
with the problems, like production. The runner `./evals/generation/run.sh` runs every suite, or
only the one named by `EVAL_SUITE` (or the first argument). Each suite has its own cost ledger and
summary row; the ledger records each call's `usage.cost`, and a missing cost or a total above
`EVAL_MAX_COST_USD` (US$ 1.00 by default, per suite) writes a block file and aborts that suite,
never treating unknown as zero. Every suite uses the same 90% gate over its cases: the JSON,
structural-coherence and per-case adherence assertions; the 5E Character dataset states the
expected class, species and background wherever the concept does, and always an expected level,
defaulting to 1 when the concept names none. An execution with no cases fails. A test in
`backend/cmd/geneval` fails when an active Template with generatable fields has no suite, checks
that every case declares its language and that pt-BR stays near 25% per suite, and checks the
enemy CR expectations. The runner prints a summary per suite with the suite label (template and
kind), prompt version, model, counts, pass rate and cost, a per-language table with cases, passed,
failed, errors and pass rate, and lists each failed case with its assertion reason. It also writes
one JSONL trace entry per attempt with the commit, prompt version, catalog version, model, raw
output, assembled sheet, latency, cost, finish reason, provider, prompt/completion/reasoning
tokens and, for the C7 character path, the corrected-choice count
as `mechanical_violations` plus the independent delivered-sheet violations as
`delivered_violations`; the report adds cost per sheet, latency p50/p95, repair rate, final
failure rate, structural legality (the `is-json` assertion) and delivered legality, with the
model error rate (corrected sheets and extra attempts) shown as information. A transient provider
error such as an empty completion is retried once; the failed attempt is a `retry` trace entry with
its finish reason, provider, tokens and cost, and the ledger/cap apply to both attempts. The delivered check
inspects the character against the catalog (identity, saves, skills and expertise, spells,
features, size, languages and tools) and the stat block against its derived math; any nonzero
count fails the gate. A corrected sheet that is legal passes but stays in the model error rate. C7 runs the new path with
`EVAL_CHARACTER_BUILD=1`; `run.sh` sets it by default. The
character build prompt varies by selection, so its ledger entries carry one stable suite version
(`CharacterBuildPromptVersion`, template ID plus `CharacterBuildPromptRevision`) while the trace
keeps the per-selection prompt hash; the single-version gate still applies. Bump
`CharacterBuildPromptRevision` when the build prompt or schema changes.
`evals/generation/baselines/` holds the committed synthetic baseline; other runs are uploaded as
the `generation-eval-<run_id>` CI artifact from `evals/generation/.artifacts/`. The workflow pins
`LLM_REASONING_EFFORT=none`: without it the default reasoning consumed the 8000-token completion
budget (the 2026-12-02 scheduled run 46781678968 scored 31/60 with 29 errors and cost US$
0.1045). The app's own default is also `none`, so a worker without the variable does not fall back
to the provider default. The monthly cron (`0 6 1 * *`) is kept by decision; a manual dispatch needs authorization,
and no pull request triggers it. The workflow refuses an empty `vars.LLM_EVAL_MODEL` and a missing
`OPENROUTER_API_KEY`. Each suite keeps its own US$ 1.00 cap and the job has a 60-minute timeout;
the 5E Character suite takes about 13 minutes and the stat block about 2, so both fit, and a
normal monthly run costs about US$ 0.08-0.11, well under the cap. The 90% gate is unchanged.
Locally, export `LLM_API_KEY` (or put it in `.env`) and run `./evals/generation/run.sh [suite]`;
`LLM_MODEL` overrides the model and `EVAL_MAX_COST_USD` the cap. The workflow reads the
`OPENROUTER_API_KEY` secret and fails with a clear message when it is absent.

### Repetition evals

`evals/generation/repetition/cases.json` holds the on-demand repetition dataset: 10 Character
concepts (half vague, half specific) at 10 samples each, 5 NPC concepts and 5 Enemy concepts,
each tagged with its language. `./evals/generation/repetition.sh` sets
`EVAL_CHARACTER_BUILD=1` by default, so its character block runs on the build path; the committed
baseline is legacy, so C7 compares the candidate against the legacy baseline. Set
`EVAL_CHARACTER_BUILD=0` to reproduce the legacy path, and a new two-round paid baseline is only
needed to measure round-to-round noise on the build path. It builds `geneval`, keeps one cost
ledger and the US$ 1.00 cap per block, writes every sample under
`evals/generation/.artifacts/repetition-<timestamp>/samples/`, and runs `repetition.mjs`.
`REPETITION_BLOCKS` selects `all`, `character`, `npc` or `enemy` and
`REPETITION_MAX_COST_USD` changes the cap. `REPETITION_RESUME=1` reuses non-empty sample files
and only fills the missing ones; `REPETITION_BASELINE_RESUME_DIR` points the baseline runner at
an existing two-round artifact directory for that retry. The report computes pairwise Jaccard
over the free choices per category (Character: spells, skills, features and equipment; stat
block: skills, features/traits, actions and resources). Jaccard is informative in all blocks (user decision of 11/12): the model stays free and the
optimal-choice floor is accepted, so it does not decide the C7 verdict. The report shows the values,
the `n` of each category, the matched same-day control, the noise and a line recording the decision.
A category with no free choices on either side is `info` with that reason; a category empty on only
one side, a missing control or an unmatched control is also `info` with an explicit detail. Nothing
in Jaccard is a pass or a fail. The control repetition pass runs the
branch `repetition.sh`/`repetition.mjs` and the branch `cases.json` in the `origin/main` worktree, so
the metric and the sample count are the same as the candidate. It sets `REPETITION_NO_SEED=1`
because the `origin/main` `geneval` predates the `--seed` flag; the control still generates with the
main code, only the eval script and manifest come from the branch. A control report is used only after a
successful recalculation with a matching sample count; a stale report, a missing sample or a count
mismatch makes the row `not measured` with an explicit `reference_source` instead of silently
reusing the old report. For the character it also excludes the
fixed parts derived from the catalog for that sheet's class, subclass, species, background and
level: the feature entries the builder adds, every item of both class and background equipment
package options (A and B, not only the chosen one), the tool aliases and the always-prepared
spells granted by the subclass, species or lineage; the same rule applies to the candidate, the
control and any baseline rerun. The full metric without
that catalog exclusion stays in the JSON as `full_mean_jaccard` and in a separate informative
table. Names fixed by the concept or declared in the dataset's `fixed` lists are excluded in both
views. The report also shows the repeated-name rate by suite and language. It has no quality gate:
a nonzero exit means a sample failed to generate, not that a metric crossed a threshold. The
committed baseline predates the catalog exclusion, so it stays informative and the NPC/enemy gate
requires a same-day control; the fixed-floor evidence is the A08 sample (12 of its 14 feature names and 9 of
its 12 equipment names are catalog/package entries and leave the gated metric). `./evals/generation/repetition-baseline.sh` runs the block twice (400 generations)
after `REPETITION_BASELINE_CONFIRM=1`, and writes `evals/generation/baselines/repetition/` with
the Jaccard averages and round-to-round noise by suite and language, commit, prompt versions,
model, cost and the -20% target. The committed baseline data lives under
`evals/generation/baselines/`: `standard/baseline.json` and `repetition/baseline.json` hold the
two rounds, gate results and noise, and `spend.json` records the task spend. The `Repetition evals` workflow is `workflow_dispatch` only and
is never scheduled or triggered by a pull request.

`./evals/generation/c7.sh` runs the paid C7 round: the three standard suites and the
repetition blocks on the build path for the candidate, the same suites from a fetched
`origin/main` for the same-day control (the control commit is recorded), and the v4 judge on the
candidate sheets for each suite and split, under one `C7_MAX_COST_USD` cap (US$ 0.60 by
default). `C7_CONFIRM=1` is required before spending; `c7.sh` exports
`LLM_REASONING_EFFORT=none` unless set, because the provider default reasoning consumes the
completion budget. It
stops when the summed ledgers reach the cap and writes `c7-spend.json`; `spend.mjs` totals the
ledgers without treating an unknown cost as zero. `C7_CONTROL_ROOT` points at an existing main
worktree, and `C7_SUITES`, `C7_BLOCKS`, `C7_CONTROL`, `C7_SKIP_JUDGE`, `C7_SKIP_REPETITION` and
`C7_COST_SCOPE` narrow a no-cost smoke run. `C7_COST_SCOPE=standard` measures cost and the verdict
over the standard candidate and control runs only; it is the supported way to skip repetition
without leaving cost `not measured`. The default `total` still sums standard plus repetition. `judge/candidate-cases.mjs` replaces the committed judge sheets with
the candidate's assembled sheets for the same concepts. `c7-report.mjs` writes
`c7-report.md` and `c7-summary.json` with delivered legality across the character, stat block
and enemy suites, Jaccard information for every block (not a gate), the F/C/L paired judge gate (LGN-644, below), cost
(standard plus repetition by default, or standard only), p50/p95 and final failure
rate. The standard pass rate (90% target)
is shown as information, not a gate; an unmeasured official criterion is never a pass. The control `run.sh` is copied before the cost
ledger/report patch, so a supplied worktree is not modified.

### Keen Senses choice (LGN-616)

- An Elf's Keen Senses picks one of Insight, Perception or Survival. When the class and background picks already use all three, the fallback frees one class pick from that set (chosen by seed), gives the class slot the first legal unused skill outside the set, and gives Keen Senses the freed skill. The sheet's Keen Senses feature text then reads `Chosen: <skill>`. The regression fixture is `testdata/fallback_legality/nomad_level1_elf.json`.

### Stat block checker regression (LGN-617)

- The R05 sheet fixture (`testdata/stat_block_checker/`) pins that the stat block checker reads Nature with Intelligence (SRD 5.2.1): a judge that reads it with Wisdom is wrong, not the sheet.
### Character fallback legality (LGN-615)

- The deterministic fallback fill never offers a feat the character already has through the class: when the class grants a Fighting Style, every Fighting Style feat is removed from the origin and ASI feat options and counted as used, so a sheet cannot hold two styles. The regression fixture is `backend/internal/generation/testdata/fallback_legality/ranger_level15_human.json`.
- Decided by the user: the worker does not re-validate the fallback sheet (LGN-615 part b is not built). The fallback still delivers the sheet even when the sheet checker finds a violation, with no re-validation, refund or interface warning; the checker runs only in geneval.

### Oath of Devotion Spells text (LGN-618)

- The sheet's `Oath of Devotion Spells` feature carries the always-prepared text approved by QA (235 characters; the feature text field is limited to 300). It is set in `characterRecordOathOfDevotionSpells`, which runs on the base feature list, so both the fill path and the build path record it. The text names the spells for levels 3, 5, 9, 13 and 17, as in `subclasses.json`. Regression test: `character_oath_test.go`.

### Stage 0 prompt and output fixes (LGN-619)

- Output that is not JSON after a `stop` finish is `llm.ErrInvalidOutput` (wraps `llm.ErrPermanent`). The OpenRouter client returns the response with the error, the worker and geneval hand its output to the normal parse, and the output is a schema problem: it spends one of the schema retries and ends as `invalid_output` when they run out, not `provider_failed`. Truncated JSON (`length`) is still transient.
- A character name needs at least two letters or digits (`characterNameValid`). A name such as `,` passes the non-empty check but fails the sheet checker (`name is empty`), so `ParseCharacterOrder` now rejects it as a schema problem.
- The stat block prompt (NPC and enemy) states a challenge rating scale by party level, with the weak fractions only for weak creatures. The scale is written for this prompt, not taken from the evaluation cases. Changing the guidance changes the prompt version hash; the version number stays.
- The judge default output limit is 16000 tokens (`JUDGE_MAX_TOKENS`, was 8000), so a long rationale is not cut off. The criteria are unchanged.
- Tests: `worker_invalid_output_test.go`, `character_name_test.go`, `TestGenerateNonJSONContentIsInvalidOutput` (openrouter), `prompt_guidance_test.go`, `evals/generation/judge_test.go`.

### Prompt token and call measurement (LGN-620)

- `geneval -layers` prints the estimated tokens (characters / 4, rounded up; the repo has no tokenizer, so this is an estimate) of each prompt layer for the character, NPC and enemy kinds: preamble, brief, guidance, fields and the output schema, which is sent on every call. `TestMeasureLayersWithinSnapshot` fixes the current totals as limits (character 5349, NPC 3941, enemy 3931). The NPC and enemy limits rose from 3860 and 3850 when the LGN-619 CR scale guidance (about 80 characters) was added; the character limit is unchanged. Raising a limit needs a reason in the PR.
- `geneval -trace-summary <trace.jsonl>...` counts provider calls per generation from C7 trace files: one trace line per call; a generation starts at the line with `attempt == 1`; the rejected-output summary line is not a call. It prints cases, calls, the calls histogram and the real prompt and completion tokens per kind.
- Current baseline from the C7 round c7-20261211T122253Z is in `/data/OpenBot/Shared/legnaris/lgn595/etapa1-medicao/SUMMARY.md`. Control traces do not record prompt tokens (zero), so the token comparison is candidate-only.
- Helper: `generation.MeasurePromptLayers` (`prompt_layers.go`) returns the layers that `SystemPrompt` joins; it does not change the prompt.

### Provider call budget and recovery (LGN-621)

- One generation makes at most `MaxProviderCalls` (3) provider calls. The budget counts the transport retry too: a transient failure followed by a rejected output leaves one call for the schema retry. When the budget runs out, the job ends with the code of its last outcome: `invalid_output` after a rejected output, `provider_failed` after a transport failure.
- A character build with mechanical violations is delivered with the corrected choices on the same call; there is no repair call for violations. Build parse errors and build errors still retry inside the budget.
- The job lease is `LeaseDurationFor`: 3 × LLM timeout, 2 backoffs, the settle time and the margin. At the default LLM timeout (120 s) the lease is 391 s (was 751.5 s with six calls).
- Each claimed generation records its prompt version on the running document before the first provider call (`JobStore.RecordPrompt`). A failed record is logged and the job continues; completion and failure still write the version.
- A failure write with empty metadata (the lease reaper, `FailExpired`) no longer clears the prompt version, catalog version or model already on the document.
- Tests: `worker_budget_test.go`, `store_fail_fields_test.go`; the character tests `CorrectsIncompleteBuildWithoutRetry`, `DeliversCorrectedBuildOnFirstCall` and `DeliversCorrectedBuildWithoutAskingAgain` replace the repair-call expectations.

### Eval harness shares the worker's loop (LGN-631)

`geneval` no longer has its own generation loop. `generation.DraftCharacter` (character build) and `generation.DraftSheet` (NPC and enemy) hold the schema-attempt loop, the repair rules and the call budget that the worker uses; `geneval` (`draftCharacter`, `draft`) supplies only the provider transport (`evalDraft.call`, with transport retries spending the same `generation.CallBudget`) and the trace (`evalDraft.record`). Each schema attempt is reported once to the caller as `generation.Attempt`, with its outcome.

- A character build with mechanical violations is corrected on the same provider call and delivered (`AttemptCorrected`). It is no longer sent back to the model, so a violating generation costs one call, as in the worker.
- Each generation spends at most `MaxProviderCalls` (3) provider requests, transport retries included, for all three kinds.
- Trace attempts: `success` for an accepted or corrected sheet (`mechanical_violations` is the count of the build the model chose), `repair` for a rejected reply, `failed` for a non-output error, and the final `failed` entry with `output rejected after 3 attempts` when the budget ends. The character tests compare calls and sheet between `draftCharacter` and `DraftCharacter`, the same function the worker calls.
- The control of a C7 round is `origin/main` built in its own worktree: `evals/generation/c7.sh` copies `run.sh` from the control tree (`run.sh.c7`) and `repetition.sh` builds `geneval` from the tree it runs in, so the control keeps measuring `main`'s own harness and loop. The judge and the report are shared by both passes (they run from the candidate tree).

### Concept gear in the deterministic build (LGN-641)

- `ReadSelection` reads the weapons and armor, shields included, that the concept names as whole words (a plural `s` is allowed) and stores them in `Selection.Gear`, in concept order.
- Only gear the class can use counts: a weapon needs its category in the class weapon training and no weapon restriction for that category; armor needs its category in the class armor training, with shields matched as `shields`. Other gear is ignored by the build.
- When a usable item is in one of the class starting-equipment options, the build uses the option that holds the most cited items. The model's `classEquipment` label is then ignored, with no violation.
- When no option holds them, the build uses the class gold option and buys the cited items in concept order while their price fits the gold. The build does not add a cited item it cannot pay for; the item stays only where the model wrote it in `conceptNotes`. Silver change is dropped because the sheet stores whole GP.
- Armor rule: a sheet never ends without armor when armor is affordable. On a gold option, when no armor is bought, the build buys the best armor the class can wear (armor training, Strength minimum met by the build's Strength, price within the remaining gold; higher AC first, then lower price). This applies to a gold option the model picks without concept gear too.
- Limit: a breastplate (400 GP) cannot be bought from a 150 GP option; the build keeps the armor it can afford and does not sell or skip the cited items to fit another rule.
- Attacks and armor class come from the inventory, so they follow the items that were bought.
- Examples: a fighter who favors a longsword and shield gets Longsword (15 GP), Shield (10 GP) and Chain Mail (75 GP) from option C; a paladin with a greatsword and a breastplate buys the greatsword (50 GP) and Chain Mail (75 GP) from the 150 GP option B, and the breastplate stays out.
- The prompt and the schema are unchanged; the model still writes `classEquipment`, and the build overrides it only when cited gear is usable.
- Tests: `character_concept_gear_test.go`.

### SRD challenge rating data and rules (LGN-640)

Part 1 of LGN-640: the data and the rules that choose a challenge rating in code. Part 2 wires them into the stat block (see "Challenge rating set by the code (LGN-640 part 2)" below).

- Source: SRD 5.2.1 (CC-BY-4.0), the PDF with SHA-256 `8974902d109d6e63672d7c490bde9ccf052410503d9cfa768237154fbc5e3d87` (364 pages). The attribution is already in the product: the `/srd` page with the CC-BY sentence, linked from the landing page and the demo footer.
- Data: `backend/internal/sheet/catalog/data/srd-5.2.1+1/challenge.json`, loaded and validated by `LoadChallenge`. It holds the XP for each CR (34 rows; the SRD's "0 or 10" row for CR 0 is stored as 0), the proficiency bonus ranges (checked against `2 + floor((CR - 1) / 4)`, with CR 0 to 1/2 at 1), the XP budget per character for levels 1 to 20 (low, moderate, high), and stat bands per CR.
- Stat bands come from the 331 stat blocks of the SRD. Each band has `own_samples` (blocks of that CR), `samples` (blocks the band is computed from) and `method`, with `lo`/`mid`/`hi` for AC, HP, attack bonus and hit damage. A CR with fewer than four blocks borrows the nearest CRs, lower first then higher, one CR group at a time, until it has four (`pooled_from` names them): CR 12 borrows CR 11, CR 14 borrows CR 13. `quartiles` (4 or more blocks) uses the 25th and 75th percentiles, rounded outward; `range` (2 or 3 blocks) uses the minimum and maximum; `single` (1 block) is a point. Hit damage is the largest single hit of a block; riders and multiattack are not summed, so this band is the least stable one.
- Reproduce the data: `node scripts/srd/extract-text.mjs <SRD_CC_v5.2.1.pdf> <pdfjs-dist/legacy/build/pdf.mjs> <srd.txt>` with `pdfjs-dist` 4.x installed, then `go run ./backend/cmd/srdcr -in <srd.txt> -out backend/internal/sheet/catalog/data/srd-5.2.1+1/challenge.json`. The generator reads the text header with the PDF hash, so the JSON records its source.
- Rule `ChallengeRatingForParty(data, level, tier)`: the party is four characters (`ChallengePartySize`). The threat tier picks the XP budget per character: `weak` uses Low, `fair` uses Moderate, `strong` uses High, and `legendary` uses High too, so `strong` and `legendary` give the same CR (the SRD has no budget above High). The encounter budget is four times that value. The CR is the highest CR whose XP fits the budget, capped at CR 17 (`ChallengeBudgetCap`): the SRD has too few stat blocks above 17 to build reliable bands. Levels outside 1 to 20 and unknown tiers are errors.
- Explicit CR in the concept wins (`ExplicitChallengeRating`): `CR n` or `challenge rating n`, with n from 0 to 30 and the fractions 1/8, 1/4 and 1/2. A value above 30 becomes 30; other fractions are ignored. An explicit CR above 17 keeps the requested CR, and `StatBandFor` gives the CR 17 band as a floor only (its `lo` values as minimums, no maximum), because no reliable band exists above 17.
- Known limits: the SRD has no stat block for CR 18 and CR 25 to 29, and 1 to 3 blocks for CR 19 to 24 and CR 30, so those bands are not used for budgets. Pooled bands for CR 12 and 14 are wider than their own blocks suggest; the PR lists every band.
- Tests: `challenge_rules_test.go` (data, budget rule, explicit CR) and `backend/cmd/srdcr/main_test.go` (parser on `testdata/fixture.txt`, with an excerpt of the SRD text, plus inline cases for the `(700 XP; PB +2)` CR form, a flat hit and a hit number at the end of a line).

### Challenge rating set by the code (LGN-640 part 2)

- The stat block (NPC and enemy) no longer asks the model for a challenge rating. `challengeRating` is a state field (not generatable), so it is not in the output schema, and the proficiency bonus derives from it. The guidance no longer carries the CR scale.
- `resolveChallenge(concept, level, requested)` (`backend/internal/generation/challenge_choice.go`): an explicit CR in the concept wins; otherwise the threat (`resolveThreat`) picks the CR. The level is the one from the concept (`ReadSelection`, clamped to 1 to 20), then `partyLevel`, then 1.
- Threat precedence: a CR in the concept wins. Then a legendary or strong word in the concept (legendary, legend, mythic, ancient, ancestral, lendário, mítico, then strong, powerful, elite, boss, deadly, dangerous, forte, poderoso, perigoso, chefe) beats the field. Then a non-standard `threat` field (`civilian`, `strong`, `legendary`) beats a weak word, so `civilian` stays CR 1/4 with "fraco" in the concept. Then a weak word (weak, minor, feeble, harmless, frail, fraco, inofensivo) selects the weak tier. Then `standard`. `threatOfConcept` reads whole words, EN and PT.
- The four field values (`ValidStatBlockThreat`): `civilian` is CR 1/4 (`civilianChallengeRating` in `challenge_choice.go`, the one place to change it) and ignores the party level; `standard` is `ChallengeRatingForParty` with the fair tier; `strong` is the catalog strong tier; `legendary` is the strong CR plus `legendaryCRBonus` (2), capped at `ChallengeBudgetCap` (17). The weak tier (`threatWeakTier`, catalog weak tier, Low budget) is not a field value; a weak word in the concept reaches it. An unknown field value is refused with `INVALID_REQUEST` (`MsgThreatInvalid`).
- The user prompt states the code's CR and the stat ranges to fit: armor class, hit points, attack bonus and damage per hit, as lo to hi with the typical (mid) value. Above CR 17 the ranges are minimums only ("at least"), because the table stops at 17.
- `AssembleResolved` merges the code's CR into the values before the DAG recalculates, so the proficiency bonus and the XP derive from it. The model cannot set it: a model output with `challengeRating` is an unknown key and retries.
- The guidance text changed, so the NPC and enemy prompt version hashes change. The stat block golden (`testdata/templates/fifth_stat_block_v1.json`) drops `generatable` on the challenge rating and nothing else.
- The generation request takes an optional `partyLevel` (integer 1 to 20, JSON key `partyLevel`; OpenAPI in `backend/internal/app/openapi.yaml` and `api/openapi.yaml`). Outside 1 to 20 is `INVALID_REQUEST` (`MsgPartyLevelRange`). It is stored on the generation document (`party_level`) only for `npc` and `enemy`; a character request ignores it.
- The generation request takes an optional `threat` (JSON key `threat`: `civilian`, `standard`, `strong` or `legendary`; LGN-643). Outside those values is `INVALID_REQUEST`. It is stored on the document (`threat`) only for `npc` and `enemy`, as `partyLevel` is. The threat table above is the rule; the design is that the client sends the field and the code picks the CR.
- The level behind the CR, in this order: a level the concept states ("level 5", "nível 5", clamped to 1 to 20 as before), then `partyLevel`, then 1. An explicit CR in the concept still wins over all of them (`StatBlockSelection`, used by the worker and by the eval harness; it takes the threat as its last argument).
- Tests: `challenge_choice_internal_test.go` (threat words, CR choice, prompt ranges, schema without the CR, sheet derivation), `fifth_stat_block_guidance_test.go`, `content_metadata_test.go`, `cmd/geneval/main_test.go` (no CR in the model object).
- The eval datasets (LGN-642, LGN-643) carry the stat block case's settings: `metadata.partyLevel` (1 to 20) and `metadata.threat` (one of the four). `run.sh` exports `GENEVAL_DATASET`; `exec-provider.sh` looks up the case by its concept and passes `--party-level` and `--threat`, which `geneval` passes to the draft (`StatBlockSelection`; `geneval -threat` is the same flag by hand). The offline test (`TestEvalSuites`, `assertChallengeRatingCoherence`) computes the rule's CR for each case with its settings and requires the expectation to match. A case that cannot match is flagged `crUnreachable` with a reason; the test then requires that no threat at the case's own party level gives the expected CR. A flagged case keeps its original expectation and fails the live CR assertion by design, so the report shows it.
- Civilian cases (`threat: civilian`, CR 1/4) are the 0 to 0.25 NPC and goblin cases: `npc/02`, `04`, `05`, `07`, `10`, `12`, `13`, `15`, `16` and `enemy/01`. They no longer carry `partyLevel` or the flag. The troll (`enemy/04`) and umber hulk (`enemy/08`) use `threat: strong`, which gives CR 5 at party level 4.
- Still flagged (expectation kept, scope in `crUnreachableScope`): `npc/03` and `npc/06` (`all-levels`) need CR 1/2; no threat and no party level gives 1/2. `enemy/05` (beholder, `party-level`) needs CR 13 at party level 10: no threat gives 13 at level 10 (standard 12, strong 14, legendary 16, weak 10), but CR 13 appears at other levels (strong at 9, weak at 13), so that flag only holds for level 10. Changing its party level is a product choice, not made here.
- Reachable CRs across party levels 1 to 20: `standard` gives CR 1, 2, 3, 4, 7, 8, 9, 10, 11, 12, 14, 15, 16 and 17; the weak tier gives 1, 2, 3 and 5 to 17; `strong` gives 1, 3, 4, 5, 8, 9, 10, 12, 13, 14, 16 and 17; `legendary` gives 3, 5, 6, 7, 10, 11, 12, 14, 15, 16 and 17; `civilian` gives only CR 1/4. No tier gives CR 0, 1/8 or 1/2.
- Baselines under `evals/generation` still record CR from earlier model output and are not re-run; no paid run was made.

### Initiative derived by the code (LGN-646)

- The stat block (NPC and enemy) no longer asks the model for `initiative.modifier`. It is a state field (not generatable), so it is not in the output schema. A model output that still writes it is an unknown key: `Expand` refuses it and the call retries as a schema error.
- `statBlockInitiativeModifier` (`backend/internal/generation/stat_block_initiative.go`) sets it from the Dexterity score: the Dexterity modifier, plus the proficiency bonus only when the sheet cites initiative in a trait, bonus action, reaction, legendary action or resource row (`statBlockMentionsInitiative`, the same rule the delivery check uses). The proficiency comes from the challenge rating (`statBlockProficiency`: 2 at CR 0 to 4, rising by one every four CRs). The initiative score stays 10 plus the modifier.
- `resolvedSelectionValues` merges the code's modifier with the code's CR, and `AssembleSelected` applies it on both paths: the worker's `parseAndAssemble` and the eval harness. The delivery check (`statBlockInitiativeIssues`, `StatBlockSheetViolations`) is unchanged and stays as a safety net.
- The geneval trace records the rule that set the modifier in `initiative_source`: `dexterity`, or `dexterity+proficiency` when the sheet cites initiative.
- Prompt version hashes change because the schema changes: the NPC prompt moves from `v1+faf5a910e7a4` to `v1+718abe8352a6`, and the enemy prompt from `v1+e00a8bc84f89` to `v1+fd037766dde5`.
- Tests: `stat_block_initiative_internal_test.go` (Dexterity positive, zero and negative; the proficiency case; the source label; and the enemy/11 reproduction from `testdata/stat_block_checker/enemy11_clockwork_sentry_raw.json`, where the model's `initiative.modifier` 2 is rejected at parse and the code's modifier with Dexterity 12 is 1, score 11).
- Known limit, unchanged: the production stat block path (`parseAndAssemble`) does not run the delivery check, so an illegal value that a model still delivers is not retried there. With the field out of the schema, the model cannot write the initiative at all.

### Armor generation normalization

After the model output is assembled, the fifth-character and stat-block
templates normalize armor from the concept without another model call. A concept with no armor
(or an explicit no-armor phrase) selects `choiceNone`, sets `armor.base` to 0 and selects or keeps a
Barbarian/Monk unarmored-defense choice when the template offers it; a named armor or natural
armor maps to the matching light/medium/heavy/natural choice and base. A generic armor mention only
counts with a wearing phrase, so mending or keeping armor does not select it. The armor base schema
now allows 0. This change is after the `618c2b41` baseline; it changes the fifth-character
`prompt_version` from `v1+f92f5dcfb46b` to `v1+4c11154da704` because the output schema changed.

The same post-assembly normalization repairs stat block values without another model call: a
zero `hitPoints.current` becomes `hitPoints.maximum`, a named weapon action takes the catalog die
(the versatile die when the notes use it) and the selected ability modifier, and a custom action
without an ability selection keeps its text. Character builds choose a spellcasting ability for
spells granted by a species lineage or Magic Initiate when the class has none.
`CharacterSheetViolations` and `StatBlockSheetViolations` are the independent delivered-sheet
checks for the character and stat block/enemy paths. Internally each finding is a `Violation{Field, Reason}`
(`violation.go`): the field is the sheet path, with a trailing colon for group messages such as `spells:`, and
the string form that `DeliveredSheetViolations` returns is unchanged. `DeliveredViolations` returns the typed list.
`tools.go` holds the two character tools of LGN-624, offered to the model only when `GENERATION_TOOLS_ENABLED` is true (see Tool loop below): `lookup_catalog` (spells, subclasses and
feats by term, class and level; a result with no match is a success with `total: 0`; with a class and a level, spells stop at the circles that class can cast there, using `characterSpellsForClass`, the rule the generation uses; without a class, spells ignore the level; a level always filters feats and subclasses by their minimum level) and `validate_draft` (the same build and `DeliveredViolations` path as the delivered sheet, with
its `campo` and `motivo`). Their errors are `ToolError` codes returned to the model as results, never as job failures. `geneval` records the result as
`delivered_violations` and the standard report gates on it. The character check recalculates
abilities and modifiers, proficiency bonus, saves, skills, passive Perception, HP maximum and
current, armor class, initiative, attack to-hit and damage bonus, spellcasting ability, attack and
DC. The stat block check recalculates CR proficiency, saves, skills, HP maximum and current, AC,
initiative, action to-hit, catalog weapon damage and damage bonus. The stat block initiative
modifier must equal the Dexterity modifier or Dexterity plus the CR proficiency bonus, unless a
record mentions an Initiative bonus. Empty feature text is exposed by
`CharacterSheetFeatureTextGaps` as a content signal instead of a hard violation because the
catalog stores no feature prose.

### Tool loop (LGN-624 PR 4)

With `GENERATION_TOOLS_ENABLED=true` the character worker offers `lookup_catalog` and `validate_draft` to the model (`tool_loop.go`, `tool_prompt.go`). A character job sends the same first request as before plus `Tools`. When the reply carries tool calls, each is answered by name (an unknown name gets `unknown_tool` as a result, never a job failure), and the next call carries the user prompt, the assistant tool-call message and one tool message per call. A job has at most `MaxToolRounds` (2) tool rounds across all schema attempts; after the second round the next call goes without tools, and a tool call still returned then ends as invalid output through the existing repair path. Every provider call goes through the same breaker and transport retry as before. A job has `MaxToolCalls` (5) = `1 + MaxSchemaRetries + MaxToolRounds` calls, so its budget and lease grow: the lease covers five calls at the configured timeout, 632 s at the 120 s default. Each round is logged with the tool name, round number, latency and error code only, never the arguments or results. The prompt gets a short tools paragraph only with the flag on, and the prompt version gets the `+tools=1` marker, so the two versions are separated in metrics. With the flag off nothing changes: no `tools` field, the plain request body (pinned by `openrouter/testdata/request_without_tools.json`), the same `PromptVersion`, three calls per job and the 391 s lease. NPC and enemy generation do not offer tools in this version. The flag is off by default and is not set in production.

### C7 harness comparison (LGN-618)

- The C7 control is judged with the same rubric (v4) on the same datasets and assertions as the candidate; the baseline is the same-day control. Without a same-day control judged with v4, the judge gate is not measured; the committed v3 calibration is not used.
- The judge gate is paired (LGN-644), not agreement with human labels. For each split (tuning, reserved) and each of fidelity, coherence and language, the candidate mean must be at least the control mean minus 0.10 over the cases judged on both sides of the same round (`judge/paired.mjs`, `c7-report.mjs`). Specificity is informative only. Only cases with a score on both sides count; a missing pair against an expected case is `not measured`, never a pass. Human-label agreement (`judge/report.mjs`) stays only as calibration of the judge on the original labeled sheets and is not part of the C7 verdict.
- `extra_attempts` counts model calls per case minus one (not per trace record). The judge row records `finish_reason`.
- Still open: the rotulagem labels for A05/A11/R06 and the Oath of Devotion spell text need a QA/PO decision.

### Judge calibration

`evals/generation/judge` prepares the four-criterion LLM judge without running it in CI:
fidelity, internal coherence, specificity and language, each 1–3 with English anchors and a
justification before the score. The judge gets only the concept and the assembled sheet; it never
gets the category, prompt version, human labels or result. It uses the same
`deepseek/deepseek-v4.1-flash-1017` model with reasoning `medium` (override
`JUDGE_REASONING_EFFORT`) and temperature `0`, a `JUDGE_MAX_TOKENS` budget (default 8000, which
fixes the earlier 4000-token length stop), two retries for an invalid response and then
`not_judged`, its own ledger and a US$ 1.00 cap per suite. Rubric v4 records the 2026-12-09 user
decision: English catalog names are acceptable in a pt-BR request and concept items outside the
fixed package may live in `identity.conceptNotes`; a baseline re-evaluation under v4 is a paid
judge run planned separately.
`evals/generation/baselines/judge/` holds Paulo's 20 tuning labels and 10 reserved labels; only
the tuning labels may change the rubric or prompt, and the reserved ones are validation only.
`run.mjs` records the model, rubric, prompt, iteration, scores and cost; `report.mjs` reports
exact agreement, 2-point divergence and the score distribution per criterion. The calibration
rule is ≥70% exact and ≤5% 2-point divergence per criterion; it is reported, not a product gate.
The 2026-12-05 calibration used v1 for iteration 1 and v2 for iteration 2; v2 met fidelity,
specificity and language on tuning but coherence fell to 60%, and the partial reserved check
showed a 20% coherence 2-point divergence, so v2 is not accepted. The authorized v3 run judged
all 30 sheets with 0 `not_judged`; tuning fidelity, coherence and language passed but specificity
was 60%, while reserved met all four criteria (coherence 100%). v3 is accepted for fidelity,
coherence and language; specificity is informational and uncalibrated, and no further iteration was
run. `report.mjs` has no calibrated-criteria flag and still prints the threshold result for all
four criteria, so the acceptance is recorded in the calibration README. `rubric-v3.md` tightens only the coherence anchors;
`run.mjs` allows 4000 completion tokens and records the finish and token counts when content is
empty. `run.mjs --rubric` and `--prompt` select a candidate; the plan, raw notes, ledgers and
reports are under `evals/generation/baselines/judge/calibration/`.

### Template metadata

`FieldSchema` carries `Generatable`, `GeneratableKinds`, `GenerationEnum`, `GenerationValues`, `NotGeneratable`, `PreferDefault`, `Min`, `Max` and `MaxLength`; `Template` carries `NameLeaf`, `GameSystemID`, the shared `PromptGuidance`, the per-kind `PromptGuidanceByKind`, an optional `ClassSubclass` rule (the class, subclass and level paths plus the first subclass level), an optional `SaveProficiencies` rule (the flagged paths plus how many must be on) and an optional `ProficiencyBonus` rule (the bonus path, the base bonus and the level step). `GenerationEnum`, `GenerationValues`, `NotGeneratable`, `ClassSubclass`, `SaveProficiencies` and `ProficiencyBonus` are generation metadata and are not part of the client DTO. A Game system may also declare `ClassSaves`, the two saving throws for each class. Boot (`BuildRegistry`, in API and worker) rejects a generatable leaf that is not editable, kinds on a non-generatable leaf or outside the known kinds, a `GenerationEnum` on a non-generatable or non-text leaf or with duplicate values, `GenerationValues` on a non-generatable or non-number leaf, with duplicates or outside the declared bounds, a `NotGeneratable` leaf that is also generatable, carries kinds or is not editable, `prefer_default` on a non-generatable leaf or outside its bounds, `Min > Max`, bounds on a non-number, a non-positive `MaxLength` and `MaxLength` on a non-text leaf; a class/subclass rule must resolve to generatable class and subclass text leaves with enums and a generatable number level, with a positive subclass level, and its class enum must equal the game system classes in order while its subclass enum must equal the game system subclasses plus the empty option, both the same length; a save-proficiency rule must ask for between one and all of its distinct paths, each path resolving to a generatable flagged number; a proficiency-bonus rule must resolve to a number path and a bounded number level, with a positive base and step; a game system with class saves must cover every class with two distinct known abilities and no extra class; a guidance entry must name a valid kind the Template accepts and carry text; a non-empty `NameLeaf` must resolve to a text leaf, and a non-empty `GameSystemID` must resolve to a registered Game system. In `fantasy_v1` every editable leaf is generatable except `rules.*` and `identity.playerName`; `level`, `xp` and `proficiencyBonus` prefer their defaults so a concept without a stated level yields a starting character. In the 5E Character the identity class, subclass, species and background are generatable with their enums and remain editable free text; `level` prefers 1 and `status.xp` prefers 0, the six save proficiencies are generated with exactly two on, the Hit Die is the value set 6/8/10/12, spell slot totals are generated with a zero minimum, and feature text is capped at 300 runes. The 5E Stat Block takes its challenge rating from the concept with no preferred default, and its trait, action, bonus-action, reaction and legendary-action text is capped at 300 runes. Each stat block action offers one save ability through the exclusive group `saveAbility` (the six `save<Ability>` flags plus `saveNone`, which the model picks for an action with no save), so a model that writes two or an unknown option is an output problem; `saveMisc` and the conditions are not offered, and `saveDC` is derived by the code (8, the proficiency bonus, the action ability modifier and `saveMisc`, or 0 with no save). The stat block guidance tells the model to set `saveAbility` to `saveNone` unless the action forces a save, and not to write a save DC in the notes; the delivered-sheet checker reports a `DC` in notes that differs from the derived DC (an `escape DC`, as in a grapple, is not a save DC and is skipped), and a draft created before these fields accepts with DC 0 and its old text unchanged.

A Record list carries `MaxRecords`, the generation cap that is separate from its storage `Capacity`. The 5E Character caps attacks at 6, inventory at 20, features and feats at 15, spells at 30 and resources at 6; the 5E Stat Block caps traits, actions, bonus actions, reactions and legendary actions at 6 each and limited uses at 4. A declared cap must be between 1 and `Capacity`, and boot rejects anything else (`ErrMaxRecordsInvalid`); 0 means no generation cap. The output cap is `MaxOutputTokens` (8000). The worker takes the configured `LLM_TIMEOUT`, refuses a non-positive value and derives the job context budget as `MaxProviderCalls * timeout + (MaxProviderCalls - 1) * TransportBackoff`, where every provider call, including a transport retry, spends one of the `MaxProviderCalls` = 3 calls; the claim lease adds the 10 s settle window and a 20 s margin, 391 s at the 120 s default (with the tools flag on, 5 calls, 632 s), so every advertised schema retry and its transport retry fits inside the job context and the settle write still lands before the lease expires. A test builds the maximum-size draft of each 5E Template (every cap full, 300-rune prose) and asserts that its chars/3.5 estimate stays under the output cap, and another asserts the lease covers every retry at the timeout for the default and a configured timeout.

### Configuration and boot checks

`GENERATION_ENABLED` (default false) is the kill switch: the API answers 503 `PROVIDER_UNAVAILABLE` before reserving anything, and the worker does not open the LLM consumer. `GENERATION_DAILY_CAP` (default 200) must not be negative. `LLM_PROVIDER` is `openrouter`; the other keys are `LLM_BASE_URL`, `LLM_API_KEY` (worker only), `LLM_MODEL` (default `deepseek/deepseek-v4.1-flash-1017`), `LLM_TIMEOUT` (default 120 s, which also derives the job lease), `LLM_REASONING_EFFORT` (default `none`; `minimal`, `low`, `medium`, `high`, `xhigh` override it, and an empty value normalizes to `none`), `LLM_BREAKER_THRESHOLD` (default 5 consecutive outages) and `LLM_BREAKER_PROBE_INTERVAL` (default 60 s). `GENERATION_TOOLS_ENABLED` (default false, worker only) turns on the character tool loop above; it is documented as a comment in `deploy/.env.example`, so a `PRODUCTION_ENV` without it passes the deploy key check. The environment check refuses a `:free` model, a non-positive breaker threshold or interval, a negative cap and an unknown effort; building the worker client additionally refuses an unknown provider or a missing key, model or logger, a non-HTTP base URL and a non-positive timeout. Rollback is `LLM_MODEL=deepseek/deepseek-v4.1-flash` in `PRODUCTION_ENV` plus a worker redeploy, with no code change.

## Code map

- `backend/internal/generation` — service, worker, prompt/schema/validation, assembly, Mongo store, lease reaper, republish queue and shared types.
- `backend/internal/generation/amqp` — confirmed publisher and consumer (prefetch 4); declares the exchange, quorum queues and dead-letter topology.
- `backend/internal/llm` — `Client` port, request/response types and transient/permanent/unavailable errors. A request may carry `Messages` (assistant tool calls and tool results) and `Tools`; a response may carry `ToolCalls`. Without them the request is unchanged.
- `backend/internal/llm/factory` and `backend/internal/llm/openrouter` — adapter selection and the OpenAI-compatible HTTP client, routing and logging. The client sends `tools` with `tool_choice: auto` only when tools are given, and a tool call with arguments that are not JSON is invalid output. `backend/internal/llm/openrouter/testdata/request_without_tools.json` pins the body of a plain request byte for byte.
- `backend/internal/llm/fake` — scripted `llm.Client` for tests: replays steps in order, records requests, never calls a gateway.
- `backend/internal/llmconsent` — consent service, Mongo stores, version check and the embedded disclosure.
- `backend/internal/quota` — paid daily counter, reservation and refund.
- `backend/internal/sheet` — `create_values.go` (accept) and `limits.go` (limit check and slot reservation).
- `backend/internal/sheet/template` — generation metadata, name leaf, seeding and the registry.
- `backend/internal/app` — `generation.go`, `llm_consent.go`, `plan.go`, `router.go` and `bootstrap.go`.
- `backend/cmd/worker` — builds the LLM client, registry, worker and consumer when generation is enabled; `backend/cmd/relay` runs the sweeper queues; `backend/cmd/geneval` is the prompt-eval bridge over the selected Template and sheet kind.
- `evals/generation` — per-template eval suites (template/kind manifest, dataset and assertion), the shared promptfoo runner, the cost/report scripts, the on-demand repetition dataset, runner, Jaccard report and two-round baseline, and the prepared judge rubric, prompt, cases and agreement report.
- `backend/shared/db/indexes.go`, `backend/shared/env/env.go`, `backend/shared/apperr/err.go` and `backend/internal/platform/{breaker,metrics}` — indexes, config, error codes, circuit breaker and cap gauges.
- `web/src/generate` — concept screen, consent dialog (`consent_dialog.tsx`, summary and expandable details), polling and accept; `generation_flow.ts` holds the pure length and wait rules; `web/src/api` holds the calls, models and error-kind mapping. The review (`review_sheet.tsx`) is the same tabbed preset sheet the user gets after saving, editable over an in-memory draft (`review_store.ts`, which reuses `createSheetEditStore` and never writes IndexedDB drafts or calls sheet endpoints). It opens on the preset's Overview tab, keeps tabs in memory only, and hides Reset, Roll, PendingChangesCard and the Edit sheet menu through the `review` flag on `PresetProvider`. A Template with an `identity.name` leaf edits the name in the header; one without shows one labelled Sheet name, seeded from the generated `identity.name` or the suggested name. Each edit previews every editable leaf and Record of the draft (never derived leaves) through `POST /templates/{id}/preview` and merges the cascade; a response for an older revision is dropped and a failure keeps the edits and shows `generate.previewFailed`. The manual-preview throttle does not apply. Save sends the trimmed name as `sheet_name` and the full current values; an empty name never calls the API. Regenerate asks before discarding edits. Its sticky bar and the tab band stick at every width (`web/src/generate/generate.css`). The screen title and the way back to Sheets are in the top bar (`useTrailName('generate', …)` gives it the kind-aware title), and the sticky review bar and companion start below that bar at `--lg-nav-offset`. Discarding a pending draft moves focus to the top-bar title, or to the page heading where there is one.
- The waiting view (`web/src/generate/waiting_view.tsx`) shows the submitted concept in a bordered card (from the submit, or from the API's `concept` when the screen resumes), the kind-aware label with an elapsed `m:ss` clock and a thin indeterminate bar with no value. The clock counts from the submit in this visit; on resume it counts from `created_at` when that parses and is not in the future, else from the resume. The 120 s give-up clock restarts with each "Check again", which polls at once; a completion at the limit wins. The timed-out view has the heading "Still working after 2 minutes", "Check again" and "Back to sheets". A polite live region outside the wait announces only started, still working, ready and failed, never the time. Under `prefers-reduced-motion` the bar is a static partial fill.
- **End states (LGN-675).** `web/src/generate/pending_generation_notice.tsx` is the one pending-draft notice, drawn by the concept step and by the Sheets list (it replaces `catalog/resume_notice.tsx`). It reads `active_generation_id` first, then `pending_generation_id`, and loads the job: `queued` or `running` shows `Open` and no Discard; `succeeded` shows the kind-aware ready title, a concept excerpt cut at a word boundary within 60 code points (`web/src/generate/pending_copy.ts`), the age from `finished_at` (omitted when missing, invalid or in the future), `Discard` and `Review it`. Discard asks first (`DELETE /generations/{id}`): success or 404 removes the notice, 409 refreshes the plan, any other error keeps the notice and shows the typed copy. `Review it` starts in place when the template and kind match the screen, else it navigates to `/generate/<template>?kind=` with the generation id in state, which the screen picks up on the same route. A `failed`, `accepted` or 404 job draws nothing and refreshes the plan; every settled job refreshes the plan. The failed view keeps the concept, level and threat and offers `Try again` (resubmits at once through the normal submit path, so Free, consent and in-progress handling apply; a refusal keeps the concept in the form) and `Edit concept` (pre-filled, sends nothing). The refund line is shown only for the generic failure; specific codes keep their own copy. The already-saved view names the sheet from `identity.name`, else `suggested_name`, and offers `Open sheet` (`/sheets/<sheetId>`, when the sheet id is known), `Generate another` (an empty concept step) and `Back to sheets`. Regenerate from a review pre-fills the concept, level and threat of its draft. A poll that fails with a transient kind (network, timeout, 5xx, rate limit: `isTransientFailure`) keeps the concept card and the clock and offers `Check again` (polls at once) and `Back to sheets`; any other poll error shows the typed error with `Back to sheets` only. A poll that answers `NOT_FOUND` (draft discarded or expired) returns to the concept step, refreshes the plan and shows `That draft is no longer available.` once; a handed-over generation id from `location.state` is consumed by replacing the history entry on mount, so reload or back does not reopen it. The waiting, long-wait, failed and poll-error screens share one concept card (`ConceptCard`) and one `.lg-waiting` column of 40rem. The suggestion confirm's `Replace` is secondary; `Generate` is the only primary there.
- `deploy/.env.example`, `deploy/docker-compose.yml` and `deploy/prometheus/rules-f1a.yml` — keys, process placement and the 80% alert.

## Tools & dependencies

- **OpenRouter** chat completions with strict `json_schema` response format; every request carries `provider.require_parameters` and `allow_fallbacks`, with no retention or provider filter. A plain `http.Client` applies `LLM_TIMEOUT`. The eval bridge and production both send temperature 1.0 from `generation.Temperature`.
- **Ollama** (development only, `make dev-ai`): the `openrouter` adapter pointed at `http://localhost:11434/v1`, whose chat endpoint honours the same strict `json_schema` and `reasoning.effort: none` and ignores the `provider` block. `LLM_TIMEOUT` is 9 m there, so three attempts stay below RabbitMQ's 30 m consumer acknowledgement limit. It reports no cost, so `legnaris_gen_ai_cost_unknown_total` grows and `geneval` aborts against it.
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
