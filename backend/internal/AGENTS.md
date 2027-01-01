# AGENTS.md — backend/internal

- A domain package may declare an interface that `platform` implements, never the reverse.
- `email_intent.go` is the one controller-side write to the email outbox.
- Validate client ids with `idgen.Validate` before the first repository call.
- Repositories do not import `apperr`; services and controllers translate into it (`backend/shared/apperr/AGENTS.md`).
