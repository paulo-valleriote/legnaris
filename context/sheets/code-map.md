# Sheets: Code map and known limits

Part of [Sheets](../sheets.md).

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
- `backend/internal/dice` — Dice grammar used by defaults and choices; see [dice](../dice.md).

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
  history (see [dice](../dice.md)).
- `web/src/library/sheet_store.ts`, `idb_sheet_store.ts`, `sheet_library.ts`, `draft_backup.ts`,
  `session_data.ts` — local cache, drafts, cadence, sign-out.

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
  read through the campaign routes and rendered read-only there; see [campaigns](../campaigns.md).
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
