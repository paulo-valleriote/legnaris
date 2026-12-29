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
