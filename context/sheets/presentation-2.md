# Sheets: Presentation, continued

Part of [Sheets](../sheets.md).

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
