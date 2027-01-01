# AGENTS.md — backend/shared/idgen

- `idgen.New()` is the only generator; map its failure to `apperr.CodeInternal`.
- Call `idgen.Validate` on every client-provided entity id before the first repository call and map `ErrInvalidID` to `apperr.CodeInvalidRequest`. It is defense in depth, not authorization.
- A client request id takes `ValidateRequestID` (any RFC 4122 version); a sheet Record id is not a server entity id and takes neither.
- This package imports only `github.com/google/uuid`.
