# AGENTS.md — backend/shared/db

- `NewTransactor(client, hook)` is the only transaction entry.
- Every repository call inside the callback uses the context the callback receives, and the callback has no side effects outside the database: the driver may re-run it.
- Reads outside a transaction that decide authorization or a compensation must request `readpref.Primary()` themselves.
