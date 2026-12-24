# Sheets

## Purpose

A sheet is one character, NPC or enemy: the values of a template's field tree, the player's
Dice choices and the player's Section order and pins. Templates are defined in code and served
read-only; the server validates writes, recalculates derived fields and stores a MongoDB
document, while the web client renders any template from its schema, edits only the changed
delta and keeps drafts locally. This file covers the template catalog, sheet
create/read/update/preview, layout and Arrange mode, and the web rendering and edit cycle.

The web edit store checks every number a person writes against the Template's declared `min`/`max`
(attributes 1–30, level 1–20, XP 0–355000, coins and quantities at least 0, and the rest the
Template declares). An out-of-range value stays visible instead of reverting, the field shows
`<label> must be between <min> and <max>` (or the one-sided minimum/maximum copy), `<label> must be a whole number` for a fraction on a field declared `integer`, and `<label> must be one of a, b, c` for a value outside a declared `allowed` list (the Hit Die size: 6, 8, 10, 12), the pending card
repeats the first error and Preview and Save stay disabled until it is fixed. Only paths that were
written are validated, so a Sheet that arrived out of range stays editable and savable until that
field changes. The demo edit store flags the same values, and the server repeats the check on
PATCH, preview and create.

A number field that is not a number (letters) shows `<label> must be a number. The last value was kept.` and goes back to the last value, and an empty field is kept only while it has focus; on leaving it returns to the last value. An empty value never becomes 0 (LGN-627). The rule sits in the numeric control and in the inline numeric edit, so the demo and the real sheet share it.

A current hit point above the maximum is lowered to the maximum (LGN-653). The server does it on save and preview; the real sheet reads the answer (a current value sent above the maximum that came back at it) and the demo applies the same rule on each write and on preview and save. The notice `sheet.hitPoints.capped` (`Current hit points were capped at the maximum, {max}.`) sits on its own line under the hit point readout, is not an error, and never blocks Save or Preview; it describes only the latest write, save or preview. The rule lives in `src/sheet/hit_points_cap.ts`.
A numeric field in a preset row shows sign, minus and plus (44 px each) inside its own box, on hover and on tap or focus, and never covers its label. A steppable field stacks under its label (`data-overflow`, measured in `engine/numeric_fit.ts`) only when its value, with the three 44 px buttons and borders, does not fit the field's width in the row, so ordinary values stay beside the label; at 320 px the three buttons alone do not fit, so the field stacks (LGN-628). In a `bare` fields piece the label is always above, and a steppable field is wide enough for the value beside its three buttons.

## Why

- **Class-agnostic fifth-edition Templates (LGN-382), shipped complete, with a
  separate stat block Template over one class-aware character Template because** SRD 5.2.1
  carries only twelve classes with one subclass each and the engine has no choice field, and a
  creature's proficiency bonus comes from its challenge rating while a Template derives a value
  the same way for every kind it accepts. `fifth_character_v1` "5E Character" (`character`) keeps
  class, subclass, species and background as text, the player enters what they grant, and
  everything the rules derive from the Sheet is derived; `fifth_stat_block_v1` "5E Stat Block"
  (`npc`, `enemy`) derives the proficiency bonus and the XP from the challenge rating, and the code
  sets that rating (not the model): an explicit CR in the concept, otherwise the party level and
  threat tier on the SRD XP budget (LGN-640, see [generation](generation.md)). Both are
  `active` Templates of the `fifth` Game system, and `fifth_character_v1` is the catalog default.
  Both play through the composable
  `fifth_character` and `fifth_stat_block` configs (LGN-417, LGN-418); the character draws every
  5E character surface and the stat block the compact NPC/enemy body. Cost: the player types
  class-granted values, and a Template without a config keeps the generic Section/Row form as its
  whole presentation; the engine capabilities they rely on are live: dice sized by Fields with a
  minimum total, Record lists with derived Record formulas, Reset actions, `min`, `max`, `lookup`,
  numeric flags and the d20-test marking of the Roll modes (LGN-390).
- **Composable presets (LGN-383): one config per Template over a bespoke preset per Template or
  Template-declared presentation roles because** a new Template should cost
  one config instead of about 35 files, while layout stays in the web rather than in the API
  contract. A need no piece covers becomes a new generic piece, and a Template without a
  config plays through the generic Section/Row view, which also draws Record lists, Reset
  actions and Roll modes. Cost: the library must grow generically, and the bespoke `fantasy`
  preset stays a frozen exception.
- **A Template lifecycle (`draft`, `active`, `retired`) over feature flags or registering new
  Templates only at release because** the codebase has no flags and a new Template must merge and be
  playable in local development before it is offered. Every Template declares its state at boot; a
  Draft is listed, fetched and creatable only when the API's `APP_ENV` is `development` (trimmed,
  case-insensitive), and an empty or any other value refuses it, so a process without the variable
  fails closed. A Retired Template leaves the catalog but keeps its existing Sheets, their reads,
  edits, rolls, layouts and duplicates working, and stays fetchable so the web can render them.
  Cost: every creation path checks the state, and nobody can try a Draft in production.
- **Templates as code over a `template` collection because** a template is reviewed content and
  no user-supplied game content may ship; the registry and its DAGs are built once at boot, so a
  read costs neither a query nor a compile. Cost: a template change is a deploy, an incompatible
  change needs a new slug (`fantasy_v1` → `fantasy_v2`), and users cannot author templates.
- **A code-defined Game system registry referenced by id over a field copied onto every Template
  because** the name, compatibility label and notice belong to the system, not to one Template, and
  a Template only chooses it. Boot refuses an unknown id, so a DTO never resolves a system at read
  time. Cost: a new system is a deploy, a Template cannot change its system under the same slug, and
  the notice path is validated twice (backend registry and web decoder) because it is rendered as a
  same-origin link target.
- **Dotted DAG keys with a validated alphabet over raw template keys because** formulas read
  identifiers such as `stats_dexterity` while documents and errors use `stats.dexterity`;
  restricting every segment to `^[A-Za-z][A-Za-z0-9]*$` makes the encodings collision-free.
  Cost: field names cannot contain `_` or `.`, and every template is checked at boot.
- **One read-lock acquisition per recalculation over three separate calls because** validation,
  exclusive normalization and the topological walk must see the same frozen graph, and a
  recursive `RLock` deadlocks once a writer is queued. Cost: a larger critical section, and
  callers must not nest DAG methods that lock.
- **Returning only changed derived fields over the whole sheet because** the client merges a small
  cascade and a no-op update writes nothing derived. Cost: change detection uses a relative
  epsilon (`1e-9 × max(1, |a|, |b|)`), so absolute slack grows with magnitude and integers above
  2^53 are indistinguishable in `float64`; this is unsuitable for exact large values, and a no-op
  PATCH never repairs an already-stale derived value.
- **Numeric 0/1 proxies for exclusive groups over an enum field because** one schema drives the
  formula environment and the single-choice control. Cost: members are numbers, a non-numeric
  member is a 400, and turning the chosen member off does not choose a sibling.
- **An opt-in `flag` marker on a number leaf over a `bool` field because** the generic sheet can
  draw an explicit 0/1 toggle in any path while formulas keep reading a number. Cost: a flag is a
  number with a marker, boot validates that it is an editable number defaulting to 0 or 1, and a
  value other than 0 or 1 is rejected.
- **Record lists as maps keyed by a client-made id over arrays because** the edit path is dotted
  keys and a slice is an opaque leaf, while a map keeps every Record Field on the same flatten and
  validation path and lets one PATCH create, reorder or remove a Record without rewriting the list.
  Cost: the client owns the id format (`r` plus 32 lowercase hex characters), every Record carries a
  reserved numeric `position` (ties order by id), the capacity is a Template constant, and derived
  formulas inside Records compile at boot and evaluate per Record on every save.
- **A compare-and-swap write over a server-side merge or lock because** it is one conditional
  `FindOneAndUpdate` with no lost writes and an honest conflict. Cost: a lost race spends a
  request on a 409, the version stays internal, and the client resends the delta.
- **Declared Reset actions over client-side arithmetic because** a rest may touch several leaves in
  one atomic save, and the server can validate every target against the DAG at boot. Cost: only a
  Template author can add an action, a target is an editable `number` leaf or list Field, and the
  server stores just the last applied request id.
- **Layout as user data on the sheet, with its own endpoint, over template variants or a `data`
  field because** the arrangement belongs to the player, survives devices and never enters the
  flatten/editability/DAG path. Cost: a second write path, a row-key grammar defined twice, and
  readers that tolerate stale keys. Rows pin instead of moving because a table Row owns its
  columns; cost: no arbitrary Row order and no page-level pinned zone.
- **No state library, with per-path subscriptions because** typing in one field must rebuild one
  control, not the whole sheet; `useSyncExternalStore` gives that without a dependency. Cost:
  stores are wired by hand, and the screen subscribes to coarse signals for the footer and marks.
- **A delta for edit, preview and save over a snapshot because** the server owns derived values
  and preview returns the same cascade a save would. Cost: the client tracks edited paths and a
  baseline, and a stale baseline yields a 409.
- **Best-effort local records over a durable offline database because** drafts and layout staging
  must survive a crash without becoming a second source of truth. Cost: no offline open, older
  records are discarded rather than migrated, and every local failure is silent.

## Flows

### Open a sheet

```mermaid
sequenceDiagram
  Player->>Screen: open /sheets/:id
  Screen->>API: GET /sheets/:id
  API-->>Screen: SheetDTO
  Screen->>API: GET /templates/:id
  API-->>Screen: TemplateDTO
  Screen->>Screen: seed edit store, cache, restore draft
```

A sheet created from the New sheet modal or a Campaign dialog is seeded into the `['sheet', id]` query, so opening it makes no
second sheet fetch. A 404 evicts the cached sheet and its drafts; a restored draft is laid over
stored values and filtered to editable leaves.

### Edit → preview → save

```mermaid
sequenceDiagram
  Player->>Store: change a field (copy-on-write, edited path, clear marks)
  Player->>Store: Preview (throttled)
  Store->>API: POST /sheets/:id/preview {data: delta}
  API->>DAG: flatten, validate editable, normalize exclusive, recalc
  API-->>Store: cascade (changed derived only)
  Store->>Store: merge without advancing baseline, mark rows
  Player->>Store: Save (throttled)
  Store->>API: PATCH /sheets/:id {data: delta, dice?: whole block}
  API->>API: FindOneAndUpdate on _id + version, $inc version
  alt version matched
    API-->>Store: cascade
    Store->>Store: merge, advance baseline, clear marks, delete draft
  else version changed
    API-->>Store: 409 CONFLICT, Retry-After: 1
    Store->>API: retry the save (3 attempts in total), backoff and jitter
    Store->>Store: on final failure keep edits pending, show error
  end
```

A new edit clears the preview marks. An offline save or preview writes the pending delta to the
draft immediately; the normal cadence is 60 seconds. A successful save and an applied reset also
replace the cached `['sheet', id]` data with the new baseline, so leaving and reopening a Sheet in
the same session draws the saved values; the screen seeds its edit store once, so that cache write
never resets the open form. A save whose delta carries a non-empty `identity.name` also stores it
as the Sheet's top-level name; the server keeps the previous name when the value is cleared. The
screen writes name, data and Dice to the cache, updates the local library record and invalidates
the owned-sheet and campaign queries, so the library, the campaign list and the linked character
refetch the new name. The list and the legacy single-sheet read order by `updated_at DESC, _id
DESC`, so a freshly imported or saved sheet lands first.

### Rest → reset action

```mermaid
sequenceDiagram
  Player->>API: POST /sheets/:id/resets/:actionId {request_id}
  API->>API: fetch owned sheet, action lookup, replay check or DAG.CalculateReset
  API->>API: FindOneAndUpdate on _id + version, $set data + last request id
  alt version matched
    API-->>Player: 200 cascade including the assigned Fields
  else version changed
    API-->>Player: 409 CONFLICT, Retry-After: 1
    Player->>API: retry with the same request_id
    API-->>Player: 200 current assigned and derived values, no second effect
  end
```

A foreign Sheet and an unknown action are 404 before a malformed request id is 400, all before the
write; a replay of the last applied id never reaches the write. The owner's generic form draws one button per declared action
through `web/src/sheet/reset_actions.tsx`: one request id per tap is reused until that tap
succeeds, so an offline retry or a 409 resends the same id safely, and a 409 first refreshes the
Sheet. The bar is absent from `fantasy_v1`, from read-only campaign views and from Arrange mode.

### Arrange → commit layout

```mermaid
sequenceDiagram
  Player->>Layout: enter Arrange (staged = committed)
  Player->>Layout: drag Sections, toggle Row stars, reset
  Player->>Layout: Done
  alt staged equals committed
    Layout->>Layout: leave Arrange, delete layout draft
  else staged differs
    Layout->>API: PUT /sheets/:id/layout {layout}
    API->>API: validate against Rows, $set layout, $inc layout_version
    API-->>Layout: 200 {layout}
    Layout->>Layout: resolve and update cache, delete layout draft
  end
  Player->>Layout: Cancel / Reset (Cancel discards, Reset stages default)
```

Nothing is sent while staging. A failed `PUT` keeps the staging and shows the mapped copy; `Done`
retries. A pending arrangement counts as unsaved work for the leave guard and `F5`; arranging
never marks values as unsaved and `Ctrl+S` saves nothing.

## Contracts

- **Ad slot on Sheets.** The Sheets list (`sheet/sheets_screen.tsx`, `/sheets`) ends with an `AdSlot` (`catalog` surface, LGN-679) shown only to Free accounts; the sheet screen, dice and Arrange mode never show ads (see web-client Ads).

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
Rows and Sections whose dice are not d20 tests (see [dice](dice.md)). `actions` is omitted when the
Template declares none and is otherwise a list of `{id, label, assignments}`, where each assignment
is `{target, expression, filter?}` (see Reset actions). Sections follow the template's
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

### Content catalog

The Content catalog also holds `challenge.json` (LGN-640, part 1): the XP by challenge rating, the proficiency bonus ranges, the XP budget per character by level, and the per-CR stat bands from the 331 SRD 5.2.1 stat blocks. `LoadChallenge` validates it; `ChallengeRatingForParty` and `ExplicitChallengeRating` choose a CR in code. The rule, the data's source hash and the regeneration steps are in [generation](generation.md) under "SRD challenge rating data and rules (LGN-640)".

The `fifth` Game system also has a versioned Content catalog, distinct from the Template catalog:
the openly licensed names and mechanical data a Template may reference. It lives in
`backend/internal/sheet/catalog`, embeds one JSON file per entity type under
`data/srd-5.2.1+1/`, and is loaded and validated at boot. Version `srd-5.2.1+1` ships the 12
classes, the 12 subclasses, 9 species, 8 lineages, 4 backgrounds, 17 feats, 28 eldritch
invocations, 10 Metamagic options, all 339 spells (levels 0-9) and the equipment catalog (38
weapons, 13 armor, 79 gear and 25 tools); the class, subclass, species and background names in
`game_system.go` derive from it, and `catalog_test.go` checks the counts, ids, levels and
cross-references. A subclass carries its class, its features by level and its always-prepared spells
by class level, with an option for the Circle of the Land spell lists; feature text is not stored.
A species carries its creature type, allowed sizes, speed, traits by level and options (such as the
Draconic Ancestors or Giant Ancestries); a lineage carries its species, traits, spellcasting ability
choices, granted spells with always-prepared/free-cast/swap metadata, an optional device and optional
darkvision, speed or damage resistance. A background carries its three ability scores and the
+2/+1 or +1/+1/+1 increase modes, its Origin feat by id and option (such as Magic Initiate's
Cleric or Wizard list), two skills, a fixed or chosen tool proficiency and the two starting
equipment packages. A feat carries its category, minimum level, prerequisites, repeatable flag,
ability choices/increase and structured mechanics (for example Magic Initiate's spell lists and
spell counts, the Fighting Style conditions, Grappler's benefits and each Epic Boon's benefit);
feat text is not stored. An eldritch invocation carries its Warlock level, prerequisites,
repeatability and mechanics (spell and whether it targets only the caster, damage die/type,
at-will/free cast, numeric bonuses, pact grants and familiar benefits); a Charisma-derived count
carries its explicit minimum. A Metamagic option carries its Sorcery Point cost and mechanics,
including the minimum for a Charisma-derived target or reroll count. Neither stores the feature
paragraph. A spell carries its level, school, class list with the spell level per class, casting
time, optional modes and trigger, range (self, touch, feet or miles), components (V/S/M, plus the
material name, cost in copper pieces and whether it is a minimum, per-item cost, wear requirement
and consumption; multi-component materials carry their own component list with quantity and
per-component consumption), duration with an up-to flag, concentration and ritual. The `classes`
field keeps the per-spell header; where the printed class lists disagree (Phantasmal Force),
`class_list_conflict` records the header and class-list sides. `attack_roll` is present and true
only for the nine damage cantrips that use an attack roll; its absence means false, so invocation
prerequisites can distinguish attacks from saves.
Damage, save, area and scaling are not stored. Every spell, equipment item and feat carries tags
from a closed vocabulary of 22 tags in two axes (10 function and 12 theme), loaded and validated at
boot; each entity has 1-3 function tags and 1-2 theme tags, with no free text and no tag that only
repeats a field. `common` is the exclusive fallback for an entity with no specific theme; it never
combines with another theme. C3 reads only specific themes from a concept; C6 filters spells by
specific themes and fills by function. Common is not a concept or filter theme, and no tag chips or
user tag validation ship in this slice. The `review/tags.txt` sample summarizes the vocabulary,
coverage, common/acid counts, 25 examples and borderline assignments. A test keeps every spell name
cited by the other catalog entities present in `spells.json`. Prepared and granted
spells are stored by SRD name until the spells entity
type supplies ids and the cross-reference. Equipment carries exact costs in copper pieces and weights
in ounces, with a note when a weight applies only to the full container (Waterskin). A weapon carries
its category, kind, damage/type, structured properties (range,
ammunition, versatile, reach, exception), mastery and cost/weight. Armor carries its category, AC
base or shield bonus, Dex cap, Strength, Stealth, don/doff and cost/weight. Gear carries its category,
variants, ammunition bundle quantities/units and pack contents. Tools carry their category, ability,
variants and cost/weight. Magic items, mounts, vehicles and lifestyle expenses are out of scope. A
resource carries either `max_by_level` or
`max_ability`/`max_minimum` (Bardic Inspiration is the Charisma modifier, minimum 1), plus an
explicit `{short_rest, long_rest}` amount (`none`, `one_use` or `all_uses`) and an optional
`limit` (Action Surge is `once_per_turn`). Special recoveries
are separate `recoveries` entries with level, target, trigger, amount, frequency and optional
slot cap, so an exception never replaces the base recharge (Font of Inspiration, Superior
Inspiration, Sorcerous Restoration, Pact Magic, Arcane Recovery). Weapon training restrictions are
explicit objects, not a free-text note. `catalog/review/` keeps the human review sample per entity
type. Later entity types append files to the same version; an incompatible data change starts
`srd-5.2.1+2`. The source, license and per-type provenance live in
[catalog provenance](catalog-provenance.md).

Every catalog entry also draws the Template's `license` (`own`, `cc-by-4.0`, `orc`) as a static
label — `Original`, `CC BY 4.0` or `ORC` — through `web/src/catalog/license_badge.tsx`, at 11 px
uppercase in a pill of `--lg-color-border-strong`; `own` uses the weaker border and
`--lg-color-text-subtle`. The label sits beside the name on the same line and wraps below it when
narrow. The card stays one button and carries no link: its accessible name is
`5E Character, CC BY 4.0`, and the id and the compatibility line are decorative, so the license is
known before the Template opens. The create-sheet dialog adds one line, `License: [label] ·
Read the license`, linking to `/srd` for `cc-by-4.0`, `/legal#orc` for `orc` and `/legal#original`
for `own`. A payload without `license` (an older capture) draws no label.
`Registry.TemplateStatesByGameSystem` returns every Template id of a Game system with its state,
without cloning; Campaign scope resolution filters that list with `Available` so Drafts appear
only in development and Retired Templates always do.

Every web view that draws a Template name draws its notice beside it through
`web/src/catalog/template_name.tsx`: the owner Sheet on the owner screen, the campaign read-only GM and
NPC views, and the generation review. The name reads `5E Character · SRD 5.2.1` (the `·`
separator is copy from `web/src/l10n/strings.ts`, never a literal in the component), and the notice
label is a router link to the Template's same-origin notice path. The link passes through the shell
leave guard, so leaving a Sheet with unsaved work still asks first. A Template without a Game system
draws the previous name markup with no link; `fantasy_v1` views are unchanged, and the catalog, the
create-sheet dialog, navigation, Account and Help never draw the notice. The `/srd` page itself is
not part of the Sheet feature.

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

The inventory and the denylist rules live in [catalog provenance](catalog-provenance.md).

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
event; the client links the Sheet afterwards. See [campaigns](campaigns.md) for the Campaign side.

### Fifth-edition Templates

`fifth_character_v1` and `fifth_stat_block_v1` share every field path below, so a later story
extends a Template without renaming a shared part. Both are `active` Templates of the `fifth` Game
system, carry `identity.name` as their Name leaf, and use the same static Section order: `identity`,
`abilities`, `saves`, `skills`, `exhaustion`, `passive`, `armor`. The character adds `hitDice`,
`spellcasting`, `combat`, `status` and `coins` after `armor`, then its Record Sections `attacks`,
`inventory`, `features`, `spells` and `resources`.

- **Identity** — `identity.name` (text, generatable); `identity.class`, `identity.subclass`,
  `identity.species` and `identity.background` (editable text, capped at 60 like the name,
  character only) are generatable with generation enums, and the subclass enum carries the empty
  option; `identity.level` (1–20, character only) or
  `identity.challengeRating` (0–30, fractional CRs entered as `0.125`, `0.25`, `0.5`) and the
  derived `identity.proficiencyBonus`. The character bonus is `2 + floor((level - 1) / 4)`; the
  stat block bonus is `2 + floor((max(CR, 1) - 1) / 4)`, so CR 0 and every fractional CR give +2.
  `identity.conceptNotes` (text, editable, 600 runes, character only) keeps the concept's role,
  history and cited items outside the fixed equipment package; it complements class, subclass,
  species and background, is written by the builder from `build.conceptNotes` and survives
  export/import with the rest of the data map.
  `identity.jackOfAllTrades` is a numeric 0/1 flag on the character only.
  `identity.size`, `identity.creatureType`, `identity.languages`, `identity.tools`,
  `identity.training` and `identity.pendingChoices` are editable text fields on the character;
  the builder fills them and the accept path keeps them because they are declared in the Template.
  The public landing demo uses `fifthDemoCharacterConfig`, the shared preset without the
  `identity.pendingChoices` field, so the demo stays a finished character while the real sheet
  keeps the choices.
  Known difference: the demo hides `identity.pendingChoices` because it is a finished character;
  the real sheet fills that field only for AI drafts with unresolved choices.
- **Abilities** — `abilities.<ability>.score` is entered (default 10) and
  `abilities.<ability>.mod` is `floor((score - 10) / 2)`.
- **Saves** — `saves.<ability>.prof` (numeric 0/1 flag), `.misc` (entered) and `.total`
  = modifier + prof × proficiency bonus + misc.
- **Skills** — all 18 SRD skills as `skills.<skill>.rank` (entered 0/1/2, never under `config`),
  `.misc` and `.total` = modifier + rank × proficiency bonus + misc. On the character,
  `identity.jackOfAllTrades` adds `floor(PB / 2)` to a rank-0 skill only; expertise (rank 2)
  doubles the bonus and never stacks with the half bonus. The stat block has no such flag.
- **Exhaustion** — `exhaustion.level` (entered 0–6) and the derived `exhaustion.penalty`
  = `-2 × level`. The penalty appears only inside the dice expression of the ability checks,
  saves and skills (`1d20 + @.mod` / `@.total + exhaustion.penalty`); no displayed total and no
  Passive Perception includes it.
- **Passive Perception** — `passive.perception` = 10 + `skills.perception.total` + the exclusive
  choice `perceptionChoice` (`choiceNone` is the default, `choiceAdvantage` +5,
  `choiceDisadvantage` −5). The choice never sets a Roll mode and the Section declares no dice.
- **Armor class** — the exclusive `armorChoice` group with `choiceNone` as the default,
  `choiceLight`, `choiceMedium`, `choiceHeavy`, `choiceBarbarian`, `choiceMonk` and, on the stat
  block, `choiceNatural`; plus `armor.base`, the numeric 0/1 `armor.shield` flag and `armor.misc`.
  `armor.armorClass` is the chosen base: none 10 + Dex, light base + Dex, medium base + min(Dex, 2)
  (a negative Dex still applies), heavy base, Barbarian 10 + Dex + Con, Monk 10 + Dex + Wis,
  natural base + Dex. The Shield adds +2 to every choice, except that a Monk with a Shield drops
  the Wisdom and uses 10 + Dex + 2; `armor.misc` stacks on top. The setup draws `armor.base` only
  while light, medium, heavy or natural armor is chosen, the choices the formula reads it for
  (LGN-600); none, Barbarian and Monk hide it and keep its value for when it applies again.
- **Hit Dice** — character only. `hitDice.primary.size` enters the class Hit Die size (4–12,
  default 8), `hitDice.primary.count` = `max(0, level − the extra counts)`, and each pool enters a
  `spent` behind a derived `remaining` = `max(0, count − spent)`: `hitDice.primary.spent`, and
  `hitDice.d6|d8|d10|d12.spent` for the multiclass `extra` counts (default 0, never generatable).
  Every pool rolls one die plus the Constitution modifier with ` min 1`:
  `1d{hitDice.primary.size} + abilities.constitution.mod min 1` for the primary pool (it reads the
  entered size) and `1d6|d8|d10|d12 + abilities.constitution.mod min 1` for an extra pool. The
  `hitDice` Section is marked as not a d20 test, so no Hit Die Row offers a Roll mode.
- **Spellcasting** — character only. The six `spellcasting.ability<Ability>` leaves are the
  exclusive `spellcastingAbility` group of numeric 0/1 flags; `spellcasting.abilityMod` selects the
  chosen ability's modifier, `spellcasting.attack` = ability modifier + PB and
  `spellcasting.saveDC` = 8 + ability modifier + PB. The spell attack Row rolls
  `1d20 + @ + exhaustion.penalty` and stays a d20 test; the save DC never includes Exhaustion.
  `spellcasting.preparedLimit` enters the prepared-spell limit. Levels 1–9 are `spellcasting.slotN`
  with an entered `total` and `spent` behind `remaining` = `max(0, total − spent)`; Pact Magic is
  `spellcasting.pact` with an entered `count`, `level` and `used` behind
  `remaining` = `max(0, count − used)`. Every spent and used entry stays an editable number leaf so
  a later rest action can zero it.
- **Combat (character)** — `combat.initiative.alert` (numeric 0/1 flag), `.misc` and `.total`
  = Dex mod + Alert × PB + misc; its Row dice is `1d20 + @.total + exhaustion.penalty`, and Jack
  of All Trades never applies. `combat.speed.base` and `.total` = base − 5 × Exhaustion − 10 when
  `armor.choiceHeavy` is chosen and the Strength score is below
  `combat.armorStrengthRequirement` (default 0 means no requirement, and a requirement left on
  other armor is ignored); there is no floor. `combat.hp.base`, `.perLevel`, `.misc`, `.current`
  and `.temp` are entered and `.max` = base + Con mod × level + per-level × level + misc.
  A new character starts with `current` = `max`; on an edit, a sheet that was full follows the new
  maximum, while a damaged sheet keeps its current value (and is clamped if the new maximum is
  lower). An edit that sends `current` explicitly is kept as sent (damage, healing or 0).
  Imported data keeps its current value, including 0. `combat.carryingCapacity` = Strength × 15.
- **Status (character)** — `status.xp` is entered independently of `identity.level`;
  `status.heroicInspiration` is a numeric 0/1 flag; `status.conditions.<condition>` has one
  numeric 0/1 flag for every SRD condition except Exhaustion, each label carrying its rule text;
  `status.deathSaves.successes` and `.failures` are entered 0–3 with the rule text on the Row, and
  the Row dice is `1d20 + exhaustion.penalty` because a death save is a d20 test.
- **Coins (character)** — `coins.cp`, `.sp`, `.ep`, `.gp` and `.pp` are entered, default 0, and
  stay outside the Inventory weight total.
- **Attacks (character Records)** — `attacks.list` (capacity 10) with `name`, the exclusive
  `attackAbility` group `abilityStrength` (the default), `abilityDexterity`, `abilityConstitution`,
  `abilityIntelligence`, `abilityWisdom` and `abilityCharisma`, the numeric 0/1 `proficient` flag,
  `misc`, `damage` (text) and `notes`. The derived `toHit` is the chosen ability modifier +
  `proficient` × PB + `misc`, and `damageBonus` is the chosen ability modifier, so damage adds it
  while its dice stay text; a damage roll button shows the die its formula rolls (`dieShapeFor`, LGN-632). The list Row default is `1d20 + @.toHit + exhaustion.penalty`, and the
  Exhaustion penalty never enters the displayed `toHit`.
- **Inventory (character Records)** — `inventory.items` (capacity 100) with `name`, `quantity`
  (default 1), `weight`, the numeric 0/1 `attuned` flag and `notes`, plus the derived Record
  `lineWeight` = quantity × weight. `inventory.totalWeight` sums those Record values and
  `inventory.attuned` counts the non-zero `attuned` flags; an empty list gives 0, a quantity of 0
  adds nothing, and attunement is shown, never blocked. Coins stay static leaves outside the list,
  so they never enter the total.
  A new row's formula fields that come to 0 (`lineWeight`) show 0 at once on the real sheet and the demo, without recalculating anything else and without being sent on save (LGN-634). In record lists only `notes` and `text` columns are multi-line textareas that start one line tall and grow with their content; other text columns stay single-line inputs. Below 40rem the text columns take the full row width so long names and notes stay readable at 320 px.
- **Features and feats (character Records)** — `features.list` (capacity 50) with `name`, `source`
  and `text`, all text.
- **Spells (character Records)** — `spells.list` (capacity 100) with `name`, `level` (0 for a
  cantrip), the numeric 0/1 `prepared`, `concentration` and `ritual` flags, and `notes`.
- **Resources (character Records)** — `resources.list` (capacity 20) with `name`, `max`, `used` and
  the exclusive `resourceRecharge` group `rechargeShort`, `rechargeLong` and `rechargeNone` (the
  default). The rests zero `used` by recharge kind: the long rest sets it to
  `record_used * record_rechargeNone` and the short rest to
  `record_used * (1 - record_rechargeShort)`.
- **Rests (character)** — two Reset actions. `long_rest` sets `combat.hp.current` to
  `combat.hp.max`, zeroes `spent` in `hitDice.primary` and each `hitDice.d6|d8|d10|d12` pool, in
  every `spellcasting.slot1..slot9` and in `spellcasting.pact.used`, zeroes both
  `status.deathSaves` counters and `used` on every `resources.list` Record whose recharge is short
  or long, and lowers `exhaustion.level` by one with a floor of 0. `short_rest` zeroes
  `spellcasting.pact.used` and `used` on short-recharge Resources only. The list assignments read
  their own Record: `record_used * record_rechargeNone` for the long rest and
  `record_used * (1 - record_rechargeShort)` for the short rest. Every expression reads the stored
  Sheet before the action, and spending a Hit Point Die stays a Roll where the player enters the
  HP gained and the die spent.

- **Generation metadata (5E)** — both Templates declare per-kind prompt guidance; the 5E
  Character text is generated from the declared rules rather than copied values. The character
  asks for an SRD class and, at level 3 or higher, its subclass, an original name, level 1 with 0
  XP when the concept states none, a Hit Point base equal to the Hit Die size and per level half
  the die plus one, and text at most about 300 runes. It also says that experience, mastery, a
  title or flavor never raises the level, that the subclass stays empty below level 3, that
  exactly two save proficiencies are set from the class's two saving throws (listed per class),
  that the proficiency bonus follows the level, and that the sheet stays compact; the stat block
  asks for an SRD or original creature and takes the challenge rating from the concept against a CR scale by party level (LGN-619). The
  `fifth` Game system supplies the brief, the allowed class, subclass, species, background and
  condition names, the two saving throws for each class, and a denylist of product and setting
  terms (including `race`); boot rejects an unknown or unaccepted guidance kind and empty text.
  Record lists carry `MaxRecords`: the character caps attacks at 6, inventory at 20, features and
  feats at 15, spells at 30 and resources at 6; the stat block caps traits, actions, bonus actions,
  reactions and legendary actions at 6 each and resources at 4. A cap is 1–capacity, and 0 means
  no generation cap. The character's class, subclass, species and background leaves use generation
  enums from the allowed names, `identity.level` and `status.xp` prefer their defaults, the Hit Die
  size is generated as one of 6, 8, 10 or 12, and spell slot totals and the Pact Magic count are
  generated with a zero minimum. Its class/subclass rule binds the class, subclass and level paths
  with the subclass available from level 3, and requires the class enum to equal the allowed
  classes in order and the subclass enum to equal the allowed subclasses plus the empty option.
  The save-proficiency rule lists the six `saves.<ability>.prof` flags and requires exactly two on.
  The proficiency-bonus rule declares the `identity.proficiencyBonus` path, base 2 and step 4, and
  the generated guidance turns it into the level bands. Hit points are generated from
  `combat.hp.base` (1–20) and `combat.hp.perLevel` (0–20) on the character, and `hitPoints.count`
  (1–20) and `hitPoints.size` (4–20) on the stat block. Boot rejects a bad enum value or rule
  shape, a class/subclass enum that drifts from the Game system, a save rule that does not ask for
  one to all of its distinct flagged paths, a proficiency rule without a bounded level or number
  path, and a class-save table that does not cover every class with two distinct abilities.

The character's Record Sections use the generic list contract below: one Record Row per
`<list>.<id>`, a flat shape and the per-Record exclusive groups. The Template Section dice are the
three d20 checks only; `attacks.list` carries its own Row default.

The three d20 Sections declare Section dice, not per-Row defaults: `abilities`
`1d20 + @.mod + exhaustion.penalty`, `saves` and `skills` `1d20 + @.total + exhaustion.penalty`.
The character's initiative and death save Rows declare Row dice: `1d20 + @.total +
exhaustion.penalty` and `1d20 + exhaustion.penalty`. Every expression stays inside the
64-character cap. Only the character's `hitDice` Section and the stat block's `hitPoints.maximum`
Row are marked as non-d20 tests. Both Templates use only SRD terms in labels, keys and names.

`fifth_character_v1` plays through the composable config in
`web/src/sheet/preset/compose/configs/fifth_character.ts`, registered in `PRESET_CONFIGS`. The
identity header binds the name and the class subtitle; both stay editable (inside a sheet level of the
trail the name field is portalled into the bar's title, so it is shown once), with no resting
underline, a solid hover/focus underline, a pencil hint on the same hover/focus and a visible
focus ring; one stat-pill row carries class, subclass,
species, background and level, another carries armor class, initiative, speed, proficiency bonus
and Passive Perception; the hit-point track binds `combat.hp.current`, `.max` and `.temp`; the
ability grid, save list and 18-skill list bind their score/modifier, proficiency/total and
rank/total leaves with an explicit `row`, so each roll reads the Exhaustion-penalised Section
expression from its own Row. The conditions piece carries every SRD condition and the Exhaustion
pips (level of 6 with the derived penalty); pips draw death save successes and failures out of 3,
the primary Hit Die and the four extra pools from their `spent` leaves, and the nine spell levels
and Pact Magic from `spent`/`total` and `used`/`count`; Record tables draw attacks, inventory,
features, spells and resources; the Reset bar binds `long_rest` and `short_rest`; and the Roll mode
bar drives the next roll. The wide layout keeps identity, vitals and hit points above four columns
(abilities; saves and skills; status and rest pips; spell slots) with the Record tables below;
the narrow layout flattens the same Sections in reading order. A test decodes the golden with `parseTemplateDetail`
and asserts `configPathErrors` is empty.

`fifth_stat_block_v1` keeps the seven shared Sections as a prefix and appends `experience`,
`hitPoints`, `initiative`, `speed`, `details`, `traits`, `actions`, `bonusActions`, `reactions`,
`legendaryActions` and `resources`; `fifth_character_v1` appends its own Record Sections above.

- **Experience (stat block)** — `experience.xp` is the SRD XP of `identity.challengeRating` by
  `lookup` over the whole table: CR 0 gives 10, the fractional CRs `0.125`, `0.25` and `0.5`
  give 25, 50 and 100, and every whole CR 1–30 gives its table value.
  `experience.zero` (numeric 0/1 flag) makes the XP 0 but is honoured only at CR 0;
  `experience.inLair` (numeric 0/1 flag) replaces the XP with the XP of CR + 1 only when the CR
  is a whole number from 1 to 29, so a fractional CR and CR 30 keep the table value.
- **Hit points (stat block)** — `hitPoints.count` (N, 1–20) and `hitPoints.size` (M, 4–20) are
  entered, `hitPoints.conBonus` = N × Con modifier is derived and
  `hitPoints.maximum` = `floor(N × (M + 1) / 2)` + `hitPoints.conBonus`; `hitPoints.current`
  and `hitPoints.temp` are entered. A new stat block starts with `current` = `maximum`; an edit
  follows the same full/damaged rule as the character, and an explicit `current` edit is kept as
  sent. Import keeps the current value. The
  `hitPoints.maximum` Row rolls
  `{hitPoints.count}d{hitPoints.size} + hitPoints.conBonus` and is marked a non-d20 test, so the
  Roll offers no mode even for d20 dice. The generation accept path sets
  `hitPoints.current` to `hitPoints.maximum` when the model leaves it at zero and keeps an
  entered positive current.
- **Initiative and speed (stat block)** — `initiative.modifier` is a state field the code sets from
  Dexterity (LGN-646): the Dexterity modifier, plus the CR proficiency bonus when a record mentions
  an Initiative bonus. The model does not write it. The derived `initiative.score` = 10 + modifier
  is never imported; its Roll is `1d20 + initiative.modifier + exhaustion.penalty`. The delivered
  check still requires the modifier to equal the Dexterity modifier or Dexterity plus the CR
  proficiency bonus, allowing a special modifier when a record mentions an Initiative bonus. `speed.walk|fly|swim|climb|burrow` are
  entered as printed (walk defaults to 30) and each derived `<speed>Total` is
  `entered > 0 ? entered − 5 × exhaustion.level : 0`, so a printed speed has no floor while an
  unprinted 0 stays 0; the Strength-requirement penalty is character only.
- **Conditions (stat block, LGN-690)** — a top-level `conditions` section holds the 14 SRD conditions of
  the character (`conditions.<key>`, numeric 0/1 flags in the same order). They are never generated.
- **Save DC (stat block, LGN-690)** — `actions.<record>.saveStrength|…|saveCharisma` is an exclusive
  `saveAbility` group of 0/1 choices (none by default) and `saveMisc` is a whole number −20…20. The derived
  `saveDC` = 8 + proficiency bonus + the modifier of the action's `actionAbility` (0 when none) + `saveMisc`,
  and 0 when no save ability is chosen. The proficiency bonus counts whether or not `proficient` is set. The
  save flags and `saveNone` (LGN-691) are generatable, so the model picks one per action; `saveMisc` is not, like
  the to-hit `misc`, which the model never writes. The attack roll and `toHit` are unchanged.
  A Sheet stored before the change has no such leaves and they stay absent in its stored data: a missing `conditions` flag
  reads off (the web counts only a number other than 0 as on), and a missing Record save field is read as its seed in the
  formula environment only (`recordEngineEnv`; a missing member of an exclusive group is 0 when another member is present).
  The Record and the stored data are never rewritten apart from the derived value.
- **Records (stat block)** — `traits`, `bonusActions`, `reactions` and `legendaryActions` are
  name-and-text Record lists. `actions` holds a name, an `actionAbility` exclusive group of
  numeric choices (one per ability), the `proficient` flag, `misc`, a derived
  `toHit` = ability modifier + PB if proficient + misc, damage and notes; its Records roll
  `1d20 + @.toHit + exhaustion.penalty` as a d20 test. The generation accept path rewrites a
  named weapon action's damage to the catalog die (the versatile die when the notes use it) and
  the selected ability modifier; a custom action without an ability selection keeps its text.
  `resources` holds a name, `max`, `used`,
  the derived `remaining` = max − used and a recharge text, so Legendary Resistance, X/Day and
  Recharge 5-6 are entered as printed. `details.resistances|immunities|senses|languages` are
  text. Every Record list holds at most 50 Records.

Both Templates also stay usable end to end through the generic form: every Section draws with
its title, a `flag` leaf draws as a toggle, a skill rank draws as a number entry, each Record list
draws as its table, and the Rows marked not a d20 test offer no Roll mode. The character's Edit
form still draws the Reset action bar with `Long rest` and `Short rest`. Their wire contract is
pinned by
`testdata/templates/fifth_character_v1.json` and `fifth_stat_block_v1.json`, full
`GET /templates/:id` bodies that a Go test compares to the registry's DTO and the web suite
decodes with `parseTemplateDetail`; a DTO change moves the goldens deliberately. Their ids,
names, labels, option and column labels and action labels stay SRD-only.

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

### Sheet DTO and endpoints

`SheetDTO` is `{id, template_id, kind, name, data, layout?, dice, campaign_id?, created_at,
updated_at}`. `kind` is `character`, `npc` or `enemy`. `layout` appears only when set; `dice` is
always present (`{"section": {}, "row": {}}` when empty); `version` and `layout_version` are
never exposed.

| Method and path                     | Body                                            | Success                        |
| ----------------------------------- | ----------------------------------------------- | ------------------------------ |
| `POST /sheets`                      | `{template_id, kind, sheet_name, campaign_id?}` | 201 sheet                      |
| `GET /sheets/owned?kind=character`  | —                                               | 200 array of sheets plus `summary`, most recently updated first |
| `GET /sheets/:id`                   | —                                               | 200 sheet                      |
| `PATCH /sheets/:id`                 | `{data?, dice?}`                                | 200 cascade                    |
| `POST /sheets/:id/preview`          | `{data}`                                        | 200 cascade, no write          |
| `POST /sheets/:id/resets/:actionId` | `{request_id}`                                  | 200 cascade, one write         |
| `PUT /sheets/:id/layout`            | `{layout}`                                      | 200 `{layout}`                 |
| `POST /sheets/:id/duplicate`        | —                                               | 201 sheet (NPC and enemy only) |
| `GET /sheets/:id/export`            | —                                               | 200 self-contained JSON document; `Content-Disposition` attachment |
| `POST /sheets/import`               | the export document                             | 201 created sheet DTO |
| `DELETE /sheets/:id`                | —                                               | 204                            |

Every JSON success is wrapped in `{"data": ...}`. A malformed id is 400; a missing sheet and a
foreign sheet are both 404. Creating a Sheet stores the name trimmed; an empty or whitespace-only
name is 422 `SHEET_NAME_INVALID`. Creating reserves a per-owner, per-kind plan slot and inserts in
one transaction; deleting releases it. Free plans allow 1 character, 2 NPCs and 2 enemies; paid
plans allow 10/50/50. Duplicating a character is 422 `SHEET_KIND_MISMATCH`; exceeding the plan on
create is 409 `SHEET_LIMIT_REACHED` and on duplicate 403 `PLAN_LIMIT_REACHED`.

When the Template declares a `NameLeaf` (the 5E Templates use `identity.name`), the stored
`name` mirrors `TrimSpace(identity.name)`. Creation seeds `identity.name` from the validated
`sheet_name`, so both start equal. A data PATCH with a non-empty `identity.name` updates the stored
name in the same compare-and-swap; a blank or whitespace-only `identity.name` leaves the previous
name untouched. The values path (generation accept) uses a non-empty `identity.name` when present
and otherwise seeds it from `sheet_name`. Duplicate appends ` (copy)` to the copied
`identity.name` and stores the same value as the name; when the result would exceed the
`NameLeaf`'s `max_length`, the base name is truncated so the suffix still fits. A Template without
a `NameLeaf` keeps the creation name and duplicate still appends the suffix to it. Names are always
trimmed, and a name above the `NameLeaf`'s `max_length` is 422 `SHEET_NAME_TOO_LONG`.

### PATCH and preview

`data` is a nested map of editable leaves, flattened to DAG dot-keys. An unknown key or group
prefix is 400 `UNKNOWN_FIELD`; a derived leaf is 400 `INVALID_REQUEST`. A text leaf longer than its
schema `max_length` (counted in runes) is 400 `INVALID_REQUEST`, checked on every PATCH and preview
that carries the leaf; stored text is never re-validated, so a legacy sheet still saves an unrelated
delta. A leaf carrying `flag` accepts only a numeric 0 or 1 on PATCH, preview and create with
values; anything else is 400 `INVALID_REQUEST`. Each touched exclusive group may have at most one
non-zero member in the payload: two is 400,
a non-numeric member is 400, and a member set to zero leaves siblings unchanged.

Numeric limits are checked on the fields a save changes (LGN-639). A number outside the min or max its template declares is 400 `INVALID_REQUEST`, on PATCH, preview, create with values and import, with the message `field '<dot path>' must be between a and b` (or `at least` or `at most`) and details `{field, min, max}` (`min` and `max` only when declared). The 5E Character and 5E Stat Block declare attributes 1 to 30, level 1 to 20, XP 0 to 355000 on the character, and the hit point die count and size. Coins, inventory quantities, resource max and used, hit dice spent, spell slot spent and Pact Magic used must not be negative; the template declares that minimum 0. A field the template does not bound at zero, such as a modifier, still accepts a negative value. Only changed fields are checked: a sheet already out of range still saves an unrelated change. The check sits at the service boundary (PATCH, preview, create with values, import and template preview), not in the template save path that generation assembly shares, so an AI draft keeps an out-of-range value and an accepted draft is created through create with values, which refuses it with the same 400.

LGN-626 adds two rules to the same check. `integer` refuses a fractional value with 400 `INVALID_REQUEST`, message `field '<dot path>' must be a whole number`, details `{field}`. `allowed` refuses a value outside a list, message `field '<dot path>' must be one of a, b, c`, details `{field, allowed}`. The 5E Character uses `allowed` for the primary Hit Die size (6, 8, 10, 12) and `integer` on levels, counts and coins. Choice fields (one of an exclusive group, such as Passive Perception or Armor) and the stat block's choices accept only 0 or 1. LGN-654 marks every bounded number that is a whole number in 5E as `integer`: attribute scores, save and skill modifiers, skill ranks, armor class base and misc, initiative misc, speed, hit point base and per level, experience, death save counts, exhaustion, the horror template's characteristics and skills, and the stat block's hit point dice and speeds. Two stay fractional on purpose: inventory weight (a half-pound item is valid) and the stat block challenge rating (1/8, 1/4 and 1/2 are valid). The limits LGN-626 declares: current and temporary hit points 0 to 1000 (current is capped at the maximum, LGN-653), hit point misc -100 to 500, attack and to-hit misc -20 to 20, inventory weight 0 to 1000 (fractions allowed), quantity 0 to 10000, each coin 0 to 1000000, spell level 0 to 9, spell slot total and spent 0 to 4, Pact Magic count and used 0 to 4, Pact Magic slot level 0 to 5, prepared spell limit 0 to 30, hit dice extra and spent 0 to 20, resource max and used 0 to 50, Heavy armor Strength requirement 0 to 30, stat block initiative modifier -20 to 20. The generation prompt and JSON schema carry the new min and max of the generatable fields (spell slot totals and Pact Magic count), so the character prompt grows; the measured total is recorded in the geneval snapshot.

Hit points follow the same rule in preview and save (LGN-648). For the 5E Character (`combat.hp.current`) and the 5E Stat Block (`hitPoints.current`), a save that does not edit the current value keeps it at the maximum when the sheet was full, lets it fall to a lower maximum, and otherwise keeps it. Save persists that value in the merged sheet; preview returns that current only when the save changes it, so the preview and the PATCH agree on the hit points. The cascade alone does not carry it, which is why preview sets it explicitly. LGN-653: an explicit current above the maximum is set to the maximum (the save and the preview agree), and an explicit current below the maximum is kept. The response of PATCH and preview carries `combat.hp.current` (or `hitPoints.current`) with the saved value whenever the save set it: the client compares it with what it sent, and a different value means the server adjusted it. Import caps a current above the maximum. Only the hit point current is adjusted; a sheet already out of range still saves other fields unchanged (LGN-639).

`dice` is `{"section": {sectionKey: expr | null}, "row": {rowKey: expr | null}}`. A present block
replaces the whole block (an empty block clears it); an absent or `null` block leaves it
untouched. `null` means "no dice", an absent key means "use the template default". The block is
capped at 64 entries, keys must name a Section or Row, expressions must parse, a Row expression
must fit its Row and a Section expression at least one Row. A Row key may be a Record Row
`<list>.<well-formed id>`: it is checked against the list shape and id format without reading Sheet
data, so an id no Record carries any more is kept and does not block the save. Dice-only saves skip
the DAG and return `{"data": {}}`. A body with neither a top-level non-empty `data` nor a `dice`
block is 400. Preview reads `data` only and never writes; the Dice grammar and both implementations
are in [dice](dice.md).

The response is only the changed derived leaves, nested. A PATCH whose values do not change
returns `{}` and recomputes nothing. Sheets nest at most five levels; deeper input is 400.

### Stat block unarmed strike (LGN-617)

- The stat block normalizer fixes an Unarmed Strike to 1d4 (the checker's rule) and keeps the damage type the model wrote. Other actions keep the catalog-or-ability rule. The Nature total follows SRD 5.2.1 (Intelligence); the judge's Wisdom reading of R05 was a judge error, pinned by `stat_block_checker_test.go`.

### Record lists

A Template list declares a Record shape, a label, a display column order and a required capacity
(1–200). The list path is at most three segments, so a Record Field path (`<list>.<id>.<field>`)
never exceeds the five-level limit. The shape is flat: only leaves, using the normal leaf schema,
with the normal key rules; `position` is reserved, and a nested list or group fails boot. Flags and
`max_length` apply inside a Record exactly as on a static leaf.

The stored shape is always a map keyed by Record id, never an array:
`{"inventory": {"items": {"r<32 hex>": {"name": "Rope", "quantity": 1, "position": 0}}}}`. The
client creates the id as `r` followed by 32 lowercase hex characters (a UUID without hyphens); it is
not a `Sheet`-style server entity id and is never validated with `idgen`. A new Sheet seeds every
list as `{}`. Each Record carries the reserved numeric `position`; readers order Records by
`position` and, on a tie, by id. The server stores the value and never sorts or rewrites the map.

A Record is one Row, keyed `<list>.<id>`; its Fields are `<list>.<id>.<field>`. The Row key and its
Section (the first list-path segment) are decided from the Template and the id format alone, never
by reading Sheet data, so a pin or dice override for an id that no longer exists is still a
well-formed key. The shape decides what `@.<field>` means inside that Row: only a numeric shape
leaf fits, and `position` is not a Field. A list is one declaration for its Records: `dice` is the
Row default and `not_d20` the marking for every Record. A Section dice override or default fits
when it fits at least one static Row or one Record shape of the Section, including an empty list.

`PATCH /sheets/:id` and `POST /sheets/:id/preview` accept the same nested `data`; a key under a list
path is split out before the DAG runs:

- writing any shaped Field under a new id creates the Record, seeded from the shape (leaf defaults
  and the position after the current maximum), then applies the Fields;
- writing `<list>.<id>.position` moves the Record; the value must be numeric;
- `null` at `<list>.<id>` removes the Record; removing an absent id is a no-op, and a removal wins
  over a Field write to the same id in one PATCH (so a client cannot resurrect it in the same
  request);
- capacity is checked on the merged list, not on the delta, so removing one Record while adding
  another at capacity is allowed and one Record over capacity is 400;
- an empty list (`{}`), including one just cleared to empty, accepts a new Record.

Unknown Fields in a shape are 400 `UNKNOWN_FIELD`; a malformed id, a derived or non-editable shape
Field, a `null` Field value, a non-numeric `position`, a `flag` value other than 0 or 1, text over
`max_length`, two non-zero exclusive members in one Record and an over-capacity list are 400
`INVALID_REQUEST`. The response is the derived cascade: adding, editing or removing a Record
returns the Record's derived values under its id, and any aggregate they change; a save that changes
nothing derived answers `{}`.

### Record formulas and aggregates

A derived shape Field is declared like any other derived leaf, but its formula runs once per Record
and reads its own Record as `record_<field>`; the Sheet is read through the normal static keys, and
`record` is only a reserved top-level key (a top-level field of that name fails boot), never a
formula input, so a `record.<field>` read fails boot. Every own-Record dependency is a one-segment `depends_on` path (a
shape field name, or a top-level static field name); every Sheet dependency is its dotted path.
Boot rejects a missing shape field, a missing static path, an undeclared `record_<field>` read and a
cycle that crosses a Record and an aggregate, because the Record and aggregate nodes join one
topological sort. `position` is not a formula input.

An exclusive group in a shape behaves per Record: two non-zero members in one Record are 400, a
chosen member clears its siblings in that Record, and two Records may choose different members. A
Record's derived values are recomputed whenever any Record Field, `position` change, removal or any
Sheet Field it reads changes; the cascade carries them nested as
`{"inventory": {"items": {"r<id>": {"derivedTotal": 6}}}}`.

A Sheet-level aggregate is a derived number leaf declaring `{list, field, op}`, with `op` `sum` or
`count` (count counts non-zero values). It reads the Record Field of every Record in the list —
editable or derived — may feed another formula, and joins the same cascade. The dependency on
`<list>.<field>` is implicit, an empty or missing list gives 0, and the values are summed as stored
(non-numeric or missing values count as 0, and `count` ignores zero).

### Reset actions

A Template may declare named Reset actions; nothing about them is stored on the Template collection
because templates are code. `actions` in the DTO is the ordered list of `{id, label, assignments}`,
and an assignment is `{target, expression, filter?}`. The action `id` is a slug
(`^[a-z][a-z0-9_]*$`) and is unique within the Template.

`target` is an editable `number` leaf (`level`) or a list Field written as `<list>.<field>`
(`inventory.items.quantity`). A static target is rejected at boot when it is unknown, derived or
not editable; a list target is rejected when the field is absent from the shape, derived or not
editable. `filter` is optional and only valid on a list target: it names a numeric shape Field, and
only Records whose value is non-zero receive the assignment. An expression that does not compile —
for its static environment or, on a list target, for one that exposes only the declared
`record_<field>` reads — fails boot, as does a filter on a static target, an unknown filter Field, a
text filter and a duplicate id. `fantasy_v1` declares none, so its DTO has no `actions` key.

`POST /sheets/:id/resets/:actionId` takes `{"request_id": "<uuid>"}` and is owner only. Every
expression is evaluated against the Sheet as stored before the action, so two assignments in one
action never see each other's result; a list assignment is evaluated per matching Record. The
assigned values, the recalculated Record and aggregate values and the derived cascade are written in
one compare-and-swap `data` save under one `version`, with `updated_at`; the response is the assigned
Fields plus the derived cascade. A lost race is the usual 409 `CONFLICT` with `Retry-After: 1`.

The `request_id` is a canonical UUID (any version) and is required. The Sheet stores the last applied
id: replaying it answers 200 with the current stored values of every path the action assigns (for a
list target, that Field in every Record) plus every derived value, and writes nothing and emits no
event, so a retried rest never applies twice and merging the response into a client baseline is
idempotent; a different id is a new rest. A foreign or missing Sheet is 404 before anything else, an
unknown action is 404 before a malformed or missing request id, and a malformed or missing request id
is 400 `INVALID_REQUEST`. An action whose assignments change nothing still writes the request id and
answers 200 with the assigned values. The `sheet.updated` event lists the assigned target paths that
actually changed, flat, in sorted order.

### Layout

Body: `{"layout": {"section_order": [...], "pinned": [...]}}`; `{"layout": null}` or empty lists
reset it to none. The write is a full replacement and idempotent. An order equal to the
template's is stored as given when sent; the web sends only the lists that deviate and `null`
when none does. A partial list is valid: missing Sections fall back to template order, stale keys
are ignored on read, an unknown Section or pin is 400, and a duplicate within one list is 400. A
pin may be a static Row key or a Record Row `<list>.<well-formed id>`; the Record key is checked
against the Template shape and id format, so it saves without reading Sheet data and a key left by
a removed Record does not block a later save. Pins never reorder Rows across Sections: a pinned Row
is drawn at the top of its own Section in pin order. `PUT` does not touch `version` or
`updated_at`, so it never conflicts with a save.

### Row-key grammar (backend and web)

A Row key is derived only from the template:

- lone leaf → dotted path (`stats.dexterity`)
- group with a resolvable `columns` child → its path (`skills.acrobatics`); its columns and any
  exclusive members below it are not Rows
- editable leaves sharing a non-empty `exclusive_group` in one Section → `<parent path>#<group id>`
  (`config#armorClassAbility`); a one-member group stays a lone leaf
- one Record of a list → `<list path>.<id>` (`inventory.items.r<32 hex>`); the list path alone and
  any Field below the Record are not Rows, and a malformed id is no Row

Sections follow `SectionOrder`; children follow their declared `Order`, then alphabetical; a
Section with no leaf is omitted unless it declares a list. The backend definition is
`template.SectionRowKeys` for static Rows plus `template.IsRowKey`/`template.ParseRecordRowKey` for
Record Rows; the web definition is `buildRows`/`rowKey` in `web/src/engine/field_grouping.ts` plus
`isRowKey`/`parseRecordRowKey` in `web/src/engine/row_identity.ts`. They must change together. A
pinned key must be one of these Rows.

### Optimistic locking

`version` counts saved value and Dice changes. The CAS filter is `_id` + expected version, where
expected 0 matches a missing field as well as 0 (pre-versioning sheets). A match `$set`s `data`
when the save carries a delta, `dice` when it carries a block, and `updated_at`, then `$inc`s
`version`. A mismatch is 409 `CONFLICT` with `Retry-After: 1`; the service does not retry. The web
treats 409 as retryable: up to three attempts, exponential backoff with jitter, never shorter
than the hint, capped at five seconds, then the footer keeps the edits and shows the conflict
copy. Because the version is hidden, two open tabs find a conflict only on save.

### Errors

| Code                  | Status | Raised when                                                                                                                                                                                                                                                                                                                                                                                                                           |
| --------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `INVALID_JSON`        | 400    | malformed body, wrong value type, unknown body key                                                                                                                                                                                                                                                                                                                                                                                    |
| `INVALID_REQUEST`     | 400    | non-editable field, text longer than its `max_length`, invalid layout or dice, exclusive conflict or non-numeric member, nesting too deep, nothing to update, invalid kind or template/kind mismatch on create, malformed sheet id, malformed Record id, non-numeric Record `position`, over-capacity list, invalid Record field value, missing or malformed Reset `request_id`, or a Template whose lifecycle state refuses the path |
| `UNKNOWN_FIELD`       | 400    | data key or group prefix absent from the DAG, or a Record Field absent from its shape                                                                                                                                                                                                                                                                                                                                                 |
| `NOT_FOUND`           | 404    | sheet or template missing, including a foreign sheet; unknown Reset action                                                                                                                                                                                                                                                                                                                                                            |
| `CONFLICT`            | 409    | value/Dice save lost the version race; `Retry-After: 1`                                                                                                                                                                                                                                                                                                                                                                               |
| `SHEET_LIMIT_REACHED` | 409    | create would exceed the plan; details carry `kind` and `limit`                                                                                                                                                                                                                                                                                                                                                                        |
| `PLAN_LIMIT_REACHED`  | 403    | duplicate would exceed the plan                                                                                                                                                                                                                                                                                                                                                                                                       |
| `SHEET_KIND_MISMATCH` | 422    | duplicate of a character sheet                                                                                                                                                                                                                                                                                                                                                                                                        |
| `SHEET_NAME_INVALID`  | 422    | blank or whitespace-only name on Sheet create or generation accept                                                                                                                                                                                                                                                                                                                                                                     |
| `SHEET_NAME_TOO_LONG` | 422    | name above the `NameLeaf` max_length; details carry `max_length`                                                                                                                                                                                                                                                                                                                                                                      |
| `RATE_LIMITED`        | 429    | shared per-user budget (`USER_RATE_LIMIT_*`, 80 per minute)                                                                                                                                                                                                                                                                                                                                                                           |

### Record lists in the generic form

A Template list draws in the generic form as one table inside its Section: a header naming the
columns, then one Row per Record keyed `<list>.<id>`, ordered by the stored `position` and then the
id. The columns are the list's declared `columns` first and any remaining shape Field after them;
an exclusive group collapses into one choice cell, a `flag` leaf draws the toggle, and a derived
shape Field draws the read-only readout. Cells edit `<list>.<id>.<field>` through the usual draft,
Preview and Save cycle. A Record keeps its Row key, so it is pinned, revealed and rolled like any
other Row; the list's `dice`/`not_d20` declaration gives every Record its Row default and d20-test
marking.

Add appends a Record: the client makes the id (`r` plus 32 lowercase hex characters), seeds every
editable shape Field and writes the next `position`, all inside the pending delta. The button is
disabled with the reason `At capacity (N of M).` once the list is full. Remove writes `null` at
`<list>.<id>`; Move up and Move down rewrite the positions of the two Records. All three are real
buttons reachable from the keyboard. Focus lands on the new Record's first cell after Add, on the
next (or previous) Record's first cell after Remove, and on the moved Row's action after a move; one
polite live region announces the add, the removal and the new position. The edit store owns these
operations (`addRecord`, `removeRecord`, `moveRecord`), and its draft filter accepts Record Field,
`position` and removal paths, so a restored draft keeps added Records, a Discard restores removed
ones and drops added ones, and a 409 keeps the whole pending list.

Without the record seam the same table is drawn with no Add, Move or Remove control and, when empty, says `No records yet.`. The Campaign GM
sheet draws the same columns through `ReadOnlyRecordTable` as plain values with no input or action,
and the generation review reuses the data-mode form.

### Reset actions in the generic form

The owner's generic form draws one `outline` button per declared action, in Template order, in a
`role="group"` bar above the Sections. The bar is not drawn when the Template declares no action
(`fantasy_v1`), in a read-only view or in Arrange mode. Each tap mints one request id
(`crypto.randomUUID`) and keeps it until that tap succeeds: a retry after a network failure reuses it,
and a 409 offers `Refresh and retry`, which refetches the Sheet and then resends the same id, so the
server's replay check makes a retried rest safe. Every button is disabled — still focusable, with the
reason linked through `aria-describedby` — while the draft has unsaved values, while a save or preview
is in flight and while a reset is running. On success the returned cascade is merged into the Sheet in
the query cache; the edit store is reseeded from it, so both its baseline and the local cached Sheet
take the cascade without marking the Sheet unsaved. One polite live region announces `<label> applied`.
A failure shows the mapped copy (muted for offline) and one retry control.

### Sheet presentation

A sheet has one layout: every editable value is edited where it is drawn and every derived value is
read-only. A preset sheet opens locked; the header `Edit sheet` / `Done editing` button (an outline button, LGN-632) unlocks the
build values in place, without moving anything. A campaign read-only view uses the same preset with
the provider's `readOnly` flag and a no-op edit store: pip, condition and hit point controls render
as static values, the XP panel, reset and roll mode bars are absent, every roll target is a plain
value, and no pending card is drawn; a generic Template uses `SheetForm` data mode. Values stay
focusable and copyable. The owner header and the campaign read-only header carry one `Campaign`
button driven by `GET /sheets/:id/campaigns`: one active Campaign opens `/campaigns/:id` directly,
two or more open a dialog listing each name and `campaigns.role*` role, and none, a hidden sheet
(404) or a failed read draw no button. While locked, current and temporary hit points,
Damage and Heal, every pip track, conditions, the Record columns a piece lists as `playColumns`,
rolls and rests stay live. The lock is screen state: it is never stored or sent, and pending edits
survive it. While locked, a text or number build value is a read-only input with `aria-readonly`
(focusable, selectable and copyable) drawn without the edit-mode box: no border or raised fill, and
the text colour and placeholder stay the locked ones; a toggle stays disabled because a checkbox
has no read-only state. The generic form has no lock. A Template id with a preset draws the preset body; every other
Template (including the retired `fantasy_v1`) draws the generic form. The preset registry maps a
template id to a header component and ordered section slots, so later gameplay surfaces are additions
to the preset rather than branches in the screen.
The composable library (`preset/compose/`) is the generic half of that registry. One data-only
`PresetConfig` per Template carries its `templateId`, an identity `header` binding (the name Field
path and an optional subtitle Field path), an ordered `pieces` list and the same `layout` /
`narrowLayout` blocks as a `SheetPreset`; `presetFromConfig` marks its column blocks
with `columnsClassName`, so the compose configs lay out with
`repeat(auto-fit, minmax(20rem, 1fr))`. A piece carries a
stable `key`, a `kind` and its Field-path bindings, and holds no React, no strings and no
per-Template code. The fourteen kinds are:

- `statPills` — one labelled pill per bound leaf, passed through `RollableValue` (a Row without
  dice stays plain text); an optional `row` names the Row whose dice the pill reads. On a phone the
  pills sit on a six-track grid, three per row, and a short last row splits its width evenly.
- `spellSlots` — one titled group (`Spell slots`) holding a compact pip row per bound spell-slot
  level (`Level N`, drawn only while its total is above zero) plus an optional pact row under its
  schema label, and the note `Higher levels appear as you gain them.` while the highest bound level
  has no slots; a sheet with no slot at all draws no row.
- `pips` — the `count` leaf filled out of a `max` leaf path or a fixed number; each pip is a
  pressed toggle that commits through `usePresetCommit` and is named for what it does (a filled
  pip offers to clear to its own index minus one), and a zero maximum draws nothing. A track shows
  its filled count, and may declare a group `heading`, a short visible `label` (accessible names keep
  the field label) and `critical`; a track draws at most 40 pips, so a nonsensical maximum cannot
  freeze or blank the page.
- `abilityGrid` — one cell per bound `score`/`modifier` pair, the signed modifier rolled inside an
  accent ring and the score edited through the boxed `InlineEdit`, so the roll target and the edit
  target never look alike.
- `saveList` — one row per bound `proficiency`/`total` pair, its flag a pressed toggle that
  commits `0`/`1` and its signed total rolled; the group header names the list and carries the
  filled-dot `Proficient` legend, and the toggle's accessible name states `Proficient` or
  `Not proficient`.
- `skillList` — one row per bound `rank`/`total` pair plus an optional literal `ability` tag; the
  `0..max` rank is a segmented pill control (one segment per rank, filled in accent) (a `max` leaf path or fixed number) that cycles and wraps, and
  the signed total rolls. Its header names the list and explains the filled-dot `Proficient` and
  two-dot `Expertise` marks (expertise only when the ceiling is at least two), and the rank
  control's accessible name states the same meaning.
- `hitPoints` — the bound `current`, `max` and optional `temp` leaves, one row of quick changes
  (−5, −1, +1, +5, each applied at once and undoable), a meter and a labelled `Amount` entry; Damage
  lets the temp leaf absorb first and floors the current at zero, Heal clamps to the maximum and
  never lowers a current already at or above it (a zero maximum heals nothing), and a derived maximum
  stays read-only. Damage and Heal stay disabled until the amount parses as a positive whole number.
  When the piece declares `downNotice` and the current value is zero under a positive maximum, the
  card turns to the danger tone, a polite status line says so, and `critical` pip tracks follow.
- `conditions` — numeric flags as toggle chips that commit `0`/`1` (the part before the first
  colon stays the chip, the rest is its accessible description), under a `Conditions` heading
  whose `Show all` / `Show active only` toggle (`aria-expanded`) starts collapsed: only active
  chips render (inactive ones are `hidden`), with `No active conditions` when none is on plus an optional exhaustion track
  (`level`, a fixed or bound `max`, an optional derived `penalty`) that reuses the pips.
- `recordTable` — a bound Record list's chosen `columns` as editable `SheetFieldControl` cells
  plus Add, Move up/down (focus follows the moved Record and a live region announces the position;
  drawn only when the store can move and there are two or more Records) and an icon-only Remove
  named for the Record through the edit store's list operations (each guarded by the store method it
  needs), a visible level-2 heading with the list label, one shared column header per run of
  Records aligned to the cells by a grid template the table publishes as `--lg-record-template`
  (text fields take two shares, selects 1.25 with an 8.5rem floor, numbers and toggles one with a
  6.5rem floor) with the per-cell labels returning only
  on a phone, a d20 `RollableValue` on the To hit value when the piece names its `nameColumn`,
  `rollColumn` and `damageColumn` and the list declares Row dice (its accessible name carries the
  attack name and modifier), a damage cell that holds a dice expression drawn as its own damage
  roll, otherwise a `RollableValue` on the Record Row when the list declares Row default dice, and
  the shared empty and at-capacity copy. Every cell subscribes to its own path.
- `resetBar` — `ResetActions` for its bound action ids over the provider's reset binding (the same
  run, apply and refresh callbacks as the generic form, so there is no new request path).
- `rollMode` — a provider-held Normal / Advantage / Disadvantage choice that the next d20
  `RollableValue` roll applies and consumes, then returns to Normal; a non-d20 roll, an explicit
  Shift/Alt click, a dialog choice or a `not_d20` Row leaves it alone. It writes nothing to the
  Sheet.
- `xpBar` — the bound `level` and `xp` leaves as a progress bar between the level floor and the next
  threshold, with the floor-to-threshold total, a Gain XP form, Set XP through `InlineEdit` while
  editing, and `Level up to N?` at the threshold; level 20 fills the bar and offers no next level.
  On a locked sheet Gain XP and Level up stay live, like the other play actions.
- `fields` — a closed `details` disclosure of bound leaves drawn with the engine controls
  (`SheetFieldControl`, and one native select per exclusive group); derived leaves read as readouts
  and the title row may show one derived `summary` value. It is the home of every editable leaf no
  other piece draws (identity, armor, movement, hit-point and spellcasting setup, misc bonuses,
  passive choice, coins). An entry may carry `showWhen`, a list of choice flags: the row is drawn
  only while one of them is on, and it subscribes to those paths so a choice change redraws it at
  once. An entry marked `multiline` leaves the grid for a full-width band under it: a textarea
  that grows with its lines while editing, and read-only text that keeps its line breaks in play.
  On a locked sheet every text leaf of this piece is drawn as wrapping read-only text (with the
  quiet `—` mark when empty, still named `<label>: Not set` for assistive tech) instead of a
  one-line input, so a long value stays readable instead of being clipped. Every read-only text
  input or textarea (`SheetFieldControl` without `onChanged`) uses the same `—` placeholder;
  editable ones keep `Not set`.
- `diceFormulas` — a closed disclosure that, once open, draws the generic form with no value
  control, only the Row and Section dice actions, so a formula is edited or rolled without a mode.
- `textFields` — bound text leaves with their original label, an inline text edit that commits
  through `usePresetCommit`, and the shared inline add copy when the value is blank.

`presetFromConfig(config)` turns a config into the existing `SheetPreset` shape, so
`PresetPlayView` draws it unchanged: the header becomes `Header`, each piece becomes one `sections`
entry in its listed order, and the optional blocks pass through. A piece component reads values
only through `usePresetValue` / `usePresetLabel` / `usePresetCommit` (`preset_context.tsx`); the
Record table additionally reads its list membership from the store's ordered Records, while every
cell still subscribes to its own path.
Missing values draw the shared empty copy and offer no roll. The score pieces keep their rolls on
`RollableValue`, bind the Section whose dice they read (`section`) instead of deriving it from the
row, and take an optional `row` for a Section expression that reads its Row's columns (`@.mod`,
`@.total`), falling back to the bound leaf path; `compose/scores_data.ts` holds the pure signed
formatting, integer score parse, proficiency toggle and clamped rank helpers, and
`compose/hit_points.ts` the hit-point math.

`registry.ts` keeps `PRESET_CONFIGS` and resolves a Template id through `presetFor`; the registry
holds `fifthCharacterConfig`, `fifthStatBlockConfig` and `horrorConfig`, and a Template with no
registered config opens the generic form.
`configPathErrors(config, template)` is pure: it collects every header and piece binding and
reports the paths absent from the Template's `buildSections(template.fields)` leaves, Record list
paths and their column names, a score piece's `section` that names no Template Section, a `row`
that is not a real Row key (a leaf path is refused), a `layout` / `narrowLayout` key that names
no piece, and a Reset bar action id.
`web/src/test/preset_fixtures.tsx` builds the Template-agnostic Template, Sheet, edit store, Dice
context and `PresetProvider` wrapper every piece test reuses, and the piece suites name no 5E or
fantasy id; `preset_config_paths.test.ts` covers the path validation, the piece suites cover each
kind, and `preset_fifth_a11y.test.tsx` sweeps both 5E configs for accessible names, Tab order,
Enter/Space operation and the reduced-motion CSS block.

The `fifth_character_v1` config (`compose/configs/fifth_character.ts`) and the
`fifth_stat_block_v1` config (`compose/configs/fifth_stat_block.ts`) are the two Fifth-edition
data-only presets, described under Fifth-edition Templates. The third is `horror_v1`
(`compose/configs/horror.ts`), described under the horror Template: its skills and weapons pieces are
the only ones that roll an explicit `1d100`, and `compose/brp.ts` holds its pure outcome and damage
bonus rules. Together the pieces bind every editable leaf of their Template, and none needs
per-Template React.

Every rollable total shares one affordance through `rollable_value.tsx`: text
colour, a dashed underline and an accent fill on hover or focus, while every typeable value is a
bordered box. A d20 rollable takes the roll mode: Shift-click rolls with advantage, Alt-click with
disadvantage (Shift wins), and a long press, the Context Menu key or Shift+F10 opens a dialog with
Normal, Advantage and Disadvantage. A Row or Section the Template marks `not_d20` offers no mode.

Preset edits go through the same edit store (`setPath`), so Preview, Save, the draft cadence and
both guards behave exactly as in the generic form. The header holds one action group (`Duplicate`
for an NPC or enemy, `Help`, and `Arrange` on the generic form only: a layout orders the generic
form, so a preset sheet has no Arrange mode or pins). The reusable inline-edit control (`inline_edit.tsx`)
opens on click or Enter, commits on Enter or blur, cancels on Escape, writes one dotted path and
shows `Add <label>` while the value is empty; its accessible name is the template's field label,
an optional display node can replace the shown value and an optional `editLabel` names the trigger
separately. On one column (`max-width: 40rem`, the single exported `NARROW_QUERY` that
every preset CSS media query matches) the same control keeps its trigger and
opens a bottom-sheet `Dialog` instead, portalled to the document body: the input takes `type` and `inputMode` from the field schema
(`number`/`numeric` for numbers), Enter commits, and Escape or the close button cancels without
writing. The narrow check reads `matchMedia` through `useNarrowViewport`; a browser without it edits
inline. The hit points bar animates its width and the roll toast animates in, and
every one of those animations is switched off under `prefers-reduced-motion`; on a phone the roll
toast is flush with the bottom edge. The roll result floats above the current bottom surface: the
sticky footer on the generic form, or the pending bar on a preset, which carries the same floor
marker as the footer. A panel already open lifts or drops when that surface appears or disappears, through the
floor observer, so the bar never covers the total, the parts or the `role="status"` announcement.
The panel keeps the last three rolls of the session (`dice_history.ts`, `rememberRoll`), newest
first: a fourth roll evicts the oldest, only the newest is announced through the one polite live
region, and its × or Escape clears the whole history. The history is in memory only, so a reload
starts empty. A roll made with a mode names `Advantage` or `Disadvantage` beside its total, lists
every thrown d20 with the kept one in text colour and the dropped one struck through, and announces
the newest as `<label> rolled <total> with advantage` (or `with disadvantage`).

Every inline edit and rollable value keeps its label first and appends the visible value to its
accessible name when the name does not already contain it as a whole token
(`nameWithVisibleText` in `web/src/sheet/inline_edit.tsx`: `Strength, 12`, `Roll Initiative, d20,
0`), so voice control can target what is on screen (WCAG 2.5.3). Compose group and table titles
render through `GroupTitle`, at h2 by default and h3 under the `/demo` page's h2 character heading
(`PresetProvider` `groupHeadingLevel`). The temporary hit
points value and each ability score keep at least a 40px hit area (44px on a coarse pointer).

The 5E Character header names `rollMode` as its `trailing` piece: the adapter draws that piece at
the far end of the identity header (wrapping under the name on a phone) as a pill segmented
control, and leaves it out of the body sections. Its `narrowLayout` opens on hit points, the death-save and hit-dice pips and the conditions, then the
vitals, the three setup disclosures, identity and the rest, so the phone's first screen carries the
table-play controls. On wide screens identity comes first, then a wide column with the vitals above
hit points beside a bordered column with the pips and conditions, then the armor, movement and
hit-point setup disclosures at full width, and two columns with abilities and saving throws beside
skills. On every width the Spell slots group
sits directly above the Spells table. Pips drawn as
their own section are compact rows (label then marks, start-aligned, a hairline under each) and
consecutive pip sections drop the column gap between them.

The landing demo (`web/src/landing/fifth_demo_sheet.tsx`) reuses the same preset components and the
`SheetEditStore` interface without the sheet screen: `demo_provider.tsx` builds the real Dice
context, `demo_store.ts` keeps the sample in memory, and `template_derivation.ts` evaluates the
demo Template's own formulas after every write. The demo Template and Sheet come from the
invented level 3 Cleric in `fifth_demo_character.ts` decoded from the `fifth_character_v1` golden,
so the sample derives the same values the server Template does. `fifth_demo_sheet.tsx` is a separate lazy module and `/demo` is its only route. It makes no
API or auth call and resets on every mount; it supplies no reset binding, so no Reset bar is drawn.
Given a `pendingAction`, it wraps the sheet in `PendingCardOverrideProvider`
(`pending_card.tsx`): the pending card keeps Discard and Preview and replaces Save with that action
and `not saved yet` with the override note, so the demo never offers a save it cannot keep (LGN-636).

Any unsaved value or Dice edit on a preset floats the pending-changes bar (`pending_card.tsx`, fed by the pure
`pending_changes.ts`): the only save surface of a preset sheet, which draws no footer.
It is a compact pop-up: a toggle showing the change count and `not saved yet`, with Discard,
Preview and Save wired to the same edit store; opening the toggle lists each changed field as
`<label> <old> → <new>`. The bar clears the phone home indicator
(`viewport-fit=cover` plus `env(safe-area-inset-bottom)`); while it is shown it marks the Play root
with `lg-preset--pending-card` and publishes `--lg-pending-card-space` (its measured height plus its
distance from the viewport bottom), which the root turns into bottom padding where the bar is fixed,
so the last content scrolls fully above it; it also publishes `--lg-pending-card-floor` (height plus
distance) on the body. On a phone the bar sits at the top of the preset in normal flow and sticks to
the top while the sheet scrolls, and the root drops the bottom padding, so the bar covers no sheet
action at the start of the page; a saved-only bar keeps the floating placement at the bottom edge.
While a preset sheet has unsaved edits, its header actions carry an empty chat slot; on a phone the
Campaign chat entry moves there with its unread badge instead of floating over the sheet, so the
entry covers no action while keeping its label, focus ring and dialog trigger. Hiding the bar
removes the slot and returns the floating button. On `/demo` the phone card also stacks above
the sticky sign-up bar instead of covering it. Its actions
are `--lg-size-control` tall on a phone, it slides in unless `prefers-reduced-motion` asks it not
to, and one polite, debounced live region announces the change summary once typing settles instead
of on every committed edit. Escape never discards pending edits; `Ctrl+S`/`Cmd+S` saves. The bar appears while a value or a Dice formula differs from the saved baseline and hides on Save
or Discard, or when every edit is reverted; a failed save or preview keeps it and shows the mapped
failure copy. A successful save, from the card's Save button or `Ctrl+S`/`Cmd+S`, shows a brief `Saved` status in
the same polite region; the button path also moves focus to the header's Edit sheet / Done editing
button, so the card can disappear without dropping focus to the page body, while the shortcut keeps
the caret in the field. The status clears after two seconds or on the next edit. The generic footer
reads the same signal for its `Saved` label and announces it in its own polite live region, cleared
with the label; the card and the footer never mount together, so one save produces one announcement. The bar is also the roll result's floor: the result panel sits fully above it and moves
with it; it takes the side of the bar with more room (above, or below when the bar sticks to the top) and never covers the bar's actions; it is capped to that room and scrolls inside itself (LGN-638, `e2e/dice_panel_mobile.spec.ts`). Dice changes are summarised as one `Dice formulas changed` line. A field reverted to its old
value while a save is in flight stays pending after that save resolves.

### Web local records

IndexedDB database `legnaris-sheets` (`SCHEMA_VERSION` 3) with stores `sheets`, `drafts` and
`layoutDrafts`. Every record is an envelope `{schemaVersion, id, ...}`; a different version or id
reads as missing rather than being migrated. The draft holds only the pending editable delta plus
the whole Dice block, never a credential. View state (collapsed Sections, pinned filter,
explainer seen, settings open, active tab) lives in `localStorage` under `lg.sheet-view.<sheetId>`,
record version 2 (`SCHEMA_VERSION` in `web/src/sheet/view_store.ts`); a version 1 record migrates to
the default tab with its other fields kept, and an unknown tab or a corrupt record reads as the
default. Local to the viewer and never sent. Every local write and delete is best-effort.

**Play feedback (roll labels and HP undo).** The Dice panel names a field term by its Template schema label (`web/src/sheet/dice_label.ts`: own label, then parent label plus leaf, then a humanized path; never a dotted path) and hides zero-valued field terms; the total is unchanged and nothing is system-specific. The compose hit-point track keeps the last Damage or Heal as an undo entry (`aria-live` line with an Undo button, cleared after 8 s, on use, or by the next apply) (the divider between Heal and Damage was later removed). An undo that returns a value to the saved baseline removes that path from the pending set (both edit stores drop any written path whose value matches the saved one), so the pending card clears unless an earlier unsaved value or another change is still pending. The 5E Character config places conditions under the ability grid.

**Preset tabs (LGN-659a).** The 5E Character preset groups its pieces into six tabs (`tabs` and `defaultTab` on the config: Overview, Actions, Magic, Gear, Bio, Config; the labels are `sheet.tabs.*` in the l10n sheets domain). Play renders only the active tab's Sections through the shared `TabBar` (`web/src/ui/tab_bar.tsx`); on a phone each tab is one column. The active tab id is kept in the view record through `usePresetTabs`, which the real sheet, the read-only GM view and the demo (not persisted) share. The Roll mode switch stays in the header until LGN-659b. On a phone the tab bar and the pending card form one sticky band (`.lg-preset__band`, tabs first, card below); `--lg-preset-band-height` is set from its height and `scroll-padding-top` uses it, so a focused control is not hidden under the band. Desktop keeps the card fixed. Below 640 px (`max-width: 39.99rem`) the header Roll mode bar is hidden and its three modes are radio items at the end of the More actions menu (`web/src/sheet/preset/roll_mode_menu.tsx`, after Export JSON and Delete sheet; the demo menu gets the modes too, with Export JSON and Help and no Delete). Wider screens show the bar and no radio items. Below 24rem the menu opens from the button's right edge on the sheet and from its left edge on the demo, where the button starts the row, so it stays inside the viewport. LGN-667.

**Field-to-tab index (LGN-668).** Each preset piece declares the field paths it renders (`web/src/sheet/preset/compose/piece_paths.ts`: `fields` paths, `recordTable` list as prefix, other kinds by their path properties); `presetFromConfig` exposes them as `fieldTabs`. Two rules, checked by `web/src/test/preset_field_tabs_668.test.ts`: (1) a field shown in two tabs (a mirror) must declare a primary tab in `fieldTabPrimaries`, and the primary must be one of its tabs; the 5E primaries are Overview for `combat.hp.max` and `armor.armorClass`, Magic for `spellcasting.slotN.total` and `spellcasting.pact.count`, and Actions for `hitDice.dN.extra`; Config is the editor mirror. (2) a template field that no tab renders must be listed in `unrenderedFields` (the 5E list is the derived `*.remaining` fields); a listed field that becomes rendered fails the test.
**Reveal and counts across tabs (LGN-660, LGN-661).** `rowTabIndex` (`web/src/sheet/reveal_row.ts`) maps each drawn row to the tab that shows its first field, using `fieldTabs` and the explicit primaries from LGN-668. `revealThroughTabs` (`web/src/sheet/sheet_view.tsx`) selects that tab, then reveals the row, in one `flushSync`; a reveal with no row or an unknown row keeps the current tab, and a tab change is view state only, never a pending edit. `revealRow` finds a row by `data-row-key` (generic form) or `data-field-path` (preset) and opens any closed `<details>` around it. With a Preview result the tab bar shows a count of recalculated rows per tab (`recalculatedRowCountByTab`); the pending card's "Go to recalculated" button jumps to the first recalculated row in tab order (`firstRecalculatedRowKeyByTab`). Clicking a dotted tab only switches tabs. The read-only GM view and the demo do not show counts or the jump.

**Overview status board (LGN-662).** The 5E Overview tab opens with a status board: a layout block `{ sections, statusBoard: true }` (`web/src/sheet/preset/play_view.tsx`) holds `hitPoints`, `vitals` and a `conditionsSummary` piece; on desktop the vitals strip runs full width above hit points, one line per label. The summary is a read-only list of the active conditions (`web/src/sheet/preset/compose/conditions.tsx`), `aria-hidden` and hidden on desktop; the full `conditions` list moves to the second column under the skills. Field paths are unchanged, so the row-to-tab index and the reveal still work.

**Actions, Magic and Gear layout (LGN-663).** On desktop Actions draws `attacks` and `resources` as full-width tables, one above the other: one row per record with a header row, every other row striped, the move and remove buttons in a column at the end (gone in play mode, with the record name visually hidden). Attack cells are reordered with CSS `order` to Name, Attack ability, Proficient, Misc, To hit, Damage, Damage bonus, Notes, so the to-hit inputs sit just before the result; resources read Name, Used, Max, Recharge. `web/src/test/actions_table_layout.test.tsx` fails when a template column has no order. The Notes box is one line and grows on focus. Below them, death saves and hit dice share one panel: a columns block with `panel: true` wraps its columns in `lg-preset__panel` (auto-fit columns of at least 16rem), and the narrow one-column fallback keeps the panel. On narrow widths each record stays a stacked card. Magic opens with a read-only `readout` piece (`web/src/sheet/preset/compose/readout.tsx`: spell save DC, attack, ability modifier, prepared limit, as `dl`/`dt`/`dd` with no `data-field-path`, no focus and no paths in the field-to-tab index), then `spellSlots` and `spells` full width. `spells` lists `prepared` in `playColumns`, so Prepared stays a live toggle in play mode. A record flag cell that is not live (play mode outside `playColumns`, or read-only) draws a static mark instead of a locked switch: a check when on, a short hairline when off, named `<column>: Yes|No` (`lg-compose-record__mark`). Gear opens with the `coins` fields as a panel (`{ sections, panel: true }`, class `lg-preset__panel`) above `inventory`. In the features column, each record cell is a label and value pair on one line (label left, value right, two pairs per row), with the notes box across the record; a read-only row hides its lead. Table records (spells, inventory) show only the row number in a narrow lead column on desktop. Calculated rows inside a panel (Gear coins: total weight, carrying capacity, attuned items) start a new grid row as tiles (uppercase label above the value); outside a panel they keep the hairline row.

**Bio and Config layout (LGN-664).** Bio opens with a progress strip (`xp` beside the bare `progress` fields piece: level, Heroic Inspiration, Jack of All Trades; XP shows and edits only through the `xp` bar; side by side from 64rem, stacked below), then `identity` on the left and `features` on the right. A fields piece with `bare: true` renders a labelled group instead of a disclosure. A field's `group` (a message key) puts consecutive fields under a titled subgroup; `identity` uses Origin, Proficiencies and Notes, with labels above the controls, and a subgroup whose fields are all missing draws no title. Features records are bordered cards. In edit mode the stacked features cells put the label above a start-aligned control; right-aligned values belong to play mode only. Config splits its seven setup groups (`*Setup` and `diceFormulas`) into two columns. Armor, movement, hit points and saves setup carry `openWide` on the fields piece: they start open on wide viewports and closed on narrow ones; the long spellcasting and skills setups always start closed and summarise the spell save DC and passive Perception in their header. The passive Perception choice reads "Passive Perception adjustment" (`web/src/sheet/preset/compose/fields_group.tsx`, using `useNarrowViewport`). No field path changes tab, so the field-to-tab index and the reveal are unchanged.

**Generic tabs (LGN-666).** A generic sheet (no preset) with two or more top-level Sections draws one tab per Section in arranged order (`section_index.tsx`, `TabBar` with `SECTION_TAB_PREFIX`), and only the selected Section is in the page (`SectionPanels`). The selected tab persists in the view store (`activeTab`). The pinned filter lists only Sections with a pinned Row. Arrange draws no tabs and every Section, and returning from Arrange keeps the selected tab. Preview counts show in the tab name ("N recalculated"). A Preview's Jump, a reveal, or an invalid field in another Section selects its tab through `revealRow`, announces "Opened <label>" in `tab-live` (an `aria-live` region, not a second status), and focuses the field. The read-only generic sheet (campaign GM view) uses the same tabs. `web/e2e/generic_tabs_666.spec.ts` checks eight long-named Sections at 320, 390 and 1280 px: one row of tabs, no page overflow, one Section in the page, Arrange hides the tabs, and the tab row marks its overflow at 320 px. `section_index.tsx` replaces the former chip strip and scrollspy (`use_active_section.ts` removed).

**Sheet toolbar and Roll mode tip.** The config's `header.toolbar` names a piece drawn in the sheet toolbar instead of a tab; the preset exposes it as `Toolbar` and drops it from `sections`. The 5E Character sets it to `rests`, so Long rest and Short rest lead the header actions on the sheet page and lead the demo toolbar, and no tab repeats them. The rest of the toolbar reads Edit sheet, Help, More actions, at the right (generic sheets: Help, More actions, Arrange). The header Roll mode bar carries a visible "Roll mode" label and an `InfoTip` (`web/src/ui/info_tip.tsx`: a button described by a `role="tooltip"` bubble, shown on hover, focus or tap, closed by Escape, a second tap or a pointer down outside) saying the mode applies to the next d20 roll and what each mode keeps. The hit points card inside the status board has no border of its own (only the danger outline at 0 hit points) and uses the vitals' 12 px inset. The tab bar takes the page background (`--lg-color-bg`) and the ability modifiers have no fill at rest, only a hover fill. In play mode a locked toggle keeps full opacity, an editable number inside a stacked record is a compact box at the end of its row, and a choice select lines up right with the other values.

**Generation review (LGN-673).** A generated draft whose Template has a preset opens in the same preset (`web/src/generate/review_sheet.tsx`) over an in-memory edit store with no sheet id. `PresetProvider` takes `review`, which keeps values editable and turns off the Roll mode bar and menu, the pending-changes bar and every roll target; the review never draws the preset `Toolbar`, so it has no rests; the tabs open on the default tab and are not persisted. See [generation](generation.md).

**Tabbed sheet flow (LGN-665).** `web/e2e/tabbed_sheet_665.spec.ts` proves the 5E tabs end to end at 320, 390 and 1280 px: the sheet opens on Overview with its status board; each tab shows its own panels and hides the others; Preview puts the count on the tab that changes ("Config 1 recalculated"); Go to recalculated switches to that tab and focuses the row; the Roll modes sit in the More menu on phones; the demo tabs work at 320 and 390 px without horizontal scroll.

### Export

`GET /sheets/:id/export` returns the owner's self-contained document
(`{schema_version:1, exported_at, sheet:{template_id, kind, name, data, layout?, dice, created_at, updated_at}}`)
without the id, owner, campaign, version or reset marker, and CORS exposes its
`Content-Disposition`. The sheet header's `More actions` menu offers `Export JSON` (with Duplicate) for every kind,
with a busy state and a typed error plus `Try again`; on a phone the same menu works. The download name is the
header's `filename*`; when a proxy strips the header the client falls back to the sanitised sheet name, so a
name can never carry a path or a control character. An NPC or enemy exports its content and a campaign sheet
its content, never the link. The client reads the document raw (`callRaw`), because it carries no `{data}`
envelope.

### Import

`POST /sheets/import` takes the exported document as-is and creates a new sheet for the session owner: it
validates the envelope, schema version (only 1), the available Template, the accepted kind, the name, the
data through the create DAG, and the optional layout and dice, then reserves the kind slot; timestamps,
`exported_at`, and any owner or campaign in the file are ignored, derived values are recalculated, and the
external name wins over the name leaf. The Sheets header offers `Import JSON`, which opens a dialog with a
`.json` file field: the 1 MiB cap, the extension and the JSON syntax are checked before the request, the
chosen name and size are shown, and on success the dialog stays with a confirmation carrying the sheet name and two ways out, `Open the sheet` and `Go to my sheets` (nothing pending, nothing auto-opened). A rejection keeps the dialog with its
own copy per code: `INVALID_JSON`, `INVALID_REQUEST`, `SHEET_IMPORT_SCHEMA_UNSUPPORTED` (naming the file
version and the supported one), `UNKNOWN_FIELD` (naming the data path), `TEMPLATE_MISMATCH`,
`SHEET_KIND_MISMATCH`, `SHEET_NAME_INVALID` and `SHEET_NAME_TOO_LONG`. `409 SHEET_LIMIT_REACHED` closes the
import and opens the same upgrade dialog the create flow uses; that dialog's `See plans` button leads to
`/plans` (LGN-564). There is no merge or idempotency: every import
creates another sheet.

## Code map

Backend:

- `backend/internal/sheet/summary.go` — the owned-list `summary` (`Summary`), class/level and CR
  rules; `template/summary.go` — `ClassLevelPaths` and `ChallengeRatingPath`, the Template shape
  it reads.
- `backend/internal/sheet/template/template.go` — `Template`, `FieldGroup`, `FieldNode`,
  `FieldSchema`, seed values; `dag.go` — DAG build, topological order, cycle detection,
  exclusive normalization, change detection and the one-lock `CalculateSave`; `list.go` —
  `ListSchema`, list boot validation and Record seeding; `records.go` — splitting a PATCH into
  static and Record updates, Record id validation, applying create/remove/position, per-Record
  exclusive groups and checking capacity; `record_formula.go` — Record formula compilation, the
  `record_<field>` environment and per-Record evaluation; `aggregate.go` — aggregate declaration,
  boot validation and `sum`/`count` evaluation; `reset_actions.go` — Reset action declaration,
  boot compilation and the one-lock `CalculateReset`; `row_identity.go` — Record Row keys, Section
  membership and the shape-aware fit schema.
- `backend/internal/sheet/template/registry.go`, `seeders.go` — boot registry,
  `TemplateStatesByGameSystem` and the `fantasy_v1` catalogue; `game_system.go` — the code-defined Game system registry, its validation
  and the DTO resolution; `layout.go` — `SectionRowKeys`, `ValidateLayout`;
  `dice_defaults.go`, `not_d20.go`, `name_leaf.go`, `generation_metadata.go`, `flags.go`, `dto.go` — boot
  validators and JSON shape (a list node is `{label, columns, capacity, shape, dice?, not_d20?}`).
- `backend/internal/sheet/service.go`, `create_values.go` — create, fetch, patch, reset, preview,
  layout, delete, seeding and `CreateWithValues` for generation, which drops derived (non-editable) leaves sent back from the
  preview and recalculates them, while unknown keys are still refused. `recalculate` hands the whole
  flattened delta to `DAG.CalculateSave`, which splits and applies Record updates and derives Record
  values and aggregates under one read lock.
- `backend/internal/sheet/repository.go` — reads, CAS PATCH, layout write and plan counters;
  `duplicate.go`, `limits.go`, `migrate.go`, `dto.go`, `events.go` — duplicate rules, limits,
  migration, DTO and events; `sheettest/list_fixture.go` — the test-only list Template (not in
  production).
- `backend/internal/engine/engine.go` — expr-lang wrapper and `floor`/`max`/`min`/`lookup`;
  `backend/internal/app/template.go`, `sheet.go`, `router.go`, `errors.go` — routes, decoding
  and boundary translation.
- `backend/internal/dice` — Dice grammar used by defaults and choices; see [dice](dice.md).

Web:

- `web/src/sheet/new_sheet_dialog.tsx` (`NewSheetDialog({ onClose })`, styles in `new_sheet_dialog.css`) — the single New sheet modal (LGN-682), mounted by `/sheets?new=1` (LGN-679): it reads `useCatalog()` (the list payload carries `kinds`, `license` and `game_system`, so no detail query), defaults to `fifth_character_v1` when listed, else the first template, and derives the kind from the template (a kind the new template does not accept falls back to its first kind; a single kind is plain text). The name error shows only after the typed name is cleared (focus and blur alone show nothing), Enter in a valid name creates once, and a created Blank sheet replaces the `?new=1` entry so Back lands on the list. The start cards are `RadioCards` (`web/src/ui/radio_cards.tsx`): Blank sheet (default, name field, `Create sheet`) and Generate with AI (no name field, `Continue` to `/generate/:templateId?kind=:kind`). The AI card carries the `Pro` badge on Free before any click; a Free user choosing it gets `See plans` and the `UpgradeDialog` instead of Continue. AI is disabled when the template accepts no kind (the list omits `kinds`), since the list does not expose per-kind generatability; a listed template is otherwise generatable (Retired templates are never listed). At the plan limit for the kind the primary action is disabled with the reason, and the notice links `/plans` only on Free. An unknown plan does not block Blank. Create and the cache seeding, plan and `['ownedSheets']` invalidation and navigation to `/sheets/:id` live in `web/src/catalog/create_sheet_shared.ts`, shared with the campaign dialog.
- `web/src/catalog/create_sheet_dialog.tsx`, `queries.ts` — the Campaign create-and-link dialog (LGN-679 removed the non-campaign path; `onCreated` is required, keeps the dialog open and receives the created Sheet; `campaignId` is optional for the join flow),
  creation surface and query keys; the surface offers only the Template's `kinds`, preselects the
  first and shows a single kind without a choice, with the limit and submit following the selected kind; at the limit the notice carries a `Compare plans` link to `/plans`
  and the Create action stays disabled (LGN-564); a Template with a Game system shows its compatibility label as plain
  text in the catalog entry and the dialog, with no attribution link. The AI entry is in the New sheet modal (LGN-682). The same dialog serves the Campaign screen through optional
  `campaignId`, `allowedKinds`, `replaceWarning` and `onCreated`: it filters the Template kinds to
  the role's, hides the generation entry, sends `campaign_id`, keeps the created Sheet when the
  caller's link fails and lets the caller link and navigate; `useTemplateDetails` reads every
  Campaign scope entry through the detail route, so a Retired Template still offers a button.
  `template_name.tsx` is the one Template name with its Game system
  notice as a same-origin link, used on the owner Sheet, the campaign read-only views and the
  generation review; a Template without a notice draws the name alone.
- `web/src/engine/field_grouping.ts` — schema → Sections and Rows (static Rows and one `record`
  Row per Record), the list column model and static row keys; `row_identity.ts` — list discovery,
  Record Row keys and order, shape Fields and Section membership; `layout.ts`, `arrange_ops.ts` —
  arrangement resolution, view and staging; a flagged leaf is a toggle, never a number Row.
- `web/src/engine/sheet_form.tsx`, `field_control.tsx`, `exclusive_control.tsx`,
  `sheet_defaults.ts`, `sheet_mark.ts`, `dependents.ts` — stateless rendering core, seed/merge
  and marks; `record_table.tsx` — the read-only Record table of the Campaign GM sheet.
- `web/src/sheet/sheet_open.ts` — open situation; `sheet_edit.ts` — edit store, delta, marks,
  Record add/remove/move, throttle and restore; `save_retry.ts` — 409 retry;
  `reset_actions.tsx` — the declared Reset action bar of the generic form (per-tap request id,
  refresh-and-retry, cascade merged into the cached Sheet).
- `web/src/sheet/sheet_screen.tsx` — mounted screen, the template line (name plus notice), the
  generic-form footer, the guards and, when the Sheet carries a `campaign_id`, the Campaign chat
  dock;
  `layout_store.ts` — committed/staged layout, commit and backup.
- `web/src/sheet/preset/compose/readout.tsx` — the read-only `readout` piece (LGN-663): labels and values only, no field path, no focus.
- `web/src/sheet/preset/` — template-id registry, `play_view.tsx` (ordered section slots, column
  and narrow layouts), `rollable_value.tsx` (the reusable roll target),
  `pending_card.tsx` and `pending_changes.ts` (the preset save bar and its pure summary);
  `compose/` — the data-only `PresetConfig`
  contract, its `presetFromConfig` adapter, the pure `configPathErrors` validation and the generic
  pieces; `inline_edit.tsx` — the reusable single-path inline editor (inline on a wide viewport, a
  schema-typed bottom sheet on a phone, with Cancel and Save actions beside Return and Escape).
- `web/src/sheet/view_store.ts`, `sheet_view.tsx`, `section_index.tsx` — local view state,
  collapse/filter and the sticky bar with one tab per Section (`SectionIndex`, `SectionTools`, `SectionPanels`; LGN-666); `dice_store.ts`, `dice_row.tsx`, `dice_panel.tsx`,
  `dice_history.ts`, `dice_view.ts` — Dice choices over the edit store and the recent-roll
  history (see [dice](dice.md)).
- `web/src/library/sheet_store.ts`, `idb_sheet_store.ts`, `sheet_library.ts`, `draft_backup.ts`,
  `session_data.ts` — local cache, drafts, cadence, sign-out.

## Tools & dependencies

- **expr-lang/expr** evaluates formulas; the engine exposes `floor`, `max`, `min` and `lookup` and
  coerces numeric types. Formulas compile once per template at boot.
- **MongoDB** stores `sheets` and the `sheet_counts` plan counters; a conditional
  `FindOneAndUpdate` is the only concurrency control for values.
- **React, TanStack Query and React Router** drive the Sheets and sheet screens; query keys are
  `['templates']`, `['template', id]` and `['sheet', id]`.
- **idb** is the only IndexedDB dependency (imported only by `idb_sheet_store.ts`);
  **@dnd-kit core, sortable and utilities** are the only drag dependency, mounted only while
  arranging. They touch the DOM through React props and CSSOM, so the production CSP needs no
  relaxation.
- **No state library** (per-path subscriptions use `useSyncExternalStore`), **no template
  database** and no template mutation endpoint.

## Known limits

- `GET /sheets/:id/export` and `POST /sheets/import` move a sheet as JSON; the database remains the only full backup.
- Record lists store editable Fields and their derived Fields: a shape formula is compiled at boot
  and evaluated per Record, and Sheet aggregates read the list. A derived Field is still refused as
  a write (the server computes it). The web client draws a list in the generic form and in a
  preset's record tables.
- Users cannot create or edit templates; the registry is frozen at boot. The two fifth-edition
  Templates are `active` and `fifth_character_v1` is the default, `fantasy_v1` is retired, and
  only the `fifth` Game system ships. Both 5E Templates draw through their composable presets and
  read their declared generation metadata (see Fifth-edition Templates); a Template without a
  config keeps the generic form and its footer. A template change
  requires a deploy and, if incompatible, a new ID, and a Template bound to a Game system keeps it
  for the life of its slug.
- No offline open: the IndexedDB sheet copy is written and evicted but never read as a fallback,
  so a failed `GET /sheets/:id` fails the screen. A draft can be restored only after a successful
  open.
- No live sync between tabs or devices. `version` is internal and the owner sheet endpoints send no
  ETag, so a stale tab discovers a conflict only when it saves.
- After a Preview the pending bar keeps Preview disabled and shows a short line, `sheet.pending.previewed`
  (`data-testid="sheet-pending-previewed"`), saying the changes are calculated; a new edit re-enables Preview and hides the line, on the real sheet and the demo alike (LGN-636 follow-up).
- Preview marks are ephemeral: a new edit, a save or a discard clears them, and a dice-only change
  cannot be previewed. Preview and save are each limited to three requests per rolling minute on
  the client.
- The relative epsilon and `float64` formulas make the engine unsuitable for exact currency or
  experience arithmetic; values above 2^53 lose precision.
- The ranges on 5E entries — `status.deathSaves.successes|failures` 0..3, a skill `rank` 0..2,
  `exhaustion.level` 0..6 and `identity.level` 1..20 — are generation metadata only and are not
  enforced on PATCH: an entered value outside its range is stored as entered.
- A layout is seeded at open, so a template refresh that changes Sections within the same session
  does not reseed it. Row order inside a Section is template-defined; only pins lift a Row, and
  there is no pin cap.
- A Reset action only assigns numeric leaves and list Fields, evaluates no text expression and
  stores only the last applied request id: replaying an older id after a newer rest applies again.
  The generic form cannot preview a rest; the 5E Character preset draws its own Reset bar.
- Collapsed Sections and the pinned filter are local to one browser profile and one sheet; they
  are not part of the layout and are not exported.
- The landing demo's cascade is local to `web/src/landing/demo_store.ts` and
  `template_derivation.ts`; it evaluates the demo Template's own formulas but is not the server
  engine, and it is not a second template registry.
- A preset sheet has no Arrange mode, pins, section collapse or pinned filter, and ignores a stored
  layout. Collapsed `fields` disclosures hide their controls but not the pending bar.
- Each `GET /sheets/owned` item carries a server-computed `summary` (LGN-680), always present and
  empty when unknown: `<Class> <level>` for a Template with a class leaf and a level leaf
  (`ClassSubclass`), `CR <value>` for a Template with `identity.challengeRating` (0.125 → `1/8`,
  0.25 → `1/4`, 0.5 → `1/2`, whole 0..30). Class is trimmed and verbatim (one free-text leaf, no
  multiclass); a blank or missing class, a level that is missing, fractional or outside 1..20, or
  a CR outside the SRD values gives `""`, never an error. Templates come from the in-memory
  registry (retired ones included), an unresolved Template gives `""`, and no sheet costs an extra
  query. `summary` is not on other SheetDTO responses. The web decodes it as optional
  (`parseOwnedSheet`, absent is undefined, non-string is drift).
- `/sheets` lists the owned sheets in three groups, Characters, NPCs and Enemies, from
  `GET /sheets/owned` per kind, newest first; a person with exactly one sheet still sees the list (no shortcut opens it), and each row opens the sheet and can be deleted behind the existing
  confirmation. `GET /sheets` still returns the most recently updated owned sheet for legacy
  callers; both sorts are `updated_at DESC, _id DESC` (UUID v7 breaks a tie by newest id), served by
  `sheets {owner_id, updated_at, _id}` and `{owner_id, kind, updated_at, _id}`; the campaign
  sheet picker shares the list and inherits the same order.
- The Sheets home (LGN-681) renders a group only when it has sheets. The group heading shows the plan
  count from `GET /me/plan` (`sheets[kind]`) as `used of limit`, and no count while the plan is
  loading, failed or lacks the kind. The plan has no unlimited value (every limit is an integer, and
  the free and paid limits are positive), so a non-positive limit shows `N sheets` (`1 sheet`) instead
  of `of 0`. Each row is a real link to `/sheets/:id` (`Button` with `to`) whose accessible name is the
  sheet name; the second line reads `<template name> · <summary>`, the separator and summary dropped
  when the summary is empty. Names come from `useCatalog()`; a Retired template is not listed, so each
  distinct unknown `template_id` is fetched once with `useTemplateDetails` and falls back to the id
  when that fails. Deleting a sheet invalidates `['ownedSheets']` and `PLAN_QUERY_KEY`.
- Character sheets cannot be duplicated; only NPCs and enemies can. Campaign-linked sheets are
  read through the campaign routes and rendered read-only there; see [campaigns](campaigns.md).
- Template state is code with no admin surface, so moving a Template between `draft`, `active` and
  `retired` is a deploy. A Retired Template's Sheet is creatable only from inside an active Campaign
  that includes it, and that request stores no link.

`GET /sheets/:id/export` returns the owner's sheet as a self-contained document:
`{schema_version:1, exported_at, sheet:{template_id, kind, name, data, layout?, dice, created_at, updated_at}}`.
It never carries the id, owner, campaign, version, layout version or reset marker; NPCs and campaign sheets
export the content without the link. The download name is an ASCII slug plus an RFC 5987 `filename*` with
the original UTF-8 name, and CORS exposes `Content-Disposition`.

`POST /sheets/import` accepts that document as-is. It validates the envelope and schema version (only 1;
another value is 422 `SHEET_IMPORT_SCHEMA_UNSUPPORTED`), the available Template and accepted kind, the name,
the data through the same DAG as a create, and the optional layout and dice through the PATCH validators
(400 `INVALID_REQUEST`), then reserves the kind slot and creates the sheet for the session owner. Timestamps
and `exported_at` are ignored; the external name wins over the name leaf inside `data`; derived values are
recalculated; an unknown data path is 400 `UNKNOWN_FIELD`; the plan limit is 409 `SHEET_LIMIT_REACHED` with
`{kind, limit}`. There is no idempotency or merge: every import creates a new sheet.

A whole-number field refuses a fraction on the screen too (LGN-654): the ability score keeps the typed fraction so the store refuses it with `<label> must be a whole number.`, Preview and Save block, and the notice sits under the field. The vendored template copy now matches the server's whole-number declarations.

**Stat block status panel and columns (LGN-692).** The 5E Stat Block (`web/src/sheet/preset/compose/configs/fifth_stat_block.ts`) sets `header.trailing: 'rollMode'`, so Roll mode sits in the header as on the character. Desktop: a status board (`statusBoard`) holds the `combat` pills (CR, armor class, initiative, walk, fly, swim, climb, burrow, proficiency, passive Perception) and then `hitPoints`; below it two columns, left `abilities`, `saves`, `skills`, right `actions`, `bonusActions`, `reactions`, `legendaryActions`, `resources`, `conditions`, `traits`, `details`. The setup groups and `identity` follow after every other section so their fields stay reachable until the edit-only setup (LGN-694). Phone: the status board, then the lists in the same order as the right column, then the left column, then the setup groups. Pill options in `compose/types.ts`: `label` is a short l10n key (`preset.vitals.*`, the Template label is not renamed), `format: 'challengeRating'` reads 1/8, 1/4 and 1/2 (`compose/challenge_rating.ts`), and `showWhenEntered` draws the pill only while the entered speed above it is above 0, so a speed that exhaustion takes to 0 stays visible. Walk always shows.

**Record lists per piece (LGN-693).** Each `recordTable` piece in `compose/configs/*.ts` declares its own columns and layout; the CSS has no `nth-child` or section-key position rules for record tables. `columns` lists the play-mode cells in display order (a list column name or group id, or the synthetic `save`); `editColumns` replaces them in Edit sheet, in template order; `tracks` gives one grid track per listed column, and `full` makes a cell span the whole row (a second line) and leaves the track list. A table with `tracks` gets `lg-compose-record--tuned` (the attack and resource styling: name hidden from the lead, row stripes, compact textareas); a `full` cell also marks it `--spanned` (phone: the cells share one line). `stacked` (play only) draws no header and no lead, so a trait reads as bold name over text; `hideWhenEmpty` (play only) hides an empty list and its Add button. The synthetic `save` cell reads `STR DC 15` from the `saveAbility` group and `saveDC`, or a dash. A `full` cell that is empty in play is not drawn at all (no empty line, no dash). Stat block: actions show name, to hit, damage, save and notes (second line) in play and every setup field in Edit sheet; traits, bonus actions, reactions and legendary actions are stacked; resources show name, used, max and recharge in play (remaining in Edit sheet). The character's attacks and resources keep their desktop order (name, attack ability, proficient, misc, to hit, damage, damage bonus, notes; name, used, max, recharge), so their desktop look is unchanged; below 40rem the character's cells follow the same order, which replaces the old DOM order there. Test helpers in `web/src/test/preset_records.test.tsx` and `preset_fifth_stat_block.test.tsx`.

Record lists (LGN-693, follow-up): a piece may give `slots`, one grid column per listed column, so the character's attacks and resources keep their desktop order while the DOM and the phone order stay the list order. A `compact` piece (the stat block lists in play) draws text fields as wrapping text, names in bold, no lead and no Add button; in Edit sheet the save cell reads `STR DC 15` in place of the labelled derived `saveDC`. A `saveNone` option (LGN-691) is never shown as a choice in the Edit select and reads as a dash in the save cell.

**Stat block setup in Edit sheet (LGN-694).** The seven setup groups (`identity`, `combatSetup`, `movementSetup`, `hitPointsSetup`, `savesSetup`, `skillsSetup`, `diceFormulas`) are not drawn in play or on the read-only campaign sheet; they sit in a layout block with `editOnly: true` (`PresetLayoutBlock` in `web/src/sheet/preset/types.ts`), last in `layout` in two columns (`proportions: [1, 1]`) and last in `narrowLayout` as one column. `play_view.tsx` drops an edit-only block unless `editing && !readOnly`, so the generation review (editing and review) shows it. Their config pieces keep `openWide` (open on wide sheets, closed on phones). `config_paths.ts` still counts them, because the layout keys are read from both layouts whatever the mode. Focus: a blur whose element is still connected clears the remembered field after the microtask, so a field left on purpose never takes focus back; a field removed with the groups is restored when they return. The width used for the first paint is measured synchronously (`useLayoutEffect`, when the element has a width), so a sheet narrowed by the chat never flashes the wide layout. Focus restore picks a tab stop (`TAB_STOP`), not the non-tab sign toggle.

**Record edit form (LGN-694 part B).** A `recordTable` piece may set `editRows`: in Edit sheet each Record draws as a form, its move and remove buttons beside the head line (the lead label and the buttons share it), then one line per listed group of cells; the table header is not drawn. The 5E Stat Block's actions use name, damage and the save group on the first line, action ability, misc, proficient, save DC misc and to hit on the second, notes below; bonus actions, reactions, traits and legendary actions draw name then text. Each field in a form line shows its label; move and remove sit in a column at the right; the lead label shows only below 40rem. Play and read-only keep the table. The numeric fit check no longer reserves stepper width (steppers show only on focus or hover), so two-digit setup values stay inline; a missing number Record field shows its schema default without marking the sheet edited.
