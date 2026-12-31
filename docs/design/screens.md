# Design: landing and per-screen patterns

Part of [DESIGN.md](../../DESIGN.md).

## Landing surface

The public page a visitor without a session sees on `/` is the one surface where the app's
restraint is relaxed, because its job is to persuade, not to operate. The exceptions below apply
to `web/src/landing/` and to the auth surface in `web/src/auth/`, which the landing's actions lead into and
which therefore keeps the landing's world. The signed-in app shares that world through the
semantic layer (see "Signed-in app" in [app](app.md)) but keeps the rules above ([foundations](foundations.md) and [components](components.md)), so it takes no photograph and
no display-scale heading.

- **One photograph, in the hero and on the auth surface.** A self-hosted WebP under `web/public/images/` in two widths
  (`srcset`), decorative (`alt=""`), never decoding a third-party origin. A scrim built from
  `--lg-color-stage` and `--lg-color-stage-scrim` keeps the type legible over it; the scrim and
  the top-to-bottom fade are the only gradients the product allows. From `64rem` the photograph sits
  behind the upper `40rem` of the hero, object-positioned right, with a left-to-right dark fade and
  a bottom fade into `--lg-color-stage`; the hero keeps its normal document flow and grows with its
  content, and only the top bar is absolutely positioned over the image, inset to the content
  edges at every width. Below `64rem` the photograph is an
  `18rem` top band with the castle in frame, fading into the stage behind the headline.
- **Stage roles.** The whole page sits on the `--lg-color-stage-*` roles, declared in both themes
  with the same values: a teal-black ground (the colour of the hero photograph's rock), an
  alternate band for the campaign section, a raised layer for the contextual action, a lava
  orange accent sampled from the photograph's lava, a danger tone
  for refusals
  (`--lg-color-stage-danger`) and an information tone for an informational notice edge
  (`--lg-color-stage-info`, asserted on the stage band). The landing is therefore always dark, whatever
  the theme, and carries no theme control. The accent is used for the primary action, the sigil's
  core, the hero sheet's and the campaign table's accent rules, the hero sheet's selected ability
  border and faint tint, its derived values, its spell-slot pips and the masked invite code; the
  muted labels stay `--lg-color-stage-text-muted`.
- **Display type.** Bricolage Grotesque 800 (`--lg-font-family-display`, `--lg-font-weight-display`)
  at `--lg-type-display-xl` on the wide hero, clamped to `6.75rem` with a line height of `1` and
  `--lg-tracking-display` (never tighter than `-0.04em`, `text-wrap: balance`); the stacked hero
  drops to `--lg-type-display-md`, and the closing title and section titles use
  `--lg-type-display-sm`. The auth surface's main heading takes the same family and weight, as do the
  feedback page's headline (`--lg-type-display-sm`) and its type cards (`--lg-type-24`). The
  hero sheet's ability scores, derived values and hit-point total use it too, at
  `--lg-type-30` and `--lg-type-display-sm`, as do the campaign table's sheet and NPC names, at
  `--lg-type-18` below `80rem` and `--lg-type-30` from `80rem`. Section leads sit at
  `--lg-type-18`, one clear step above body text.
- **Hero sheet.** Under the H1 and its actions sits one playable preview over invented 5e values:
  the character line, a six-box ability grid (Strength selected), its lower and raise steppers, the
  values that follow from Strength, and hit points with four damage and heal buttons plus spell
  slots and a long rest. From `64rem` it is not a card: one accent rule spans the content width and
  three hairline-divided columns (`1.15fr 1fr 1fr`) hold the source, the derived rows and the
  resources in normal flow. Below `64rem` it is one bordered stage panel with the same three blocks
  stacked, its accent rule on top and a neutral hairline around it. A change flashes the recalculated
  values from the text colour back to the accent, in order; the derived list is a polite live
  region and hit points and slots share a visually hidden polite status.
- **Rhythm.** Section padding uses `--lg-space-96` and, from the wide breakpoint, `--lg-space-128`;
  the compact close uses `--lg-space-64` at every width. Content is capped at `--lg-size-landing-max`.
  Rows and questions are hairline-divided, never cards; the contextual action is the one bounded
  object, on `--lg-color-stage-raised`, while the hero sheet is a ruled band on a wide screen and one
  panel on a narrow one. The campaign table replaces the bounded preview card and the numbered
  steps: one accent rule spans the content width, three hairline-divided columns from `64rem`
  (`1fr 1.15fr 1fr`) and a stacked list below it, each with a tracked uppercase label, its content
  and a caption whose title starts at the same height in every column.
- **Proof, not claims.** The hero sheet runs the real 5E arithmetic over invented values, with no
  network request. The page carries no testimonial, statistic, price or customer claim.
- **Motion.** One authored entrance: the photograph settles (`--lg-motion-1200`) and the hero
  content and hero sheet rise (`--lg-motion-600`, `--lg-ease-out`), staggered by `--lg-motion-120`
  steps. A Strength change fades each recalculated value from the text colour back to the accent in
  order (save, Athletics, attack, carrying capacity). Everything is zeroed under
  `prefers-reduced-motion` and content is visible by default.
- **Actions.** "Create your character sheet" leads to the 5E Character start intent and "Sign in" to
  `/sign-in`; both are links. Every conversion action (hero, contextual, sticky, close) carries the
  same start intent. Buttons keep `--lg-radius-md`, never a pill. The close is one compact strip:
  its title and the primary action share a row from `40rem`, stacked and left aligned below, and the
  title keeps one line at `1440`.
- **Accessibility.** Landmarks are `header`, `main` and `footer`; the questions are native
  `details` disclosures; the hero sheet's steppers and damage, heal, slot and rest controls are
  labelled buttons, its derived rows a polite live list and its hit points and slots a visually
  hidden polite status. The campaign table is a labelled group with an `h3` per column; its invite
  code is a decorative masked run of bullets (`aria-hidden`) with a visually hidden text. The stage
  focus ring is `--lg-color-stage-focus`; the stage text pairs are
  asserted in both themes like every other pair. The landing mounts no ad slot.

## Per-screen patterns

- **Sheets / list.** A page title, a hairline-divided list or table, an empty state in muted text,
  and an inline retry on failure.
- **Detail / form.** A header with the record's identity, aligned labelled fields, a sticky footer
  bar anchored to the page end carrying the dirty state and the primary action, and inline
  validation.
- **Landing.** Public `/` for visitors; see the Landing surface section. Sign-in and registration
  live on `/sign-in` and `/sign-up`, and a signed-in person on either is sent to `/sheets`.
- **Auth.** The landing's world, always dark: the photograph with the brand lockup on one side
  (a short band above the panel on a narrow viewport) and a flat panel of `--lg-size-auth-panel`
  beside it holding the title, the mode switch, the fields and the one primary action. The mode
  switch is two underlined tabs, and the active one carries the accent; the primary action is the
  stage accent fill; the lockup leads back to the landing. Errors render inline in the stage
  danger tone, never as a toast alone.
- **Auth — the code step.** The same panel in its second state, with no route of its own: it names
  the address the code was sent to and how long the code remains valid, takes the code over one
  field, keeps the refusal against that field, and offers the resend with its countdown and one way
  back to the credential form.
- **Settings rows (Account).** The page title, then hairline-divided rows of a muted label and its
  content (two columns from `40rem`, label `1fr` to content `3fr`; stacked below). A row leads with
  its value (`--lg-type-20` semibold for the plan name), may list counts in tabular figures, and
  holds its own actions and inline error. No cards.
- **Plans.** The one place cards are sanctioned in the signed-in app, because each plan is a
  genuinely bounded offer: surface layer, hairline border, `--lg-radius-lg`, `--lg-shadow-1`, one
  column, two from `60rem`. The current plan swaps its border to the accent and carries a Badge.
  The price is `--lg-type-24` bold in tabular figures with its period and note muted; the actions
  sit at the card's foot and fill the width below `40rem`. Refund lives below the cards behind a
  hairline, as plain text and one danger action, its outcome an inline status line. No comparison table, no "most popular" emphasis.
- **Generate.** A single-column flow (prompt, consent, review) with prose capped at `65ch`. The
  consent dialog shows a four-line summary, then a ghost `Show all details` toggle that reveals
  the full blocks; it opens collapsed every time. The prompt fields sit on the raised layer with a `--lg-color-border-strong` hairline and
  `--lg-radius-sm`; a counter `104/1000` in tabular figures trails the helper text and turns
  danger once it is too long; it is not a live region. A `Try:` row of pills (44px, wrapping)
  sits under the field, and a click on typed text asks "Replace what you wrote?" inline. A resumable generation is a
  Notice strip: the info tone while it is still being made (`Open`, no Discard), and once it is ready the title line, one excerpt-and-age line, a ghost `Discard` and a primary `Review it`. Discard opens a danger dialog with `Keep it` focused. A failed generation is a danger-toned strip (`We couldn't generate it`, with the refund line only for the generic failure) above a bordered `Your concept is kept` card, with `Try again` primary and `Edit concept` secondary. An already-saved draft is a plain status block: a semibold heading naming the sheet, one line, then `Open sheet` primary (or `Generate another` primary without a sheet), `Generate another` and a ghost `Back to sheets`. Consent is a definition list of muted points under one intro, and the privacy
  policy opens in the Document dialog. On Free the AI entry carries a Pro badge and opens the
  upgrade dialog, which lists the paid limits as hairline-bordered rows with the AI allowance on
  the surface layer and an accent border.
- **Generate review bar.** The review is the tabbed sheet itself. A sticky bar on the surface
  layer with an accent border, the shadow token and the radius holds the title, the line "Not saved
  yet. Change any value before you save.", `Regenerate` (secondary) and `Save to my sheets`
  (primary); on a phone it wraps with 44px targets. The tab band sticks under the bar at every
  width, and the review note sits below the bar.
- **Campaign and Join.** The Campaign page header pairs a ghost back arrow (a `--lg-size-control`
  target named "Back to your Campaigns") with the title and the role pill under it; its actions sit
  at the trailing edge, each `--lg-size-control` high: `Leave campaign` (everyone but the owner,
  muted text in a hairline border), `Invite players` (GMs, primary) and, for the owner, a square
  gear named `Campaign settings` that shows the name as a tooltip and sits on the raised layer while
  open. Their panels open full width below. On a phone the actions wrap to a second row only when
  they do not fit, and the chat button is a quiet icon at the end of the navigation bar.
  For a GM the page is one column: `Party` first, a card per member (players with a character, then
  without, then GMs), a grid from a `48rem` container and a sideways-scrolling row below it. A player
  card has an accent top edge, a GM card a neutral one, and a card without a character is dashed; the
  name is the card's one link and `⋯` holds Promote, Demote and Remove, the last in danger text.
  Below it one bordered board of two halves, `Hidden` and `Players can see` (success edge and surface
  layer), side by side from `48rem` and stacked below: a tile per NPC or enemy with `Reveal` primary
  or `Hide` outlined and `⋯` for Unlink on the viewer's own, and a dashed `New NPC/enemy` button
  that opens one dialog to create or link. Section headings are `--lg-type-20` with a muted tabular
  count beside them.
  A first step not yet done is one surface card in the place of its section: `Invite players` while
  the owner is the only member (accent top edge, share link, primary `Copy link`, invite code; no
  header button), and `Add an NPC or enemy` while none is linked. With both pending the two sit side
  by side from `48rem`, `New NPC/enemy` outlined; alone, the NPC card takes the accent edge and a
  primary button at the trailing edge. `Campaign settings` opens with the invite code and `Make a new
  invite code`.
  For a player the page is one column: `Your character` first, a bordered surface block with an
  accent top edge holding either the link form and create button, or the name at `--lg-type-30`
  with `Open sheet` primary and `Change character` outlined; then two bordered boxes, side by side
  from `48rem`, of hairline-divided rows: NPCs and enemies (name with a success dot) and Party.
  `Change character` is the one dialog, a bottom sheet on compact widths, ending in a ghost danger
  `Unlink my character`.
  Join is the same page title over one form capped at `36rem`. Long names and invite codes wrap
  anywhere, never overflow.
- **Privacy (`/privacy`).** Public and outside the shell, so it follows the stored or system theme
  on the base semantic layer rather than the stage world: the page background, prose at
  `--lg-type-16` capped at `--lg-size-content-max`, accent links that wrap anywhere. Inside the
  app the same text opens in the Document dialog instead of navigating away.
- **States (loading / empty / error / not found).** Each is designed: a short line of plain text
  and, where there is an action, one control. No illustration, no demo data.
- **Overlays.** Creation flows, destructive confirmations, blocking errors, the dice expression
  editor and the roll-mode choice use the one dialog pattern; everything else stays inline.
- **Dice.** A Row's dice controls sit at the trailing edge of its label, in every Row kind, so they
  always sit right before the value; a label beside them keeps whole words. Roll is the action of the
  table and the only outlined control: raised fill, `--lg-color-border-strong` hairline (accent on
  hover and press), `--lg-radius-md`, an accent die drawn as a bare outline in the shape of the
  expression's leading die (d4, d6, d8, d10, d12 or d20; a d100 draws the d10; no leading die or
  an uncommon one draws the d20) and the dice it throws in semibold tabular
  figures (`d20`, `2d6+d4`; numbers and Fields are left to the result panel; the word `Roll` when it
  throws none). Its accessible name is the Row plus those dice (`Roll Initiative, d20`); a press scales
  it down slightly, zeroed under reduced motion. Edit is a ghost pencil icon on a `--lg-size-control`
  target, muted until hovered; on a Row whose dice are off it draws a struck-through die instead, the
  way back. A Section's dice button is the same ghost die icon at the title row's trailing edge,
  costing no line: muted while the Section has no expression of its own, text colour once it has one.
  Icon-only buttons carry their full name as `aria-label` and `title`. Below `40rem` the Row's
  controls drop under the label text, inside the label column, and the Roll drops its die, so a
  Row with dice keeps its value on the same guide as every other Row. The editor is the dialog: title, the Section note when editing a Section, the
  `Expression` field, the two quiet ghost alternatives (`Use the Template dice`, `No dice`), then a
  hairline and the commit pair (`Keep current dice` secondary, `Save dice` primary). The Roll result
  floats at the bottom of the viewport above the sticky footer or the preset pending bar
  (`--lg-shadow-2`, raised, a short rise-in zeroed under reduced motion), moves with that surface
  when it appears, grows or leaves, names the rolled Row beside its total and lists every die and
  number; it keeps the last three results of the session, newest first, separating them with a
  hairline (a fourth result drops off the oldest, and older totals step down to `--lg-type-18`).
  A roll made with advantage or disadvantage names the mode beside its total at
  `--lg-type-13` semibold, lists every thrown d20 in muted figures with the dropped one struck
  through and the kept one in text colour semibold, and reads the whole thing in `dice.keptRolls`.
  It never traps focus and closes on its × or Escape, which also clears the history and starts the
  next roll from an empty panel.
