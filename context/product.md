# Product

## Purpose

Legnaris is a character-sheet manager for tabletop RPGs. It models generic, code-defined
Templates (typed Fields, declarative formulas, a dependency graph) instead of one
published game, so derived values recalculate themselves. The primary user is a player
at a live session, often on a phone in one hand. Game Masters are secondary: they run a
Campaign, read Players' Sheets and show NPCs and enemies. Success is a player who trusts
the Sheet during play and never calculates a modifier by hand.

## Why

- **Fifth edition first: faithful Templates first, one Game system at a time,** over
  generic Templates with little behaviour, mechanic families now, or Pathfinder 2e next,
  because a sheet that does not derive every number fails player trust at the table,
  families add a Template shape with no demand behind it, and Pathfinder 2e fails the gate
  today (ORC terms for a paid app unverified; degrees of success need Roll results to feed
  Fields). The engine stays generic. The first Game system is fifth edition through SRD
  5.2.1 (CC-BY-4.0, attribution on a public `/srd` page, "5E" and never the publisher's
  trademarks); the 5E Character and 5E Stat Block Templates are active, and the 5E
  Character Template is the catalog default. Every Template follows the coherence rule: it
  automates every value its rules derive, and anything else is plain entry, never an
  approximation; Roll modes stay the player's choice. The next Game system needs an open
  license that allows a paid app, engine coverage that keeps the coherence rule, and a real
  demand signal; a Mechanic family is the reserved fallback for a popular system without an
  open license. Cost: players of other games are knowingly not served until another Game
  system passes that gate.
- **`fantasy_v1` is a Retired Template with no migration** over keeping it beside the new
  Templates, hiding it everywhere, migrating its Sheets or porting its preset, because new
  users would otherwise keep landing on the half-automated sheet, its own Campaigns must
  still gain Sheets, and any mapping loses data (non-SRD skills, fixed attack and spell
  slots). It leaves the catalog, Write, generation and Campaign creation, while its
  existing Sheets and Campaigns keep working. Cost: the half-automation remains for
  existing `fantasy_v1` users, and the frozen `fantasy` preset gets bug fixes only.
- Code-defined Templates on one generic engine, with 0/1 `config.*` flags and `rules.*`
  tuning, over user-authored or hardcoded systems because one reviewed mechanism can
  express different systems. `fantasy_v1` carries no licensed text; the 5E Templates carry
  only openly licensed material, with attribution. Cost: another system needs a release,
  users cannot add one, and authors write rules as formulas and switches.
- A compiled dependency graph with cascading recalculation over spreadsheets and
  editable PDFs because the player should not do arithmetic at the table; cost: only
  reviewed editable Fields accept input, and derived values change only through preview
  or save.
- An installable PWA over a desktop or native app because the design target is a phone at
  the table and one codebase serves every screen; cost: a browser cookie session, drafts
  in browser storage, and installability that varies by browser. The stored Sheet stays
  server-owned with a local draft over a local-first editor because a crash must not cost
  the evening; cost: no offline editing, no draft across devices, and concurrent saves
  conflict.
- Read-only Campaign access for Game Masters over shared editing because concurrent
  writes and unclear ownership would corrupt a Player's Sheet; cost: the GM view can be
  a minute behind.
- **One in-process WebSocket channel for the Campaign chat over polling** because a
  conversation needs messages pushed as they are sent, while the Sheet values that
  motivated sixty-second polling still change only a few times per scene. The scope stays
  small: one text-only channel per Campaign, no private messages, presence, typing or
  dice, at most thirteen members, ten messages per thirty seconds per user and five
  connections per user; the connection manager lives in the existing API process, so
  there is no new service, and the fan-out stays in process until Redis pub/sub (LGN-519)
  is needed for more than one instance. Cost: a WebSocket upgrade through Traefik, a
  `wss:` CSP entry, and a connection manager to operate.
- AI generation as an asynchronous draft the player accepts over creating a Sheet
  directly because a generation takes tens of seconds and a discarded concept should not
  take a Sheet slot; cost: versioned consent, polling, a quota, and 24-hour retention.
- Paid-only AI generation over a Free allowance because every call costs money; cost:
  Free users see an upgrade modal instead of a draft.
- Plans derived from provider webhooks over the checkout redirect because a redirect can
  be spoofed or lost while a signed webhook can be replayed safely; cost: the Plan
  changes asynchronously, with a reconciliation pass for drift.
- Self-hosted delivery with no third-party scripts, styles or fonts over a managed-only
  product because a strict same-origin policy needs no content exceptions and the owner
  can run the service; cost: the operator carries deployment and backups.

## Flows

The first journey takes a visitor to a played Sheet.

```mermaid
flowchart TD
  A[Visitor lands] --> B[Pitch on the home]
  B -->|Try the live sheet| L[Live demo page]
  B -->|Create your character sheet| C[Sign up, then 6-digit email code]
  L -->|Start my sheet| C
  C -->|home CTA: start=fifth| N[Sheets with New sheet open]
  C -->|other sign-up entry points| D[Sheets]
  D --> E{Write or generate?}
  E -->|Write| F[Template, kind and name]
  E -->|Generate| G[Concept, consent, one generation]
  G --> H[Review the draft]
  F --> I[New Sheet]
  H -->|Save to my sheets| I
  I --> J[Play view: edit, preview, save]
  N --> J
  J --> K[Pins, Section order, dice, local draft]
```

The second journey covers the table and the paid Plan.

```mermaid
flowchart LR
  P[Player] --> Q[Join by invite code, optional password]
  Q --> R[Link one character]
  R --> S[GM reads it read-only, polled every minute]
  R --> X[Campaign chat, one text channel]
  T[GM] --> U[Create Campaign, share invite]
  T --> W[Link and reveal NPCs and enemies]
  T --> X
  Y[Free] -->|Subscribe| Z[Paid]
  Z -->|Cancel| Y
```

## Contracts

- **Ads only on Free (LGN-335, LGN-349).** Free accounts see manual Google AdSense units, only on passive screens: the Sheets list (`/sheets`) and the campaign list. The home carries no ad slot, and no visitor sees ads on a sheet, dice, a play session, generation, plans or checkout; no Auto ads and no interstitials. "No ads" is a paid advantage shown on the Plans page and in the upgrade dialog.
- **Anonymous home funnel (LGN-346).** The landing reports one visit when it opens and one sign-up CTA click, each a fire-and-forget `POST /v1/funnel/home` carrying only the event name. No cookie, identifier or per-user record is created, so the privacy policy needs no change; the counts feed the Prometheus dashboard `deploy/grafana/dashboards/legnaris-funnel.json`.
- **Proof before sign-up.** The hero now carries the live hit-points card and makes `Try the live sheet` the primary action; sign-up is secondary, and the sign-up form links back to the demo.
- **The landing presents 5E (LGN-430).** A `5E compatible` badge ends the hero actions row, and the FAQ names the 5E Character and 5E Stat Block templates as SRD 5.2.1 implementations. The hero sheet shows hit points under damage, a spell slot spent and a long rest on the 5E demo character. The FAQ and the footer link to `/srd`, and every sign-up CTA carries `start=fifth`; no publisher trademark appears outside the `/srd` and `/legal` notices.
- **The landing speaks to game masters.** A Campaign section after the hero tells a game master about the invite code, reading linked sheets every minute without editing, and revealing NPC and enemy sheets, and notes the Free plan includes one Campaign; the FAQ says a sheet exports as a JSON file and imports back through the catalog, and that sharing happens through a Campaign. The hero copy is visible from the first frame (transform-only entrance) under the headline `Change one number. Watch the rest follow.`. The hero carries a playable sheet (`web/src/landing/hero_sheet.tsx`) with the invented cleric's ability grid, its Strength steppers and the values that follow, hit points, spell slots and a long rest: the slot button names how many slots remain, limit-reached controls stay focusable through `aria-disabled`, and a Strength step flashes only the derived rows whose text changed; one accent-ruled three-column band on a wide screen and one bordered panel on a narrow one, so the hit-points card appears once. The hero sheet's hint invites a try, and the Campaign section presents an invented Campaign as a three-column table: a masked invite code, the linked player sheets and an NPC that can be revealed to the table. The reveal/hide toggle names the visible action and the NPC (`campaign.revealNpcAccessible` / `campaign.hideNpcAccessible`), so hiding never announces Reveal.
- **The live sheet has its own page (LGN-348).** The home hero keeps its own compact Strength-to-resources preview (headline, the primary `Try the live sheet` link, the secondary sign-up action and the playable sheet); the full interactive 5E Character sheet, its contextual sign-up CTA and the sticky mobile CTA live at the public `/demo` page, so the landing keeps its flow. The demo page ships as its own lazy chunk and loads the in-memory 5E demo; every demo conversion action uses `signUpCtaPath('fifth')` and reports a `cta_click`. The demo renders the composable 5E Character preset over the prepared demo character, so the visitor edits and rolls the same surfaces the owner Sheet draws; it supplies no reset binding, so no Reset bar is drawn, and it makes no API call. The provider only narrows the context value it passes, since the preset context carries provider-held Roll mode and Reset bindings the demo does not use.
- **`/srd` and the 5E demo (LGN-385).** `/srd` is a public page (`web/src/legal/srd_screen.tsx`) carrying only the SRD 5.2.1 CC-BY-4.0 attribution and the modification note, both read verbatim from the `cc-by-4.0` section of `GET /licenses`, with an `All licenses` link to the full `/legal` notices; long licence text wraps instead of widening the page on a phone (LGN-649); the landing FAQ and footer link to it. The demo (`web/src/landing/fifth_demo_character.ts`, `fifth_demo_sheet.tsx`) is an invented level 3 Cleric on `fifth_character_template.json`, a deep-equal copy of the `fifth_character_v1` golden (license field, the LGN-639 declared limits and the LGN-626 whole-number and allowed-size rules and the LGN-654 whole-number bounds included, so the Hit Die size selector can offer only 6, 8, 10 and 12) kept inside `web/` so the web image, built with `web/` as its Docker context, can bundle it, and `web_image_sources.test.ts` fails when the copy drifts; the copy tracks the golden's armor base minimum of 0 so an unarmored generated sheet can clear the dead base, it carries the identity size, creature type, languages, tools, training and conceptNotes text fields that the builder fills, the preset identity piece edits them, and the public demo uses a variant without the pendingChoices field so it stays a finished character, and it is rendered through the composable preset with `template_derivation.ts` recomputing formulas on edit, including row formulas and the list aggregates (the inventory total weight and attuned count), and the demo edit store accepts the row fields the preset draws and flags the same out-of-range values the real store does, showing the template's limit under the field; `DemoProvider` and the demo store require their template, sheet and derive inputs, which `fifth_demo_sheet.tsx` supplies. `demo_screen.tsx` mounts it at `/demo`; `demo_v1` and its Fantasy demo are gone. Its edit store implements the same state shape as the real store, including the `justSaved` confirmation flag, but never sets it because the demo replaces Save with its sign-up action.
- **Licenses are visible where they bind (LGN-544).** Every template in the New sheet modal's Template picker shows its license as a static label beside the name — `Original`, `CC BY 4.0` or `ORC` — and the modal links that label to the text behind it: `/srd` for CC BY 4.0, and the matching section of `/legal` for ORC and Original. `/legal` is the public `Licenses & attribution` page: an `Original content` note that names Legnaris as the maker of Original templates and one section per notice — notice, changes, attribution when distinct, and Reserved Material — all rendered verbatim from `GET /licenses`, with nothing rewritten, shortened or duplicated in the web. The landing and the demo footers link `Licenses`, so the page is reachable without an account. `fantasy_v1` is retired and absent from the catalog, so the Original label has no active template yet.
- **Demo as funnel.** `/demo` always draws its end-of-sheet sign-up block (`demo.endIdle` before any interaction, `landing.demoCtaText` after) and a header `Create your character sheet` link beside `Back to home`; the mobile sticky CTA still waits for the first interaction, and while it is shown it is a dice-panel floor, so a roll panel sits above it and never covers it (LGN-632). The demo's five record lists offer the real sheet's add, move-up, move-down and remove controls in edit mode, and the demo store runs the same add, remove and move as the real store (LGN-634). The demo header keeps the brand and both header actions in a normal row above the title, unlike the landing hero's bar that floats over the art, so the title never covers the logo. The demo's sheet follows the real one for derived values: an edit waits in the pending bar and derived values (for example speed under exhaustion) change only on Preview or Save; hit points stay immediate (LGN-636). A current hit point typed above the maximum, or left above it when the maximum falls on Preview or Save, becomes the maximum with the same short notice as the real sheet (LGN-653). The demo opens in Play mode like the real sheet, with an `Edit sheet` toggle (`#sheet-edit-toggle`) that switches to edit mode, so Attacks damage rolls as a button showing its dice and total (LGN-632).
- **The home sign-up starts a 5E Character Sheet (LGN-350, LGN-430).** Every sign-up CTA on the landing links to `/sign-up?start=fifth` through `signUpCtaPath` in `web/src/landing/start_intent.ts`, and the intent survives the credential and email-code steps; `start=fantasy` is an accepted alias for the same Template. After authentication the client opens `/sheets?new=1`, the New sheet modal with `fifth_character_v1` preselected; nothing is created until the person confirms through `POST /sheets`. A created sheet is a normal persisted `character` Sheet that counts toward the plan's character limit and the first-sheet metric. Sign-up entry points without the intent land on `/sheets`; the intent is ignored on the sign-in path. The old `/`, `/catalog` and `/your-sheet` paths redirect to `/sheets`; there is no shortcut that opens a lone sheet.
- **Campaign chat (LGN-506).** Each Campaign has one channel shared by its members, with
  no private messages. A message is plain text of at most 1000 characters, with no
  Markdown, images or link previews, and shows the author's name, a `GM` badge when
  applicable and the time; there is no editing. The author deletes their own message and
  any GM deletes any message, which becomes `Message removed` for everyone at once. A
  member sees only messages sent after their own entry; leaving or removal ends the
  subscription at once, and a re-entry starts a new milestone. Messages live while the
  Campaign exists and are deleted with it; account deletion keeps them with `Ex-member`
  as the author. Opening loads the last 50, scrolling up paginates and never reads before
  the milestone, and a reconnect carrying the last received id returns only the missing
  messages. The shared rate limiter allows 10 messages per 30 seconds per user per
  Campaign: an excess message is refused only for its sender, keeps the typed text and
  states the wait, without closing the connection. A user holds at most 5 connections.
  Free and Paid both have the chat, with no ads. Desktop shows a fixed, collapsible side
  panel; mobile shows a floating unread counter that opens a bottom sheet over the Sheet.
  Unread counts stay per device, with no sound, push or read receipt. New messages are
  announced in a live region and the whole surface is keyboard-reachable under the
  `DESIGN.md` rules. The chat
  appears on `/campaigns/:id` and on every Sheet opened from a Campaign; a Sheet outside
  a Campaign has none.
- **Campaign chat transport (LGN-506).** `POST /realtime/ticket` issues a single-use
  ticket valid for 30 seconds for the WebSocket upgrade; the upgrade checks the Origin,
  and the access token never appears in the URL. One connection manager in the existing
  API process authenticates, binds each connection to the user's Campaigns, heartbeats,
  expires it with the session and fans messages out in process; `backend/internal/chat`
  speaks only to that manager, never to the socket. Traefik allows the upgrade and the
  CSP `connect-src` includes `wss:`. Redis pub/sub is deferred to LGN-519: until there is
  more than one API instance, the in-process fan-out is enough.

Every user has exactly one Plan, Free by default.

| Entitlement | Free | Paid |
| --- | --- | --- |
| Character / NPC / Enemy Sheets | 1 / 2 / 2 | 10 / 50 / 50 |
| Owned Campaigns | 1 | 5 |
| AI generations | none (upgrade modal) | 30 per UTC day |
| Price | none | USD 6.79 per month, card only |

- Limits are enforced when a Sheet or an owned Campaign is created, never on read. A
  downgrade locks nothing: existing objects stay usable, but new ones over the limit are
  refused. A Plan is Paid only while its subscription is `active`; a failed payment drops
  the user to Free at once, a retry restores it, and cancellation ends at the close of
  the paid period. The first payment is refundable once per account, within 7 days, and
  the Paid Plan ends when the refund completes. There is no free period on the Paid Plan.
- A finished generation the player has not saved stays reachable: a notice offers to review
  or discard it until it expires. Discarding does not return the daily generation.
- AI generation is paid-only: a Free account sees an upgrade modal and cannot send a
  concept or accept LLM consent. A paid generation sends only the concept, returns values
  for editable Fields, becomes a Sheet only on accept, lives at most 24 hours, and
  refunds its quota on failure.
- A Sheet kind is set at creation and never changes. A character belongs to at most one
  Campaign; an NPC or enemy belongs to its owner, can be linked to several Campaigns,
  and is revealed per Campaign and as a whole Sheet.
- A Campaign fixes one Template at creation and holds at most 10 Players and 3 GMs;
  joining always creates a Player. Only the Owner deletes it, transfers ownership or
  changes GM roles. The invite code never expires until a GM rotates it, and the
  optional password adds a second requirement to join without removing anyone.
- Registration needs a 6-digit email code; later sign-ins use email and password. The
  session is an HttpOnly refresh cookie plus an in-memory access token. Account deletion
  is confirmed by an emailed code and erases the account's personal data, except billing
  records kept for the fiscal retention period.
- The name is Legnaris. Visual values and their accessibility contract live in
  `DESIGN.md`: AA contrast in both themes, a visible focus ring and a keyboard path
  through every surface. No separate voice guide exists.

## Code map

- `web/src/landing/`, `web/src/legal/`, `web/src/catalog/` and `web/src/generate/` —
  the home pitch, the public live-demo page and its sheet (its More actions menu has
  Export JSON, same envelope and file name as the real export, `web/src/landing/demo_export.ts`;
  its Help opens the same panel; the pending card's `Start my sheet` takes the place of Save and
  there is no Delete; `web/e2e/demo_sheet_menu_637.spec.ts`; its long and short rest
  buttons run the template's `actions` locally in `template_derivation.ts`, with no save
  and no account; `web/src/test/demo_rests.test.ts`, `web/e2e/demo_rests_633.spec.ts`),
  its limits come from the copy of the Template in `web/src/landing/fifth_character_template.json`
  (a resource holds 0 to 100, as in the backend Template),
  privacy policy, Template list,
  creation dialog, the reusable sign-up CTA intent and its post-auth 5E Character sheet
  starter, and the AI draft.
  The 5E sheet and its demo group the Play view into six tabs (Overview, Actions, Magic, Gear, Bio, Config); the demo opens on Overview in read mode and the rests, Export JSON, Help and Start my sheet work on any tab (LGN-659a). On a phone (below 640 px) the Roll mode moves from the header into the More actions menu as three radio choices (LGN-667).
- `web/src/sheet/`, `web/src/library/` and `web/src/plans/` — play view, edit, preview,
  layout, dice, local drafts, Plan display, checkout, cancellation and refund.
- `web/src/campaign/` and `web/src/join/` — Campaign management, invite and GM view.
- `backend/internal/generation/` — asynchronous draft pipeline and validation, on the
  Plans and counters in `backend/internal/plan/` and `backend/internal/quota/`.
- `backend/internal/sheet/` and `backend/internal/sheet/template/` — Sheets, the code
  catalog, recalculating saves and per-kind limits.
- `backend/internal/campaign/`, `backend/internal/billing/` and `backend/internal/auth/`
  — membership, links and reveal; subscriptions and refunds; accounts and sessions.

## Tools & dependencies

- React, TypeScript and Vite build the installable PWA; a same-origin service worker
  caches the shell, never authenticated responses.
- A Go REST API stores users, Sheets, Campaigns and billing state in MongoDB; RabbitMQ
  carries generation and email work.
- The Campaign chat adds a WebSocket upgraded by Traefik on the same origin, behind a
  single-use `POST /realtime/ticket`; the API process fans out in memory and MongoDB
  stores the messages, with Redis pub/sub deferred to LGN-519.
- Stripe hosts card payment, the customer portal and refunds (with no keys its endpoints
  answer unavailable and the app stays Free); OpenRouter routes AI generation to the
  pinned paid model after versioned consent.
- Redis, when configured, shares rate limits across replicas; deployment is self-hosted
  behind Traefik with its own email, metrics and logging stack.

## Known limits

- Legnaris targets fifth-edition players; another Game system joins only through the gate
  in Why.
- The catalog ships two reviewed Templates, the active 5E Character and 5E Stat Block,
  with the 5E Character as default and `fantasy_v1` retired. There is no user-authored
  Template, gallery or Template editor; another system needs a code change and a release.
- A sheet exports as a JSON file and imports back through the Sheets page (up to 1 MiB and
  one slot of the plan), and the client has no complete library of owned Sheets; a Sheet
  is reopened from its URL, the Sheets list (`/sheets`), or a Campaign link.
- The interface is English only (the privacy policy is also Portuguese); broader
  localisation and accessibility beyond the `DESIGN.md` baseline are undecided.
- There is no offline editing or synchronisation, and no real-time collaboration on
  Sheets beyond the Campaign chat. Drafts are per device and cover only pending edits; a
  GM's view polls once a minute and is labelled as possibly stale, and GMs never edit a
  Player's Sheet.
- The Campaign chat is v1: one text channel per Campaign, with no private messages,
  presence, typing indicator, dice rolls, edits, message expiry, sound, push or read
  receipt; unread counts are per device and history never reaches back before the
  reader's entry. A single API instance carries the fan-out until LGN-519.
- Campaigns are the only sharing mechanism: Players cannot read each other's Sheets, an
  NPC or enemy is revealed whole, and a Player has at most one character per Campaign.
- A character belongs to only one Campaign at a time, and only NPC and enemy Sheets can
  be duplicated.
- AI generation depends on an external provider and a global daily cap. It has no
  history beyond 24 hours, no moderation pass, and can be disabled entirely.
- The Paid Plan is one monthly USD price, card only. There is no BRL price, annual
  option, proration or free period.
- No testimonials, usage data or published benchmarks exist; none may be invented.
