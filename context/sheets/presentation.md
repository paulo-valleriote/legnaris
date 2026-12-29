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
