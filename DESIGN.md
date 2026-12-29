# DESIGN.md — the visual contract for the web client

This document is **the sole written source of the visual values and rules** for every screen under
`web/src/`. Where `web/AGENTS.md` and this document could disagree, this one wins and the
disagreement is a defect. `web/AGENTS.md` keeps the development, security and architecture rules
and points here for anything visual.

The detail lives in the files under `docs/design/`, which are part of this document; each section
below that moved there names its file.

The rules are enforced by tests, not by memory: the token source is mirrored in
`web/src/theme/tokens.ts`, the contrast pairs are asserted per theme, and a source scan keeps literal
colours and pixel values out of every component directory (`web/src/theme/` is the one sanctioned
exception, because it is where the literals are declared).

---

## Principles

- **Usability first; hierarchy guides the eye.** Size, weight, colour and elevation say "read this
  first". If a screen is only legible because everything is emphasised, nothing is.
- **Comfortable density, not sparse and not cramped.** Group and align so the eye scans; never go
  below the token sizes to gain density, and never pad a screen out to fill space.
- **Accessible by default.** AA contrast in **both** themes, a visible focus ring on every
  focusable control, and a keyboard-only path through every surface.
- **Token-only, zero dependencies.** There is no UI library, theme framework or font package: the
  design system is the tokens plus plain CSS plus convention.
- **Restraint.** One accent per theme, subtle depth, no decoration that does not carry data or
  hierarchy.

---

## Token architecture

See [docs/design/foundations.md](docs/design/foundations.md).

---

## Colour (Colors)

See [docs/design/foundations.md](docs/design/foundations.md).

---

## Typography

See [docs/design/foundations.md](docs/design/foundations.md).

---

## Spacing and layout

See [docs/design/foundations.md](docs/design/foundations.md).

---

## Radius, border and elevation

See [docs/design/foundations.md](docs/design/foundations.md).

---

## Motion

See [docs/design/foundations.md](docs/design/foundations.md).

---

## Component specifications (Components)

- **Shared primitives layer (`web/src/ui/`).** The sanctioned base layer holds the five primitives —
  action (`button`), field (`field`), checkbox (`checkbox`), dialog (`dialog`) and notice (`toast`),
  now joined by the `Notice` strip, the `Select` control, the state primitives
  (`EmptyState`/`ErrorState`/`LoadingState`), `PageHeader` and the one `icons` module — plus the
  focus trap (`focus_trap`). Every visual value comes from `--lg-*` tokens; no feature directory is
  imported. The class convention is `lg-<block>__<element>--<modifier>`.
  **All buttons use `Button` (`web/src/ui/button.tsx`), all modals use `Dialog`, and every icon comes from
  `web/src/ui/icons.tsx`.** A screen does not build its own button, overlay or glyph.

Every other component is specified in [docs/design/components.md](docs/design/components.md).

---

## Landing surface

See [docs/design/screens.md](docs/design/screens.md).

---

## Signed-in app

See [docs/design/app.md](docs/design/app.md), which also covers Campaign chat, Arrange mode and sheet navigation; the sheet surface is in
[docs/design/sheet.md](docs/design/sheet.md).

---

## Accessibility

- **AA in both themes** for every declared foreground/background pair (body text 4.5:1, focus ring
  3:1), asserted from the token values.
- **Visible focus** on every focusable control, from `--lg-focus-width`, `--lg-focus-offset` and
  `--lg-color-focus`; a focused control is distinguishable from a hovered one. The focus ring is
  never removed without a replacement.
- **Keyboard-first:** tab order follows visual order, there are no keyboard traps, and `Esc`
  dismisses the topmost dismissible surface.
- **Native controls match the theme** through `color-scheme`.
- **Reduced motion** is honoured.

---

## Security posture

- **No DOM injection sinks:** `dangerouslySetInnerHTML`, `innerHTML`, `eval`, `new Function` and
  `document.write` are forbidden (ESLint fails the build on them). Data is rendered as text.
- **No third-party scripts, styles or fonts.** Everything is self-hosted and same-origin, so a
  strict Content-Security-Policy can be enforced later; the theme boot script is same-origin and
  classic, so `script-src 'self'` already permits it with no inline script and no policy hash.
- **No credentials in JavaScript-readable storage.** The theme preference may live in
  `localStorage` because it is not a credential; the refresh credential stays an `HttpOnly` cookie
  and the access token stays in memory.
- Every user-facing string resolves through `web/src/l10n/strings.ts`; all code, comments and copy are
  English.

---

## Per-screen patterns

See [docs/design/screens.md](docs/design/screens.md).

---

## Enforcement

- `web/src/test/tokens_used.test.tsx` forbids hexadecimal colours and pixel values in the scanned
  component directories and asserts every referenced token resolves. `web/src/theme/` is the documented
  exception where the literals live.
- `web/src/test/tokens_contrast.test.ts` resolves both themes and asserts every declared pair meets its
  minimum.
- `web/src/test/self_hosted_assets.test.ts` asserts the font is declared, preloaded and same-origin with
  its license, and that no theme source or document head reaches a third-party origin.
- The shell, responsiveness and browser suites assert the two-region shell and the no-third-region
  rule; `web/src/test/design_guidelines.test.ts` asserts this document carries its mandatory sections
  and that `AGENTS.md` restates no visual value.
- `npm test`, `npm run lint` and `npm run typecheck` must stay green; a behaviour change ships its
  tests in the same commit.

---

## Anti-patterns

| Avoid                                                                                | Instead                                                                                                 |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------- |
| Cards for everything                                                                 | Dividers + section headers; cards only for genuinely bounded objects                                    |
| Gradients, glow, glassmorphism / backdrop blur                                       | Flat surfaces, opaque surfaces with hairline borders                                                    |
| Heavy or decorative shadows                                                          | One of the three elevation steps                                                                        |
| A second accent, or the accent used decoratively                                     | One accent per theme, reserved to action / active / selection                                           |
| Hardcoded hex, pixel or pixel-font values in a component                             | A `--lg-*` token; add one in both themes if it is genuinely missing                                     |
| Body text or an accent label that fails AA                                           | Adjust the token until the both-theme assertion passes                                                  |
| Animation longer than 240 ms, or that ignores reduced motion                         | A declared duration and easing, zeroed under `prefers-reduced-motion`                                   |
| Large decorative headings, hero text, pill buttons, emoji icons, "AI SaaS" aesthetic | The declared type scale and the restrained component set (the landing surface alone has display titles) |
| Floating action buttons, a bottom navigation bar, swipe-only actions                 | A persistent top navigation at every width and a fixed footer/toolbar action                            |
| Decorative illustrations, including empty-state art                                  | One line of plain text                                                                                  |
| Icon overload or icon-only controls without an accessible name                       | Text labels; icons only for universally recognised actions, always named                                |
| Placeholder rows, lorem text or demo data                                            | A designed empty state                                                                                  |
