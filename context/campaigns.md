# Campaigns

## Purpose

A Campaign is a shared table for one game system: it fixes a Game system or a Template that has none, groups one Owner, up to two other Game Masters and up to ten Players, and lets a Player link one character Sheet while GMs read every linked character and share NPC and Enemy Sheets with the table. A member can also create a Sheet from a Retired Template the Campaign includes, and the Campaign screen offers a Player a new character and a GM a new NPC or Enemy from each Template in scope that accepts the kind, linking the created Sheet afterwards. The area also owns the invite code and optional password, the one real-time text channel its members share, the asynchronous deletion of a Campaign, and the account-deletion settlement that passes ownership on.

## Why

- **A Campaign fixes a Game system, or a Template that has none,** because a fifth-edition Campaign must hold 5E Character and 5E Stat Block Sheets, the Game system's Templates resolve at read time so the list never goes stale when a Template joins the system, and a slug is an identifier, not a declaration. It is stored as `game_system` or `template_id`, never both; existing Campaigns keep `template_id` with no backfill, and links test membership in `template_ids` with unchanged kind rules and the same `template_mismatch` code. Creation refuses an unknown id, a Retired Template, a Draft outside local development and a Game system with no creatable Template; a stored scope is resolved tolerantly so an unknown Template still reads. Cost: two fields to interpret, and a Template can never change its Game system under the same slug.
- **Membership inside the Campaign document over a memberships collection** because role changes, counters and the Owner flag then move in one versioned write; cost is a bounded array of at most thirteen members, rewritten on every change, and a multikey index to list a person's Campaigns.
- **One shared invite code over per-person email invites** because it needs no pending, expiry or resend state and rotating it revokes every old link at once; cost is no targeted invitation and no record of who was invited.
- **Joining always as a Player over choosing a role at join time** because a stranger with a code must not grant themselves GM access; cost is a separate promotion by the Owner.
- **An `owner` flag on a GM over a third role** because every Owner is also a GM and the role matrix stays two-valued; cost is two fields to interpret on every member.
- **Characters linked by `campaign_id` on the Sheet over a link collection** because a character belongs to at most one Campaign and a conditional update on that field makes two concurrent links impossible; cost is a second, different mechanism for NPCs and Enemies.
- **NPC and Enemy links as separate documents over an array on the Sheet** because reveal is state of one Campaign's view, not of the Sheet; cost is a link collection, per-link reveal and orphan reconciliation.
- **Create-then-link on the Campaign screen over one combined call** because `POST /sheets` deliberately stores no link and the link routes already own the role and kind rules; the screen reads each `template_ids` entry through `GET /templates/:id` — so a Retired Template still offers its button — and a Player sees only Templates that accept `character` while a GM sees only those that accept `npc` or `enemy`. The dialog offers no generation entry because a generated Sheet would not link, and a failed link keeps the created Sheet and retries the link alone. Cost is two requests in sequence and one Template read per scope entry.
- **Asynchronous deletion through a `deleting` state over a synchronous cascade** because unlinking an unbounded number of Sheets in one request would time out and a crash halfway would leave dangling links; cost is a Campaign that still exists while invisible, a sweeper queue and a dead-letter state.
- **A deterministic successor over any willing GM** because a retried account deletion must choose the same person; cost is that the longest-standing GM receives ownership even if a newer GM is more active.
- **A version bump on every Campaign-scoped write, including link changes, over last-write-wins** because concurrent joins, role changes, links and deletion must serialize and every event carries a monotonic aggregate version; cost is a `CONFLICT` for the loser.
- **Sixty-second polling for Sheet values and one in-process WebSocket channel for the Campaign chat** because the two move differently: values change a few times per scene, while a conversation has to arrive as it is sent, and a short poll per Campaign would multiply requests without giving push. The chat keeps the load bounded and the design small: one text-only channel per Campaign, no private messages, presence, typing or rolls, at most thirteen members, ten messages per thirty seconds per user and five connections per user; the connection manager lives in the existing API process, with the fan-out in process and Redis pub/sub deferred to LGN-519 until there is more than one instance. Cost is a WebSocket upgrade through Traefik, a `wss:` CSP entry, a connection manager to operate, and the unchanged "Values may not reflect real time" caption on Sheet values.

## Flows

### Invite, join and link a character

Creation already returns an invite code; a GM can rotate it later. The code never expires, and the optional password is checked before the player is added.

```mermaid
sequenceDiagram
  autonumber
  actor G as GM
  actor P as Player
  participant W as Join screen
  participant A as API
  participant C as Campaign
  G->>A: POST /campaigns (creation) or /campaigns/{id}/invite/rotate
  A-->>G: Campaign view with the invite code
  G-->>P: shares /join/{code} (and the password when set)
  P->>W: opens the link
  W->>A: GET /campaigns/invite/{code}
  A-->>W: preview, or 403 PASSWORD_REQUIRED when protected
  W->>A: POST /campaigns/invite/{code}/preview {password}
  A-->>W: full preview with the name, GM, scope and player count
  P->>W: selects sheet and submits
  W->>A: POST /campaigns/join {code, password, sheet_id}
  A->>C: check rate limits, code, password and player cap, then add the player and link the Sheet atomically
  A-->>W: 200 Campaign view as Player
```

### Create and link from the Campaign screen

The Campaign screen reads every Template detail named by `template_ids` and offers `New character sheet` to a Player and `New NPC/enemy` to a GM, one button per Template whose `kinds` include a kind the role may create; a role with no such Template gets no button. The dialog carries `campaign_id` on `POST /sheets`, then links the created Sheet with the character route or the NPC route. A failed link leaves the Sheet created and offers a retry of the link alone.

```mermaid
sequenceDiagram
  autonumber
  actor M as Player or GM
  participant W as Campaign screen
  participant A as API
  participant C as Campaign
  M->>W: New character sheet / New NPC-enemy for a scope Template
  W->>A: GET /templates/{id} (name, kinds)
  A-->>W: Template detail, even when Retired
  M->>W: name and kind, Create
  W->>A: POST /sheets {template_id, kind, sheet_name, campaign_id}
  A-->>W: 201 created Sheet, unlinked
  alt character
    W->>A: PUT /campaigns/{id}/character {sheet_id}
    A->>C: replace the Player's link, version + 1
  else NPC or Enemy
    W->>A: PUT /campaigns/{id}/npcs {sheet_id}
    A->>C: upsert the hidden link
  end
  alt the link fails
    A-->>W: mapped error
    W->>W: keep the Sheet, show the copy and Retry link
    M->>W: Retry link
    W->>A: the same link request only, never a second POST /sheets
  else the link succeeds
    W->>W: invalidate the campaign queries and open /sheets/{id}
  end
```

### Reveal an NPC or Enemy

```mermaid
sequenceDiagram
  autonumber
  actor G as GM owner
  actor H as Co-GM
  actor P as Player
  participant A as API
  participant L as campaign_sheet_links
  G->>A: PUT /campaigns/{id}/npcs {sheet_id}
  A->>L: upsert (campaign_id, sheet_id), revealed = false
  A-->>G: 200 link
  H->>A: PUT /campaigns/{id}/npcs/{sheetId}/reveal
  A->>L: revealed = true
  A-->>H: 200 link
  P->>A: GET /campaigns/{id}/npcs
  A-->>P: revealed links only (name only, no open)
```

A Player never reads an NPC or Enemy Sheet, even after reveal: the card carries no link, and the `/campaigns/:id/npcs/:sheetId` route is GM-only. A Player who opens it by URL sees the no-access state with a back link and the client never requests the Sheet; the server refuses the read as well.

Any GM can reveal or hide any link; only the Sheet owner can link or unlink it. Hiding takes effect on the Player's next read or poll.

### Switch between Campaign sheets (LGN-687)

On `/campaigns/:id/sheets/:sheetId` and `/campaigns/:id/npcs/:sheetId` the trail's third level carries a chevron, but only for a viewer who is GM in the loaded Campaign (`useCampaign`). A Player, or a viewer whose Campaign is still loading or failed, gets no chevron and the lists are never requested. The panel opens two groups from `useCampaignSheets` and `useNpcLinks` (the same keys the Campaign screen uses): Players, whose rows show the owner's username from the Campaign members, and NPCs and enemies, whose rows show no detail because neither list carries a summary and the backend is not changed for it. An empty group is hidden. Rows open `/campaigns/:id/sheets/:sheetId` or `/campaigns/:id/npcs/:sheetId`, the read-only views, never the owner's `/sheets/:id`.

A sheet unlinked while the panel is open shows the unavailable copy (`gm.sheetUnavailable` for a character, `gm.npcUnavailable` for an NPC) and invalidates the list, so the stale row goes after the next open. The trail keeps its parents and chevron.

The Campaign chat is mounted once per Campaign by `CampaignSheetRoute` (`web/src/campaign/gm_sheet_screen.tsx`), which both sheet routes render, keyed by the Campaign id. Changing sheet inside the Campaign keeps the same chat instance: one realtime ticket, the draft kept. Going to another Campaign remounts it, so no draft carries over. Each sheet body is keyed by its id, so the previous sheet's values and tab state are never shown under the new name, and choosing a row in any trail switcher scrolls the window to the top. The Campaign screen and a Sheet's own chat are keyed by the Campaign id too, so switching Campaign from the trail never carries a draft or an open dialog over. On the NPC route the chat mounts only for a GM.

### Campaign chat

Every member of an active Campaign shares one text channel; leaving or being removed ends the subscription at once, and a re-entry starts a new visibility milestone.

```mermaid
sequenceDiagram
  autonumber
  actor M as Member
  participant W as Web client
  participant A as API
  participant C as Connection manager
  participant S as Chat store
  M->>W: opens the Campaign or a Sheet from it
  W->>A: POST /realtime/ticket
  A-->>W: single-use ticket, 30 s
  W->>C: WebSocket upgrade with the ticket and Origin
  C->>C: authenticate, bind the connection to the user's Campaigns
  M->>W: sends a message
  W->>C: message frame
  C->>A: deliver to the chat module
  A->>A: check membership, milestone and the 10-in-30-s rate limit
  A->>S: store the message
  A-->>C: deliver for fan-out
  C-->>W: message to every member of the Campaign
  Note over W,C: after a drop the client reconnects with backoff and sends the last received id; the server returns only the missing messages.
```

The channel carries plain text up to 1000 characters. History opens on the last 50 and paginates backwards, never before the reader's milestone. Sheets keep the one-minute poll; the chat is the only real-time surface.

### Account deletion settles Campaigns

```mermaid
sequenceDiagram
  autonumber
  participant Q as users_deleting queue
  participant S as AccountSettler
  participant C as Campaign
  participant O as campaign_owner_counts
  participant D as campaigns_deleting queue
  Q->>S: SettleAccount(user)
  loop every active Campaign where the user is a member
    alt the user is the Owner and a GM can take over
      S->>S: choose the earliest other GM, ties by smaller user id
      S->>O: reserve the successor's slot, release the departing owner's
      S->>C: move the owner flag, version + 1
      S-->>S: emit campaign.ownership_transferred
    else the user is the Owner and no GM can take over
      S->>C: status = deleting, deleting_at = now
      S->>O: release the departing owner's owned-Campaign slot
      Note over D: the campaigns_deleting queue unlinks Sheets and links, then removes the Campaign
    end
    opt the Campaign is still active
      S->>C: unlink the character, remove the member, version + 1
      S-->>S: emit campaign.member_left
    end
  end
```

Each Campaign is settled in its own transaction and every step re-reads it, so a retry after a crash finds only what is still left to do. The account deletion job runs every minute and removes the account only after billing and Campaign settlement succeed. The cascade that follows deletes the user's own Sheets and every remaining NPC link they owned.

### Realtime chat transport

`POST /realtime/ticket` is authenticated by the access token and returns a one-time
ticket valid for 30 seconds. The socket is `GET /realtime/ws`; the browser offers the
subprotocols `legnaris.realtime` and `legnaris.ticket.<ticket>`, so neither the access
token nor the ticket appears in the URL. The handshake requires an allowed Origin. On
open the server sends `ready` with the user id and `session_expires_at`; the connection
closes with 4001 when the access-token lifetime ends, and the client refreshes and opens
a new ticket. The server pings every 30 seconds and closes with 4000 when no pong arrives
within 10 seconds; shutdown closes with 1001. A client subscribes with a Campaign id,
the server checks active membership and replies `subscribed` with the role and
`joined_at`; `unsubscribe` removes it and only subscribed connections receive that
Campaign's events. The sixth simultaneous connection per user is refused by LGN-510.
A 429 on `POST /realtime/ticket` is the per-user request limit, not a spent connection: the web enters a wait state that shows the `Retry-After` countdown and keeps Retry blocked until it ends, while the `connection-limit` copy and its Retry belong only to close code 4002 or a `CONNECTION_LIMIT` refusal. The chat message and history events are the LGN-509 contract. On the web the chat appears on the Campaign screen, the GM and NPC sheet routes and any own character sheet linked to a Campaign; a sheet outside a Campaign has none. The desktop panel is fixed and collapsible, the phone uses a floating unread button that opens a bottom sheet, and unread counts stay per device in `lg.chat-read.<campaignId>`. While a preset sheet on a phone shows its pending-changes bar, the chat entry moves into the sheet header with its unread counter instead of floating, so it covers no action; the floating button returns when the bar hides and stays above the brief saved-only bar. Consecutive messages by one author within five minutes share one author, role and time header; every message keeps its own row, delete control and a visually hidden author and time, and the live region names the author of each new message, so grouping changes neither deletion nor what a screen reader hears. A removed message and an ex-member message always start their own header. New messages are announced through a polite live region; the collapsed rail keeps focus on itself and expanding moves focus to the panel title; the mobile sheet is a modal dialog with a focus trap and Escape; the delete confirmation returns focus to the composer. A message refused by the server, including `RATE_LIMITED`, puts the typed text back in the composer; a hidden tab never marks messages read; and a backlog larger than the loaded page shows `50+`. The empty state yields to a failed history (no "No messages yet" over the error), a message over 1 000 characters shows the counter in danger and blocks Send before the request, and the rate-limit countdown never starts above the `Retry-After` the server returned. The connection-limit notice states the condition only, leaving the retry to its button.

### Deletion states

```mermaid
stateDiagram-v2
  [*] --> active: create
  active --> deleting: Owner deletes, or account deletion has no successor
  deleting --> deleting: unlink one batch at a time
  deleting --> [*]: no character and no NPC link remain
  deleting --> deletion_dead: the attempt cap is reached
  deletion_dead --> deleting: an operator requeues it
  note right of deletion_dead
    Every state but active reads as not found.
  end note
```

The web list at `/campaigns` orders owned Campaigns first, then GM roles, then Player roles, shows the owned count against the Plan limit, and blocks creation at the limit with a link to the Plans screen. Each row and the detail header show the Campaign's `scope_name` from the payload, so a Retired Template's name survives the catalog no longer listing it. The create picker derives its scopes from `GET /templates`: one option per distinct Game system (named after the system) plus each Template without one (named after the Template), under the "Game system" label, and `POST /campaigns` sends exactly the matching `game_system` or `template_id`. Today `GET /templates` lists only the two active 5E Templates, both bound to `fifth`, so the picker offers one scope, the `5E` Game system; the retired `fantasy_v1` contributes no option. The web holds no Game system rule: a Player may link a character, and a GM an NPC or Enemy, whenever the Sheet's Template is in the Campaign's `template_ids`. The detail screen grants Owner and GM panels by `viewer_role` and `viewer_owner`; a Player gets the character link form, the members list, leave and the revealed NPC list, where each card shows only the name with no link or open action and no hover affordance. The GM reveal/hide control names the visible action and the NPC (`campaign.revealNpcAccessible`, `campaign.hideNpcAccessible`), so the hide state never announces Reveal and the accessible name starts with the visible label. The GM and NPC read-only routes stay GM-only: a Player who opens the NPC URL directly gets the no-access copy and a back link to the Campaign, and the NPC Sheet is never read. The character link form reads the Player's own character Sheets and shows the one whose `campaign_id` is this Campaign as a card that opens `/sheets/:id`; only the other Sheets of the scope stay in the "Character sheet" select, so a linked character is never offered again, the select hints that linking another one replaces it, and it opens on an empty choice so linking and replacing each take a deliberate pick. `Unlink my character` exists only while a character is linked. A link, an unlink and the link after create-then-link invalidate the owned character list and the Campaign's linked sheet list, so the card, the select and the unlink action settle without a reload. `/join/:code` loads the invite preview from `GET /campaigns/invite/:code` in a centered card. An open invite shows the Campaign name, game master, scope and player count; a protected one shows only the password field until `POST /campaigns/invite/:code/preview` accepts the password. The player may link an eligible character sheet (same `template_ids`, not in another Campaign) or join without one; with no eligible sheet the card offers `CreateSheetDialog` and a no-sheet join, and a reached character limit explains the Plan. Join posts `sheet_id` atomically and keeps its typed error on the card. Success seeds the Campaign cache, invalidates the Campaign list and replaces the history entry with `/campaigns/:id`, so Back never reopens the invite; the Campaign screen focuses a polite `You joined {name}.` notice. An existing member takes the same path, and a failure stays on the invite with its copy. The GM Sheet and NPC screens are read-only, poll every minute and offer a manual refresh. Their page header carries the same Campaign button as the owner sheet: it reads `GET /sheets/:id/campaigns`, opens a single Campaign directly, offers a name-and-role choice for two or more, and stays hidden for none, a hidden sheet (404) or a failed read. The page header takes the Sheet's name as its h1 and the `Character sheet` / `NPC or enemy sheet` copy is only the loading fallback, so no visible copy says read only. They draw the same Template layout the owner sees — the preset when the Template has one, the generic form otherwise — through a no-op edit store: no Edit, Save, pending bar, arrange, Undo/Reset, hit point, XP or Level up control, and no dice roll. Values stay focusable and copyable, and the caption, back link, ETag/304 flow and refresh stay on the wrapper. A Record list in a GM or NPC Sheet draws as the same table the owner sees, with plain values and no Add, Move or Remove control. NPC and Enemy kind labels on the detail screen use the shared `kind.npc` and `kind.enemy` copy that the sheet stat block header also uses.

## Contracts

- **Ad slot on the campaign list.** The campaign list (`campaigns_screen.tsx`) ends with an `AdSlot` (`campaigns` surface) shown only to Free accounts; the campaign detail, play session and shared sheets never show ads (see [web-client Ads](web-client/public-pages.md)).

All Campaign routes are under `/campaigns` behind authentication, an active account and the per-user rate limit. `POST /campaigns/join`, `GET /campaigns/invite/:code` and `POST /campaigns/invite/:code/preview` also have an IP limiter middleware and share the per-Campaign join budget.

| Method and path                               | Caller                                      | Result                                                                                                                                                                                                                                                                                           |
| --------------------------------------------- | ------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `POST /campaigns`                             | any user                                    | `201` Campaign view; name is 1–80 runes and exactly one of `game_system` or `template_id` is set                                                                                                                                                                                                 |
| `GET /campaigns`                              | any user                                    | active Campaigns where the caller is a member, oldest first                                                                                                                                                                                                                                      |
| `GET /campaigns/:id`                          | member                                      | `200` Campaign view; `404` when missing, deleting, dead or not a member                                                                                                                                                                                                                          |
| `GET /campaigns/invite/:code`                 | any user                                    | full invite preview when no password is set; `403 PASSWORD_REQUIRED` when a password is set                                                                                                                                                                                                      |
| `POST /campaigns/invite/:code/preview`        | any user                                    | body `{password?}`; full invite preview after the password check, or `403 PASSWORD_REQUIRED` / `404 INVALID_INVITE`; a blank code is `400 INVALID_REQUEST` before the lookup                                                                                                                     |
| `POST /campaigns/join`                        | any user                                    | `200` Campaign view as Player; body `{code, password?, sheet_id?}`; a blank or whitespace-only code is `400 INVALID_REQUEST`, a malformed non-blank code keeps the uniform `404 INVALID_INVITE`; with `sheet_id`, joins and links atomically; an existing member gets the current view unchanged |
| `POST /campaigns/:id/leave`                   | non-owner member                            | `204`; unlinks the character and deletes the GM's NPC links                                                                                                                                                                                                                                      |
| `DELETE /campaigns/:id`                       | Owner                                       | `202 {"status":"deleting"}`                                                                                                                                                                                                                                                                      |
| `POST /campaigns/:id/members/:userId/promote` | Owner                                       | `200` Campaign view; Player becomes GM and loses the character link                                                                                                                                                                                                                              |
| `POST /campaigns/:id/members/:userId/demote`  | Owner                                       | `200` Campaign view; GM becomes Player and loses their NPC links                                                                                                                                                                                                                                 |
| `POST /campaigns/:id/members/:userId/remove`  | Owner, or GM for a Player                   | `200` Campaign view                                                                                                                                                                                                                                                                              |
| `PUT /campaigns/:id/character`                | Player                                      | `200` Campaign view; body `{sheet_id}`; replaces the player's character                                                                                                                                                                                                                          |
| `DELETE /campaigns/:id/character`             | Player                                      | `200` Campaign view; idempotent                                                                                                                                                                                                                                                                  |
| `GET /campaigns/:id/sheets`                   | GM                                          | linked character summaries                                                                                                                                                                                                                                                                       |
| `GET /campaigns/:id/sheets/:sheetId`          | GM, or the owning Player                    | Sheet plus `ETag`, or `304`                                                                                                                                                                                                                                                                      |
| `GET /sheets/:id/campaigns`                   | owner, or a viewer with access to the Sheet | `200` active Campaigns as `{id, name, role}`; `[]` for the owner with none, `404` for a non-owner with none visible                                                                                                                                                                              |
| `PUT /campaigns/:id/npcs`                     | GM who owns the Sheet                       | `200` NPC link; idempotent upsert                                                                                                                                                                                                                                                                |
| `DELETE /campaigns/:id/npcs/:sheetId`         | GM who owns the Sheet                       | `204`; idempotent                                                                                                                                                                                                                                                                                |
| `PUT /campaigns/:id/npcs/:sheetId/reveal`     | any GM                                      | `200` NPC link, revealed                                                                                                                                                                                                                                                                         |
| `DELETE /campaigns/:id/npcs/:sheetId/reveal`  | any GM                                      | `200` NPC link, hidden                                                                                                                                                                                                                                                                           |
| `GET /campaigns/:id/npcs`                     | member                                      | all links for a GM; revealed links for a Player                                                                                                                                                                                                                                                  |
| `GET /campaigns/:id/npcs/:sheetId`            | GM                                          | Sheet plus `ETag`, or `304`; a non-GM gets `404`, revealed or not                                                                                                                                                                                                                                |
| `POST /campaigns/:id/invite/rotate`           | GM                                          | `200` Campaign view with the new code; the old code stops working                                                                                                                                                                                                                                |
| `PUT /campaigns/:id/password`                 | GM                                          | `200` Campaign view; body `{password}`, 8–128 runes                                                                                                                                                                                                                                              |
| `DELETE /campaigns/:id/password`              | GM                                          | `200` Campaign view; members stay                                                                                                                                                                                                                                                                |

- **Scope:** `POST /campaigns` takes exactly one of `game_system` or `template_id`; both or neither, an unknown id, a Retired Template, a Draft outside development, the `template_id` of a Template that has a Game system, and a Game system with no creatable Template are 400 `INVALID_REQUEST`. The stored scope is resolved through a port implemented over the Template registry, which reads a Game system's Template ids with their state and never clones a Template: `template_ids` is the Game system's Templates (Drafts only in development, Retired included) or the stored Template alone, and a stored unknown Template still reads with `scope_name` equal to its id and `template_ids` `[that id]`. For a known Template `scope_name` is the Template name; for a Game system it is the Game system name. `fantasy_v1` is retired, so it cannot start a Campaign and the only creatable scope is the `5E` Game system; the Campaigns that already store `template_id` keep it. There is no backfill and no migration.
- **Retired Template creation inside a Campaign:** a member may call `POST /sheets` with `campaign_id` to create a Sheet from a Retired Template the Campaign includes. The Campaign must be active and its `template_ids` must contain the Template; a malformed id, an unknown, foreign or non-member Campaign, a deleting Campaign and a Template outside the scope all return one 400 `INVALID_REQUEST` that reveals nothing about the Campaign, while an unexpected Campaign read failure is 500 `INTERNAL_ERROR` so an outage is not mistaken for a refusal and an unbound port fails closed. For an Active Template the field is ignored. The Sheet is created unlinked and the client links it afterwards; the check enters the Sheet service through a `CampaignScope` port implemented over `Service.Fetch` in the app layer.
- **Campaign creation surface:** the detail screen offers `New character sheet` to a Player and `New NPC/enemy` to a GM, one button per Template in `template_ids` whose `kinds` include `character` (Player) or `npc`/`enemy` (GM), named from `GET /templates/:id`; a Retired Template included in the scope still offers its button although `GET /templates` omits it. The one dialog carries `campaign_id` on `POST /sheets`, filters the Template kinds to the role's and offers no generation entry, since a generated Sheet would not link. It links the created Sheet through the existing `PUT /campaigns/:id/character` or `PUT /campaigns/:id/npcs` route, invalidates the campaign, character-sheet or NPC-link queries and then opens the owner Sheet. A failed link keeps the created Sheet, states it in the dialog and offers a retry that repeats only the link; a Player with a linked character sees the replace warning before Create, and Create sends at most one request.
- **Roles:** `gm` and `player`, mutually exclusive; exactly one GM carries `owner`. The Owner controls deletion, promotion, demotion and removal of GMs, and can remove any non-owner member. A GM can remove Players. The Owner cannot leave, be demoted, be removed or be promoted. Everyone else can leave. A GM has no character in a Campaign they run; a Player has at most one character per Campaign.
- **Caps:** at most 3 GMs (Owner included) and 10 Players per Campaign, independent of Plan. A Plan limits owned Campaigns only: Free 1, Paid 5. Participation and links are not capped by Plan. `GET /plan` exposes `owned_campaigns {used, limit}` from the `campaign_owner_counts` collection.
- **Invite:** the code is 24 URL-safe characters from 18 random bytes, unique and sparse-indexed, and never expires. The optional password is stored as an argon2id hash; when set, the join needs code and password. An unknown, rotated or inactive code and a wrong password all return `INVALID_INVITE`, and a failed lookup still runs a dummy password check to keep timing flat.
- **Invite preview:** `GET /campaigns/invite/:code` returns `{name, gm_username, scope_name, template_ids, game_system?, template_id?, password_required, player_count, already_member}` for an open invite; it never returns the member list, invite code or password. A protected invite without a password returns `403 PASSWORD_REQUIRED` with no name, GM, scope or counters; `POST /campaigns/invite/:code/preview {password}` returns the same full shape after a correct password and `404 INVALID_INVITE` for a wrong one. Invalid, rotated and deleting codes are the same `404 INVALID_INVITE`; both routes use the join IP limiter, the per-user limiter and the per-Campaign join budget.
- **Join with a character:** `POST /campaigns/join` accepts optional `sheet_id` and adds the Player and links the Sheet in one Campaign transaction. The link follows the `PUT /campaigns/:id/character` rules: own Sheet, kind `character`, Template in scope, not already linked; a refusal (422 `TEMPLATE_MISMATCH`, 409 `SHEET_ALREADY_LINKED`, 404 `NOT_FOUND`, 400 `INVALID_REQUEST`) rolls the join back, so the caller is never half-entered. Success publishes `campaign.member_joined` and, when a Sheet was linked, `campaign.sheet_linked`. An existing member is idempotent: the code and password still validate, then the current view is returned unchanged with no version bump, event or Sheet link.
- **Character link:** own Sheet only, kind `character`, Template in the Campaign's `template_ids`, and not linked to another active Campaign. A `campaign_id` pointing at a missing or non-active Campaign is treated as unlinked. The write is a compare-and-set on the previous `campaign_id`, so two concurrent links cannot both win.
- **NPC and Enemy link:** own Sheet only, kind `npc` or `enemy`, Template in the Campaign's `template_ids`, and only while the caller is a GM. One Sheet can be linked to many Campaigns; the pair `(campaign_id, sheet_id)` is unique. A new link is hidden. Reveal belongs to the link, not the Sheet, and only puts the name and kind on every member's card list; only a GM opens the linked Sheet, so a non-GM read answers `404` even after the reveal. A Retired Template never affects a link.
- **States:** a Campaign is `active`, `deleting` or `deletion_dead`. Campaign-scoped reads and writes return `CAMPAIGN_NOT_FOUND` for anything but `active`, and lists simply omit it. `deleting` is invisible and stops counting toward the Owner's limit at once. `deletion_dead` means the sweeper exhausted its retries; an operator must requeue it. A link is a document with a `revealed` boolean and no status of its own.
- **Concurrency:** every Campaign mutation through the transaction helper writes with the expected `version` and increments it, including a link or unlink; deletion batches touch the version atomically. A stale write returns `CONFLICT`.
- **Errors:** `INVALID_INVITE` 404; `PASSWORD_REQUIRED` 403; `CAMPAIGN_NOT_FOUND` 404; `CAMPAIGN_FULL` 409; `CAMPAIGN_FORBIDDEN` 403; `CONFLICT` 409 for a stale version; `TEMPLATE_MISMATCH` 422; `SHEET_ALREADY_LINKED` 409; `SHEET_KIND_MISMATCH` 422 for a `character` sent to the NPC route; `NOT_FOUND` 404 for a Sheet the caller does not own, an NPC or Enemy read by a non-GM (revealed or not), or an unlinked NPC; `PLAN_LIMIT_REACHED` 403; `RATE_LIMITED` 429; `INVALID_REQUEST` 400 for a malformed id, an invalid name, a missing invite code, a malformed `sheet_id`, a password length outside the range, a creation scope that is missing, doubled or refused, and a `template_id` that is not a slug.
- **Events:** `campaign.created`, `campaign.member_joined`, `campaign.member_left` (`left` or `removed`), `campaign.role_changed`, `campaign.ownership_transferred`, `campaign.deleted`, `campaign.sheet_linked`, `campaign.sheet_unlinked` (`unlinked`, `owner_left` or `sheet_deleted`), `campaign.sheet_revealed` and `campaign.sheet_hidden`. Payloads carry ids, roles, kinds and the stored scope (`game_system` or `template_id`); never a name, password, invite code or Sheet value. Unlinking during Campaign deletion emits nothing because `campaign.deleted` covers it.
- **Campaign chat:** every active Campaign has one text channel shared by its members, with no private messages. A message is plain text of at most 1000 characters with no Markdown, images or link previews, and carries the author's name, a GM badge when applicable and the time; no message is editable. The author deletes their own, any GM deletes any, and the message becomes `Message removed` for every member at once. A member sees only messages sent after their entry; leaving or removal ends the subscription at once (the Campaign controller calls `DisconnectMember` after the commit), and a re-entry starts a new milestone. Messages persist while the Campaign exists and the asynchronous Campaign deletion removes them; account deletion keeps them with `Ex-member` as the author. The last 50 load on open, scrolling up paginates and never reads before the milestone, and a reconnect carrying the last received id returns the missing messages plus the tombstones of messages deleted during the gap, so a message removed while the client was offline turns into `Message removed` without a reload.
- **Campaign chat limits:** the shared sliding-window rate limiter allows 10 messages per 30 seconds per user per Campaign, and a user holds at most 5 simultaneous connections. The `chat_message` bucket is built by `app/limiters.go` over `platform/ratelimit` (Redis when configured, per-process fallback), and the sixth socket completes the handshake and is immediately closed with code 4002 and reason `CONNECTION_LIMIT`, leaving the first five open. An excess message is refused only for its sender, keeps the text in the field and states the wait, without closing the connection. The chat is available on Free and Paid, with no ads.
- **Campaign chat transport:** `POST /realtime/ticket` issues a single-use ticket valid for 30 seconds for the WebSocket upgrade. The upgrade checks the Origin, and the access token never appears in the URL. One connection manager in the API process authenticates, binds each connection to the user's Campaigns, heartbeats, expires it with the session and fans out in process; `backend/internal/chat` speaks only to that manager, never to the socket. Traefik allows the upgrade and the CSP `connect-src` includes `wss:`; the server pings every 30 seconds and expects a pong within 10, so any proxy idle timeout must stay above the heartbeat. Redis pub/sub is deferred to LGN-519; until there is more than one API instance, the in-process fan-out is enough.
- **Campaign chat surface:** `/campaigns/:id` and every Sheet opened from a Campaign show the chat: a fixed, collapsible side panel on desktop, and a floating unread counter that opens a bottom sheet on mobile; while a preset sheet shows its pending-changes bar, that counter moves to the sheet header. A Sheet outside a Campaign has no chat. Unread counts stay per device, with no sound, push or read receipt; new messages are announced in a live region and the whole surface is keyboard-reachable under `DESIGN.md`.
- **Sheet campaigns:** `GET /sheets/:id/campaigns` lists the active Campaigns of one Sheet as `{id, name, role}`, sorted by name: a character by its `campaign_id`, an NPC or Enemy by its links. The owner sees all of them; another viewer needs access to the Sheet — a GM of a character's Campaign or of an NPC link — and a Player only sees a revealed NPC link. Campaigns in `deleting` or `deletion_dead` are absent; a non-owner with no visible Campaign gets `404`, never learning whether the Sheet exists.
- **Campaign view:** every member sees the name, `scope_name`, `template_ids`, `game_system` `{id, name}` when set, `template_id` only when stored, status, `version`, counters, their own role and owner flag, and the member list with username and character name. Only a `character` Sheet fills `character_name`; an NPC or Enemy Sheet never does, revealed or not. Only a GM also receives `invite_code` and `password_set`. A list summary carries the id, name, `scope_name`, `template_ids`, `game_system` when set, `template_id` only when stored, version, the viewer's role and owner flag, and `updated_at`, with neither code nor members. The web decoder accepts both the legacy `template_id`-only shape and the scoped shape, falling back to `template_id` for a missing `scope_name` and `[template_id]` for missing `template_ids`.
- **Chat message shape:** `campaign_chat_messages` stores `_id` (UUID v7), `campaign_id`, `author_id`, the author username and role snapshot, `text`, `created_at`, `deleted`, `deleted_at` and `deleted_by`. The compound index `{campaign_id, created_at, _id}` serves history and the new-message side of resume, and the partial `{campaign_id, deleted_at}` index (`deleted: true`) serves tombstones; a history page filters `created_at >= joined_at`, the cursor is `(created_at, _id)`, and a reconnect uses the same pair after the last received id. Resume also accepts `deleted_after`: the `synced_at` from the previous `subscribed`/`messages` event (server clock, never the client clock), validated as RFC3339 — malformed is `INVALID_MESSAGE`, a future instant clamps to now, an instant before the entry milestone clamps to `joined_at`, and absent keeps the pre-LGN-540 behavior. The tombstone scan selects `deleted = true AND deleted_at > deleted_after AND created_at >= joined_at`, orders by `deleted_at`, and takes a prefix of it; the new messages are a prefix by `created_at, _id`; both prefixes share the page limit, so a cut tombstone always has a greater `deleted_at` than `deleted_cursor` and cannot be skipped, and a cut message has a later `(created_at, _id)` than `after_cursor`. The `messages` event carries `synced_at`, `deleted_has_more`, `deleted_cursor` (the greatest `deleted_at` included) and `after_cursor` (the id of the last new-stream message included); the client advances `after` to `after_cursor`, never to a tombstone from the deleted stream, and repeats with `deleted_after = deleted_cursor` while `deleted_has_more` is true. The message view is `{id, campaign_id, author{user_id, username, role, deleted}, text, created_at, deleted}`; a deleted message keeps the author and time with `deleted:true` and empty text. The first 50 load on open and `before` paginates; `resume` caps at 100 per event. Delete fetches the message, requires it to be visible under the caller's current `joined_at`, requires the author or a GM, writes `deleted`, `deleted_at` and `deleted_by` and clears `text` in one conditional update, then sends the `deleted` event only to subscribers whose `joined_at` is not after the message time. The role is the send-time snapshot; history and resume, and the live `deleted` event, resolve the username from the user repository, showing `Ex-member` with `author.deleted:true` when the account is gone or deleting; a send by a deleting account is `FORBIDDEN`. The Campaign deletion sweeper removes chat messages in batches before `RemoveDeleting`, and a foreign Campaign chat is untouched; account deletion leaves the messages in place for the fallback.
- **Persisted shapes:** `campaigns` stores `_id`, `name`, exactly one of `game_system` or `template_id`, `status`, `invite_code`, `password_hash`, `version`, counters, `members[]`, timestamps and deletion bookkeeping (`deleting_at`, attempts, next attempt, lock, last error). `campaign_sheet_links` stores `_id`, `campaign_id`, `sheet_id`, `owner_id`, `revealed`, `linked_at`.
- **Env keys:** `CAMPAIGN_JOIN_IP_RATE_LIMIT_ATTEMPTS` and `CAMPAIGN_JOIN_IP_RATE_LIMIT_WINDOW` default to 20 attempts per 10 minutes per IP; `CAMPAIGN_JOIN_RATE_LIMIT_ATTEMPTS` and `CAMPAIGN_JOIN_RATE_LIMIT_WINDOW` default to 10 attempts per 10 minutes per Campaign.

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
- `web/src/campaign/campaign_screen.tsx`, `campaign_view.ts`, `campaign_queries.ts` — detail, the scope option and sheet-eligibility helpers, role-aware actions, character and NPC sections, the per-Template create buttons (`allowedKindsFor`, `hasLinkedCharacter`) and their create-and-link flow, polling keys; the mounted `CampaignChat` dock.
- `web/src/chat/chat_panel.tsx`, `use_compact_chat.ts`, `chat_read_store.ts`, `use_chat_unread.ts` — the Campaign chat surface: the fixed, collapsible desktop panel and the phone floating button with a bottom sheet, message rows, composer, history paging, rate-limit and connection states, the delete confirmation and the per-device unread record (`lg.chat-read.<campaignId>` with `lastReadId`, `lastReadAt` and `unread`; opening the panel marks the newest message read).
- `web/src/catalog/create_sheet_dialog.tsx` — the Campaign create-and-link dialog (LGN-679 removed its non-campaign path; the New sheet modal lives in `web/src/sheet/new_sheet_dialog.tsx`): `onCreated` is required, `campaignId`, `allowedKinds` and `replaceWarning` are optional, and it keeps the created Sheet when the link fails.
- `web/src/campaign/campaign_settings.tsx`, `invite_panel.tsx` — password, delete and invite rotation panels.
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
