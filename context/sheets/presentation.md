# Sheets: Presentation

Part of [Sheets](../sheets.md).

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

**Play feedback (roll labels and HP undo).** The Dice panel names a field term by its Template schema label (`web/src/sheet/dice_label.ts`: own label, then parent label plus leaf, then a humanized path; never a dotted path) and hides zero-valued field terms; the total is unchanged and nothing is system-specific. The compose hit-point track keeps the last Damage or Heal as an undo entry (`aria-live` line with an Undo button, cleared after 8 s, on use, or by the next apply) (the divider between Heal and Damage was later removed). An undo that returns a value to the saved baseline removes that path from the pending set (both edit stores drop any written path whose value matches the saved one), so the pending card clears unless an earlier unsaved value or another change is still pending. The 5E Character config places conditions under the ability grid.

**Preset tabs (LGN-659a).** The 5E Character preset groups its pieces into six tabs (`tabs` and `defaultTab` on the config: Overview, Actions, Magic, Gear, Bio, Config; the labels are `sheet.tabs.*` in the l10n sheets domain). Play renders only the active tab's Sections through the shared `TabBar` (`web/src/ui/tab_bar.tsx`); on a phone each tab is one column. The active tab id is kept in the view record through `usePresetTabs`, which the real sheet, the read-only GM view and the demo (not persisted) share. The Roll mode switch stays in the header until LGN-659b. On a phone the tab bar and the pending card form one sticky band (`.lg-preset__band`, tabs first, card below); `--lg-preset-band-height` is set from its height and `scroll-padding-top` uses it, so a focused control is not hidden under the band. Desktop keeps the card fixed. Below 640 px (`max-width: 39.99rem`) the header Roll mode bar is hidden and its three modes are radio items at the end of the More actions menu (`web/src/sheet/preset/roll_mode_menu.tsx`, after Export JSON and Delete sheet; the demo menu gets the modes too, with Export JSON and Help and no Delete). Wider screens show the bar and no radio items. Below 24rem the menu opens from the button's right edge on the sheet and from its left edge on the demo, where the button starts the row, so it stays inside the viewport. LGN-667.

**Field-to-tab index (LGN-668).** Each preset piece declares the field paths it renders (`web/src/sheet/preset/compose/piece_paths.ts`: `fields` paths, `recordTable` list as prefix, other kinds by their path properties); `presetFromConfig` exposes them as `fieldTabs`. Two rules, checked by `web/src/test/preset_field_tabs_668.test.ts`: (1) a field shown in two tabs (a mirror) must declare a primary tab in `fieldTabPrimaries`, and the primary must be one of its tabs; the 5E primaries are Overview for `combat.hp.max` and `armor.armorClass`, Magic for `spellcasting.slotN.total` and `spellcasting.pact.count`, and Actions for `hitDice.dN.extra`; Config is the editor mirror. (2) a template field that no tab renders must be listed in `unrenderedFields` (the 5E list is the derived `*.remaining` fields); a listed field that becomes rendered fails the test.

**Reveal and counts across tabs (LGN-660, LGN-661).** `rowTabIndex` (`web/src/sheet/reveal_row.ts`) maps each drawn row to the tab that shows its first field, using `fieldTabs` and the explicit primaries from LGN-668. `revealThroughTabs` (`web/src/sheet/sheet_view.tsx`) selects that tab, then reveals the row, in one `flushSync`; a reveal with no row or an unknown row keeps the current tab, and a tab change is view state only, never a pending edit. `revealRow` finds a row by `data-row-key` (generic form) or `data-field-path` (preset) and opens any closed `<details>` around it. With a Preview result the tab bar shows a count of recalculated rows per tab (`recalculatedRowCountByTab`); the pending card's "Go to recalculated" button jumps to the first recalculated row in tab order (`firstRecalculatedRowKeyByTab`). Clicking a dotted tab only switches tabs. The read-only GM view and the demo do not show counts or the jump.

**Overview status board (LGN-662).** The 5E Overview tab opens with a status board: a layout block `{ sections, statusBoard: true }` (`web/src/sheet/preset/play_view.tsx`) holds `hitPoints`, `vitals` and a `conditionsSummary` piece; on desktop the vitals strip runs full width above hit points, one line per label. The summary is a read-only list of the active conditions (`web/src/sheet/preset/compose/conditions.tsx`), `aria-hidden` and hidden on desktop; the full `conditions` list moves to the second column under the skills. Field paths are unchanged, so the row-to-tab index and the reveal still work.

**Sheets home and owned list.**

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
- The Sheets home start and resume blocks (LGN-756). With no owned sheet, `sheet/start_card.tsx`
  creates a `character` only, from the 5E Character when it is listed and otherwise the first
  Template that takes characters; `change template` opens the New sheet dialog limited to characters
  and the Templates that take them, with the typed name. NPCs and enemies are started once the list
  has a sheet. A blank name sends nothing; a reached character limit disables
  both actions. `Generate with AI` opens the upgrade dialog on the Free plan and otherwise goes to
  `/generate/:templateId?kind=character`. With sheets, the first character of the owned list (the
  most recently updated) is drawn above the groups and left out of the Characters group; when it is
  the only one, the group is not drawn and the block carries the plan count.
- After a Preview the pending bar keeps Preview disabled and shows a short line, `sheet.pending.previewed`
  (`data-testid="sheet-pending-previewed"`), saying the changes are calculated; a new edit re-enables Preview and hides the line, on the real sheet and the demo alike (LGN-636 follow-up).
