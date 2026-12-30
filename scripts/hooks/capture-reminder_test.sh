#!/usr/bin/env bash
# Exercises scripts/hooks/capture-reminder.sh in a throwaway repository.
# Run by `make hooks-test` and the CI go-lint job.
set -uo pipefail

hook=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/capture-reminder.sh
repo=$(mktemp -d)
trap 'rm -rf "$repo"' EXIT
export CLAUDE_PROJECT_DIR=$repo
cd "$repo" || exit 1
failures=0

expect() {
  local want=$1 name=$2 output status=0 got=silent
  output=$("$hook" </dev/null 2>&1) || status=$?
  [[ -z $output ]] || got=other
  [[ $output != '{"decision": "block"'* ]] || got=block
  if [[ $status -eq 0 && $got == "$want" ]]; then
    printf 'ok: %s\n' "$name"
  else
    failures=$((failures + 1))
    printf 'not ok: %s (want %s, got exit %d and: %s)\n' "$name" "$want" "$status" "$output" >&2
  fi
}

expect_screens() {
  local want=$1 name=$2 output
  output=$("$hook" --screens)
  if [[ $output == "$want" ]]; then
    printf 'ok: %s\n' "$name"
  else
    failures=$((failures + 1))
    printf 'not ok: %s (want %s, got %s)\n' "$name" "$want" "$output" >&2
  fi
}

record() { "$hook" --digest >.git/screen-capture.sha; }

expect silent "Edge: a repository without a base commit"
git init -q -b main
git config user.email test@example.com
git config user.name test
git config commit.gpgsign false
mkdir -p web/src/l10n web/src/test web/src/api web/src/sheet/preset
echo one >web/src/screen.tsx
git add . && git commit -qm base
git update-ref refs/remotes/origin/main HEAD
git switch -qc feature

expect silent "Edge: no change"
echo x >web/src/api/client.ts
echo x >web/src/test/screen.test.tsx
echo x >web/src/screen.test.tsx
expect silent "Edge: logic and tests are not screens"
expect_screens "" "Edge: no changed screen to list"
echo two >web/src/screen.tsx
expect block "Happy path: a changed screen without a recording"
expect silent "Edge: the second stop on the same state"
echo three >web/src/screen.tsx
expect block "Edge: a new state is reminded again"
echo four >web/src/screen.tsx
record
expect silent "Happy path: the current state was recorded"
git add . && git commit -qm change
expect silent "Edge: committing the recorded state keeps it recorded"
echo five >web/src/screen.tsx
expect block "Edge: an outdated recording"
record
echo x >web/src/new.css
expect block "Edge: an untracked style"
record
echo x >web/src/l10n/strings.ts
expect block "Edge: changed copy"
record
echo x >web/src/sheet/preset/layout.ts
expect block "Edge: changed 5E sheet layout"
record
rm web/src/screen.tsx
expect block "Edge: a deleted screen"
expect_screens "$(printf 'web/src/%s\n' l10n/strings.ts new.css screen.tsx sheet/preset/layout.ts)" "Happy path: every changed screen is listed"

((failures == 0)) || exit 1
