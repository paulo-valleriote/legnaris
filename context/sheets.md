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
  threat tier on the SRD XP budget (LGN-640, see [generation](generation/rules.md)). Both are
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

The contracts live in one file per subject. Read the one that covers the change, and update it there.

- **Ad slot on Sheets.** The Sheets list (`sheet/sheets_screen.tsx`, `/sheets`) ends with an `AdSlot` (`catalog` surface, LGN-679) shown only to Free accounts; the sheet screen, dice and Arrange mode never show ads (see [web-client Ads](web-client/public-pages.md)).

| File | Covers |
| --- | --- |
| [templates](sheets/templates.md) | Formula functions, Template DTO, Game system, Template lifecycle, Horror (BRP) |
| [catalog](sheets/catalog.md) | Content catalog |
| [fifth-edition](sheets/fifth-edition.md) | Fifth-edition field paths and Sections |
| [fifth-edition-2](sheets/fifth-edition-2.md) | Fifth-edition generation metadata, composition, stat block panel and setup |
| [api](sheets/api.md) | Sheet DTO and endpoints, PATCH and preview, optimistic locking, errors, export, import |
| [records](sheets/records.md) | Record lists, record tables and edit form, formulas, reset actions, layout, row keys, generic form |
| [presentation](sheets/presentation.md) | Sheet presentation: layout, compose pieces, play feedback, preset tabs, status board |
| [presentation-2](sheets/presentation-2.md) | Sheet presentation: preset configs, editing, demo, tab layouts, toolbar and review |
| [web-local](sheets/web-local.md) | Web local records |

- `CreateWithValues` (generation accept) drops derived leaves sent back from the preview and recalculates them; unknown keys are still refused.
- The New sheet modal disables AI only when the Template accepts no kind, because the list does not expose per-kind generatability; an unknown plan does not block a Blank sheet.

## Known limits

- `GET /sheets/:id/export` and `POST /sheets/import` move a sheet as JSON; the database remains the only full backup.
- Users cannot create or edit templates; the registry is frozen at boot. The two fifth-edition
  Templates are `active` and `fifth_character_v1` is the default, `fantasy_v1` is retired, and
  only the `fifth` Game system ships. Both 5E Templates draw through their composable presets and
  read their declared generation metadata (see Fifth-edition Templates in [fifth-edition-2](sheets/fifth-edition-2.md)); a Template without a
  config keeps the generic form and its footer. A template change
  requires a deploy and, if incompatible, a new ID, and a Template bound to a Game system keeps it
  for the life of its slug.
- No offline open: the IndexedDB sheet copy is written and evicted but never read as a fallback,
  so a failed `GET /sheets/:id` fails the screen. A draft can be restored only after a successful
  open.
- No live sync between tabs or devices. `version` is internal and the owner sheet endpoints send no
  ETag, so a stale tab discovers a conflict only when it saves.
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
- Character sheets cannot be duplicated; only NPCs and enemies can. Campaign-linked sheets are
  read through the campaign routes and rendered read-only there; see [campaigns](campaigns/contracts.md).
- Template state is code with no admin surface, so moving a Template between `draft`, `active` and
  `retired` is a deploy. A Retired Template's Sheet is creatable only from inside an active Campaign
  that includes it, and that request stores no link.
