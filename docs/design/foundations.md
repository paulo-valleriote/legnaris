# Design: foundations

Part of [DESIGN.md](../../DESIGN.md).

## Token architecture

Three layers live in `web/src/theme/tokens.css` (mirrored in `web/src/theme/tokens.ts`):

1. **Primitives** — raw scales with no role attached: the parchment, ink, charcoal, amber, danger
   and system ramps (`--lg-parchment-*`, `--lg-ink-*`, `--lg-charcoal-*`, `--lg-amber-*`,
   `--lg-danger-*`, `--lg-info-*`, `--lg-success-*`, `--lg-warning-*`), plus the space, radius, font,
   size, focus, motion and easing scales.
2. **Semantics** — the roles components consume, declared **per theme**: `--lg-color-bg`,
   `--lg-color-surface`, `--lg-color-surface-hover`, `--lg-color-raised`, `--lg-color-inset`,
   `--lg-color-overlay`, `--lg-color-text` / `-muted` / `-subtle`, `--lg-color-border` /
   `-strong`, `--lg-color-accent` / `-hover` / `-text`, `--lg-color-danger` / `-hover` / `-text`,
   the system states, `--lg-color-focus`, and `--lg-shadow-1` … `--lg-shadow-3`.
3. **Component** — added only where no semantic covers a component's need (for example a future
   `--lg-color-nav-bg`). None is required today.

Naming is `--lg-kebab-case`, and a primitive is never consumed directly by a component: components
read semantics.

**Adding a token — the mandatory flow**

1. Declare it in **both** themes in `tokens.css` (a semantic declared in one theme only is a defect).
2. Mirror it in `tokens.ts` (`designTokens`, and `contrastPairs` when it is a foreground).
3. Run `npm test`: the both-theme assertion resolves every declared pair and every documented token.

The light theme is declared on `:root`; the dark theme overrides the semantic layer under the
`data-theme="dark"` attribute selector on the document element.

---

## Colour (Colors)

Two themes, one accent each.

- **Light — parchment.** Page `#EFE6D4`, surface `#FBF6EA`, inset `#E4D8BF`; text `#2A2118`,
  muted `#6B5B47`, subtle `#726046`; border `#D6C9AF`, border-strong `#B9A886`; accent burnt amber
  `#B45309` (hover `#92400E`), on-accent `#FFFFFF`; danger brick `#A83232`.
- **Dark — charcoal plus amber.** Page `#17181B`, surface `#212327`, inset `#141518`; text
  `#ECE9E4`, muted `#A8A29B`, subtle `#948D85`; border `#33363B`, border-strong `#4A4E54`; accent
  `#F59E0B` (hover `#FBBF24`), on-accent `#201A10`; danger `#F87171`.

Rules:

- **One accent per theme.** The accent marks an action, an active state, a selection or a Preview mark — never
  decoration, and never a derived value. Whenever the accent fills a surface, the text on it comes from
  `--lg-color-accent-text`, never a bare white or black.
- Amber text on parchment must use the darker amber steps, not the accent fill, so it clears AA.
  Accent-coloured text and links read `--lg-color-link` (the darker amber on parchment, a bright
  amber on charcoal) with `--lg-color-link-hover` for hover; both are asserted at the body-text
  ratio on the page and on the surface layer in both themes and are remapped to the stage accent
  inside the shell. The accent fill itself is never used for text.
- **System states** are info, success and warning, each with a light and a dark value, alongside
  danger; they are roles, not decoration.
- **Contrast is the authority.** Every foreground/background pair declares its minimum ratio per
  theme and is asserted: body text 4.5:1, the focus ring 3:1. The concrete hexes above are the
  starting point; the both-theme assertion is what rules, so a value may be adjusted to pass it.
- Each theme sets `color-scheme` so native controls and scrollbars match (`light` / `dark`).

---

## Typography

- **Two self-hosted families: Geist and Bricolage Grotesque** (both OFL-1.1), vendored under
  `web/public/fonts/` with their licenses. Geist is the body family; Bricolage Grotesque 800 is the
  display family, used only on the landing h1, the landing section titles, the hero sheet's
  numbers, the campaign table's names and masked invite code, and the auth surface's main heading.
  No third family and no monospace — tabular figures cover numeric alignment. No font, style or
  script is requested from a third-party origin.
- `--lg-font-family` leads with `'Geist'` and falls back to the system stack, so text renders
  without the file and never breaks layout. `--lg-font-family-display` leads with
  `'Bricolage Grotesque'` and falls back to `--lg-font-family`.
- Loaded with `font-display: swap` and preloaded (`as="font"`, `crossorigin`).
- **Scale:** `11 / 12 / 13 / 15 / 16 / 18 / 20 / 24 / 30` px (`--lg-type-*`). There is no upper
  cap below the largest step; headings are allowed to exceed body size. Eleven is the desktop floor
  for a dense label; a phone label starts at twelve.
- **Weights:** 400 regular, 500 medium, 600 semibold, 700 bold, and 800 display (Bricolage Grotesque
  only).
- **Line height:** `--lg-line-tight` (1.2) for headings, `--lg-line-normal` (1.5) for body.
- **Tabular figures** (`font-variant-numeric: tabular-nums`) on every numeric or derived column so
  values align vertically.
- **Tracking.** `--lg-tracking-tight` for compact headings that need a slightly closed fit,
  `--lg-tracking-display` for display and page titles, `--lg-tracking-caps` (uppercase codes),
  `--lg-tracking-wide` (uppercase group labels) and `--lg-tracking-widest` (uppercase wordmarks);
  text links use `--lg-underline-offset`. A component never spells an `em` letter-spacing literal.

### Heading scale

One scale, one weight each, used by every screen and by the shared primitives:

- **Page title** — `--lg-type-30` semibold with `--lg-line-display` (`PageHeader`).
- **Section heading (h2)** — `--lg-type-20` semibold.
- **List row or card item name** — `--lg-type-18` semibold.
- **Dialog title** — `--lg-type-20` semibold.
- **Field label** — `--lg-type-13` medium.

No screen invents its own heading size; a smaller voice is a step of this list, not a new size.

---

## Spacing and layout

- **Space scale:** `2 / 4 / 8 / 12 / 16 / 24 / 32 / 48` px (`--lg-space-*`). Every gap, pad and
  margin is a step of this scale.
- **The shell is two regions: navigation then content.** The Campaign chat is the one contextual panel, docked beside the content rather than made a shell region. On every other route the shell exposes exactly a named `nav` and a `main`, in that order.
- **The top bar is persistent from 640 px:** at 640 px (`40rem`) and wider the navigation is one row
  above the content, sticky to the top, on the surface layer with a `--lg-size-hairline` line beneath
  it. It never becomes a sidebar, a column or a drawer. The brand mark opens a workspace menu (Sheets,
  Campaigns); the root links sit beside it as text, the current one on the raised layer; the signed-in
  name (Account when there is none) is truncated at `--lg-size-nav-max` and opens a menu with Account,
  Plans and Sign out. Menus open on the surface layer under their trigger, with `--lg-radius-md`,
  `--lg-shadow-2` and `--lg-size-hairline` borders.
- **Bar height and the sticky offset.** The top bar is `--lg-size-nav-bar` high (one `--lg-size-control`
  row plus `--lg-space-8` above and below) and every element that sticks under it, or that scrolls to a
  target beneath it, starts at `--lg-nav-offset`: the bar's own height from 640 px inside the shell, `0px` below that width
  and on pages without the shell (the compact bar sits in the flow there, so it adds no height above the sticky sheet bands). The section bar, the
  preset band, the review bar, the campaign member rail, the dice panel room, the scroll padding of the
  page and the scroll margin of a sheet row all add it, and the preset band and review companion add
  their own band heights below it. The campaign chat docks from `--lg-nav-offset` to the bottom edge, so
  the bar stays whole across the page; its layer (18) sits under the bar (20), so the workspace and name
  menus paint over it, and dialogs stay above both.
- **Level switcher.** A sheet or campaign level carries a chevron, a separate `--lg-size-control` button
  after the name. It opens a panel up to `22rem` wide on the surface layer: a search field, then grouped
  rows of one `--lg-size-control` line each, the name truncating and the detail (summary, CR or role) at the
  trailing edge in `--lg-type-12`, muted. The current row keeps the raised layer and a semibold name, with
  no icon. The panel stays inside the viewport and scrolls inside itself.
- **Level switcher on a phone (below 640 px).** The chevron always shows on a sheet or campaign level, even
  with no sibling, because it holds the destinations. It opens the same `SwitcherPanel` full width under the
  bar (`inset-inline: 0`, square corners, `--lg-shadow-2`), its top at the bar's bottom edge and its height
  capped by the visual viewport, so an open on-screen keyboard or a landscape phone scrolls the list inside
  the panel. Rows are `--lg-size-control` high. The order is the siblings first (search, then the groups),
  a hairline, then the destinations: `Back to <parent>` (the parent level's name), Sheets, Campaigns and
  Account. Sheets or Campaigns already named by the back row is not repeated. Destinations are never
  filtered by the search and stay visible while siblings load, fail or match nothing. A Player on a campaign
  sheet, and a role that is loading or failed, get the destinations only and no list request, so the search
  field is not drawn. The panel focuses its listbox rather than the search field, so the keyboard does not
  open over the list on a phone; the search input is 16 px so iOS does not zoom.
- **Below 640 px the trail is a compact top bar.** The same `nav`, in flow rather than sticky, with no
  hamburger. A root screen (Sheets, Campaigns) shows the mark menu, the two root links as text and the name
  menu. An inner screen shows only a back arrow to the parent (a link through the leave guard, named
  `Back to <parent>`), the current level as the h1 and the chevron: no mark and no name menu, so the level
  name takes all the free space before it is truncated. A task screen such as Generate shows only the back
  arrow and the title. A single-level screen (Account, Plans, Join, Not found) has no parent, so it keeps the
  mark menu and the name menu around its title. Every control is `--lg-size-control` high, the username
  truncates at 6 rem, and nothing scrolls horizontally at 320 px. A sheet's inline-edited name stays editable
  in the bar without changing its height. A resize across 640 px closes any open panel or menu.
  The breakpoint is `40rem` because a media query cannot read a token and the literal scan forbids
  pixel values.
- **Content keeps a minimum width** (`--lg-size-content-min`, 320 px) and a readable measure
  (`--lg-size-content-max`, 960 px, centred). From 640 px up, as the viewport narrows, the
  navigation stays put and the content reaches its minimum without ever overlapping the navigation
  — it scrolls instead of squeezing below the minimum. Below 640 px the minimum no longer applies:
  the content takes the full width on `--lg-space-16` gutters, the sheet editor and its sticky
  footer included, and the page never scrolls horizontally down to a 320 px viewport.
- **Density:** rows are `--lg-size-row` high and controls `--lg-size-control` high; prefer aligned
  rows and compact controls over whitespace-driven layouts. A pointer-width action that must stay
  denser without losing its touch target elsewhere uses `--lg-size-control-compact` (40 px) and
  returns to `--lg-size-control` (44 px) at phone widths.
- **Narrow single-column screens.** Join and privacy cap their column at `--lg-size-narrow-max`
  rather than a one-off width, so the two flows keep one measure.

---

## Radius, border and elevation

- **Radius:** `--lg-radius-sm` (4, inputs and small controls), `--lg-radius-md` (8, buttons and
  cards), `--lg-radius-lg` (12, panels and overlays), `--lg-radius-pill` (999, pills and switches).
  There is no upper cap.
- **Borders:** a one-pixel hairline (`--lg-size-hairline`) with `--lg-color-border`, or
  `--lg-color-border-strong` for emphasis.
- **Elevation is three steps:** `--lg-shadow-1` (rows and cards), `--lg-shadow-2` (popovers),
  `--lg-shadow-3` (modals). In the dark theme the shadows are deeper and a border separates the
  layers.
- **The layered model is `background → surface → raised → overlay`**, and no more than two levels
  are visible at once.

---

## Motion

- **Durations:** `--lg-motion-120` (120 ms), `--lg-motion-180` (180 ms), `--lg-motion-240`
  (240 ms); **easing** `--lg-ease-standard`. The landing's one entrance
  adds `--lg-motion-600` and `--lg-motion-1200` with `--lg-ease-out` (a steep exponential
  ease-out); `--lg-ease-out` stays declared for that surface and is not a second default.
- **Only these properties may transition:** `background`, `color`, `border-color`, `box-shadow`,
  `transform`, `opacity`.
- A hover state changes background or tint only — never layout, size or position. No shared or
  screen control moves, scales or translates on hover.
- **The reduced-motion rule is declared once**, in `web/src/theme/base.css`: under
  `prefers-reduced-motion: reduce` every animation and transition is clamped to an instant state
  change (delays removed, a single iteration), scroll behaviour becomes instant, and the spinners
  in the shared layer stop turning and draw a static ring. Feature stylesheets do not add their own
  copy of the rule.
- **Loop exception (generation waiting bar).** `.lg-waiting__bar` is the one animation that loops:
  a segment 28% of its track crosses it with `transform` only, over `--lg-motion-1200` and
  `--lg-ease-standard`. Under reduced motion it stops as a static 40% fill. No other loop is allowed.
