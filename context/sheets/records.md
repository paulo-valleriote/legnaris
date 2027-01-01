# Sheets: Records and layout

Part of [Sheets](../sheets.md).

### Record lists

A Template list declares a Record shape, a label, a display column order and a required capacity
(1–200). The list path is at most three segments, so a Record Field path (`<list>.<id>.<field>`)
never exceeds the five-level limit. The shape is flat: only leaves, using the normal leaf schema,
with the normal key rules; `position` is reserved, and a nested list or group fails boot. Flags and
`max_length` apply inside a Record exactly as on a static leaf.

The stored shape is always a map keyed by Record id, never an array:
`{"inventory": {"items": {"r<32 hex>": {"name": "Rope", "quantity": 1, "position": 0}}}}`. The
client creates the id as `r` followed by 32 lowercase hex characters (a UUID without hyphens); it is
not a `Sheet`-style server entity id and is never validated with `idgen`. A new Sheet seeds every
list as `{}`. Each Record carries the reserved numeric `position`; readers order Records by
`position` and, on a tie, by id. The server stores the value and never sorts or rewrites the map.

A Record is one Row, keyed `<list>.<id>`; its Fields are `<list>.<id>.<field>`. The Row key and its
Section (the first list-path segment) are decided from the Template and the id format alone, never
by reading Sheet data, so a pin or dice override for an id that no longer exists is still a
well-formed key. The shape decides what `@.<field>` means inside that Row: only a numeric shape
leaf fits, and `position` is not a Field. A list is one declaration for its Records: `dice` is the
Row default and `not_d20` the marking for every Record. A Section dice override or default fits
when it fits at least one static Row or one Record shape of the Section, including an empty list.

`PATCH /sheets/:id` and `POST /sheets/:id/preview` accept the same nested `data`; a key under a list
path is split out before the DAG runs:

- writing any shaped Field under a new id creates the Record, seeded from the shape (leaf defaults
  and the position after the current maximum), then applies the Fields;
- writing `<list>.<id>.position` moves the Record; the value must be numeric;
- `null` at `<list>.<id>` removes the Record; removing an absent id is a no-op, and a removal wins
  over a Field write to the same id in one PATCH (so a client cannot resurrect it in the same
  request);
- capacity is checked on the merged list, not on the delta, so removing one Record while adding
  another at capacity is allowed and one Record over capacity is 400;
- an empty list (`{}`), including one just cleared to empty, accepts a new Record.

Unknown Fields in a shape are 400 `UNKNOWN_FIELD`; a malformed id, a derived or non-editable shape
Field, a `null` Field value, a non-numeric `position`, a `flag` value other than 0 or 1, text over
`max_length`, two non-zero exclusive members in one Record and an over-capacity list are 400
`INVALID_REQUEST`. The response is the derived cascade: adding, editing or removing a Record
returns the Record's derived values under its id, and any aggregate they change; a save that changes
nothing derived answers `{}`.

### Record formulas and aggregates

A derived shape Field is declared like any other derived leaf, but its formula runs once per Record
and reads its own Record as `record_<field>`; the Sheet is read through the normal static keys, and
`record` is only a reserved top-level key (a top-level field of that name fails boot), never a
formula input, so a `record.<field>` read fails boot. Every own-Record dependency is a one-segment `depends_on` path (a
shape field name, or a top-level static field name); every Sheet dependency is its dotted path.
Boot rejects a missing shape field, a missing static path, an undeclared `record_<field>` read and a
cycle that crosses a Record and an aggregate, because the Record and aggregate nodes join one
topological sort. `position` is not a formula input.

An exclusive group in a shape behaves per Record: two non-zero members in one Record are 400, a
chosen member clears its siblings in that Record, and two Records may choose different members. A
Record's derived values are recomputed whenever any Record Field, `position` change, removal or any
Sheet Field it reads changes; the cascade carries them nested as
`{"inventory": {"items": {"r<id>": {"derivedTotal": 6}}}}`.

A Sheet-level aggregate is a derived number leaf declaring `{list, field, op}`, with `op` `sum` or
`count` (count counts non-zero values). It reads the Record Field of every Record in the list —
editable or derived — may feed another formula, and joins the same cascade. The dependency on
`<list>.<field>` is implicit, an empty or missing list gives 0, and the values are summed as stored
(non-numeric or missing values count as 0, and `count` ignores zero).

### Reset actions

A Template may declare named Reset actions; nothing about them is stored on the Template collection
because templates are code. `actions` in the DTO is the ordered list of `{id, label, assignments}`,
and an assignment is `{target, expression, filter?}`. The action `id` is a slug
(`^[a-z][a-z0-9_]*$`) and is unique within the Template.

`target` is an editable `number` leaf (`level`) or a list Field written as `<list>.<field>`
(`inventory.items.quantity`). A static target is rejected at boot when it is unknown, derived or
not editable; a list target is rejected when the field is absent from the shape, derived or not
editable. `filter` is optional and only valid on a list target: it names a numeric shape Field, and
only Records whose value is non-zero receive the assignment. An expression that does not compile —
for its static environment or, on a list target, for one that exposes only the declared
`record_<field>` reads — fails boot, as does a filter on a static target, an unknown filter Field, a
text filter and a duplicate id. `fantasy_v1` declares none, so its DTO has no `actions` key.

`POST /sheets/:id/resets/:actionId` takes `{"request_id": "<uuid>"}` and is owner only. Every
expression is evaluated against the Sheet as stored before the action, so two assignments in one
action never see each other's result; a list assignment is evaluated per matching Record. The
assigned values, the recalculated Record and aggregate values and the derived cascade are written in
one compare-and-swap `data` save under one `version`, with `updated_at`; the response is the assigned
Fields plus the derived cascade. A lost race is the usual 409 `CONFLICT` with `Retry-After: 1`.

The `request_id` is a canonical UUID (any version) and is required. The Sheet stores the last applied
id: replaying it answers 200 with the current stored values of every path the action assigns (for a
list target, that Field in every Record) plus every derived value, and writes nothing and emits no
event, so a retried rest never applies twice and merging the response into a client baseline is
idempotent; a different id is a new rest. A foreign or missing Sheet is 404 before anything else, an
unknown action is 404 before a malformed or missing request id, and a malformed or missing request id
is 400 `INVALID_REQUEST`. An action whose assignments change nothing still writes the request id and
answers 200 with the assigned values. The `sheet.updated` event lists the assigned target paths that
actually changed, flat, in sorted order.

### Layout

Body: `{"layout": {"section_order": [...], "pinned": [...]}}`; `{"layout": null}` or empty lists
reset it to none. The write is a full replacement and idempotent. An order equal to the
template's is stored as given when sent; the web sends only the lists that deviate and `null`
when none does. A partial list is valid: missing Sections fall back to template order, stale keys
are ignored on read, an unknown Section or pin is 400, and a duplicate within one list is 400. A
pin may be a static Row key or a Record Row `<list>.<well-formed id>`; the Record key is checked
against the Template shape and id format, so it saves without reading Sheet data and a key left by
a removed Record does not block a later save. Pins never reorder Rows across Sections: a pinned Row
is drawn at the top of its own Section in pin order. `PUT` does not touch `version` or
`updated_at`, so it never conflicts with a save.

### Row-key grammar (backend and web)

A Row key is derived only from the template:

- lone leaf → dotted path (`stats.dexterity`)
- group with a resolvable `columns` child → its path (`skills.acrobatics`); its columns and any
  exclusive members below it are not Rows
- editable leaves sharing a non-empty `exclusive_group` in one Section → `<parent path>#<group id>`
  (`config#armorClassAbility`); a one-member group stays a lone leaf
- one Record of a list → `<list path>.<id>` (`inventory.items.r<32 hex>`); the list path alone and
  any Field below the Record are not Rows, and a malformed id is no Row

Sections follow `SectionOrder`; children follow their declared `Order`, then alphabetical; a
Section with no leaf is omitted unless it declares a list. The backend definition is
`template.SectionRowKeys` for static Rows plus `template.IsRowKey`/`template.ParseRecordRowKey` for
Record Rows; the web definition is `buildRows`/`rowKey` in `web/src/engine/field_grouping.ts` plus
`isRowKey`/`parseRecordRowKey` in `web/src/engine/row_identity.ts`. They must change together. A
pinned key must be one of these Rows.

### Record lists in the generic form

A Template list draws in the generic form as one table inside its Section: a header naming the
columns, then one Row per Record keyed `<list>.<id>`, ordered by the stored `position` and then the
id. The columns are the list's declared `columns` first and any remaining shape Field after them;
an exclusive group collapses into one choice cell, a `flag` leaf draws the toggle, and a derived
shape Field draws the read-only readout. Cells edit `<list>.<id>.<field>` through the usual draft,
Preview and Save cycle. A Record keeps its Row key, so it is pinned, revealed and rolled like any
other Row; the list's `dice`/`not_d20` declaration gives every Record its Row default and d20-test
marking.

Add appends a Record: the client makes the id (`r` plus 32 lowercase hex characters), seeds every
editable shape Field and writes the next `position`, all inside the pending delta. The button is
disabled with the reason `At capacity (N of M).` once the list is full. Remove writes `null` at
`<list>.<id>`; Move up and Move down rewrite the positions of the two Records. All three are real
buttons reachable from the keyboard. Focus lands on the new Record's first cell after Add, on the
next (or previous) Record's first cell after Remove, and on the moved Row's action after a move; one
polite live region announces the add, the removal and the new position. The edit store owns these
operations (`addRecord`, `removeRecord`, `moveRecord`), and its draft filter accepts Record Field,
`position` and removal paths, so a restored draft keeps added Records, a Discard restores removed
ones and drops added ones, and a 409 keeps the whole pending list.

Without the record seam the same table is drawn with no Add, Move or Remove control and, when empty, says `No records yet.`. The Campaign GM
sheet draws the same columns through `ReadOnlyRecordTable` as plain values with no input or action,
and the generation review reuses the data-mode form.

### Reset actions in the generic form

The owner's generic form draws one `outline` button per declared action, in Template order, in a
`role="group"` bar above the Sections. The bar is not drawn when the Template declares no action
(`fantasy_v1`), in a read-only view or in Arrange mode. Each tap mints one request id
(`crypto.randomUUID`) and keeps it until that tap succeeds: a retry after a network failure reuses it,
and a 409 offers `Refresh and retry`, which refetches the Sheet and then resends the same id, so the
server's replay check makes a retried rest safe. Every button is disabled — still focusable, with the
reason linked through `aria-describedby` — while the draft has unsaved values, while a save or preview
is in flight and while a reset is running. On success the returned cascade is merged into the Sheet in
the query cache; the edit store is reseeded from it, so both its baseline and the local cached Sheet
take the cascade without marking the Sheet unsaved. One polite live region announces `<label> applied`.
A failure shows the mapped copy (muted for offline) and one retry control.

**Record lists per piece (LGN-693).** Each `recordTable` piece in `compose/configs/*.ts` declares its own columns and layout; the CSS has no `nth-child` or section-key position rules for record tables. `columns` lists the play-mode cells in display order (a list column name or group id, or the synthetic `save`); `editColumns` replaces them in Edit sheet, in template order; `tracks` gives one grid track per listed column, and `full` makes a cell span the whole row (a second line) and leaves the track list. A table with `tracks` gets `lg-compose-record--tuned` (the attack and resource styling: name hidden from the lead, row stripes, compact textareas); a `full` cell also marks it `--spanned` (phone: the cells share one line). `stacked` (play only) draws no header and no lead, so a trait reads as bold name over text; `hideWhenEmpty` (play only) hides an empty list and its Add button. The synthetic `save` cell reads `STR DC 15` from the `saveAbility` group and `saveDC`, or a dash. A `full` cell that is empty in play is not drawn at all (no empty line, no dash). Stat block: actions show name, to hit, damage, save and notes (second line) in play and every setup field in Edit sheet; traits, bonus actions, reactions and legendary actions are stacked; resources show name, used, max and recharge in play (remaining in Edit sheet). The character's attacks and resources keep their desktop order (name, attack ability, proficient, misc, to hit, damage, damage bonus, notes; name, used, max, recharge), so their desktop look is unchanged; below 40rem the character's cells follow the same order, which replaces the old DOM order there. Test helpers in `web/src/test/preset_records.test.tsx` and `preset_fifth_stat_block.test.tsx`.

Record lists (LGN-693, follow-up): a piece may give `slots`, one grid column per listed column, so the character's attacks and resources keep their desktop order while the DOM and the phone order stay the list order. A `compact` piece (the stat block lists in play) draws text fields as wrapping text, names in bold, no lead and no Add button; in Edit sheet the save cell reads `STR DC 15` in place of the labelled derived `saveDC`. A `saveNone` option (LGN-691) is never shown as a choice in the Edit select and reads as a dash in the save cell.

**Record edit form (LGN-694 part B).** A `recordTable` piece may set `editRows`: in Edit sheet each Record draws as a form, its move and remove buttons beside the head line (the lead label and the buttons share it), then one line per listed group of cells; the table header is not drawn. The 5E Stat Block's actions use name, damage and the save group on the first line, action ability, misc, proficient, save DC misc and to hit on the second, notes below; bonus actions, reactions, traits and legendary actions draw name then text. Each field in a form line shows its label; move and remove sit in a column at the right; the lead label shows only below 40rem. Play and read-only keep the table. The numeric fit check no longer reserves stepper width (steppers show only on focus or hover), so two-digit setup values stay inline; a missing number Record field shows its schema default without marking the sheet edited.

- Record lists store editable Fields and their derived Fields: a shape formula is compiled at boot
  and evaluated per Record, and Sheet aggregates read the list. A derived Field is still refused as
  a write (the server computes it). The web client draws a list in the generic form and in a
  preset's record tables.
