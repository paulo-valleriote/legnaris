# AGENTS.md — Legnaris

## Work flow

1. **Card** — every change starts from an `LGN` Jira card. Read the code, write it with `jira-assistant`, ask everything, show screen mockups (phone, desktop) at once. No work before the owner's "ok", dated on the card; then set In Progress.
2. **Branch** — `<type>/LGN-<n>-<slug>` from a freshly fetched `origin/main`.
3. **Plan** — when the change crosses layers (persisted data, service, HTTP API, web), write the plan on the card before editing.
4. **Test** — tests ship in the same commit; run `make lint test-race` before pushing.
5. **Review** — commit, save `git diff origin/main...HEAD` to a file, and give the `reviewer` agent the card text and that path, nothing of your own reasoning. Pass the model that did not write the change: `opus` reviews Sonnet, `sonnet` reviews Opus. Fix and repeat, at most three fix rounds; then one last review may only report, with no more fixes. Record both models and the last reviewed commit in the pull request: a later change to anything but documents fails `policy-gate` until reviewed. What stays open or unreviewed goes to the owner.
6. **Pull request** — into `main`, filling every field of `.github/pull_request_template.md`, then stop: only the owner merges, and a merge deploys to production.

## Stop and ask

The "ok" approves only what the card's **Decisions** list on that date. Naming one elsewhere is not approval; list what changes:

- a new dependency
- persisted data, including accepted values (range, length, allowed set) without shape change or migration
- authentication or billing
- deployment (`deploy/`, `.github/workflows/`, `make deploy-*`)

After the "ok", do not ask the owner. On an unanswered question, an unlisted change or label, or repeated failure, stop: save work, add the question to **Decisions** as pending, label the card `blocked` until a new "ok", and report.

- Fix a red check in the code it checks. Change a test, lint rule or allow-list only when intended behaviour changes, never to get a pass, and say so in the pull request.
- Only the owner applies `no-tests:refactor` and `no-context-change`: say why one fits, in **Decisions**.
- End every report with what was not verified: checks not run, behaviour not exercised.

## Scorecard

Note on the card the model and any reported tokens or money when opening a pull request, and each owner intervention when it happens. When the owner reports a merge or a closure, and before starting a new card, add the missing entries, from #556 on: one comment starting with `Scorecard:` per merged or closed pull request that names an `LGN` card, and one per card dropped before its pull request. A value nobody recorded is `unknown`, never a guess.

- **Outcome:** `merged` or `discarded`, the pull request number or `no pull request`, and `reverted: yes` or `no` (edit the entry when a revert or another failure shows up later).
- **Owner interventions:** how many times the owner had to decide, correct or act by hand, and on what.
- **Cost:** model, tokens or money if a tool reports them, changed lines, review rounds and hours from In Progress to merge or closure.
- **Failure:** `none`, or what failed (red `main`, revert, defect found after merge, owner correction), and the step that should have caught it. Add the test, risk rule or agent rule to that step, on a card of its own, and name it here.

## Commands

```bash
make setup     # once per clone: pre-commit hook
make dev       # clean MongoDB + API + web (docs/development.md)
make dev-ai    # make dev with generation on a local model (Ollama)
make dev-db    # MongoDB alone, for `go run ./backend/cmd/api.go`
make mocks     # after interface changes
make fmt
```

## Environment

- `PORT`, `APP_NAME`, `DATABASE_URI`, `CORS_ALLOWED_ORIGINS` — defaults in `backend/shared/env/env.go`
- **GitHub token:** `OPENCODE_PR` in repo-root `.env`; use it only in an `Authorization` header or push URL (`.claude/settings.json`, `scripts/hooks/guard-secrets.sh` and gitleaks catch mistakes; none of them makes reading it another way acceptable)

## Conventions (Repo-wide)

- **Typed errors** — see `backend/shared/apperr/AGENTS.md` (reference)
- **IDs** — server-generated entity IDs are lowercase UUID v7 via `backend/shared/idgen` (`New`, `Validate` at the service boundary). Template IDs are code-defined slugs validated as `^[a-z][a-z0-9_]*$` in `FetchTemplate` — see `backend/shared/idgen/AGENTS.md`
- **Banned calls and imports** (`uuid.New`, raw JSON decoding, `fmt.Print*`, `log`, layering) — enforced by forbidigo and depguard in `.golangci.yml`; each message names the sanctioned replacement
- **English only** — identifiers, comments, logs and user-facing strings. Heuristic check: `make english` (allow-list in `scripts/ci/english-allowlist.txt`)

## Testing

Every test suite must cover, in this order of priority:

1. **Edge cases (the main focus)** — nil/empty/zero values, boundary values, invalid
   and unexpected input, missing keys, already-applied changes (idempotency),
   concurrency. Failure paths must assert the typed error (`apperr` code) and, at the
   HTTP boundary, the mapped status code.
2. **Happy path** — a representative valid input proving the code does exactly what it
   claims (correct output, side effects, cascades).

**Conventions**

- Table-driven tests with case names prefixed `Happy path:`, `Edge:` or `Error:` (`make testnames`).
- `testify`: `require` when a failure invalidates the rest of the test, `assert` otherwise (testifylint covers the mechanical cases).
- Mocks are mockery-generated in `<pkg>/mocks/` via `NewMockX(t)`; run `make mocks` after interface changes (`make mocks-check` fails on drift or hand-written mocks).
- Tests live next to the code (`*_test.go`); use `package X_test` when only the public
  API is exercised. Shared fixtures go in a dedicated package (e.g.
  `backend/internal/sheet/sheettest`).
- Unit tests need no external services; integration tests self-skip without MongoDB (the `go-test-nodb` CI job proves it).
- Run: `go test ./...` · single test: `go test -run TestName ./pkg/path` · `make test-race`.

## References

Read `context.md` to find the context for the area you change; update the owning `context/<feature>.md` with the change.

Do not create markdown files without clear, explicit authorization.

Package working rules live in the nested `AGENTS.md` files next to the code: `backend/internal/AGENTS.md`, `backend/internal/sheet/template/AGENTS.md`, `backend/internal/engine/AGENTS.md`, `backend/internal/dice/AGENTS.md`, `backend/shared/apperr/AGENTS.md`, `backend/shared/idgen/AGENTS.md`, `backend/shared/db/AGENTS.md`, `web/AGENTS.md`.
