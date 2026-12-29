# Web client: Code map

Part of [Web client](../web-client.md).

## Code map

| Path | What it owns |
| --- | --- |
| `web/index.html` | Document head, the `viewport-fit=cover` viewport that lets surfaces reach the phone safe-area insets, theme boot script, font preload, icons and manifest links, and the `google-adsense-account` meta tag that lets AdSense verify the site without loading a script; no inline script. |
| `web/public/theme-init.js` | Pre-paint theme resolution from `lg.theme` or the system preference. |
| `web/public/manifest.webmanifest`, `web/public/icons/`, `web/public/images/` | Installability identity, icon set and local imagery. |
| `web/src/main.tsx` | Trusted Types installation, runtime configuration load, root render, service-worker registration, startup failure. |
| `web/src/app/routes.ts`, `router.tsx`, `providers.tsx` | Declared routes, route tree, auth gate placement, and the client/session/store/query composition. |
| `web/src/shell/trail_model.ts` (route-derived trail and the switchable-level rule), `trail_switcher.tsx` and `trail_siblings.ts` (level chevron, sibling lists), `trail_phone_switcher.tsx` and `trail_destinations.ts` (full-width phone switcher and its destinations), `web/src/ui/switcher_panel.tsx`, `switcher_rows.ts` and `switcher.css` (reusable switcher panel), `trail_names.tsx` (live names and the trail host context), `app_shell.tsx`, `top_nav.tsx`, `trail_bar.tsx`, `nav_entry.tsx`, `nav_paths.ts`, `session_nav.ts`, `compact_nav.ts`, `not_found.tsx` | Two-region shell, the trail bar from 640 px and its compact phone form below it (their media query), the shared session and sign-out state, payment banner and fallback screen. `web/src/ui/disclosure.ts` is the menu behaviour both use. |
| `web/src/shell/leave_guard.ts`, `shortcut_registry.ts` | One active leave guard and the central keyboard map. |
| `web/src/shell/brand_mark.tsx`, `payment_banner.tsx` | Inline brand mark and the billing-problem banner. |
| `web/src/auth/auth_gate.tsx`, `auth_session.ts` | Cold-start restore, session state machine, single-flight refresh, code step and sign-out. |
| `web/src/api/client.ts` | One typed method per consumed operation. |
| `web/src/api/transport.ts`, `authenticated_transport.ts`, `request.ts` | Fetch adapter, Bearer/refresh decorator, URL and body building, timeout, retry and conditional reads. |
| `web/src/api/envelope.ts`, `errors.ts`, `error_mapper.ts` | Envelope decoding, typed failures, code-to-kind mapping and failure copy. |
| `web/src/api/config.ts`, `runtime_config.ts`, `csrf.ts`, `auth_api.ts` | Base-address resolution, runtime document, CSRF cookie and auth operations. |
| `web/src/api/models/`, `web/src/api/parse.ts` | Decoders for templates, sheets, layout, dice, plan, billing, generation and campaigns; defensive payload helpers. |
| `web/src/realtime/` | The Campaign chat socket client, protocol decoders and the `useCampaignChat` hook: ticket, subscribe, resume, backoff and pending sends. |
| `web/src/chat/` | The Campaign chat panel and phone bottom sheet: message rows, composer, history paging, connection and rate-limit states, delete confirmation, the per-device unread store and the desktop body-space reservation. |
| `web/src/api/fixtures/` | Real captured requests and responses plus the capture script and inventory. |
| `web/src/pwa/sw.ts`, `cache_rules.ts`, `register_sw.ts`, `trusted_types.ts` | Precache and runtime cache rules, shell fallback, external registration and the Trusted Types policy. |
| `web/src/theme/theme.ts`, `use_theme.ts`, `tokens.css`, `tokens.ts`, `base.css`, `fonts.css` | Theme store, hook, token declarations, base styles and the vendored font face. |
| `web/src/sheet/` (with `engine/`, `library/`) | Sheet open, edit, preview, save, drafts, Dice, Arrange and the per-template sheet presets; see [sheets.md](../sheets.md). |
| `web/src/sheet/preset/`, `web/src/sheet/inline_edit.tsx` | Per-template sheet presets (including the composable library in `preset/compose/`: the data-only `PresetConfig` contract, `presetFromConfig`, the pure `configPathErrors` validation and its `preset_config_paths.test.ts`, the registered `fifth_character` and `fifth_stat_block` configs, the generic identity-header, stat-pill, pips, ability-grid, save-list, skill-list, hit-point-track, conditions, Record-table, Reset-bar, Roll-mode-bar and text-fields, field-group and Dice-formula pieces, the `preset_fifth_a11y` accessible-name, Tab, Enter/Space and reduced-motion sweep; stat pills and the score pieces take an optional `row` for a Section expression that reads its Row's columns), their responsive body layout (a preset keeps a wide 85rem pagees and skills and attacks and spells, two columns near 1100px and one on a phone, while the compose configs lay their column blocks out with auto-fit 20rem tracks, with ability names stacked above their medals in narrow layouts; rollable values take a quiet dashed underline and the accent only on hover or focus, while every typeable value is a bordered box), the floating preset save bar over the edit store (a preset draws no footer and there is no Play/Edit mode), the reusable roll target (`rollable_value.tsx`) and the reusable inline-edit control (inline when wide, a schema-typed bottom sheet on a phone). |
| `web/src/ui/` | Shared button, field, checkbox, select, dialog, focus trap, toast, notice, page header, state, icon and tab bar (`TabBar`, `TabPanel`), radio cards (`RadioCards`) primitives. |
| `web/src/catalog/template_name.tsx` | The one Template name with its Game system notice as a guarded same-origin link; a Template without a notice draws the name alone. |
| `web/src/l10n/strings.ts` | English copy catalog and the parameterised resolution. |
| `web/src/landing/` | Public home screen with its hero and playable preview sheet (`hero_sheet.tsx`), the public `/demo` page (`demo_screen.tsx`) with its own short header and footer, and the lazy 5E Character demo over the composable 5E preset (`fifth_demo_sheet.tsx`, `fifth_demo_character.ts`, which decodes `fifth_character_template.json`, a copy of the golden `testdata/templates/fifth_character_v1.json` kept inside `web/` because the web image builds with `web/` as its Docker context, `demo_provider.tsx`, `demo_store.ts`, and `template_derivation.ts`, which evaluates a Template's formulas for the in-memory sheet), the reusable sign-up CTA intent and its post-auth 5E Character sheet starter, the interaction signal that reveals the contextual CTA, stage colour and local hero images. |
| `web/src/legal/` | Privacy policy sources, markdown parser, full screen, consent dialog, the SRD attribution screen (`web/src/legal/srd_screen.tsx`) and the `/legal` notices screen (`web/src/legal/legal_screen.tsx`, `legal.css`, `queries.ts`). |
| `web/src/library/` | IndexedDB sheet store, cache and draft helpers, session-data sweep. |
| `web/src/types/trusted_types.d.ts` | Trusted Types declarations for TypeScript. |
| `web/src/test/`, `web/e2e/` | Vitest and Playwright suites; tests are flat with feature prefixes. |
| `web/config/security_headers.ts` | Development headers and the policy mirror asserted by tests. |
| `web/nginx.conf`, `web/docker-entrypoint.d/40-runtime-config.sh`, `web/Dockerfile` | Static hosting, cache rules, SPA fallback, runtime `/config.json` and `/ads.txt`, the static `/robots.txt` (`web/public/robots.txt`, allows every crawler), and the container image. |
| `deploy/traefik/dynamic.yml` | The production web router and its security-header middleware. |
