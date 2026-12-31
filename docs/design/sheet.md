# Design: sheet surface

Part of [DESIGN.md](../../DESIGN.md).

### Sheet surface

The sheet is read at the table, so it is built from bounded units rather than a stack of labels
and inputs (`web/src/engine/engine.css`, `web/src/sheet/sheet.css`; tokens only, none added).

- **Section card.** A Section is the one bounded object: `--lg-color-surface` with a hairline
  border, `--lg-radius-lg` and `--lg-shadow-1`, opening with its title at `--lg-type-20`
  semibold and a hairline. Rows are never cards: they are hairline-divided lines inside it.
  In the play view the title row is a disclosure control that folds the Section's Rows away (see
  "Sheet navigation" in [app](app.md)); in Arrange mode it is plain text beside the handle.
- **Row.** Every Row (lone field, exclusive group, table row, Record) is one full-width line of at
  least `--lg-size-control`, label left and control right on the shared 2:3 split. A table row stacks
  its label above its cells in a narrow container.
- **Record rows.** A Record of a list is its own Row drawn as one line of the list's table: its
  position label and per-Record actions lead, then the shape's columns as cells with the same
  raised editable controls and recessed derived readouts. One header naming the columns opens each
  run of Records; on a narrow container the cells stack, each above its own small column name, so
  the page never scrolls horizontally. Add is a ghost button under the list (disabled with its
  reason at capacity); Move up, Move down and Remove are icon buttons on a full
  `--lg-size-control` target.
- **Editable versus derived.** An editable field is a raised, bordered control
  (`--lg-color-raised`, `--lg-color-border-strong`). A derived field is a recessed readout on
  `--lg-color-bg` with no border, its value in `--lg-color-text` and bold, so it reads as a result
  and never as an input. A derived value is never the accent: the accent is for actions, pins,
  selection and marks, and about forty orange results would out-shout Save.
  The recessed look carries that meaning alone: there is no per-Row
  "Calculated" caption, in a lone Row or a table cell alike (a table of readouts would
  repeat the word on every line: 12 times in Skills). The word stays as a visually hidden
  description (`aria-describedby`, unique id per readout), so assistive technology reads it
  unchanged, and the sheet's `Help` explains the recessed readout once. A marked readout carries the
  "Recalculated" pill instead and no description. A marked readout keeps the accent on its border and
  pill only; its value stays text colour. A derived row's label is muted.
- **Phone tap targets.** Sheet controls stay at least `--lg-size-control` (44 px) square at phone
  widths, however compact their drawing. A save or skill row still draws at 36 px tall: its
  proficiency dot, rollable total and base-bonus edit keep the full 44 px target on a 44 px row
  pitch (an 8 px row gap), so the list stays dense without shrinking what the finger hits and
  adjacent targets never overlap. Boxed edit targets, the spell-slot pips (whose drawn diamond
  stays compact) and the Record row actions are the same 44 px.
- **Rollable totals.** A rollable total reads in `--lg-color-text` with a dashed
  `--lg-color-link` underline; hover and focus fill it with `--lg-color-accent` and
  `--lg-color-accent-text`. Filled accent stays for the proficiency dot and the primary action, so
  "proficient" and "rollable" never share a shape. A d20 rollable takes a roll mode: Shift-click is
  advantage, Alt-click is disadvantage, and a long press or the Context Menu key / Shift+F10 opens one
  small dialog with Normal, Advantage and Disadvantage as full-width secondary buttons (the first
  takes focus). A Row or Section its Template marks as not a d20 test takes no mode at all, and a
  non-d20 roll ignores all of it. No sheet label renders below `--lg-type-11`, or below
  `--lg-type-12` on a phone.
- **Edit in place.** One layout, never two. A preset sheet opens locked and reads clean; the header
  `Edit sheet` button (pencil, then check and `Done editing`) turns the build values into boxes in
  the same positions. Table-play controls (hit points, pips, conditions, resource use) are live in
  both states, and the generic form is always live.
- **Typed in place.** While editable, every value a person can type is a raised, bordered
  box (`--lg-color-raised`, `--lg-color-border-strong`, `--lg-radius-sm`), including the
  tap-to-edit values of a preset (name, class, ability scores, hit points, text lines); hover
  strengthens the border and focus draws the shared ring. No pencil icon and no dashed underline
  mark an editable value, because the dashed underline belongs to rolling.
- **Setup disclosures.** The editable parts behind a derived total (armor, movement, hit points,
  spellcasting, save and skill bonuses) sit next to that total in a closed disclosure: a hairline
  title row on `--lg-size-control` with a chevron, the title and the derived result at the trailing
  edge, over a grid of label-and-control lines. Never a card inside a card. Dice formulas are the
  last disclosure of the sheet.
- **Derived beside its input.** An editable number Row whose value directly feeds one or two derived
  leaves (`schema.dependsOn`, direct edges only; none or three and more draw nothing; a `config.*`
  switch, a text or a table cell never does) carries a second line inside the same Row, under the
  control column's right edge: each dependent's full label (`--lg-type-13`, `--lg-color-text-muted`,
  one line, ellipsis, full label as title) and its value (`--lg-type-15` semibold,
  `--lg-color-text`, tabular). No caption, no arrow and no border. While the input has been edited and
  no Preview has recalculated it the value is stale: `--lg-color-text-muted` and slanted (the weight
  is unchanged, so the line never changes width or height), with a visually hidden "Not recalculated
  yet". A Preview or a Save settles it with the merged cascade; the derived value keeps its own Row,
  marks and `data-row-key`. The input is described by the list (`aria-describedby`), the list is
  never a live region, and it is not drawn while arranging. No token is added: the dim state reuses
  `--lg-color-text-muted`.
- **Numbers lead.** Numeric values are `--lg-type-20` semibold (derived `--lg-type-24` bold),
  right-aligned with tabular figures.
- **Combat block.** Hit points is a bordered card: the value, a labelled `Amount` entry with Damage
  and Heal, and four equal quick changes (`−5`, `−1` in danger text, `+1`, `+5` in success text) on
  `--lg-size-control`. At zero the card border, the value, a one-line notice and the death-save
  labels and empty pips take `--lg-color-danger`; colour is never the only signal because the notice
  says it. Pips are `--lg-space-16` plus `--lg-space-4` rings with a `--lg-space-2` muted stroke and
  a trailing count.
- **Preset pending pop-up.** Unsaved changes on a preset sheet float as one compact pop-up at the
  bottom trailing corner (full width with `--lg-space-8` side gaps on a phone): a toggle with the
  change count and `not saved yet`, then `Discard`, `Preview` and `Save`. The change list is closed
  until the toggle opens it, scrolls on its own and never pushes the actions away.
- **Booleans are switches.** A toggle is a pill track (`--lg-radius-pill`) with a knob drawn on
  the native checkbox: accent track and `--lg-color-accent-text` knob when on, the knob position
  carrying the state as well as the colour. The touch area is at least `--lg-size-control` high: the native input itself is that tall, its track
  drawn in the padding box inside a transparent border so the visible switch stays the same size.
- **Preview mark.** A marked control keeps the `--lg-color-surface` tint and gains an accent
  border; the row's "Modified" / "Recalculated" label is a small outlined pill. The pill sits on the
  Row's top hairline, out of the label's flow, so marking a Row never wraps its label or changes its
  height.
- **Heading.** Above the sheet's name a small muted line names the template ("5E Character"),
  falling back to "Sheet" when the template has no name; a long name wraps. Preview (secondary) and
  Save (primary, the accent fill) are both `md` buttons in the sticky footer; `Arrange` stays a
  small outline button in the heading, so the footer carries the weight.
- **Reset actions.** A generic form whose Template declares Reset actions draws one `outline` `md`
  button per action in one wrapping bar above the Sections, a `role="group"` named "Reset actions"
  with `--lg-space-12` column gaps; every button keeps the `--lg-size-control` (44 px) target and the
  shared focus ring. A blocked action stays focusable with its reason as a small muted line under
  the button, and a running one shows the button's spinner. Success is announced through one
  visually hidden polite region; a failure is `--lg-color-danger` text beside one ghost retry, muted
  when it is an offline failure. A Template with no action, a read-only view and Arrange mode draw
  no bar.
- **Readout names.** A derived readout in a lone Row is named by that Row's visible label through
  `aria-labelledby`, so the name has one source; a table cell, which has no Row label of its own,
  keeps its `aria-label`.
- **Footer and preview summary.** The sticky footer is at most two rows: one status line, then
  Preview and Save. The status line merges the unsaved state and the last Preview's cascade into one
  phrase in `--lg-color-text` (`--lg-type-15` medium): "Unsaved changes" before a Preview, then
  "Unsaved, 4 recalculated", "Unsaved, 1 recalculated", "Unsaved, none recalculated"; with nothing
  unsaved a leftover Preview reads "4 values recalculated" / "No values recalculated". After a Preview
  the Jump control sits on the same line at the trailing edge, shown only when something recalculated:
  a ghost `sm` button (text colour, underlined, `--lg-space-32` high, 24 px minimum target; a deliberate
  step down from the 44 px actions, since it is a text-weight shortcut and not an action of the
  footer). With nothing to say the status block is empty and takes no room, so an error slot (the
  preview and save alerts; an offline one is the muted `--lg-color-text-muted` tone, not danger, since the player did nothing wrong) appears under the line without moving the actions. On a
  phone the actions share the second row equally (`--lg-size-control` high, Preview the `secondary`
  surface button, Save the `primary` accent fill; a disabled Save keeps the accent, dimmed, instead of
  the flat global disabled style, so an idle pair is never two identical outlines); from `40rem` the
  status sits left and the actions right on one row. Measured: 61 px idle, 87.5 px with unsaved edits, 97 px
  after a Preview at 390 and 320 wide (budget 104; before, about 150), 69 px at 1280.
  The jump scrolls the first recalculated Row to the centre (instantly under `prefers-reduced-motion`),
  clear of the footer and top bar through `scroll-margin-block`, and focuses it with the shared focus
  ring. One visually hidden polite live region announces the cascade ("4 values recalculated"); the
  visible phrase is hidden from assistive technology while a Preview shows, so it is read once, and the
  Jump button stays outside that hidden phrase. An edit, a Save or a discard clears the summary exactly
  as it clears the marks.

- **Play header (5E Character).** The name (`--lg-type-30` semibold, hidden on a phone, where the
  top bar shows it) and one muted identity line lead, with `Edit sheet` (outlined), `Help` and `More
  actions` as ghost buttons at the trailing edge and no bounding group. A play bar between two
  hairlines holds Roll mode and, at its trailing edge, the rests; its selected `Normal` is raised and
  not accent, so only `Advantage` or `Disadvantage` draws the accent. In Edit sheet the identity
  becomes labelled fields in place; on a phone it is one button that opens a bottom panel. Grouped
  panels (identity, ability scores) confirm with `Done`.

- **Header.** The sheet name is the heading (`--lg-type-30` semibold) with the template name under it
  in `--lg-type-15` muted: no kicker above the heading. The actions sit at the trailing edge as one
  bounded group (hairline border, `--lg-radius-md`) of ghost text buttons divided by hairlines, each
  on a `--lg-size-control` target: `Help`, `Arrange` (pinning is part of Arrange mode). None is primary, because none is: Save stays the only one. Below
  `40rem` the group wraps under the name and takes the content width edge to edge, its segments
  sharing it equally with centred labels (`Help`, `Duplicate` on an NPC or enemy, `Arrange` on the
  generic form). From `40rem` the group stays
  compact and trailing. `Collapse all` is not a header action: it sits at the trailing edge of the
  sticky section strip, next to the links it acts on. There is no vitals strip and no card of pinned
  numbers above the Sections: pinned Rows rise to the top of their own Section.

  **Help.** The ghost `Help` button in the header group (`aria-expanded`) opens a quiet note under the
  heading: a hairline-bordered `--lg-radius-md` box on `--lg-color-surface` with two `--lg-type-13`
  muted sentences and a close button (an × icon on a `--lg-size-control` target, named `Got it`) at
  its trailing edge: calculated numbers are flat and borderless and are worked out from the rows you
  can edit; Preview shows what edits change without saving, Save keeps them. No modal, tour,
  spotlight or colour. It opens by itself once, until it is closed (or `Help` is pressed again),
  which is remembered per viewer and sheet.
