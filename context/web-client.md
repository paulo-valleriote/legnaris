# Web client

## Purpose

The product client: an installable React PWA that serves the public landing, live demo, privacy and SRD attribution pages, gates the workspace behind the browser session, and renders every screen on one typed network layer. It owns the shell and navigation, the route table and leave guard, keyboard shortcuts, the theme, the shared UI primitives, the English copy catalog, the offline shell and service worker, and the client half of the security posture. Feature screens (sheets, dice, generation, billing, campaigns, account) are described by their own context files; this file covers the platform they mount on.

## Why

- **PWA over a desktop app.** Players use the sheet on a phone at the table, so one installable, same-origin client reaches every device with no installer, no Windows cross-build and no separate release channel. The cost is that the client lives inside browser capabilities: no native file access, no reliable background execution, and installability depends on HTTPS and a valid manifest.
- **No general state library.** Server state belongs to TanStack Query; per-field and per-viewer state belongs to small stores read through `useSyncExternalStore`. A mutation rebuilds only the controls subscribed to the changed path, and the client adds no state package. The cost is hand-written stores, subscription cleanup and immutable snapshots instead of generated selectors.
- **Self-hosted everything but ads.** Scripts, styles, fonts, images and icons come from the app origin, so `style-src` stays `'self'`; only the AdSense and CMP origins the ad unit needs are added to `script-src`, `connect-src`, `frame-src` and `img-src`. The cost is vendored Geist and Bricolage Grotesque woff2 files plus their licenses, a larger bundle, and releasing a new build for every asset change.
- **Accessible overlays over native `<dialog>`.** `role="dialog"`, `aria-modal`, a focus trap and a dialog stack work in every browser and in jsdom, which does not implement `showModal`; the cost is owning focus entry, Escape ordering, scrim clicks and focus restoration.
- **One transport and memory-only credentials.** Every request crosses one transport, the refresh credential is an `HttpOnly` cookie, and the access token lives only in module memory. A script cannot persist a credential across reloads; the cost is that a reload starts unauthenticated until the single-flight refresh completes and every protected call needs the transport decorator.
- **Runtime API origin and ads.** The container writes `/config.json` from `API_BASE_URL` plus the optional AdSense client and slot ids, so one image serves every environment and changing them needs a restart, not a rebuild; a valid client also publishes `/ads.txt`. The cost is asynchronous boot, a read that must never be cached, and a visible startup failure when the value is malformed.
- **Client-side routing with a host fallback.** `BrowserRouter` plus the host's `try_files` fallback keeps deep links working and makes the route table one declarative list. The leave guard is a small shell registry rather than a router blocker because the app does not mount a data router; the cost is that browser-back and a manual reload are not intercepted, only in-app navigation.
- **Typed failures and pinned captures.** A refusal becomes a `FailureKind` the interface can render, and real captured responses pin the wire contract with no backend in CI. The cost is maintaining the mapping and regenerating captures deliberately whenever the backend contract changes.
- **Landing, live demo and legal are public, the product copy is English.** The landing page and the interactive demo market the product before sign-in, and the privacy policy ships as English and Brazilian Portuguese content chosen from the browser's languages. The interface itself has one English copy catalog; a full locale switch is not built.

## Flows

### App boot and session gate

```mermaid
flowchart TD
  A[index.html] --> B[theme-init.js sets data-theme before paint]
  B --> C[main.tsx installs the Trusted Types default policy]
  C --> D{loadApiConfiguration}
  D -- VITE_API_BASE_URL set --> E[resolve the build value]
  D -- absent --> F[GET /config.json, no-store]
  F --> G[resolve apiBaseUrl or the production default]
  E --> H[createRoot]
  G --> H
  D -. invalid value .-> X[role=alert message, no app rendered]
  H --> I[BrowserRouter > AppProviders > AppRoutes]
  I --> J[AuthGate calls session.restore: one refresh]
  J -->|restoring| K[stage and restoring status]
  J -->|authenticated| L[AppShell: navigation and main content]
  J -->|unauthenticated| M{path is / and no form restored?}
  M -- yes --> N[LandingScreen]
  M -- no --> O[AuthScreen, the pending code step, or the password recovery screens]
  L --> P[route screen]
  H --> Q[register the service worker]
```

`AppProviders` constructs the fetch transport, the auth API, the session, the authenticated transport, the API client, the IndexedDB sheet store, the view storage and the query client.

`/forgot-password` posts the email to `POST /v1/auth/password/forgot` and always shows the generic sent state, even for an unknown email, then links to the reset screen with that email prefilled; `/reset-password?email=` takes the email, the 6-digit code and the new password, enforces eight characters and a matching confirmation, maps `OTP_INVALID` to the expired-code copy, and on success commits the returned session and enters. Resending calls the forgot endpoint again with a 60 s cooldown and the 429 wait. Both routes are public and leave once authenticated. The calls live in `auth_api.ts`, mocked until the backend contract lands. Tests may inject any of them. The theme store follows `lg.theme` when present and the live system preference otherwise; the head script repeats the same resolution before the first paint so the wrong theme never flashes.

### An API call through the transport and error mapper

```mermaid
sequenceDiagram
  participant S as Screen
  participant C as ApiClient
  participant A as AuthenticatedTransport
  participant N as Fetch transport
  participant M as Envelope and mapper
  S->>C: named operation
  C->>C: caller builds URL and body, credentials omit, 5 s abort
  C->>A: HttpRequest
  alt /health or /v1/auth/*
    A->>N: pass through
  else protected path
    A->>A: attach Bearer when a memory token exists
    A->>N: request
    N-->>A: status and body
    A->>A: reject with SessionChangedError when the session version moved during the call
    alt 401 after a token was sent
      A->>A: session.refresh(), single flight
      A->>N: replay once when the session version is unchanged
    end
  end
  N-->>C: status, body, retry-after, etag
  C->>M: decodeEnvelope
  alt 2xx
    M-->>C: data through the operation decoder
  else 4xx or 5xx
    M-->>C: DomainFailure with code and status
    C->>M: classifyDomainFailure maps the code to a FailureKind
  else unreadable body
    M-->>C: DefensiveParseFailure
  end
  C-->>S: typed payload or typed failure
  S->>S: failureCopy resolves the English message
```

A transport-level failure repeats a `GET` once after 300 ms and never repeats a write; once both attempts fail the call is `offline`. A received HTTP failure is classified immediately and is not retried. A rejected base address raises `ConfigurationFailure` before the first request.

### Offline behavior

```mermaid
flowchart TD
  A[first successful load] --> B[service worker precaches the built shell, excluding /auth/ and /csp-report]
  B --> C[activate claims clients and deletes the legacy runtime cache]
  C --> D{request}
  D -- navigation: network first, not /auth or /config.json --> N[network only]
  N -- network fails --> E[serve the precached /index.html shell at any in-app path]
  D -- same-origin GET, no Authorization, not /config.json or /auth --> F[stale-while-revalidate pwa-runtime-static]
  D -- API origin, auth path or write --> G[network only]
  H[sheet edit] --> I[pending delta and dice]
  I -- every 60 s --> J[best-effort draft write to IndexedDB]
  I -- save or preview fails offline --> K[write the draft immediately, then say kept or not kept]
  L[open a sheet] --> M[GET /v1/sheets/:id, then GET /v1/templates/:id]
  M --> N[NOT_FOUND evicts the cached sheet and both drafts]
  O[sign-out or forced unauthorised] --> P[clear all IndexedDB records]
```

The shell and static assets load offline; product data does not. The API is a different origin, so the service worker never caches it, and the open flow always asks the network. Drafts make a successful open restorable, and an offline save keeps the pending work on the device with a manual retry.

### In-app navigation and the leave guard

```mermaid
flowchart LR
  A[activate a navigation entry] --> B{leaveIsGuarded?}
  B -- no --> C[navigate]
  B -- yes --> D[requestLeave]
  D --> E[the screen's one confirmation modal]
  E -- cancel, Escape or scrim --> F[stay]
  E -- confirm --> G[discard pending work, then navigate]
```

Only one guard is registered at a time. The screen owns the modal, so the refresh guard and the leave guard share one surface instead of stacking.

## Contracts

The contracts live in one file per subject. Read the one that covers the change, and update it there.

| File | Covers |
| --- | --- |
| [shell](web-client/shell.md) | Routes, shell, menus, phone trail, leave guard, shortcuts, theme, local records, query cache |
| [public-pages](web-client/public-pages.md) | Landing, live demo, legal pages, ads |
| [copy-and-ui](web-client/copy-and-ui.md) | English catalog, generation gate, shared primitives, menus on phones, tab bar |
| [api](web-client/api.md) | Versioning, API surface, realtime chat, decoding, errors, credentials, offline, captures, security |

## Code map

See [code-map](web-client/code-map.md).

## Tools & dependencies

- React 19 and React DOM, Vite 8, TypeScript 6 and React Router 7.
- TanStack Query for server state; `idb` for IndexedDB; `@dnd-kit` core/sortable/utilities for the Arrange mode drag; `workbox-*` with `vite-plugin-pwa` in `injectManifest` mode for the service worker.
- Vitest, Testing Library, jsdom, `fake-indexeddb`, Playwright and axe for unit, rendering, contract and browser coverage.
- ESLint 9 with the TypeScript, React, hooks, accessibility, `no-unsanitized` and security plugins; Prettier; Node 24.
- nginx as the static host, Traefik as the TLS edge and header emitter, Docker Compose for deployment.
- Geist (`web/public/fonts/geist/`) and Bricolage Grotesque 800 (`web/public/fonts/bricolage/`) are vendored with their OFL licenses; no font, UI kit, icon pack, state library, HTTP wrapper or i18n runtime is installed.
- No runtime package is added without strict necessity. The drag trio is the one justified exception, because accessible pointer, touch and keyboard reordering with announcements is not worth hand-rolling; a design-system package never is.

## Known limits

- A Campaign sheet's switcher shows no detail on NPC and enemy rows, because the Campaign sheet and NPC lists carry no summary (see [campaigns.md](campaigns/flows.md)).
- Product data is not available offline. The shell and assets load, but opening a sheet still requires the API; cached sheet records are written but no screen reads them, and there is no Background Sync or offline write queue. An offline save keeps the draft and waits for a manual retry.
- The service worker registers with a prompt strategy but exposes no update prompt. A new build waits until the old clients close instead of applying on acceptance.
- Only in-app navigation runs through the leave guard. A manual reload or the browser-back gesture can discard work that has not reached the 60 s draft cadence.
- The theme store supports an explicit choice, but no theme control is mounted in the current surfaces; the effective theme comes from `lg.theme` or the system preference.
- The interface copy is English-only. The privacy policy is the only content with an English and a Brazilian Portuguese version; there is no runtime locale switch or translated UI.
- The production policy is strict, but the development server allows inline styles and the React refresh preamble by hash. Trusted Types default policy passes strings through; the protection rests on the CSP, the ESLint sink bans and React escaping, not on an HTML sanitiser.
- Invite codes travel in page URLs, so logs keep no path: the static nginx logs no request, `POST /csp-report` logs only the origin of each URL (a keyword or bare scheme stays), the API request log records the route pattern, and the Traefik access log drops `RequestPath`.
- The live contract suite needs a configured API and the capture script needs a local stack plus `mongosh` to read the one-time code; neither runs in ordinary CI.
- A malformed runtime configuration stops startup with a visible message instead of offering a degraded mode. A plaintext API base is reported on the resolved configuration but no surface warns about it.
- The demo sheet is ephemeral: it resets on every mount, writes no local record and makes no network request. The sheet lives only on the public `/demo` page and ships as its own lazy page chunk after the static copy, so the home's initial JavaScript carries no sheet code.
- The `/demo` sheet is the 5E demo: `web/src/landing/fifth_demo_character.ts` decodes `web/src/landing/fifth_character_template.json` (a copy of the golden `testdata/templates/fifth_character_v1.json`; `web_image_sources.test.ts` fails when the copy drifts from the golden or when production code imports a file outside `web/`, the web image build context) with `parseTemplateDetail` into a local `fifth_character_v1` sheet (`Ysolde Ashgrave`, a level 3 SRD 5.2.1 Cleric with the note `An invented character on the 5E Character template.` from the copy catalog), and `fifth_demo_sheet.tsx` renders it through `presetFromConfig(fifthCharacterConfig)` and the in-memory `DemoProvider`. Its derived values come from `template_derivation.ts`, which evaluates the Template's own formulas, so an edit recomputes the modifiers, saves, skills, passive Perception, armor class and spell values exactly as the server does. It makes no network request beyond loading its lazy chunks. The retired `fantasy_v1` demo (`demo_v1`, `demo_character.ts`, `demo_sheet.tsx`) is gone.
- Installability and the service worker are verified automatically only in Chromium; the other target browsers are checked manually per release.

The 5E Stat Block vitals use short visible labels (`preset.vitals.*` in `web/src/l10n/domains/landing.ts`: Initiative, Speed, Proficiency, CR, Fly, Swim, Climb, Burrow); the Template labels stay on the accessible names (LGN-692, see [sheets](sheets/fifth-edition-2.md)).

The player's Campaign screen keeps short visible labels with the full accessible name (`web/src/l10n/domains/campaigns.ts`): `Open sheet` is named `Open sheet of {name}`, and a single `New character sheet` button is named `New character for {name}` (LGN-760, see [flows](campaigns/flows.md)).
