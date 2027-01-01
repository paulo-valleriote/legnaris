# AGENTS.md — backend/shared/apperr

- `backend/shared/json` and repositories must not import this package.
- Declare a sentinel in the package that owns the condition; wrap it into `apperr` at the service or controller boundary.
- Translate lower-layer errors with `errors.Is`/`errors.As` so they do not fall back to 500.
- A new `apperr.Code` needs its HTTP status in `err.go`, a working `HTTPErrorHandler` path and a test for the mapping.
