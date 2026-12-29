# Sheets: Templates

Part of [Sheets](../sheets.md).

### Formula functions

The engine exposes only `abs(v)`, `ceil(v)`, `clamp(x, lo, hi)`, `floor(v)`, `lookup(x, k1, v1, k2, v2, ...)`,
`max(a, b)`, `min(a, b)` and `round(v)`; every expr-lang builtin is disabled, so a formula cannot
call `now`, `len`, `toJSON`, string/collection helpers, trigonometry or random. The whitelist map is
the single registration source: `NewFormulaEngine` registers exactly its entries, so a name cannot
be allowed by the visitor and missing at runtime, or vice versa. Every argument is
coerced to `float64`, so int and float literals and field values mix freely and every result is a
float; a non-numeric argument is a typed engine error. `abs`, `ceil`, `floor` and `round` take one
argument, `round` goes half away from zero, and `min`/`max` take exactly two. `clamp` takes three
arguments and refuses `lo > hi` (`ErrInvalidClampRange`). `lookup` takes an input plus at least one
key/value pair, requires strictly ascending keys, and returns the value of the greatest key less
than or equal to `x`; below the first key it returns the first value and above the last the last
value, so a half-typed input never breaks a save. Wrong arity (`ErrInvalidFloat`,
`ErrInvalidLookupArity`), unordered or duplicate keys (`ErrInvalidLookupKeyOrder`), non-numeric
arguments (`ErrInvalidFloat`), a non-finite result (`ErrNonFiniteResult`) and any function outside
the list (`ErrFunctionNotAllowed`, naming the function) are typed engine errors; a forbidden
function fails template compilation at boot or in CI and never reaches an HTTP request. The engine
never imports `apperr`, and the service translates failures at the boundary. `fantasy_v1` uses only `floor`.

### Template DTO

`GET /templates` returns an array and `GET /templates/:id` one object; both require an
authenticated, active account and share the per-user rate limit.

`TemplateDTO` is `{id, name, license, kinds, default, fields, dice?, actions?, game_system?}`; `license` is `own`, `cc-by-4.0` or `orc`, with the empty template value normalized to `own` and an unknown value failed at boot. `kinds` is the ordered list of
Sheet kinds the Template accepts (`character`, `npc` or `enemy`); creation and generation with any
other kind stay 400 `INVALID_REQUEST`, and a Template that declares none omits the key. A node
carries exactly one of `schema` (leaf), `children` (group) or `list`; a group may carry `label` and
`columns`; a list carries `{label, columns, capacity, shape, dice?, not_d20?}` where `shape` is a
flat group of leaf schemas using the same schema shape as a leaf. A list's `dice` is the default
dice of every Record and `not_d20` marks every Record as not a d20 test. A leaf schema is `{type, label,
is_editable, default, formula?, depends_on?, exclusive_group?, option_label?, column_label?,
generatable?, generatable_kinds?, prefer_default?, min?, max?, max_length?, flag?, aggregate?}`. `default` stays
numeric for every type, so a text leaf shows `0`. `flag` marks an editable number leaf as a 0/1
toggle and is absent otherwise; boot rejects it on a non-number or derived leaf, or with a default
other than 0 or 1. `aggregate` is `{list, field, op}` on a derived number leaf: `op` is `sum` or
`count` (non-zero values), the field is a numeric shape Field (derived or editable), and an empty
list gives 0. A list path has at most three segments and its capacity is 1–200; boot rejects a
reserved `position` shape key, an invalid shape key, a group or list inside the shape, a deeper
path or an out-of-range capacity. `dice` is `{section?, row?, not_d20?}`; it is omitted when the
Template has no defaults and no marking, and `not_d20` is `{section: [...], row: [...]}` naming the
Rows and Sections whose dice are not d20 tests (see [dice](../dice.md)). `actions` is omitted when the
Template declares none and is otherwise a list of `{id, label, assignments}`, where each assignment
is `{target, expression, filter?}` (see Reset actions in [records](records.md)). Sections follow the template's
`SectionOrder` and children their declared `Order`;
unlisted keys are alphabetical. Template IDs passed to the API are slugs (`^[a-z][a-z0-9_]*$`); a malformed ID is
400, an unknown one 404. A shipped template id is `<slug>_v<N>`, immutable after publication; an
incompatible change creates the next version and retires the previous one, which stays readable,
and a retired slug or version is never reused.

### Armor base

The fifth-edition armor base is a number with a minimum of 0. Generation clears it to 0 when the
concept has no armor and derives the armor choice/base from a named armor, natural armor or an
explicit wearing phrase; mending or keeping armor alone does not select it. The armor-class formula
is unchanged. The UI part of the follow-up hides and recalculates the dead
base separately.

### Game system

Game systems are code-defined and built once at boot, like Templates. `BuildGameSystems` validates
every entry: the `id` matches `^[a-z][a-z0-9_]*$`, the name and compatibility label are non-empty,
a duplicate id is refused and the notice path is a same-origin path. Exactly one entry ships:
`fifth`, name `5E`, compatibility label `5E compatible`, notice `SRD 5.2.1` at `/srd`.

A same-origin notice path starts with one `/`. A protocol-relative (`//host/x`), relative (`srd`),
absolute (`http:`, `https://host/x`) or `javascript:` path, and one carrying a backslash or a
control character, is refused by the backend registry and by the web decoder.

`Template.GameSystemID` is optional and resolved at boot: an unknown or malformed id fails
`BuildRegistry`, and `fantasy_v1` declares none. A Template never changes its Game system under the
same slug; the change is a new slug. In the DTO, `game_system` is
`{id, name, compatibility_label, notice: {label, path}}` and is omitted when the Template has none.
The catalog entry and the create-sheet dialog show the compatibility label as plain text, with no
attribution link and no notice label; a Template without a Game system renders exactly as before.

### Template lifecycle

Every Template declares `state` as `draft`, `active` or `retired`; boot rejects a missing or
unknown value. `fifth_character_v1` and `fifth_stat_block_v1` are `active` and
`fifth_character_v1` is the default, while `fantasy_v1` is `retired`. The state stays
server-side: it is not in `TemplateDTO`.

| Template id | State | Provenance |
| --- | --- | --- |
| `fantasy_v1` | retired | own content, no third-party text |
| `fifth_character_v1` | active, catalog default | own structure; SRD 5.2.1 names under CC-BY-4.0, attributed at `/srd` |
| `fifth_stat_block_v1` | active | own structure; SRD 5.2.1 names and vocabulary under CC-BY-4.0, attributed at `/srd` |
| `horror_v1` | draft until the Play preset lands, then active | own structure; Basic Roleplaying-derived rules under ORC, attributed through `GET /licenses` |

The inventory and the denylist rules live in [catalog provenance](../catalog-provenance.md).

Drafts are visible only when `APP_ENV`, trimmed and compared case-insensitively, is `development`.
An empty value, `production`, `staging` or anything else fails closed; the production API
deliberately carries no `APP_ENV` (only the worker sets `production`), so a bare `go run` without
the variable hides Drafts, while `scripts/dev.sh` exports `development`.

| Path                                                | active | draft in development | draft elsewhere | retired                                                                                                              |
| --------------------------------------------------- | ------ | -------------------- | --------------- | -------------------------------------------------------------------------------------------------------------------- |
| `GET /templates`                                    | listed | listed               | omitted         | omitted                                                                                                              |
| `GET /templates/:id`, `POST /templates/:id/preview` | yes    | yes                  | 404             | yes                                                                                                                  |
| `POST /sheets`                                      | yes    | yes                  | 400             | 400, or 201 from the catalog default template that accepts the kind, or 201 with an active Campaign that includes it |
| `POST /generations`                                 | yes    | yes                  | 400             | 400                                                                                                                  |
| Accept a succeeded generation job                   | yes    | yes                  | 400             | yes                                                                                                                  |
| Duplicate an existing NPC or enemy                  | yes    | yes                  | 400             | yes                                                                                                                  |
| Read, edit, roll, layout or link an existing Sheet  | yes    | yes                  | yes             | yes                                                                                                                  |

A refused creation or generation is 400 `INVALID_REQUEST` before any plan slot, quota or daily-cap
reservation, and the message names the reason: a Draft outside development says the Template is
not available in this environment, a Retired Template says it is retired and cannot start new
sheets (or generations). Duplicating a Retired Template is allowed because it follows the
existing-Sheet rule. A malformed Template slug is 400 `INVALID_REQUEST`; a well-formed slug that
is not registered is 404 `NOT_FOUND` (`template not found`), through the shared
`internal/sheet/templateerr` mapping.
The Draft 404 is public only: `Registry.FetchByID` and `Registry.DAG` return every state, so an
existing Sheet's recalculation, rolls, Dice validation, layout and Reset actions never depend on
the environment.

The web loads a Sheet's Template through `GET /templates/:id`, which 404s for a Draft outside
development. There is no separate endpoint for it: a Draft Sheet can only be created where Drafts
are allowed, a Template never moves back to `draft`, and running without `APP_ENV=development`
against a database that holds Draft Sheets leaves those Sheets unopenable in the web. Keep the
environment aligned with the database instead of widening the Template read.

`POST /sheets` accepts an optional `campaign_id`, and that field is the only way to create a Sheet
from a Retired Template: it must name an active Campaign the caller belongs to whose `template_ids`
includes the Template. Every "not allowed" campaign outcome (malformed id, unknown, foreign or
non-member, deleting, out of scope) is the same 400 `INVALID_REQUEST` with
`campaign does not allow creating a sheet from this template`, so a foreign Campaign is
indistinguishable from one that does not exist; an unexpected Campaign read failure is 500
`INTERNAL_ERROR` with `campaign scope could not be checked`, so an outage is never reported as a
refusal. A present `campaign_id` must be a canonical UUID v7: a malformed one is
400 `INVALID_REQUEST` with `campaign_id must be a canonical UUID v7` before the Template lookup,
so the create can never carry a broken reference. For an Active Template a well-formed id is
ignored and not checked against a Campaign, and the field never bypasses the Draft gate, the
accepted kinds or the plan limit.
Without a `campaign_id`, a request naming a Retired Template falls back to the catalog `default`
Template that accepts the kind (today `fifth_character_v1`, and only for `character`); when none
accepts it, the request is the same 400 retired refusal. The fallback applies to `POST /sheets`
only, never to the generation accept path. Creation stores no `campaign_id` and publishes no link
event; the client links the Sheet afterwards. See [campaigns](../campaigns/contracts.md) for the Campaign side.

### Horror (BRP)

`horror_v1` is a non-default Template with no Game system, licensed under ORC, kept `draft` (creatable only in development) until the Play preset lands and then flipped to `active` in a follow-up; it accepts
`character`, `npc` and `enemy` and uses `identity.characterName` as its Name leaf. The seven
attributes `str`, `con`, `siz`, `dex`, `int`, `pow` and `app` are editable numbers 3–18. The derived
leaves are `hitPoints = ceil((con + siz) / 2)`, `magicPoints = pow` and `sanity = min(pow * 5, 99)`;
the BRP damage bonus is not a Sheet field because text leaves do not carry formulas, so the Play
preset computes its label from `str + siz`. The twelve skills are editable 0–100 numbers with the
BRP base chances: Brawl 25, Dodge 00 (base DEX×2), Firearm (Handgun) 00, Firearm (Rifle) 00,
Stealth 10, Spot 25, Listen 25, Persuade 15, Insight 05, First Aid 30, Drive 20 and Knowledge
(Occult) 05. Three static weapon groups hold name, skill, damage and notes; equipment, notes and the
sanity/madness notes are text. There is no reset action: BRP restores lost HP at 1D3 per game week,
PP at 1 per hour of full rest (or 1 per two hours of normal activity) and SAN not at all outside
specific circumstances, and a reset action cannot roll dice. The ORC notice and attribution come
from `GET /licenses`; the catalog shows the ORC tag. The Play preset (`compose/configs/horror.ts`)
draws the identity fields, the three derived values with the computed damage bonus as their fourth
item, the seven attributes in an open section, the twelve percent skills, the three weapon groups
(skill, damage, notes, with the name once as the row title; an empty group shows in Edit only) and
the gear and sanity notes, with no Reset bar: the record has no reset action and the rules recover hit points and
magic points on their own schedule. Each skill and each weapon skill rolls `1d100` through
`compose/percent_skills.tsx` and `compose/weapons.tsx` on the shared `RollableValue` with an explicit
`expression`; `compose/brp.ts` classifies the total against the skill — critical (≤ ceil(skill/20)),
special (≤ floor(skill/5)), success (≤ skill), failure, and fumble on 99 or 00 — and the dice panel
prints that verdict under the total. The damage bonus reads STR+SIZ: −1D6 to 12, −1D4 to 16, none to
24, then +1D4 to 32, +1D6 to 40, +2D6 to 56 and one more D6 per 16 up to +7D6 at 121–136. In edit
mode a percentage is the inline editor instead of the roll button, so the same value is typed or
rolled but never both at once.
