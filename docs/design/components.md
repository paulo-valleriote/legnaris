# Design: component specifications

Part of [DESIGN.md](../../DESIGN.md).

## Component specifications (Components)


- **Button.** Variants `primary` (accent fill with `--lg-color-accent-text`), `secondary`
  (surface), `ghost`, `outline`, `danger` (danger border and text) and `row` (a full-width list-row
  entry: left-aligned content, surface layer, surface-hover tint, never a position change). Sizes
  `sm`/`md`, minimum height 36–40 px, radius `sm`/`md`. Props: `variant`, `size`, `type`
  (`button` by default, `submit` opt-in), `label`, `name`, `children` (rendered instead of `label`),
  `icon` (leading, `aria-hidden`), `trailingIcon` (after the content, `aria-hidden`, pushed to the
  trailing edge of a row entry), `className`, `fullWidth`, `id`, `title`, `ariaDescribedBy`,
  `ariaExpanded`, `ariaControls`, `ariaPressed`, `ariaHasPopup`, `disabled`, `loading`,
  `disabledReason` and `onClick`, which receives the React mouse event. The component is
  `forwardRef`, so a caller reaches the underlying element for focus. Link mode: `to` renders a
  router `Link` and `href` a plain anchor, with the identical classes, variants, sizes and aria
  state, so a middle click and "open in a new tab" work; `disabled`, `loading` and
  `disabledReason` are button-only and are ignored by a link. States: `hover`, `active`,
  `focus-visible`, `disabled`, `loading`. Loading draws a real border spinner
  (`.lg-button__spinner`, a declared motion token, a static ring under reduced motion) beside the
  label with `aria-busy`, never a glyph. A disabled action that needs a reason passes
  `disabledReason`: the button stays focusable with `aria-disabled`, suppresses `onClick`, and a
  small muted line is linked through `aria-describedby` instead of hiding the reason in a `title`.
  A destructive button is never a one-click destroy and never a confirm-by-Enter default.
- **Sheet tabs (5E preset).** Six tabs in one `TabBar` (Overview, Actions, Magic, Gear, Bio, Config); the Overview status board is the top panel of the first tab. A tab's count point reads as "N recalculated" while Preview changes it, and a reveal or Go to recalculated opens the tab that holds the field. Checked end to end in `web/e2e/tabbed_sheet_665.spec.ts`.
- **Status board (`StatusBoard`, `web/src/sheet/preset/play_view.tsx`).** The top panel of the 5E Overview tab: hit points with the current value in the lead, then the five secondary values. A layout block with `statusBoard: true` renders it in a bordered surface; two columns from 40.0625rem (hit points left), one column below (hit points, then the values in a grid of two columns at 320 px and three at 390 px, the last value spanning the row). A read-only conditions summary sits inside the panel on phones only: `aria-hidden` (the full list below is the one read aloud), no buttons and no field path, so it is never a second editor.
- **Tab bar (`TabBar`, `TabPanel`, `web/src/ui/tab_bar.tsx`).** A row of tabs that shows one panel
  at a time. `TabBar` takes `label` (the tablist's name), `tabs` (`id`, `label`, optional `count`
  and `countLabel`), `activeId`, `idPrefix` and `onSelect`; each `TabPanel` takes the same
  `idPrefix` and its `tabId`. The tablist is `role="tablist"`, each tab `role="tab"` with
  `aria-selected` and `aria-controls`, each panel `role="tabpanel"` labelled by its tab through
  `aria-labelledby`, and an inactive panel is `hidden`. Only the selected tab is in the tab order;
  Left and Right move focus and selection, wrapping at the ends, Home and End jump to the first and
  last tab, and other keys do nothing. Selection follows focus. A count above zero draws a small
  accent point with the number, aria-hidden, and the `countLabel` phrase is read after the tab's
  label (for example "Checks, 2 recalculated"); a zero count draws nothing. Each tab is at least
  `--lg-size-control` high, and the row scrolls sideways rather than wrapping. While tabs sit past the right edge the bar sets `data-more="end"` and a fade draws over that edge (`.lg-tab-bar::after`, sticky, `pointer-events: none`, no animation, so reduced motion has nothing to stop); the fade goes at the end of the row. The count point uses the dark text on the accent (`--lg-color-accent-text`), measured at 6.2:1 on the stage accent. Panels are not
  focusable themselves, so their content is reached through the normal tab order. The bar has no
  animation or transition, so reduced motion has nothing to stop. Only `--lg-*` tokens are used.
- **Fields.** Input, select, textarea, checkbox, radio, switch. A permanent label (never a
  placeholder as label), an inline error, and the design-token border and radius. `Field` renders a
  `.lg-form-field` wrapper holding the `<label>` (its only accessible-name source), the control, the hint
  and the error as siblings, so no message inflates the name; the hint, any caller-supplied
  `describedBy` ids and the error are linked through `aria-describedby` in that order and the error
  is never inside the label. The error is a polite live region (`aria-live="polite"`), so a new
  message is announced without the double announcement a `role="alert"` would add when focus moves.
  Props: `label`, `id`, `type` (`text`/`password`/`email`/`number`), `name`, `value`, `placeholder`,
  `hint`, `error`, `describedBy`, `disabled`, `readOnly`, `numeric`, `required`, `multiline`, `rows`
  (the textarea form, same label/error contract and `.lg-form-field__textarea` styling), `autoComplete`,
  `inputMode`, `maxLength`, `pattern`, `autoFocus`, `inputRef`, `onChange`, `onBlur`, `trailing` (an
  inline control such as a reveal-password button). `Select` carries the same contract with
  `options`/`children` and `describedBy`. Controls sit on `--lg-color-raised` with a
  `--lg-color-border-strong` hairline and `--lg-radius-sm`; focus is the global focus ring, never
  only a border colour. Text and numeric inputs are right-aligned; numeric fields use tabular
  figures (via a class, never an inline style). An empty text field shows
  the muted "Not set" as its placeholder (`--lg-color-text-muted`, full opacity, so it clears AA): a
  hint about the value, never the label, which stays permanent and is the field's accessible name.
  A textarea reuses `.lg-form-field__input` (`.lg-form-field__textarea`) without a second contract.
- **Radio cards.** `RadioCards` (`web/src/ui/radio_cards.tsx`) is a choice between a few options that each need a title and a sentence, such as how to start a sheet. It is a real `role="radiogroup"` labelled by a permanent group label, built on native `<input type="radio">` elements that share one generated name, so the browser owns the arrow keys, Space and the single tab stop. The inputs are visually hidden inside each card `<label>`; the card draws the focus ring through `:has(:focus-visible)`, a filled accent ring when checked, and a `--lg-color-accent` badge (for example `Pro`) beside the title. A disabled option keeps its text and explains why in its body. Only `--lg-*` tokens are used.
- **Data.** Tables and aligned rows over cards; tabular figures; a header row in muted text; a
  hairline divider between groups. No zebra striping.
- **Navigation.** A persistent top bar: the brand mark and a workspace menu, the root links as text
  with the current one on the raised layer, and the name menu at the trailing edge. Below 640 px it is
  the compact trail bar described under "Spacing and layout" in [foundations](foundations.md): the mark, the back arrow, the level and the
  chevron, with the name menu at the trailing edge. Its controls are `--lg-size-control` high at every
  width and pointer. There is no theme switch: the signed-in app is
  always dark.
- **Dialog / overlay.** `--lg-shadow-3` on the surface layer, `--lg-radius-lg`, the
  `--lg-color-overlay` scrim with an inset of `--lg-space-16`, so a full-height dialog never touches
  the viewport edge, a fade-and-small-rise entrance from the declared motion tokens (zeroed under
  reduced motion), `role="dialog"`, `aria-modal`, `aria-labelledby` pointing at the title element
  (never a duplicated `aria-label`), `Esc` cancels and focus is trapped within.
  `Dialog` (`web/src/ui/dialog.tsx`) is **the single dialog**: props `open`, `title`, `titleId` (the id the title gets, and
  therefore the id a child region may name itself by; generated when absent), `description`,
  `onClose`, `children`, `tone` (`default`/`danger`), `actions` (a `.lg-dialog__actions` footer of
  secondary/primary buttons), `closeLabel` (a named ghost icon close button from `web/src/ui/icons.tsx`),
  `initialFocusRef`, `error` (a `role="alert"` danger line above the actions) and `className` (an
  extra class on the panel). Dialogs form one module-level stack: only the topmost open dialog reacts
  to `Esc`, so a document opened over a consent dialog closes alone. Focus returns to the element
  that opened the dialog when it closes or unmounts, and a parent that recreates `onClose` on every
  render never re-runs the focus effect or steals focus.
  The panel is capped at the viewport minus the scrim's `--lg-space-16` inset on every side (`dvh`, with a `vh` fallback). Its header and actions stay fixed and its description and children scroll inside `.lg-dialog__body`; a short dialog keeps its paddings and gaps.
- **Select.** `Select` (`web/src/ui/select.tsx`) renders a native `<select>` with the `Field` label/hint/error contract and
  the identical control styling (`.lg-form-field__input lg-form-field__select`); it is a field, not a menu.
- **Notice strip.** A standing, non-blocking condition the person should act on (a payment issue,
  an exhausted generation quota, a generation still running from an earlier visit) is one flat
  strip inline in the flow: the surface layer, a `--lg-size-hairline` leading edge in the state's
  system tone (`--lg-color-warning` for a problem, `--lg-color-info` for information, danger and
  success for their own conditions), one line of `--lg-type-15` text and at most one way forward, an
  accent link or a secondary button. `Notice` (`web/src/ui/notice.tsx`) takes `tone`, an optional `surface` (`app` by
  default, `stage` for the landing's world, where the strip sits on the stage band with the stage
  text roles and `--lg-color-stage-info` for its information edge), `children`, an optional `action`,
  `live` (`polite` renders `role="status"`), `id` and `className`. It is never a toast, never
  dismissible while the condition holds, and the payment strip above the signed-in content carries
  `role="status"`.
- **States.** `EmptyState`, `ErrorState` and `LoadingState` (`web/src/ui/state.tsx`) are the designed states of every
  async region; each accepts `id` and `className` on its root. An empty state is **one line of muted
  text** plus, where it applies, one secondary action — never a dashed box, a card, a border or
  illustration. An error state is the mapped copy in the danger tone with `role="alert"` and one
  secondary Retry (`common.retry`, "Try again") only when retrying is offered. A loading state is
  muted text plus the shared spinner with `aria-busy`.
- **Page header.** `PageHeader` (`web/src/ui/page_header.tsx`) is the one page title block: the `h1` at `--lg-type-30` semibold
  on `--lg-line-display`, an optional ghost icon back link on a `--lg-size-control` target named by
  `backLabel` (the `common.back` "Back" fallback), an optional meta row (pill or caption) and
  right-aligned actions that wrap under the title below `40rem`. It accepts `id` and `className` on
  the header and `titleId` on the `h1`, so a region outside the header can name itself by the page
  title. The back link is a router `Link`.
- **Icons.** One module, `web/src/ui/icons.tsx`, exports the named glyphs (`ChevronRight`, `ChevronLeft`/`Back`,
  `ChevronDown`, `Close`, `Plus`, `Minus`, `Pencil`, `ArrowRight`/`Open`, `Check`, `Dice`).
  Every glyph is a 24-unit viewBox, stroke `1.6`, `currentColor`, `aria-hidden` and sized in `em`
  (or a token), so colour and size come from the text it sits in. An icon-only control is always
  named by `aria-label`.
- **Feedback.** Every async action shows progress and an inline result (success or a mapped error).
  Loading, empty and error states are designed, never blank.
- **Badge.** A short status label on a bounded object (the current plan): `--lg-type-12` semibold
  on the accent fill with `--lg-color-accent-text`, `--lg-radius-pill`. A badge is never a control;
  the pill shape stays banned for buttons.
- **Document dialog.** Long reading content opened from a flow (the privacy policy) uses the one
  dialog pattern, built on `Dialog`, at `--lg-size-dialog-max`: a hairline-divided header with the
  title and a ghost icon close button on a `--lg-size-control` target, and a body that scrolls on its
  own, contains its overscroll, is named by the dialog title through `aria-labelledby` and takes the
  focus ring when focused for keyboard scrolling. The panel's shape comes from the `className` the
  document passes to `Dialog`, never from a selector over the dialog's descendants.
- **Code field.** One editable field holds the whole code, presented as six
  single-digit positions that follow the field's value. The field keeps a
  permanent label, a numeric input mode and the platform's one-time-code
  autofill, so a paste, an autofill and a code with leading zeros land whole.
  The positions are presentational and never a second copy of the value.
- **Code surface.** The auth surface's second state: the origin line replaces
  the mode switch, and the blocks follow a fixed order — the origin line, the
  heading, the instruction, the code field, the refusal, the primary action, the
  resend row and the way back. The swap between the two surfaces is a fade and a
  small movement, at most the longest declared motion duration, and zeroed under
  `prefers-reduced-motion`.
