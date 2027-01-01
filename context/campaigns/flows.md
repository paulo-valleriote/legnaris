# Campaigns: Flows

Part of [Campaigns](../campaigns.md).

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

The Campaign screen reads every Template detail named by `template_ids` and offers `New character sheet` to a Player (named `New character for {name}`, and labelled that way when there are several) one button per Template whose `kinds` include a kind the role may create; a Player with no such Template gets no button. A GM has one `New NPC/enemy` button, which opens a dialog (bottom sheet on compact widths) with a `Template` field when several Templates qualify, and `Or link a sheet you already have` below it; with no qualifying Template the dialog only links. The dialog carries `campaign_id` on `POST /sheets`, then links the created Sheet with the character route or the NPC route. A failed link leaves the Sheet created and offers a retry of the link alone.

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

### Web surface

The detail header holds the viewer's Campaign-level actions: `Invite players` for a GM, a gear named `Campaign settings` for the owner, and `Leave campaign` for everyone else (disabled while the Campaign is being deleted).

The web list at `/campaigns` orders owned Campaigns first, then GM roles, then Player roles, shows the owned count against the Plan limit, and blocks creation at the limit with a link to the Plans screen. Each row and the detail header show the Campaign's `scope_name` from the payload, so a Retired Template's name survives the catalog no longer listing it. The create picker derives its scopes from `GET /templates`: one option per distinct Game system (named after the system) plus each Template without one (named after the Template), under the "Game system" label, and `POST /campaigns` sends exactly the matching `game_system` or `template_id`. Today `GET /templates` lists only the two active 5E Templates, both bound to `fifth`, so the picker offers one scope, the `5E` Game system; the retired `fantasy_v1` contributes no option. The web holds no Game system rule: a Player may link a character, and a GM an NPC or Enemy, whenever the Sheet's Template is in the Campaign's `template_ids`. The detail screen grants Owner and GM panels by `viewer_role` and `viewer_owner`; a Player gets the `Your character` block, then the revealed NPC list and `Party`, plus leave; NPC rows show only the name with a success dot, with no link or open action and no hover affordance, and `Party` lists the other players by character name (or `No character`) and username, then the GMs by username and role. The GM reveal/hide control names the visible action and the NPC (`campaign.revealNpcAccessible`, `campaign.hideNpcAccessible`), so the hide state never announces Reveal and the accessible name starts with the visible label (`Reveal`, `Hide`). A GM who is not the only member sees `Party` cards (players first, then GMs; the name opens the linked Sheet, `⋯` holds the member actions the role allows) and the `Hidden` / `Players can see` board, with Unlink in `⋯` only on the viewer's own links. After a reveal or hide, focus follows the tile to its new side; after a removal or unlink it goes to the section heading. Each first step not yet done takes the place of its section. While the owner is the only member, an `Invite players` card (share link, `Copy link`, invite code) replaces `Party` and the header has no `Invite players` button; another GM counts as a member. While no NPC or enemy is linked, an `Add an NPC or enemy` card with `New NPC/enemy` replaces the board; a list that is still loading or failed keeps the board. With both pending the two cards sit side by side from `48rem`. When an action swaps a card and its section, focus goes to the heading that took its place. The owner can also make a new invite code from `Campaign settings`, with the same confirmation as in the invite panel. The GM and NPC read-only routes stay GM-only: a Player who opens the NPC URL directly gets the no-access copy and a back link to the Campaign, and the NPC Sheet is never read. `Your character` reads the Player's own character Sheets. With none linked it holds the "Character sheet" select, `Link character` and the create buttons. With one linked (the Sheet whose `campaign_id` is this Campaign) it shows the name, `Open sheet` to `/sheets/:id` and `Change character`, a dialog (bottom sheet on compact widths) that holds the select, the create buttons and `Unlink my character`, with no confirmation. Only the other Sheets of the scope are in the select, so a linked character is never offered again, it hints that linking another one replaces it, and it opens on an empty choice so linking and replacing each take a deliberate pick. The dialog closes when a replace or unlink succeeds and keeps the error inside when one fails. A link, an unlink and the link after create-then-link invalidate the owned character list and the Campaign's linked sheet list, so the block and the select settle without a reload. `/join/:code` loads the invite preview from `GET /campaigns/invite/:code` in a centered card. An open invite shows the Campaign name, game master, scope and player count; a protected one shows only the password field until `POST /campaigns/invite/:code/preview` accepts the password; a member is never asked for it. The player may link an eligible character sheet (same `template_ids`, not in another Campaign) or join without one; with no eligible sheet the card offers `CreateSheetDialog` and a no-sheet join, and a reached character limit explains the Plan. Join posts `sheet_id` atomically and keeps its typed error on the card. Success seeds the Campaign cache, invalidates the Campaign list and replaces the history entry with `/campaigns/:id`, so Back never reopens the invite; the Campaign screen focuses a polite `You joined {name}.` notice. An existing member takes the same path, and a failure stays on the invite with its copy. The GM Sheet and NPC screens are read-only, poll every minute and offer a manual refresh. Their page header carries the same Campaign button as the owner sheet: it reads `GET /sheets/:id/campaigns`, opens a single Campaign directly, offers a name-and-role choice for two or more, and stays hidden for none, a hidden sheet (404) or a failed read. The page header takes the Sheet's name as its h1 and the `Character sheet` / `NPC or enemy sheet` copy is only the loading fallback, so no visible copy says read only. They draw the same Template layout the owner sees — the preset when the Template has one, the generic form otherwise — through a no-op edit store: no Edit, Save, pending bar, arrange, Undo/Reset, hit point, XP or Level up control, and no dice roll. Values stay focusable and copyable, and the caption, back link, ETag/304 flow and refresh stay on the wrapper. A Record list in a GM or NPC Sheet draws as the same table the owner sees, with plain values and no Add, Move or Remove control. NPC and Enemy kind labels on the detail screen use the shared `kind.npc` and `kind.enemy` copy that the sheet stat block header also uses.
