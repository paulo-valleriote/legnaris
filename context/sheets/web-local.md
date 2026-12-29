# Sheets: Web local records

Part of [Sheets](../sheets.md).

### Web local records

IndexedDB database `legnaris-sheets` (`SCHEMA_VERSION` 3) with stores `sheets`, `drafts` and
`layoutDrafts`. Every record is an envelope `{schemaVersion, id, ...}`; a different version or id
reads as missing rather than being migrated. The draft holds only the pending editable delta plus
the whole Dice block, never a credential. View state (collapsed Sections, pinned filter,
explainer seen, settings open, active tab) lives in `localStorage` under `lg.sheet-view.<sheetId>`,
record version 2 (`SCHEMA_VERSION` in `web/src/sheet/view_store.ts`); a version 1 record migrates to
the default tab with its other fields kept, and an unknown tab or a corrupt record reads as the
default. Local to the viewer and never sent. Every local write and delete is best-effort.
