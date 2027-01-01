# AGENTS.md — Legnaris

## Work flow

1. **Card** — every change starts from an `LGN` Jira card. Read the code, write it with `jira-assistant`, ask everything, show screen mockups (phone, desktop) at once. No work before the owner's "ok", dated on the card; then set In Progress.
2. **Branch** — `<type>/LGN-<n>-<slug>` from a freshly fetched `origin/main`.
3. **Plan** — when the change crosses layers (persisted data, service, HTTP API, web), write the plan on the card before editing.
4. **Test** — tests ship in the same commit; run `make lint test-race` before pushing.
5. **Review** — commit, save `git diff origin/main...HEAD` to a file, and give the `reviewer` agent the card text and that path, nothing of your own reasoning. Pass the model that did not write the change: `opus` reviews Sonnet, `sonnet` reviews Opus. Fix and repeat, at most three fix rounds; then one last review may only report, with no more fixes. Record both models and the last reviewed commit in the pull request: a later change to anything but documents fails `policy-gate` until reviewed. What stays open or unreviewed goes to the owner.
6. **Pull request** — into `main`, filling every field of `.github/pull_request_template.md`, then stop: only the owner merges, and a merge deploys to production.

In Orca, open the `coordinator` skill when asked to carry approved cards to pull requests.

Open the `scorecard` skill when opening a pull request, when the owner intervenes or reports a merge or a closure, and before starting a new card.

## Proof

- Tests cover, in this order: **edge cases, the main focus** (nil/empty/zero values, boundaries, invalid and unexpected input, missing keys, already-applied changes, concurrency), where failure paths assert the typed error (`apperr` code) and, at the HTTP boundary, the status code; then a **happy path** proving correct output, side effects and cascades.
- End every report with what was not verified: checks not run, behaviour not exercised.

## Never

- Change a test, lint rule or allow-list to get a pass: fix a red check in the code it checks. Change one only when intended behaviour changes, and say so in the pull request.
- Apply `no-tests:refactor` or `no-context-change`: only the owner does. Say why one fits, in **Decisions**.
- Create a markdown file without clear, explicit authorization.
- Use the GitHub token, `OPENCODE_PR` in the repo-root `.env`, anywhere but an `Authorization` header or push URL. The guards catch mistakes; none of them makes reading it another way acceptable.

## Stop and ask

The "ok" approves only what the card's **Decisions** list on that date. Naming one elsewhere is not approval; list what changes:

- a new dependency
- persisted data, including accepted values (range, length, allowed set) without shape change or migration
- authentication or billing
- deployment (`deploy/`, `.github/workflows/`, `make deploy-*`)

After the "ok", do not ask the owner. On an unanswered question, an unlisted change or label, or repeated failure, stop: save work, add the question to **Decisions** as pending, label the card `blocked` until a new "ok", and report.

## Before editing

- Read `context.md`, then the file it names for your area; update that `context/<feature>.md` with the change.
- Read the `AGENTS.md` next to the code you change.
- English only: identifiers, comments, logs and user-facing strings.
