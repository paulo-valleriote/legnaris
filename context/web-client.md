# Web client

## Purpose

The product client: an installable React PWA that serves the public landing, live demo, privacy and SRD attribution pages, gates the workspace behind the browser session, and renders every screen on one typed network layer. It owns the shell and navigation, the route table and leave guard, keyboard shortcuts, the theme, the shared UI primitives, the English copy catalog, the offline shell and service worker, and the client half of the security posture. Feature screens (catalog, sheets, dice, generation, billing, campaigns, account) are described by their own context files; this file covers the platform they mount on.

## Why

- **PWA over a desktop app.** Players use the sheet on a phone at the table, so one installable, same-origin client reaches every device with no installer, no Windows cross-build and no separate release channel. The cost is that the client lives inside browser capabilities: no native file access, no reliable background execution, and installability depends on HTTPS and a valid manifest.
- **No general state library.** Server state belongs to TanStack Query; per-field and per-viewer state belongs to small stores read through `useSyncExternalStore`. A mutation rebuilds only the controls subscribed to the changed path, and the client adds no state package. The cost is hand-written stores, subscription cleanup and immutable snapshots instead of generated selectors.
- **Self-hosted everything but ads.** Scripts, styles, fonts, images and icons come from the app origin, so `style-src` stays `'self'`; only the AdSense and CMP origins the ad unit needs are added to `script-src`, `connect-src`, `frame-src` and `img-src`. The cost is a vendored Geist woff2 plus its license, a larger bundle, and releasing a new build for every asset change.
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

`/forgot-password` posts the email to `POST /auth/password/forgot` and always shows the generic sent state, even for an unknown email, then links to the reset screen with that email prefilled; `/reset-password?email=` takes the email, the 6-digit code and the new password, enforces eight characters and a matching confirmation, maps `OTP_INVALID` to the expired-code copy, and on success commits the returned session and enters. Resending calls the forgot endpoint again with a 60 s cooldown and the 429 wait. Both routes are public and leave once authenticated. The calls live in `auth_api.ts`, mocked until the backend contract lands. Tests may inject any of them. The theme store follows `lg.theme` when present and the live system preference otherwise; the head script repeats the same resolution before the first paint so the wrong theme never flashes.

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
  alt /health or /auth/*
    A->>N: pass through
  else protected path
    A->>A: attach Bearer when a memory token exists
    A->>N: request
    N-->>A: status and body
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
  D -- navigation while offline --> E[serve the cached / shell]
  D -- same-origin GET, no Authorization, not /config.json or /auth --> F[stale-while-revalidate pwa-runtime-static]
  D -- API origin, auth path or write --> G[network only]
  H[sheet edit] --> I[pending delta and dice]
  I -- every 60 s --> J[best-effort draft write to IndexedDB]
  I -- save or preview fails offline --> K[write the draft immediately, then say kept or not kept]
  L[open a sheet] --> M[GET /sheets/:id, then GET /templates/:id]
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

- **Ads (`web/src/ads/`).** `/config.json` may carry `adsense: {client, slots: {catalog, campaigns}}` (strictly validated; invalid or unknown surfaces → no slot). `AdsProvider` loads Google's certified CMP (Funding Choices, TCF v2) and, only after a consent decision, the `adsbygoogle.js` script, and only while an eligible `AdSlot` is mounted; a declined consent sets `requestNonPersonalizedAds`. Script URLs pass the `lg-ads` Trusted Types policy, which admits only those two prefixes. `AdSlot` renders for Free accounts, reserves its height via `--lg-size-ad-slot` tokens, and is mounted only in the catalog and the campaign list (`ads_placement.test.ts` guards the list); the landing mounts no slot.

- **Routes.** `web/src/app/routes.ts` is the declared table. `/demo`, `/privacy` and `/srd` are public; the single `*` entry is the fallback; every other declared path is session-only and deep-linkable. An unknown path renders the designed not-found screen inside the shell. The host serves `index.html` for unknown paths; the service worker does the same for an offline navigation. An unauthenticated deep link carries a sanitised local `next` path to sign-in; protocol-relative and auth paths are rejected. The landing's sign-up CTAs carry `?start=fifth` through `web/src/landing/start_intent.ts`, and `start=fantasy` is an accepted alias for the same 5E Character Template; the auth gate reads either after authentication and opens a new 5E Character sheet, while other entry points keep the catalog flow. The starter strips the intent from the address with a replace navigation before it posts the sheet, so reloading the address cannot create a second sheet.
- **Shell.** Two regions only: `LeftNav` and `main`. The navigation column paints its surface and trailing hairline across the full page height, and a viewport-high sticky rail inside it keeps the links and Sign out in place while a long page scrolls; below 640 px the same `nav` is a static top bar. The payment-issue banner sits at the top of the content when cached plan data reports a billing problem. The landing page, the live demo and the auth stage own their own layouts and set the browser `theme-color` to the stage ground.
- **Public pages.** The home at `/` leads with proof: the headline, the lead, a primary `Try the live sheet` link to `/demo`, a secondary `Create your character sheet` sign-up action and a small muted `5E compatible` note under them (no badge above the headline), over the photograph of a lava-lit ruin whose castle crowns the chain card on wide screens and is cropped into frame on a phone, beside the interactive derivation chain (`web/src/landing/derivation_chain.tsx`: a group titled by its level-2 heading `Change one number. Watch the rest follow.`, one Strength score with lower and raise steppers, recalculating the modifier, attack bonus and carrying capacity in local state; under the copy on a phone; it ships with the page, so the hero waits on no lazy chunk, and it lifts in without an opacity fade). Below come a game-moments section on the hero's own ground (hit points under damage, a spell slot spent, a long rest), a game-master section on the band whose steps sit beside `CampaignPreview` (`web/src/landing/campaign_preview.tsx`: an invented Campaign with two linked player sheets and one NPC whose `Reveal to players` toggle flips its visibility and announces it in local state, reusing the Campaign screen's copy), the FAQ, and the close: the closing title, the three steps under a small `Three steps to the table.` heading (in one row on wide screens) and one sign-up action, with sign-in left to the top bar; section titles take `--lg-type-display-sm` under the hero and closing `--lg-type-display-md`, and section leads `--lg-type-18`; all copy from the catalog and the hero images from the app origin. The lead, step 1 and FAQ name the 5E Character and 5E Stat Block templates as SRD 5.2.1 implementations. `MomentsSlot` (`web/src/landing/moments_slot.tsx`) mounts the lazy `GameMoments` chunk behind a `Suspense` skeleton of three card shells at the real card height (a `status` naming the wait) and an error boundary whose `Try again` re-imports the chunk after a failed load (`web/src/landing/game_moments.tsx`): the real hit-points track and spell-slot pips over an in-memory `DemoProvider` on the 5E demo character (the hit-points card appears only here), with one action per moment (take damage, spend a spell slot, take a long rest that restores hit points and clears every spent slot), an accent `Try it` hint per moment (the same cue as the derivation chain) and a polite result line; an action moves focus to that line, so a control that exhausts or removes itself never drops focus to the page. The home's sticky mobile sign-up bar stays hidden and `inert` until the hero actions leave the viewport (an `IntersectionObserver`; without one it shows). The new-account form states `Free to start. No card needed.` and offers `Try the live sheet first` to `/demo` unless it is opening a shared sheet. Signed modifiers draw a typographic minus (U+2212). Every home sign-up action is labelled `Create your character sheet` (the `/demo` page uses `Start my sheet`); the word archive is gone. The home carries no ad slot and never mounts the sheet. It reports one anonymous visit and its sign-up CTA clicks as fire-and-forget beacons whose body carries only the event name; the endpoint stores no cookie or identifier. `/demo` is public, loads as its own lazy page chunk (`web/src/landing/demo_screen.tsx`) and shows a short header (title, one-line lead, `Back to home`) over a second `Suspense` boundary for the lazy `FifthDemoSheet` (`web/src/landing/fifth_demo_sheet.tsx`): the real 5E Character Play components over the in-memory 5E demo character, with a local edit store and `template_derivation.ts` recomputing the Template's own formulas, and no API or auth call. The lead tells the visitor to tap a modifier to roll it or a value with a pencil to change it. The demo provider reports its first edit or roll, which reveals the contextual sign-up CTA, and a sticky sign-up CTA covers narrow viewports once the visitor has interacted (hidden and `inert` before). Once a value is edited, the pending card takes that role: `DemoScreen` passes `FifthDemoSheet` a `Start my sheet` link as its `pendingAction`, the card's note reads `Demo only: changes reset when you leave`, Preview and Save are not drawn, and the sticky bar is hidden while the card shows (the card then sits at the bottom edge on a phone). Every demo conversion action is labelled `Start my sheet` (header, end block, sticky bar, pending card), uses `signUpCtaPath('fifth')` and reports a CTA click; below 400px the header drops the wordmark to keep both header actions on one line. The end block is a flat raised surface with no gradient. The demo's character heading is level 2 under the page's one H1, its note names the 5E Character template, and its footer links `/srd`. `/privacy` renders the policy for `en` or `pt-BR` from the browser's languages; a small markdown parser produces typed blocks, and bold runs and HTTP links become React elements. The same article opens in a dialog from the account and generation surfaces. No policy text is injected as raw HTML. `/srd` is a separate public page beside `/privacy` (`web/src/legal/srd_screen.tsx`) that renders two fixed paragraphs from the copy catalog: the System Reference Document 5.2.1 attribution to Wizards of the Coast LLC with the dndbeyond and Creative Commons links as plain text, and the statement that Legnaris adapts those rules into sheet fields, formulas and labels. It carries no further publisher credit and no disclaimer; the landing FAQ and footer and the `/demo` footer link to it.
- **Phone navigation.** Below 640 px `LeftNav` keeps the brand mark and one control-height menu button (`aria-expanded`, `aria-controls`); Catalog, Your sheet, Plans, Campaigns, Account and Sign out open in one panel under the bar. Opening moves focus to the first destination; Escape, an outside tap, a destination, sign-out or a resize to desktop closes it, and Escape or an outside tap restores focus to the button. The current route keeps `aria-current="page"` on its link. The panel overlays the content but is not a second shell region; from 640 px the sidebar is unchanged. `useCompactNav` follows the same `(max-width: 39.99rem)` query as the CSS.
- **Leave guard.** `registerLeaveGuard` stores one active guard; `leaveIsGuarded` and `requestLeave` are the only queries `LeftNav` makes. Pending values, dice, a pending arrangement and an in-flight layout commit all count as work to confirm. The Template notice link asks the same guard before it navigates, so a notice never bypasses unsaved work. Browser-back and a manual reload are outside this registry.
- **Shortcuts.** `SHORTCUTS` is the one action-to-key map: save is Ctrl/Cmd+S, refresh is F5. The mounted sheet registers one handler; the document listener prevents the browser default and dispatches to the latest handler. Unmounting removes it.
- **Theme and local records.** The theme is exactly `light` or `dark` under `lg.theme`; an explicit choice stops the live system follow, and storage failures are swallowed. IndexedDB `legnaris-sheets` holds cached sheets, drafts and layout drafts under schema version 3; a wrong version or corrupt record reads as missing and is rebuilt, never migrated. The sheet view store persists under `lg.sheet-view.<sheetId>`, and the Campaign chat keeps its per-device read position and unread count under `lg.chat-read.<campaignId>`; both are versioned, corrupt records read as defaults and storage failures are swallowed. The sheet's Play/Edit mode is component state for the open screen, local to the viewer, never persisted and never sent. No local record holds a credential.
- **Copy.** `web/src/l10n/strings.ts` is the typed English catalog. `message` returns an entry; `messageWith` resolves `{placeholders}` and throws on a missing value; `generationCopy` selects kind-specific copy. Feature notices such as the Plans checkout-return states (`plans.checkoutConfirming`, `plans.checkoutProcessing`, `plans.checkoutActivated`) live in the same catalog. The Reset-action, Record-list and dice-minimum copy (`sheet.reset.*`, `record.*`, `dice.minimum`) joins it. The shared dialog actions (`common.save`, `common.cancel`) also live in the catalog. Source scans keep the feature directories to keys the catalog defines, and the API module emits codes and kinds rather than copy. The privacy policy is the one localised artefact and chooses `en` or `pt-BR` from `navigator.languages`. The GM and NPC sheet page headers use the Sheet's name; `gm.heading` and `gm.npcHeading` are loading fallbacks that never say read only. A Player who opens an NPC or Enemy route sees `gm.npcNoAccess` with a back link to the Campaign and no Sheet read. The generation review's `generate.nameFromCharacter` is the one copy that explains a server-side naming rule: the generated `identity.name` wins over the typed Sheet name. The join success is announced on the Campaign screen by `campaign.joinedNotice`. The Campaign chat copy (`chat.*`) covers the panel, composer, connection and rate-limit states, the removed-message and Ex-member labels, history paging, the unread badge and the delete confirmation. The NPC reveal and hide controls read `campaign.revealNpcAccessible` ("Reveal to players: {name}") and `campaign.hideNpcAccessible` ("Hide from players: {name}"), so each accessible name starts with its visible label; the landing preview hint follows the state through `landing.gmPreviewHint` and `landing.gmPreviewHideHint`. The panel reserves its desktop width and yields the fixed pending card; on a phone the floating button clears the sheet footer and pending card.
- **Generation gate.** Free accounts cannot generate, and `GET /me/plan` carries no trial block or last-free flag. The `Generate with AI` entry stays visible with a Pro badge and, on Free, opens the one shared upgrade dialog (`UpgradeDialog`, built on `ui/Dialog`) instead of sending a request; a `403 PLAN_UPGRADE_REQUIRED` from the generation API opens the same dialog as a fallback. The dialog highlights the paid AI allowance and lists the other paid limits, read from `web/src/api/models/plan.ts`, and offers `See plans` (the `/plans` route) and `Not now`. A Free account never sees the LLM consent prompt. While the plan is loading or after a plan read failure the entry stays a plain link with no badge, and a paid plan generates normally.
- **Primitives.** `web/src/ui/` is the shared base layer and imports no feature directory; it is the one sanctioned place for a base component, and any other extraction needs at least three real usages with the same shape and purpose. `Button` defaults to `type="button"`, exposes variants and sizes, blocks activation while loading or disabled, and supports link modes. `Field` always renders a label and wires hint, error and `aria-invalid`. `Dialog` renders `role="dialog"`, `aria-modal`, a title reference, a focus trap, top-of-stack Escape, scrim dismissal and focus restoration. `Toast` announces through a polite status; `Notice` exposes an opt-in polite status; `EmptyState`, `ErrorState` and `LoadingState` standardise the three screen states. Every style consumes `--lg-*` tokens; visual values are in `DESIGN.md`.
- **API surface.** `ApiClient` exposes one named method per consumed operation: health, template catalog/detail/preview, sheet create/read/list/update/preview/reset/delete/duplicate/owned, layout replacement, plan and billing redirects, LLM consent, generations, campaigns, joins and NPC links. Request bodies are built in the client; callers never build a URL or read an envelope themselves. `resetSheet` posts `{"request_id"}` to `/sheets/:id/resets/:actionId` and returns the cascade. `createSheet` sends `campaign_id` only when the caller supplies it, so the catalog creation surface is unchanged. `getCampaignInvite` and `previewCampaignInvite` read the invite preview, and `joinCampaign` carries an optional `sheet_id`. `createCampaign` sends exactly one of `game_system` or `template_id` beside the name, and the campaign decoders read `scope_name`, `template_ids` and an optional `game_system` while still accepting a cached legacy payload with only `template_id`. `createRealtimeTicket` posts to `/realtime/ticket` and `listChatMessages` reads `/campaigns/:id/chat/messages` with an optional exclusive `before`. `listSheetCampaigns` reads `/sheets/:id/campaigns` and returns each active Campaign the sheet belongs to with its `id`, name and viewer role.
- **Realtime chat client (LGN-514).** One `CampaignChat` runs per open Campaign surface (`web/src/realtime/`). It asks `ApiClient` for a single-use ticket, then opens `wss://<api>/realtime/ws` with the subprotocols `legnaris.realtime` and `legnaris.ticket.<ticket>`; the access token and ticket never enter the URL. The first event is `ready`; the client subscribes by Campaign id, takes the `joined_at` from `subscribed`, loads the last 50 messages through the HTTP history route and merges live, resumed and paginated messages by id. A reconnect uses exponential backoff (1 s doubling to 30 s, with jitter) and `resume` after the last received id; pages with `has_more` chain another `resume`. Close 4001 refreshes the access token and asks for a new ticket; 4002 stops the loop and surfaces the connection limit; 1001, 1008, 1011 and network failures back off. Sends carry a client-generated `client_id`, so the echoed `message` clears the pending bubble; `RATE_LIMITED` removes it and exposes `retry_after_seconds` while the socket stays open. `unsubscribed` with `membership_ended` ends the surface. The socket is opened lazily by the chat hook and closed on unmount.
- **Template model.** The decoder reads `kinds`, an optional `game_system`, a leaf `flag`, list nodes, `dice.not_d20` and Reset `actions`; an unknown kind is drift. `game_system` decodes to `{id, name, compatibilityLabel, notice: {label, path}}`, and a notice path that is not a same-origin path (`//host`, a relative or absolute URL, `javascript:` or a backslash/control character) is drift, so the client never trusts an external notice target. `web/src/catalog/template_name.tsx` draws the name with that notice on the owner Sheet, the campaign read-only views and the generation review; the label is a router link, and a Template without a Game system draws the previous name alone. Dice defaults carry the `not_d20` marking, and the dice schema resolves Record Fields, so a die's count or faces can come from any numeric Field. An aggregate leaf decodes as an ordinary derived leaf.
- **Request policy.** The base address is the trimmed `VITE_API_BASE_URL` when set, otherwise `/config.json`'s `apiBaseUrl`, otherwise the production HTTPS default. Only absolute `http(s)` values are accepted; HTTP is allowed for an explicit override and reported as `secure: false`. Each attempt aborts after 5 s. A `GET` gets two transport attempts with a 300 ms injected delay; writes get one. Ordinary requests omit ambient credentials; only `/auth/*` asks for `include`. Conditional campaign reads return `notModified` on 304 and keep the ETag otherwise.
- **Step-up under `/auth`.** The step-up endpoints live under the public `/auth/` prefix but need the signed-in user, so `authenticated_transport.ts` keeps the Bearer token and the 401 refresh for `/auth/step-up*` while the rest of `/auth/` stays credential-free. `STEP_UP_REQUIRED` and `STEP_UP_INVALID` map to their own kinds, so a screen can tell a missing grant from one from another action; the copy is generic, and the flow itself owns the code-specific wording.
- **Envelope and failures.** A 2xx body must be JSON with a `data` key; a failure must carry `error.code`. A `DomainFailure` carries status, code, server message and `retryAfterMs`; `classifyDomainFailure` maps the code through `error_mapper.ts`, and an unknown code keeps its raw values under the `unknown` kind. `SHEET_NAME_INVALID` maps to `invalidSheetName` and resolves to the same `sheet.nameRequired` copy the empty-name form uses, so create, accept-generation and duplicate show one wording; `SHEET_NAME_TOO_LONG` has its own `sheetNameTooLong` copy naming the 60-character cap, and `CONNECTION_LIMIT` maps to `connectionLimit` with the live-chat-connections copy. Unreadable JSON, a missing envelope key or a missing error code is a `DefensiveParseFailure`; a malformed dotted path is a `PathFailure`; a bad base address is a `ConfigurationFailure`. `failureCopy` owns the user-visible wording.
- **Credentials.** Registration, login and code verification post with `credentials: 'include'`. Refresh and logout also echo the readable `__Host-legnaris_csrf` cookie as `X-CSRF-Token`, bootstrapping it through `/auth/csrf` when absent. The access token is never written to storage. A definitive refresh refusal or sign-out clears the session data; a transient refresh failure keeps it.
- **Offline.** The precache is the built shell manifest minus auth and CSP paths. The runtime cache accepts only same-origin `GET` requests that are not navigations, carry no `Authorization`, and are not `/config.json` or under `/auth`; entries expire after 50 records or 24 hours. `/auth/*` and API responses are never cached. Drafts are written on a 60 s cadence and immediately after an offline save or preview failure; a failed local write is reported instead of promising that the work was kept.
- **Pinned captures.** `web/src/api/fixtures/` holds real local-stack requests and responses, one file per case, plus the capture script; the pinned suite decodes them with no backend and a shape change fails it. The Template captures were refreshed with `kinds`; `fantasy_v1` still carries no `game_system`, so its capture stays byte-for-byte the same. A capture is never hand-edited to make a test pass: the shape change is a backend contract change, and the decoders move deliberately instead. The fixture directory is excluded from Prettier so the bytes stay as the server sent them.
- **Security.** The production origin enforces the CSP from the edge proxy (the Campaign chat pings every 30 s and expects a pong within 10 s, so any proxy idle timeout stays above the heartbeat): `default-src 'self'`, `script-src 'self'` plus the AdSense/CMP origins, `style-src 'self'`, `img-src 'self' data: https:`, `font-src 'self'`, `connect-src 'self'` plus the API origin, its `wss:` WebSocket origin and the ad origins, `frame-src` for the ad frames, `object-src 'none'`, `base-uri 'self'`, `form-action 'self'`, `frame-ancestors 'none'`, `require-trusted-types-for 'script'`, and reports to the API's CSP endpoint. HSTS, frame denial, nosniff, referrer and permissions policies, COOP and CORP accompany it. Development relaxes only inline styles and the React refresh preamble. The client installs a default Trusted Types policy before rendering; DOM injection sinks are forbidden by ESLint, React escapes data, no third-party style or font is loaded, the only third-party script is the AdSense unit configured at runtime, and the API and auth modules contain no logging call.

Demo and Play strings added: `demo.endIdle`, `demo.actionsLabel` (the `/demo` end block and header actions), `demo.pendingNote` (the demo pending card; `demo.headerCtaCompact` was removed) and `sheet.play.hpUndo`, `sheet.play.tookDamage`, `sheet.play.healed` (the hit-point Undo line).

The campaign player's linked-character controls read `campaign.linkLabel` (now the visible `Character sheet`), the empty first choice `campaign.chooseSheet`, the replacement hint `campaign.linkHint`, the `campaign.replace` action, and the linked card's `campaign.linkedCharacter` label and `campaign.openCharacter` name. The catalog still owns every user-facing string there; the screen supplies only the sheet name.

## Code map

| Path | What it owns |
| --- | --- |
| `web/index.html` | Document head, the `viewport-fit=cover` viewport that lets surfaces reach the phone safe-area insets, theme boot script, font preload, icons and manifest links, and the `google-adsense-account` meta tag that lets AdSense verify the site without loading a script; no inline script. |
| `web/public/theme-init.js` | Pre-paint theme resolution from `lg.theme` or the system preference. |
| `web/public/manifest.webmanifest`, `web/public/icons/`, `web/public/images/` | Installability identity, icon set and local imagery. |
| `web/src/main.tsx` | Trusted Types installation, runtime configuration load, root render, service-worker registration, startup failure. |
| `web/src/app/routes.ts`, `router.tsx`, `providers.tsx` | Declared routes, route tree, auth gate placement, and the client/session/store/query composition. |
| `web/src/shell/app_shell.tsx`, `left_nav.tsx`, `compact_nav.ts`, `not_found.tsx` | Two-region shell, navigation (the phone menu and its media query), sign-out, payment banner and fallback screen. |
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
| `web/src/sheet/` (with `engine/`, `library/`) | Sheet open, edit, preview, save, drafts, Dice, Arrange and the per-template sheet presets; see [sheets.md](sheets.md). |
| `web/src/sheet/preset/`, `web/src/sheet/inline_edit.tsx` | Per-template sheet presets (including the composable library in `preset/compose/`: the data-only `PresetConfig` contract, `presetFromConfig`, the pure `configPathErrors` validation and its `preset_config_paths.test.ts`, the registered `fifth_character` and `fifth_stat_block` configs, the generic identity-header, stat-pill, pips, ability-grid, save-list, skill-list, hit-point-track, conditions, Record-table, Reset-bar, Roll-mode-bar and text-fields, field-group and Dice-formula pieces, the `preset_fifth_a11y` accessible-name, Tab, Enter/Space and reduced-motion sweep; stat pills and the score pieces take an optional `row` for a Section expression that reads its Row's columns), their responsive body layout (a preset keeps a wide 85rem pagees and skills and attacks and spells, two columns near 1100px and one on a phone, while the compose configs lay their column blocks out with auto-fit 20rem tracks, with ability names stacked above their medals in narrow layouts; rollable values take a quiet dashed underline and the accent only on hover or focus, while every typeable value is a bordered box), the floating preset save bar over the edit store (a preset draws no footer and there is no Play/Edit mode), the reusable roll target (`rollable_value.tsx`) and the reusable inline-edit control (inline when wide, a schema-typed bottom sheet on a phone). |
| `web/src/ui/` | Shared button, field, checkbox, select, dialog, focus trap, toast, notice, page header, state and icon primitives. |
| `web/src/catalog/template_name.tsx` | The one Template name with its Game system notice as a guarded same-origin link; a Template without a notice draws the name alone. |
| `web/src/l10n/strings.ts` | English copy catalog and the parameterised resolution. |
| `web/src/landing/` | Public home screen with its static hero and the lazy game-moments chunk, the public `/demo` page (`demo_screen.tsx`) with its own short header and footer, and the lazy 5E Character demo over the composable 5E preset (`fifth_demo_sheet.tsx`, `fifth_demo_character.ts`, which decodes `fifth_character_template.json`, a copy of the golden `testdata/templates/fifth_character_v1.json` kept inside `web/` because the web image builds with `web/` as its Docker context, `moment_demo.ts`, which points the hero and the moments at it, `demo_provider.tsx`, `demo_store.ts`, and `template_derivation.ts`, which evaluates a Template's formulas for the in-memory sheet), the derivation chain beside the steps, the reusable sign-up CTA intent and its post-auth 5E Character sheet starter, the interaction signal that reveals the contextual CTA, stage colour and local hero images. |
| `web/src/legal/` | Privacy policy sources, markdown parser, full screen, consent dialog and the SRD attribution screen (`web/src/legal/srd_screen.tsx`). |
| `web/src/library/` | IndexedDB sheet store, cache and draft helpers, session-data sweep. |
| `web/src/types/trusted_types.d.ts` | Trusted Types declarations for TypeScript. |
| `web/src/test/`, `web/e2e/` | Vitest and Playwright suites; tests are flat with feature prefixes. |
| `web/config/security_headers.ts` | Development headers and the policy mirror asserted by tests. |
| `web/nginx.conf`, `web/docker-entrypoint.d/40-runtime-config.sh`, `web/Dockerfile` | Static hosting, cache rules, SPA fallback, runtime `/config.json` and `/ads.txt`, the static `/robots.txt` (`web/public/robots.txt`, allows every crawler), and the container image. |
| `deploy/traefik/dynamic.yml` | The production web router and its security-header middleware. |

## Tools & dependencies

- React 19 and React DOM, Vite 8, TypeScript 6 and React Router 7.
- TanStack Query for server state; `idb` for IndexedDB; `@dnd-kit` core/sortable/utilities for the Arrange mode drag; `workbox-*` with `vite-plugin-pwa` in `injectManifest` mode for the service worker.
- Vitest, Testing Library, jsdom, `fake-indexeddb`, Playwright and axe for unit, rendering, contract and browser coverage.
- ESLint 9 with the TypeScript, React, hooks, accessibility, `no-unsanitized` and security plugins; Prettier; Node 24.
- nginx as the static host, Traefik as the TLS edge and header emitter, Docker Compose for deployment.
- Geist is vendored under `web/public/fonts/geist/` with its OFL license; no font, UI kit, icon pack, state library, HTTP wrapper or i18n runtime is installed.
- No runtime package is added without strict necessity. The drag trio is the one justified exception, because accessible pointer, touch and keyboard reordering with announcements is not worth hand-rolling; a design-system package never is.

## Known limits

- Product data is not available offline. The shell and assets load, but opening a sheet still requires the API; cached sheet records are written but no screen reads them, and there is no Background Sync or offline write queue. An offline save keeps the draft and waits for a manual retry.
- The service worker registers with a prompt strategy but exposes no update prompt. A new build waits until the old clients close instead of applying on acceptance.
- Only in-app navigation runs through the leave guard. A manual reload or the browser-back gesture can discard work that has not reached the 60 s draft cadence.
- The theme store supports an explicit choice, but no theme control is mounted in the current surfaces; the effective theme comes from `lg.theme` or the system preference.
- The interface copy is English-only. The privacy policy is the only content with an English and a Brazilian Portuguese version; there is no runtime locale switch or translated UI.
- The production policy is strict, but the development server allows inline styles and the React refresh preamble by hash. Trusted Types default policy passes strings through; the protection rests on the CSP, the ESLint sink bans and React escaping, not on an HTML sanitiser.
- The live contract suite needs a configured API and the capture script needs a local stack plus `mongosh` to read the one-time code; neither runs in ordinary CI.
- A malformed runtime configuration stops startup with a visible message instead of offering a degraded mode. A plaintext API base is reported on the resolved configuration but no surface warns about it.
- The demo sheet and its game moments are ephemeral: each resets on every mount, writes no local record and makes no network request. The sheet lives only on the public `/demo` page and ships as its own lazy page chunk after the static copy and the lazy game-moments chunk, so the home's initial JavaScript carries no sheet code.
- The `/demo` sheet is the same 5E demo the hero and the game moments use: `web/src/landing/fifth_demo_character.ts` decodes `web/src/landing/fifth_character_template.json` (a copy of the golden `testdata/templates/fifth_character_v1.json`; `web_image_sources.test.ts` fails when the copy drifts from the golden or when production code imports a file outside `web/`, the web image build context) with `parseTemplateDetail` into a local `fifth_character_v1` sheet (`Ysolde Ashgrave`, a level 3 SRD 5.2.1 Cleric with the note `An invented character on the 5E Character template.` from the copy catalog), and `fifth_demo_sheet.tsx` renders it through `presetFromConfig(fifthCharacterConfig)` and the in-memory `DemoProvider`. Its derived values come from `template_derivation.ts`, which evaluates the Template's own formulas, so an edit recomputes the modifiers, saves, skills, passive Perception, armor class and spell values exactly as the server does. It makes no network request beyond loading its lazy chunks. The retired `fantasy_v1` demo (`demo_v1`, `demo_character.ts`, `demo_sheet.tsx`) is gone.
- Installability and the service worker are verified automatically only in Chromium; the other target browsers are checked manually per release.
