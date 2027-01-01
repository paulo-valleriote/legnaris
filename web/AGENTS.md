# AGENTS.md — web

- Visual values are written only in [DESIGN.md](../DESIGN.md).
- Screens compose the primitives in `src/ui/` instead of re-implementing controls.
- `src/engine/` owns no value, request or mark; a preset owns no wire model, state or request.
- Every user-facing string, attributes included, comes from `src/l10n/strings.ts`.
- Row keys in `src/engine/field_grouping.ts` and `row_identity.ts` change together with the backend's `sheet/template`.
- Every rollable total draws through `rollable_value.tsx`.
- Nothing previews on its own, not even on blur: Preview is throttled.
