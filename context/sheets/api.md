# Sheets: API

Part of [Sheets](../sheets.md).

### Sheet DTO and endpoints

`SheetDTO` is `{id, template_id, kind, name, data, layout?, dice, campaign_id?, created_at,
updated_at}`. `kind` is `character`, `npc` or `enemy`. `layout` appears only when set; `dice` is
always present (`{"section": {}, "row": {}}` when empty); `version` and `layout_version` are
never exposed.

| Method and path                     | Body                                            | Success                        |
| ----------------------------------- | ----------------------------------------------- | ------------------------------ |
| `POST /sheets`                      | `{template_id, kind, sheet_name, campaign_id?}` | 201 sheet                      |
| `GET /sheets/owned?kind=character`  | —                                               | 200 array of sheets plus `summary`, most recently updated first |
| `GET /sheets/:id`                   | —                                               | 200 sheet                      |
| `PATCH /sheets/:id`                 | `{data?, dice?}`                                | 200 cascade                    |
| `POST /sheets/:id/preview`          | `{data}`                                        | 200 cascade, no write          |
| `POST /sheets/:id/resets/:actionId` | `{request_id}`                                  | 200 cascade, one write         |
| `PUT /sheets/:id/layout`            | `{layout}`                                      | 200 `{layout}`                 |
| `POST /sheets/:id/duplicate`        | —                                               | 201 sheet (NPC and enemy only) |
| `GET /sheets/:id/export`            | —                                               | 200 self-contained JSON document; `Content-Disposition` attachment |
| `POST /sheets/import`               | the export document                             | 201 created sheet DTO |
| `DELETE /sheets/:id`                | —                                               | 204                            |

Every JSON success is wrapped in `{"data": ...}`. A malformed id is 400; a missing sheet and a
foreign sheet are both 404. Creating a Sheet stores the name trimmed; an empty or whitespace-only
name is 422 `SHEET_NAME_INVALID`. Creating reserves a per-owner, per-kind plan slot and inserts in
one transaction; deleting releases it. Free plans allow 1 character, 2 NPCs and 2 enemies; paid
plans allow 10/50/50. Duplicating a character is 422 `SHEET_KIND_MISMATCH`; exceeding the plan on
create is 409 `SHEET_LIMIT_REACHED` and on duplicate 403 `PLAN_LIMIT_REACHED`.

When the Template declares a `NameLeaf` (the 5E Templates use `identity.name`), the stored
`name` mirrors `TrimSpace(identity.name)`. Creation seeds `identity.name` from the validated
`sheet_name`, so both start equal. A data PATCH with a non-empty `identity.name` updates the stored
name in the same compare-and-swap; a blank or whitespace-only `identity.name` leaves the previous
name untouched. The values path (generation accept) uses a non-empty `identity.name` when present
and otherwise seeds it from `sheet_name`. Duplicate appends ` (copy)` to the copied
`identity.name` and stores the same value as the name; when the result would exceed the
`NameLeaf`'s `max_length`, the base name is truncated so the suffix still fits. A Template without
a `NameLeaf` keeps the creation name and duplicate still appends the suffix to it. Names are always
trimmed, and a name above the `NameLeaf`'s `max_length` is 422 `SHEET_NAME_TOO_LONG`.

### PATCH and preview

`data` is a nested map of editable leaves, flattened to DAG dot-keys. An unknown key or group
prefix is 400 `UNKNOWN_FIELD`; a derived leaf is 400 `INVALID_REQUEST`. A text leaf longer than its
schema `max_length` (counted in runes) is 400 `INVALID_REQUEST`, checked on every PATCH and preview
that carries the leaf; stored text is never re-validated, so a legacy sheet still saves an unrelated
delta. A leaf carrying `flag` accepts only a numeric 0 or 1 on PATCH, preview and create with
values; anything else is 400 `INVALID_REQUEST`. Each touched exclusive group may have at most one
non-zero member in the payload: two is 400,
a non-numeric member is 400, and a member set to zero leaves siblings unchanged.

A written value must have its Field's type (`number`, `text` or `bool`), with no coercion and no `null`, on PATCH, preview, create and import, else 400 `INVALID_REQUEST`. Stored values are not repaired. Every sheet write (data, dice, layout, delete, campaign link) filters by owner as well as id.

Numeric limits are checked on the fields a save changes (LGN-639). A number outside the min or max its template declares is 400 `INVALID_REQUEST`, on PATCH, preview, create with values and import, with the message `field '<dot path>' must be between a and b` (or `at least` or `at most`) and details `{field, min, max}` (`min` and `max` only when declared). The 5E Character and 5E Stat Block declare attributes 1 to 30, level 1 to 20, XP 0 to 355000 on the character, and the hit point die count and size. Coins, inventory quantities, resource max and used, hit dice spent, spell slot spent and Pact Magic used must not be negative; the template declares that minimum 0. A field the template does not bound at zero, such as a modifier, still accepts a negative value. Only changed fields are checked: a sheet already out of range still saves an unrelated change. The check sits at the service boundary (PATCH, preview, create with values, import and template preview), not in the template save path that generation assembly shares, so an AI draft keeps an out-of-range value and an accepted draft is created through create with values, which refuses it with the same 400.

LGN-626 adds two rules to the same check. `integer` refuses a fractional value with 400 `INVALID_REQUEST`, message `field '<dot path>' must be a whole number`, details `{field}`. `allowed` refuses a value outside a list, message `field '<dot path>' must be one of a, b, c`, details `{field, allowed}`. The 5E Character uses `allowed` for the primary Hit Die size (6, 8, 10, 12) and `integer` on levels, counts and coins. Choice fields (one of an exclusive group, such as Passive Perception or Armor) and the stat block's choices accept only 0 or 1. LGN-654 marks every bounded number that is a whole number in 5E as `integer`: attribute scores, save and skill modifiers, skill ranks, armor class base and misc, initiative misc, speed, hit point base and per level, experience, death save counts, exhaustion, the horror template's characteristics and skills, and the stat block's hit point dice and speeds. Two stay fractional on purpose: inventory weight (a half-pound item is valid) and the stat block challenge rating (1/8, 1/4 and 1/2 are valid). The limits LGN-626 declares: current and temporary hit points 0 to 1000 (current is capped at the maximum, LGN-653), hit point misc -100 to 500, attack and to-hit misc -20 to 20, inventory weight 0 to 1000 (fractions allowed), quantity 0 to 10000, each coin 0 to 1000000, spell level 0 to 9, spell slot total and spent 0 to 4, Pact Magic count and used 0 to 4, Pact Magic slot level 0 to 5, prepared spell limit 0 to 30, hit dice extra and spent 0 to 20, 5E Character resource max and used 0 to 100, 5E Stat Block resource max and used 0 to 50, Heavy armor Strength requirement 0 to 30, stat block initiative modifier -20 to 20. The generation prompt and JSON schema carry the new min and max of the generatable fields (spell slot totals and Pact Magic count), so the character prompt grows; the measured total is recorded in the geneval snapshot.

Hit points follow the same rule in preview and save (LGN-648). For the 5E Character (`combat.hp.current`) and the 5E Stat Block (`hitPoints.current`), a save that does not edit the current value keeps it at the maximum when the sheet was full, lets it fall to a lower maximum, and otherwise keeps it. Save persists that value in the merged sheet; preview returns that current only when the save changes it, so the preview and the PATCH agree on the hit points. The cascade alone does not carry it, which is why preview sets it explicitly. LGN-653: an explicit current above the maximum is set to the maximum (the save and the preview agree), and an explicit current below the maximum is kept. The response of PATCH and preview carries `combat.hp.current` (or `hitPoints.current`) with the saved value whenever the save set it: the client compares it with what it sent, and a different value means the server adjusted it. Import caps a current above the maximum. Only the hit point current is adjusted; a sheet already out of range still saves other fields unchanged (LGN-639).

`dice` is `{"section": {sectionKey: expr | null}, "row": {rowKey: expr | null}}`. A present block
replaces the whole block (an empty block clears it); an absent or `null` block leaves it
untouched. `null` means "no dice", an absent key means "use the template default". The block is
capped at 64 entries, keys must name a Section or Row, expressions must parse, a Row expression
must fit its Row and a Section expression at least one Row. A Row key may be a Record Row
`<list>.<well-formed id>`: it is checked against the list shape and id format without reading Sheet
data, so an id no Record carries any more is kept and does not block the save. Dice-only saves skip
the DAG and return `{"data": {}}`. A body with neither a top-level non-empty `data` nor a `dice`
block is 400. Preview reads `data` only and never writes; the Dice grammar and both implementations
are in [dice](../dice.md).

The response is only the changed derived leaves, nested. A PATCH whose values do not change
returns `{}` and recomputes nothing. Sheets nest at most five levels; deeper input is 400.

### Stat block unarmed strike (LGN-617)

- The stat block normalizer fixes an Unarmed Strike to 1d4 (the checker's rule) and keeps the damage type the model wrote. Other actions keep the catalog-or-ability rule. The Nature total follows SRD 5.2.1 (Intelligence); the judge's Wisdom reading of R05 was a judge error, pinned by `stat_block_checker_test.go`.

### Optimistic locking

`version` counts saved value and Dice changes. The CAS filter is `_id` + expected version, where
expected 0 matches a missing field as well as 0 (pre-versioning sheets). A match `$set`s `data`
when the save carries a delta, `dice` when it carries a block, and `updated_at`, then `$inc`s
`version`. A mismatch is 409 `CONFLICT` with `Retry-After: 1`; the service does not retry. The web
treats 409 as retryable: up to three attempts, exponential backoff with jitter, never shorter
than the hint, capped at five seconds, then the footer keeps the edits and shows the conflict
copy. Because the version is hidden, two open tabs find a conflict only on save.

### Errors

| Code                  | Status | Raised when                                                                                                                                                                                                                                                                                                                                                                                                                           |
| --------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `INVALID_JSON`        | 400    | malformed body, wrong value type, unknown body key                                                                                                                                                                                                                                                                                                                                                                                    |
| `INVALID_REQUEST`     | 400    | non-editable field, text longer than its `max_length`, invalid layout or dice, exclusive conflict or non-numeric member, nesting too deep, nothing to update, invalid kind or template/kind mismatch on create, malformed sheet id, malformed Record id, non-numeric Record `position`, over-capacity list, invalid Record field value, missing or malformed Reset `request_id`, or a Template whose lifecycle state refuses the path |
| `UNKNOWN_FIELD`       | 400    | data key or group prefix absent from the DAG, or a Record Field absent from its shape                                                                                                                                                                                                                                                                                                                                                 |
| `NOT_FOUND`           | 404    | sheet or template missing, including a foreign sheet; unknown Reset action                                                                                                                                                                                                                                                                                                                                                            |
| `CONFLICT`            | 409    | value/Dice save lost the version race; `Retry-After: 1`                                                                                                                                                                                                                                                                                                                                                                               |
| `SHEET_LIMIT_REACHED` | 409    | create would exceed the plan; details carry `kind` and `limit`                                                                                                                                                                                                                                                                                                                                                                        |
| `PLAN_LIMIT_REACHED`  | 403    | duplicate would exceed the plan                                                                                                                                                                                                                                                                                                                                                                                                       |
| `SHEET_KIND_MISMATCH` | 422    | duplicate of a character sheet                                                                                                                                                                                                                                                                                                                                                                                                        |
| `SHEET_NAME_INVALID`  | 422    | blank or whitespace-only name on Sheet create or generation accept                                                                                                                                                                                                                                                                                                                                                                     |
| `SHEET_NAME_TOO_LONG` | 422    | name above the `NameLeaf` max_length; details carry `max_length`                                                                                                                                                                                                                                                                                                                                                                      |
| `RATE_LIMITED`        | 429    | shared per-user budget (`USER_RATE_LIMIT_*`, 80 per minute)                                                                                                                                                                                                                                                                                                                                                                           |

### Export

`GET /sheets/:id/export` returns the owner's self-contained document
(`{schema_version:1, exported_at, sheet:{template_id, kind, name, data, layout?, dice, created_at, updated_at}}`)
without the id, owner, campaign, version or reset marker, and CORS exposes its
`Content-Disposition`. The sheet header's `More actions` menu offers `Export JSON` (with Duplicate) for every kind,
with a busy state and a typed error plus `Try again`; on a phone the same menu works. The download name is the
header's `filename*`; when a proxy strips the header the client falls back to the sanitised sheet name, so a
name can never carry a path or a control character. An NPC or enemy exports its content and a campaign sheet
its content, never the link. The client reads the document raw (`callRaw`), because it carries no `{data}`
envelope.

### Import

`POST /sheets/import` takes the exported document as-is and creates a new sheet for the session owner: it
validates the envelope, schema version (only 1), the available Template, the accepted kind, the name, the
data through the create DAG, and the optional layout and dice, then reserves the kind slot; timestamps,
`exported_at`, and any owner or campaign in the file are ignored, derived values are recalculated, and the
external name wins over the name leaf. The Sheets screen offers `Import JSON` (under the list, the empty state or a failed load), which opens a dialog with a
`.json` file field: the 1 MiB cap, the extension and the JSON syntax are checked before the request, the
chosen name and size are shown, and on success the dialog stays with a confirmation carrying the sheet name and two ways out, `Open the sheet` and `Go to my sheets` (nothing pending, nothing auto-opened). A rejection keeps the dialog with its
own copy per code: `INVALID_JSON`, `INVALID_REQUEST`, `SHEET_IMPORT_SCHEMA_UNSUPPORTED` (naming the file
version and the supported one), `UNKNOWN_FIELD` (naming the data path), `TEMPLATE_MISMATCH`,
`SHEET_KIND_MISMATCH`, `SHEET_NAME_INVALID` and `SHEET_NAME_TOO_LONG`. `409 SHEET_LIMIT_REACHED` closes the
import and opens the same upgrade dialog the create flow uses; that dialog's `See plans` button leads to
`/plans` (LGN-564). There is no merge or idempotency: every import
creates another sheet.

`GET /sheets/:id/export` returns the owner's sheet as a self-contained document:
`{schema_version:1, exported_at, sheet:{template_id, kind, name, data, layout?, dice, created_at, updated_at}}`.
It never carries the id, owner, campaign, version, layout version or reset marker; NPCs and campaign sheets
export the content without the link. The download name is an ASCII slug plus an RFC 5987 `filename*` with
the original UTF-8 name, and CORS exposes `Content-Disposition`.

`POST /sheets/import` accepts that document as-is. It validates the envelope and schema version (only 1;
another value is 422 `SHEET_IMPORT_SCHEMA_UNSUPPORTED`), the available Template and accepted kind, the name,
the data through the same DAG as a create, and the optional layout and dice through the PATCH validators
(400 `INVALID_REQUEST`), then reserves the kind slot and creates the sheet for the session owner. Timestamps
and `exported_at` are ignored; the external name wins over the name leaf inside `data`; derived values are
recalculated; an unknown data path is 400 `UNKNOWN_FIELD`; the plan limit is 409 `SHEET_LIMIT_REACHED` with
`{kind, limit}`. There is no idempotency or merge: every import creates a new sheet.
