# Design: signed-in app

Part of [DESIGN.md](../../DESIGN.md).

## Signed-in app

While the shell or the landing is mounted, `:root:has(.lg-shell), :root:has(.lg-landing)` in
`tokens.css` remaps the semantic layer onto the stage roles, always dark whatever the stored or
system theme: page and inset are the stage ground, surface is the stage band (the navigation,
dialogs, the sheet footer, the landing demo's cards), raised and surface-hover are the stage raised
layer, text pairs are the stage text roles, border is the stage line, and the accent is the lava
orange with `--lg-color-stage-accent-text` on its fill. Components keep reading semantics, so no
route, dialog, portaled panel or control carries its own colour for this world.

- **Same ground, quieter voice.** The app is an operating surface: page titles use
  `--lg-type-30` with `--lg-tracking-display` and `--lg-line-display`, list-row and card names use
  `--lg-type-18` semibold per the heading scale; there is no photograph and no section-scale display
  type.
- **Rows, not boxes.** Sheets list entries are hairline-divided rows inside one bordered group per
  kind (Characters, NPCs, Enemies). The group heading is `--lg-type-15` semibold in the text colour,
  with the plan count (`2 of 10`) right-aligned in muted text; the row name is `--lg-type-15`
  semibold and its template and summary line is `--lg-type-13` muted. The trailing arrow
  and the accent mark hover and focus only. A row ends in a "More actions" menu that holds Delete, so
  no destructive control sits under a thumb.
- **Sheets home.** With no sheets, a column centred on both axes (`--lg-size-narrow-max`, no card) asks
  "Who are you playing?" at `--lg-type-30`, and the `Sheets` title stays for screen readers only: the sheet name, `Create sheet` as the one accent action, `Generate with AI` as a
  secondary action (marked `Pro` on the Free plan), and the default template with `change template`.
  `Import JSON` and the demo link sit under it, and the header has no `New sheet`. The screen footer
  stays at the bottom of the page in every state. With sheets, the
  most recently updated character leads in a card with its edit date and `Open sheet`, and is not
  repeated in the list; NPCs and enemies never appear there. The header `New sheet` is secondary and
  `Import JSON` follows the list.
- **Navigation.** The current item sits on the raised layer with the accent on its icon; the
  accent fill is reserved for actions.
- **Browser chrome.** The shell paints `theme-color` in the stage ground, like the landing. The web
  manifest's `theme_color` and `background_color` and both `<meta name="theme-color">` entries carry
  that same stage ground (`--lg-color-stage`, teal-950 `#061516`). The BrandMark core takes
  `--lg-color-stage-brand` (brand orange `#F2692A`, the app icon's frame), which is asserted at 3:1 on the
  stage ground and the stage band.
- **Contrast.** The remap uses only stage pairs already asserted in `tokens.ts`, plus
  `--lg-color-border-strong`, which carries no text.

### Campaign chat

The chat is the one contextual panel: a fixed column on the trailing edge, `22rem` wide, from 1280 px, beside the Campaign screen and every sheet opened from it. It is not a shell region; the content reserves its width, and the panel collapses to a `--lg-size-control` rail that keeps the open action. On a phone the same conversation opens in a bottom sheet over the sheet (85dvh cap) from one floating accent button; on the Campaign screen below 640 px the button is instead a quiet icon at the end of the navigation bar, so it covers no content. Messages are never bubbles: author at `--lg-type-13` semibold, an outlined accent `GM` pill, a tabular time at `--lg-type-11`, and the text at `--lg-type-15` with `pre-wrap`. A day label (`Today`, `Yesterday` or the date) sits centred between two `--lg-size-hairline` `--lg-color-border` lines in `--lg-type-11` semibold uppercase with `--lg-tracking-caps` in muted text; a hairline divides one group from the next and none divides consecutive messages inside a group. The composer is one raised, bordered textarea over a quiet count and one accent `Send`; the accent is not used on messages. While scrolled up, new messages from others raise one centred accent pill at the bottom of the message list, with a down-arrow icon and the count, `--lg-radius-pill`, `--lg-shadow-2`, 44 px high, that jumps to the latest. A removed message is muted italic, a pending send is muted, and the delete control joins the row's trailing edge (always on touch, on hover or focus otherwise). An unread count sits on the collapsed rail and the phone button as an accent pill, capped at 99+, and clears when the panel opens. New messages are announced through a polite live region; collapsing moves focus to the rail, expanding to the title, and closing the delete dialog returns focus to the composer. The panel paints `--lg-color-surface` with the stage remap, the header keeps the title at `--lg-type-18` semibold, and reduced motion removes no information. The fixed sheet pending card keeps a `--lg-space-16` gap from the panel or rail, and the phone button lifts above the sheet footer and the pending card.

### Arrange mode

Arrange mode (`web/src/sheet/sheet.css`, `web/src/engine/engine.css`; tokens only, none added) is the one
mode where structure is edited; playing the sheet never shows any of it. It offers exactly two
controls: a handle on each Section and a star on each Row.

- **Entry.** A small outline `Arrange` button at the trailing edge of the sheet heading. In the
  mode it disappears, a short muted hint (two lines on a phone) takes focus under the title, and the sticky footer is
  replaced by `Reset to default` (outline), `Cancel` (secondary) and `Done` (the one primary
  action), with the unsaved-arrangement indicator and any commit failure in the status area
  (`--lg-color-text-muted` and `--lg-color-danger`, as for values).
- **Compact rows.** While arranging, a Row is a hairline-divided line of at least
  `--lg-size-control`: its label, and the star at the trailing edge. Controls and table headers are
  not drawn, so no value is edited by accident and a long sheet stays short. A Section keeps its
  card and opens with its handle and title.
- **Section handle.** A grip glyph in `--lg-color-text-muted` on a `--lg-size-control` target
  (`--lg-color-text` and `--lg-color-surface-hover` on hover, the shared focus ring on focus), with
  `touch-action: none` so a touch drag does not scroll. It is the only way to reorder Sections;
  Rows are never reordered and there are no Move up / Move down buttons for them; a Record's own
  list order is a value edited by its form controls, never by the Layout.
- **Pin star.** An icon button on the same `--lg-size-control` target, drawn as an inline SVG on
  `currentColor`: an outline star in `--lg-color-text-muted` when the Row is not pinned, a filled
  star in `--lg-color-accent` when it is (the state is carried by shape as well as colour). It is a
  toggle named "Pin <label>" whose name never changes (`aria-pressed` carries the state), keeps focus
  after toggling, and uses the shared focus ring.
- **Pinned Rows.** A pinned Row rises to the top of its own Section, in the order the Rows were
  pinned, and the others keep their Template order below it. There is no page-level pinned zone, no
  caption and no extra Section, and no limit on how many Rows are pinned; a Section whose Rows are
  all pinned renders like any other. Unpinning returns the Row to its Template position. Outside Arrange mode
  the toggle is absent and a pinned Row carries a small filled `--lg-color-accent` star right after its label (a picture
  plus a visually hidden "Pinned"), before any preview mark, so a pinned Row reads as pinned beyond
  being first.
  An optional pinned filter can show only the pinned Rows (see "Sheet navigation"): it is a filter
  over the same Sections, each keeping its own card and title, never a zone, a caption or an extra
  Section, and a Row is still drawn once.
- **Dragging.** The dragged Section takes `--lg-color-raised` and `--lg-shadow-2`; the Sections it
  displaces slide with `--lg-motion-180` and `--lg-ease-standard` (transform only). Reduced motion
  removes the slide, the handle and star colour transitions and the keyboard drag's smooth
  scrolling.
- **Announcements.** The drag library's live region speaks every pick-up, move, drop and cancel
  ("Alpha, position 2 of 3"); a visually hidden polite live region speaks every pin and unpin.

### Sheet navigation

Getting around a long sheet while playing (`web/src/sheet/section_index.tsx`, `web/src/sheet/section_index.css`, `web/src/sheet/sheet_view.tsx`,
`web/src/engine/engine.css`; tokens only, none added). Nothing here edits the sheet: it is view state.

- **The strip.** One sticky row at the top of the scrolling content region, the same on a phone and
  on a desktop: `--lg-size-control` high on `--lg-color-surface` with a bottom hairline, its content
  at the readable measure and the page gutters. The narrow top bar is a grid row above the content
  region, never over it, so the strip sticks to the region's own top edge (offset zero); the editor
  carries the region's top padding so nothing slides above it. It is drawn for one or more Sections,
  not for none. It is not drawn during Arrange mode, which shows every Section in the staged order.
- **Pinned filter.** The leading control: a pinned-star glyph, a `aria-pressed` toggle on a
  `--lg-size-control` target, muted when off, on the raised layer with a filled accent star when on.
  Its name "Pinned only" is read at every width and drawn beside the star from `40rem`; below it the
  star stands alone. On, only the pinned Rows are drawn, in pin order, and the tabs list only the
  Sections that have one. An empty filter shows one line ("Nothing pinned yet. Pin the rows you check
  most and they will be here.") and an outline `Edit pins` button; with pins, `Edit pins` sits at the
  strip's trailing edge. Both enter Arrange mode. The filter is remembered per viewer and per sheet
  (see "Memory"), and announces "Showing pinned rows, N" / "Showing all sections" through the sheet's
  one polite live region.
- **Section tabs.** After the filter, only with two or more Sections: one tab per Section in the
  arranged order, in a `tablist` named "Sections" (`TabBar`, the same control as the 5E preset's
  tabs). The selected tab is `aria-selected` with the accent underline; the others are muted text.
  One tab stop, Left / Right / Home / End move and select. Labels stay on one line and ellipsise at
  `--lg-space-96`, the full label stays the accessible name. The row scrolls sideways when the tabs
  do not fit, with the same `data-more="end"` fade cue as the preset tabs. A tab whose Section holds
  Rows marked by the last Preview carries a count dot: a `--lg-radius-pill` badge on
  `--lg-color-accent` with `--lg-color-accent-text` (the accent button's asserted pair),
  `--lg-type-12` semibold, tabular, the number of marked Rows drawn in that Section; the tab's
  accessible name carries it ("Combat, 3 recalculated"). A tab is at most 60 % of the viewport wide
  (20 rem on wider screens), so a piece of the next tab shows; a long name ellipsises on one line and
  the count stays whole at its end. Only the selected Section is in the page;
  the others are not drawn. The selected tab is remembered per viewer and per sheet with the view
  state, and falls back to the first Section when it is gone.
- **Going to a Section.** A Preview's Jump, a reveal or a validation error in another Section selects
  its tab first and announces "Opened <label>" through the sheet's polite live region, then opens
  the Section if it is collapsed and focuses the row or title control. The scroll is smooth through
  the stylesheet and instant under `prefers-reduced-motion`.
- **Collapse.** In the play view the title row is `<h2><button aria-expanded aria-controls>` across
  the whole row at `--lg-size-control`: the label leading, a stroked chevron on `currentColor`
  trailing, turned with a `transform` over `--lg-motion-120` (no turn under reduced motion), with
  the shared focus ring and the `--lg-color-surface-hover` hover. A collapsed Section keeps its Rows
  mounted and hidden, so a typed value and every subscription survive. A collapsed Section holding
  preview marks shows an outlined "N changed" mark in its title row, the same mark as a Row's. One
  text button, "Collapse all" / "Expand all", sits in a row below the tabs. Everything is expanded by
  default. Collapse is unavailable while arranging and while the filter is on; its state is left
  untouched and comes back.
- **Memory.** Which Sections are collapsed, and whether the pinned filter is on, are remembered per viewer and per sheet, in the browser
  only. It is view state: it is never sent to the server, never part of the Layout or of an export,
  never unsaved work, and never triggers the leave guard; a failing or missing store falls back to
  everything expanded. The pinned filter is remembered the same way, in the same record (`onlyPinned`
  next to `collapsed`, record version 1; a record without it reads as off); a jump or reveal that
  has to turn the filter off turns it off for good. After a Preview the footer grows by the
  one status line, and Rows and Sections scroll clear of it and of the strip.
