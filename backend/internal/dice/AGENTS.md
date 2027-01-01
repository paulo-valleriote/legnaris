# AGENTS.md — backend/internal/dice

- `Parse` checks syntax only: validate through `ValidateRow` or `ValidateSection` before storing.
- A grammar change starts in `testdata/dice/vectors.json`, which the web client shares.
