# AGENTS.md — backend/internal/sheet/template

- PATCH and preview recalculate under one read lock: `DAG.CalculateSave`, or `NormalizeAndRecalculateWithRecords` when the delta is already split. Do not compose `ValidateUpdateKeys` + `NormalizeExclusiveUpdates` + `Recalculate` in production; `Create` may call `Recalculate`.
- Never nest a locking call under `Recalculate`: a recursive `RLock` deadlocks with a queued writer.
- Do not use `maputils.Equal` for exact currency or XP arithmetic: its epsilon is relative.
- Record ids are made by the client (`r` + 32 hex characters), never by `idgen`.
- Tuning numbers live in `rules` and are read by formulas.
- `SectionRowKeys` and `IsRowKey`/`ParseRecordRowKey` change together with `web/src/engine/field_grouping.ts` and `row_identity.ts`.
