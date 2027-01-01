# Campaigns: Chat

Part of [Campaigns](../campaigns.md).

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
A 429 on `POST /realtime/ticket` is the per-user request limit, not a spent connection: the web enters a wait state that shows the `Retry-After` countdown and keeps Retry blocked until it ends, while the `connection-limit` copy and its Retry belong only to close code 4002 or a `CONNECTION_LIMIT` refusal. The chat message and history events are the LGN-509 contract. On the web the chat appears on the Campaign screen, the GM and NPC sheet routes and any own character sheet linked to a Campaign; a sheet outside a Campaign has none. The desktop panel is fixed and collapsible, the phone uses a floating unread button that opens a bottom sheet, and unread counts stay per device in `lg.chat-read.<campaignId>`. While a preset sheet on a phone shows its pending-changes bar, the chat entry moves into the sheet header with its unread counter instead of floating, so it covers no action; the floating button returns when the bar hides and stays above the brief saved-only bar. Consecutive messages by one author within five minutes share one author, role and time header; every message keeps its own row, delete control and a visually hidden author and time, and the live region names the author of each new message, so grouping changes neither deletion nor what a screen reader hears. A removed message and an ex-member message always start their own header. New messages are announced through a polite live region; the collapsed rail keeps focus on itself and expanding moves focus to the panel title; the mobile sheet is a modal dialog with a focus trap and Escape; the delete confirmation returns focus to the composer. The unsent text is held in memory by the mounted chat, never on the device: it survives closing the phone sheet, collapsing the desktop panel and switching between the two layouts, and is lost on reload or on a move to a screen that mounts its own chat. A message refused by the server, including `RATE_LIMITED`, puts the typed text back in the composer, even if the chat is closed when the refusal arrives, unless the field already holds newer text; only the latest send is tracked, so the first of two unanswered messages is not restored when it is refused; a hidden tab never marks messages read; and a backlog larger than the loaded page shows `50+`. The empty state yields to a failed history (no "No messages yet" over the error), a message over 1 000 characters shows the counter in danger and blocks Send before the request, and the rate-limit countdown never starts above the `Retry-After` the server returned. The connection-limit notice states the condition only, leaving the retry to its button.

### Chat contracts


- **Campaign chat:** every active Campaign has one text channel shared by its members, with no private messages. A message is plain text of at most 1000 characters with no Markdown, images or link previews, and carries the author's name, a GM badge when applicable and the time; no message is editable. The author deletes their own, any GM deletes any, and the message becomes `Message removed` for every member at once. A member sees only messages sent after their entry; leaving or removal ends the subscription at once (the Campaign controller calls `DisconnectMember` after the commit), and a re-entry starts a new milestone. Messages persist while the Campaign exists and the asynchronous Campaign deletion removes them; account deletion keeps them with `Ex-member` as the author. The last 50 load on open, scrolling up paginates and never reads before the milestone, and a reconnect carrying the last received id returns the missing messages plus the tombstones of messages deleted during the gap, so a message removed while the client was offline turns into `Message removed` without a reload.
- **Campaign chat limits:** the shared sliding-window rate limiter allows 10 messages per 30 seconds per user per Campaign, and a user holds at most 5 simultaneous connections. The `chat_message` bucket is built by `app/limiters.go` over `platform/ratelimit` (Redis when configured, per-process fallback), and the sixth socket completes the handshake and is immediately closed with code 4002 and reason `CONNECTION_LIMIT`, leaving the first five open. An excess chat message is refused only for its sender, keeps the text in the field and states the wait, without closing the connection. Separately, a user may send 60 realtime messages of any type per 10 seconds across their connections (`realtime_message` bucket); the next one closes that socket with a policy violation and the client reconnects. The chat is available on Free and Paid, with no ads.
- **Campaign chat revocation:** leaving or removal also cancels a `subscribe` still being checked, which answers `unsubscribed` with `membership_ended`. An accepted `DELETE /auth/me` closes the account's sockets and refuses new ones for the life of the API process, including a ticket issued just before.
- **Campaign chat transport:** `POST /realtime/ticket` issues a single-use ticket valid for 30 seconds for the WebSocket upgrade. The upgrade checks the Origin, and the access token never appears in the URL. One connection manager in the API process authenticates, binds each connection to the user's Campaigns, heartbeats, expires it with the session and fans out in process; `backend/internal/chat` speaks only to that manager, never to the socket. Traefik allows the upgrade and the CSP `connect-src` includes `wss:`; the server pings every 30 seconds and expects a pong within 10, so any proxy idle timeout must stay above the heartbeat. Redis pub/sub is deferred to LGN-519; until there is more than one API instance, the in-process fan-out is enough.
- **Campaign chat surface:** `/campaigns/:id` and every Sheet opened from a Campaign show the chat: a fixed, collapsible side panel on desktop, and a floating unread counter that opens a bottom sheet on mobile; while a preset sheet shows its pending-changes bar, that counter moves to the sheet header, and on `/campaigns/:id` below 640 px it sits in the navigation bar, which scrolls away with the page. A Sheet outside a Campaign has no chat. Unread counts stay per device, with no sound, push or read receipt; new messages are announced in a live region and the whole surface is keyboard-reachable under `DESIGN.md`.
- **Chat message shape:** `campaign_chat_messages` stores `_id` (UUID v7), `campaign_id`, `author_id`, the author username and role snapshot, `text`, `created_at`, `deleted`, `deleted_at` and `deleted_by`. The compound index `{campaign_id, created_at, _id}` serves history and the new-message side of resume, and the partial `{campaign_id, deleted_at}` index (`deleted: true`) serves tombstones; a history page filters `created_at >= joined_at`, the cursor is `(created_at, _id)`, and a reconnect uses the same pair after the last received id. Resume also accepts `deleted_after`: the `synced_at` from the previous `subscribed`/`messages` event (server clock, never the client clock), validated as RFC3339 — malformed is `INVALID_MESSAGE`, a future instant clamps to now, an instant before the entry milestone clamps to `joined_at`, and absent keeps the pre-LGN-540 behavior. The tombstone scan selects `deleted = true AND deleted_at > deleted_after AND created_at >= joined_at`, orders by `deleted_at`, and takes a prefix of it; the new messages are a prefix by `created_at, _id`; both prefixes share the page limit, so a cut tombstone always has a greater `deleted_at` than `deleted_cursor` and cannot be skipped, and a cut message has a later `(created_at, _id)` than `after_cursor`. The `messages` event carries `synced_at`, `deleted_has_more`, `deleted_cursor` (the greatest `deleted_at` included) and `after_cursor` (the id of the last new-stream message included); the client advances `after` to `after_cursor`, never to a tombstone from the deleted stream, and repeats with `deleted_after = deleted_cursor` while `deleted_has_more` is true. The message view is `{id, campaign_id, author{user_id, username, role, deleted}, text, created_at, deleted}`; a deleted message keeps the author and time with `deleted:true` and empty text. The first 50 load on open and `before` paginates; `resume` caps at 100 per event. Delete fetches the message, requires it to be visible under the caller's current `joined_at`, requires the author or a GM, writes `deleted`, `deleted_at` and `deleted_by` and clears `text` in one conditional update, then sends the `deleted` event only to subscribers whose `joined_at` is not after the message time. The role is the send-time snapshot; history and resume, and the live `deleted` event, resolve the username from the user repository, showing `Ex-member` with `author.deleted:true` when the account is gone or deleting; a send by a deleting account is `FORBIDDEN`. The Campaign deletion sweeper removes chat messages in batches before `RemoveDeleting`, and a foreign Campaign chat is untouched; account deletion leaves the messages in place for the fallback.
