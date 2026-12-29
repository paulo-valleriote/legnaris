# Campaigns: Deletion

Part of [Campaigns](../campaigns.md).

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
