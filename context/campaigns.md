# Campaigns

## Purpose

A Campaign is a shared table for one game system: it fixes a Game system or a Template that has none, groups one Owner, up to two other Game Masters and up to ten Players, and lets a Player link one character Sheet while GMs read every linked character and share NPC and Enemy Sheets with the table. A member can also create a Sheet from a Retired Template the Campaign includes, and the Campaign screen offers a Player a new character and a GM a new NPC or Enemy from each Template in scope that accepts the kind, linking the created Sheet afterwards. The area also owns the invite code and optional password, the one real-time text channel its members share, the asynchronous deletion of a Campaign, and the account-deletion settlement that passes ownership on.

## Why

- **A Campaign fixes a Game system, or a Template that has none,** because a fifth-edition Campaign must hold 5E Character and 5E Stat Block Sheets, the Game system's Templates resolve at read time so the list never goes stale when a Template joins the system, and a slug is an identifier, not a declaration. It is stored as `game_system` or `template_id`, never both; existing Campaigns keep `template_id` with no backfill, and links test membership in `template_ids` with unchanged kind rules and the same `template_mismatch` code. Creation refuses an unknown id, a Retired Template, a Draft outside local development and a Game system with no creatable Template; a stored scope is resolved tolerantly so an unknown Template still reads. Cost: two fields to interpret, and a Template can never change its Game system under the same slug.
- **Membership inside the Campaign document over a memberships collection** because role changes, counters and the Owner flag then move in one versioned write; cost is a bounded array of at most thirteen members, rewritten on every change, and a multikey index to list a person's Campaigns.
- **One shared invite code over per-person email invites** because it needs no pending, expiry or resend state and rotating it revokes every old link at once; cost is no targeted invitation and no record of who was invited.
- **Joining always as a Player over choosing a role at join time** because a stranger with a code must not grant themselves GM access; cost is a separate promotion by the Owner.
- **An `owner` flag on a GM over a third role** because every Owner is also a GM and the role matrix stays two-valued; cost is two fields to interpret on every member.
- **Characters linked by `campaign_id` on the Sheet over a link collection** because a character belongs to at most one Campaign and a conditional update on that field makes two concurrent links impossible (the update also filters by the Sheet's owner); cost is a second, different mechanism for NPCs and Enemies.
- **NPC and Enemy links as separate documents over an array on the Sheet** because reveal is state of one Campaign's view, not of the Sheet; cost is a link collection, per-link reveal and orphan reconciliation.
- **Create-then-link on the Campaign screen over one combined call** because `POST /sheets` deliberately stores no link and the link routes already own the role and kind rules; the screen reads each `template_ids` entry through `GET /templates/:id` — so a Retired Template still offers its button — and a Player sees only Templates that accept `character` while a GM sees only those that accept `npc` or `enemy`. The dialog offers no generation entry because a generated Sheet would not link, and a failed link keeps the created Sheet and retries the link alone. Cost is two requests in sequence and one Template read per scope entry.
- **Asynchronous deletion through a `deleting` state over a synchronous cascade** because unlinking an unbounded number of Sheets in one request would time out and a crash halfway would leave dangling links; cost is a Campaign that still exists while invisible, a sweeper queue and a dead-letter state.
- **A deterministic successor over any willing GM** because a retried account deletion must choose the same person; cost is that the longest-standing GM receives ownership even if a newer GM is more active.
- **A version bump on every Campaign-scoped write, including link changes, over last-write-wins** because concurrent joins, role changes, links and deletion must serialize and every event carries a monotonic aggregate version; cost is a `CONFLICT` for the loser.
- **Sixty-second polling for Sheet values and one in-process WebSocket channel for the Campaign chat** because the two move differently: values change a few times per scene, while a conversation has to arrive as it is sent, and a short poll per Campaign would multiply requests without giving push. The chat keeps the load bounded and the design small: one text-only channel per Campaign, no private messages, presence, typing or rolls, at most thirteen members, ten messages per thirty seconds per user and five connections per user; the connection manager lives in the existing API process, with the fan-out in process and Redis pub/sub deferred to LGN-519 until there is more than one instance. Cost is a WebSocket upgrade through Traefik, a `wss:` CSP entry, a connection manager to operate, and the unchanged "Values may not reflect real time" caption on Sheet values.

## Flows

See [flows](campaigns/flows.md); the chat flows are in [chat](campaigns/chat.md) and the deletion flows in [deletion](campaigns/deletion.md).

## Contracts

The contracts live in one file per subject. Read the one that covers the change, and update it there.

| File | Covers |
| --- | --- |
| [flows](campaigns/flows.md) | Invite, join and link a character, create from the Campaign screen, reveal an NPC or Enemy, switch Sheets, web screens |
| [chat](campaigns/chat.md) | Campaign chat flow, realtime transport, limits, surface and message shape |
| [deletion](campaigns/deletion.md) | Account deletion settling Campaigns, deletion states |
| [contracts](campaigns/contracts.md) | Routes and results, scope, roles, caps, invites, links, states, errors, events, views and persisted shapes |

## Code map

- `backend/internal/realtime` — in-memory one-time tickets, the connection manager, the protocol envelopes, subscription routing, heartbeat and session expiry.
- `backend/internal/chat` — message and history service, Mongo store, entry milestone, cursor pagination/resume, author snapshot, delete/moderation and the WebSocket handler over the connection manager.
- `backend/internal/app/chat.go` — `GET /campaigns/:id/chat/messages`, membership/user adapters and the chat module wiring; `backend/internal/app/campaign.go` also disconnects the realtime subscription after leave and removal.
- `backend/internal/app/realtime.go` — `POST /realtime/ticket`, `GET /realtime/ws`, the Origin/subprotocol handshake and the campaign membership adapter.
- `backend/internal/campaign/campaign.go`, `service.go`, `repository.go`, `tx.go` — model, service contract, Mongo repository and the versioned transaction helper.
- `backend/internal/campaign/scope.go` — the `ScopeResolver` port, the stored-scope fallback and the creation-scope refusals.
- `backend/internal/campaign/members.go`, `rules.go` — leave, promote, demote, remove and the role matrix.
- `backend/internal/campaign/invite.go`, `join.go`, `password.go` — invite code and password, join, rotation and the rate-limit hooks.
- `backend/internal/campaign/characters.go` — character link, unlink, GM list and linked-character read with `ETag`.
- `backend/internal/campaign/links.go`, `links_store.go` — NPC and Enemy link, unlink, reveal, list, read, owner-exit cleanup and Sheet-deletion cleanup.
- `backend/internal/campaign/deletion.go`, `deletion_store.go` — Owner deletion, `deleting` state, batch unlink and the `campaigns_deleting` sweeper queue.
- `backend/internal/campaign/settle.go` — account-deletion settlement, deterministic successor and deletion when no GM can take ownership.
- `backend/internal/campaign/orphans.go` — daily reconciliation of character links and NPC links.
- `backend/internal/campaign/limits.go`, `ownership_counter.go` — owned-Campaign Plan limit and the `campaign_owner_counts` counter.
- `backend/internal/campaign/events.go`, `etag.go` — event types and the `sheet_version.layout_version.role` tag.
- `backend/internal/app/campaign.go`, `campaign_scope.go`, `router.go`, `bootstrap.go` — HTTP routes, handlers, scope resolution over the Template registry, the `CampaignScope` gate over `Service.Fetch` and wiring; `backend/internal/accountdeletion/queue.go` — the `users_deleting` consumer that calls the settler.
- `backend/cmd/relay/main.go` — registers `campaigns_deleting`, `campaigns_orphan_links` and `users_deleting`; `backend/shared/db/indexes.go` — Campaign and link indexes; `backend/shared/apperr/err.go` — error-to-status mapping.
- `backend/internal/sheet/repository.go` — conditional character link and batch unlink; `backend/internal/sheet/service.go` — Sheet writes remain owner-only.
- `web/src/campaign/campaigns_screen.tsx` — list, create dialog and its scope picker, owned limit and ordering (Owner, GM, Player).
- `web/src/campaign/campaign_screen.tsx`, `campaign_view.ts`, `campaign_queries.ts` — detail composition and every Campaign mutation, the scope option and sheet-eligibility helpers, role-aware actions, polling keys; the mounted `CampaignChat` dock.
- `web/src/campaign/campaign_header.tsx`, `player_character.tsx`, `change_character_dialog.tsx`, `new_character_buttons.tsx`, `party_panel.tsx` (the player's Party list), `party_strip.tsx` (the GM's Party cards and member menus), `reveal_board.tsx`, `new_npc_dialog.tsx`, `eligible_templates.ts` (`useEligibleTemplates`), `npc_section.tsx` (the NPC link form and the player's NPC list) — one file per area of the detail screen.
- `web/src/chat/chat_panel.tsx`, `use_compact_chat.ts`, `chat_read_store.ts`, `use_chat_unread.ts` — the Campaign chat surface: the fixed, collapsible desktop panel and the compact-width button with a bottom sheet (floating, or placed in a `data-sheet-chat` slot: the sheet header, or the navigation bar of the Campaign screen below 640 px), message rows, composer, history paging, rate-limit and connection states, the delete confirmation and the per-device unread record (`lg.chat-read.<campaignId>` with `lastReadId`, `lastReadAt` and `unread`; opening the panel marks the newest message read).
- `web/src/catalog/create_sheet_dialog.tsx` — the Campaign create-and-link dialog (LGN-679 removed its non-campaign path; the New sheet modal lives in `web/src/sheet/new_sheet_dialog.tsx`): `onCreated` is required, `campaignId`, `allowedKinds` and `replaceWarning` are optional, and it keeps the created Sheet when the link fails.
- `web/src/campaign/campaign_settings.tsx`, `invite_panel.tsx` — password, delete and invite rotation panels, and the `Invite players` first-step card (`InviteCard`); the NPC first-step card is in `reveal_board.tsx`.
- `web/src/campaign/gm_sheet_screen.tsx` — GM and NPC Sheet views with the caption, manual refresh, the Template name with its notice link (`web/src/catalog/template_name.tsx`), the shared read-only renderer `web/src/sheet/read_only_sheet.tsx` and the Campaign chat dock.
- `web/src/join/join_screen.tsx`, `web/src/app/router.tsx`, `web/src/app/routes.ts` — `/join/:code` and the Campaign routes.
- `web/src/api/client.ts`, `web/src/api/models/campaign.ts`, `web/src/api/error_mapper.ts` — request paths, payload validation and error copy.

## Tools & dependencies

MongoDB through the shared replica-set transactor (Campaign settlement and every versioned mutation are transactions), with indexes from `backend/shared/db`. The shared rate limiter for joins. `golang.org/x/crypto/argon2` for the Campaign password. `github.com/coder/websocket` for the API-side WebSocket upgrade and control frames. The shared event publisher (RabbitMQ in the API and the relay) for Campaign events, and the sweeper framework run by `backend/cmd/relay` for deletion and orphan reconciliation. The web side uses React Query for caching, the one-minute poll and `If-None-Match`, and the typed API client for all routes. The Campaign chat adds the API's WebSocket connection manager and MongoDB-stored messages; Traefik upgrades the connection on the same origin, and Redis pub/sub is deferred to LGN-519.

## Known limits

- There is no endpoint to transfer ownership by hand; succession exists only in account deletion, and a Campaign whose Owner's account is deleted without a successor is deleted.
- Deleting a Campaign is irreversible and gives no export or grace period; the Campaign disappears from lists and reads before its rows are gone.
- A Campaign stuck in `deletion_dead` needs an operator to reset the fields by hand; there is no automatic revive.
- Orphan cleanup is daily and eventual: a Sheet may briefly point at a missing Campaign, and a link left by an out-of-band deletion may briefly outlive its Sheet; reads already treat both as gone.
- Removal is not a ban: a removed Player can rejoin with a valid code and password, and rotating the code or password is the only way to keep them out.
- GMs cannot edit a Player's Sheet, and layout, Pins and dice choices stay with the owner. There is no per-Field reveal for NPCs and Enemies, only whole-Sheet reveal.
- There is no public Campaign directory, no email or push invitation, and no real-time Sheet update: the GM view can be up to a minute behind. The Campaign chat is the one real-time surface.
- The Campaign chat is v1: one text channel per Campaign, with no private messages, presence, typing indicator, dice rolls, edits, message expiry, sound, push or read receipt; unread counts are per device and history never reaches back before the reader's entry. A single API instance carries the fan-out until LGN-519.
- The Campaign scope is fixed at creation; changing game system means creating a new Campaign and relinking Sheets.
- A Retired Template is creatable only through an active Campaign that includes it; the creation request stores no link, so a client that stops before linking leaves an unlinked Sheet. The Campaign screen retries a failed link in the dialog, but closing it leaves the Sheet unlinked for a later link from the character form.
- **Rollback after the 5E cutover.** Once a Campaign stores `game_system`, builds older than LGN-381 cannot read it: roll back by reverting the cutover commit, never to a build older than LGN-381.
