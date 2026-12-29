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
