# AGENTS.md — backend/shared/idgen

- `idgen.New()` is the only generator; map its failure to `apperr.CodeInternal`.
- Call `idgen.Validate` on every client-provided id before the first repository call and map `ErrInvalidID` to `apperr.CodeInvalidRequest`. It is defense in depth, not authorization.
- This package imports only `github.com/google/uuid`.
