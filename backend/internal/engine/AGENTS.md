# AGENTS.md — backend/internal/engine (Formula Engine)

## Rules

- expr-lang wrapper with every builtin disabled; the only functions a formula may call are `abs`, `ceil`, `clamp`, `floor`, `lookup`, `max`, `min` and `round`, all registered here with normalized int/float coercion and pure evaluation only — no side effects, no external dependencies. `allowedFormulaFunctions` is the single registration source: `NewFormulaEngine` derives the `expr.Function` options from that map, so the visitor and the runtime cannot drift.
- `abs(x)`, `ceil(x)`, `floor(x)` and `round(x)` take exactly one numeric argument; `round` goes half away from zero (`math.Round`). `min(a, b)` and `max(a, b)` take exactly two and share the arity, coercion and `ErrInvalidFloat` failures. `clamp(x, lo, hi)` takes three numeric arguments and refuses `lo > hi` with `ErrInvalidClampRange`.
- `lookup(x, k1, v1, k2, v2, ...)` takes an input plus at least one key/value pair with strictly ascending keys, and returns the value of the greatest key less than or equal to `x`; below the first key it returns the first value and above the last the last value. Wrong arity, unordered keys and non-numeric arguments are typed engine errors (`ErrInvalidLookupArity`, `ErrInvalidLookupKeyOrder`, `ErrInvalidFloat`).
- A call outside the list is rejected before compilation with `ErrFunctionNotAllowed`, naming the function or the method call; a template that carries one fails at boot or in CI and never maps to an HTTP error code.
- A NaN or infinite result is refused with `ErrNonFiniteResult` so it cannot become a sheet value.
- Declare own typed errors — **do NOT import `apperr`**.
- Wrap errors with `fmt.Errorf("...: %w", err)`; the service layer translates them at the boundary.
- All identifiers, comments and logs in English.
