#!/usr/bin/env bash
# Exercises scripts/hooks/context-reminder.sh: it stays silent unless a mapped
# area changed without its context file, and then blocks the stop once per
# distinct set of missing updates.
# Run by `make hooks-test` and the CI go-lint job.
set -uo pipefail

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
hook="$script_dir/context-reminder.sh"
repo_root=$(cd "$script_dir/../.." && pwd)
cd "$repo_root" || exit 1

if [[ ! -x $hook ]]; then
  printf 'context-reminder_test: %s is not executable\n' "$hook" >&2
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  echo "context-reminder_test: go is required to run context-check; skipping"
  exit 0
fi

checks=0
failures=0
marker_dir=$(mktemp -d)
trap 'rm -rf "$marker_dir"' EXIT
export CONTEXT_REMINDER_MARKER=$marker_dir/seen

pass() {
  checks=$((checks + 1))
  printf 'ok: %s\n' "$1"
}

fail() {
  checks=$((checks + 1))
  failures=$((failures + 1))
  printf 'not ok: %s\n' "$1" >&2
}

expect_silent() {
  local name=$1 payload=$2 files=$3 output status=0
  output=$(printf '%s' "$payload" | env -u CLAUDE_PROJECT_DIR CONTEXT_REMINDER_FILES="$files" "$hook" 2>/dev/null) || status=$?
  if [[ $status -eq 0 && -z $output ]]; then
    pass "$name"
  else
    fail "$name (want exit 0 and no output, got exit $status and: $output)"
  fi
}

expect_reminder() {
  local name=$1 payload=$2 files=$3 needle=$4 output status=0
  rm -f "$CONTEXT_REMINDER_MARKER"
  output=$(printf '%s' "$payload" | env -u CLAUDE_PROJECT_DIR CONTEXT_REMINDER_FILES="$files" "$hook" 2>/dev/null) || status=$?
  if [[ $status -ne 0 ]]; then
    fail "$name (want exit 0, got $status)"
    return
  fi
  if [[ $output != *'"decision": "block"'* || $output != *"$needle"* || $output != *"Missing context updates:"* ]]; then
    fail "$name (unexpected output: $output)"
    return
  fi
  pass "$name"
}

expect_silent "skips: no changes" '{}' ""

expect_silent "skips: stop_hook_active is true" \
  '{"stop_hook_active": true}' 'backend/internal/auth/session.go'

expect_silent "skips: the mapped context file also changed" \
  '{}' $'backend/internal/auth/session.go\ncontext/auth.md'

expect_silent "skips: only a context file changed" \
  '{}' 'context/auth.md'

expect_silent "skips: an unmapped file" \
  '{}' 'README.md'

expect_reminder "reminds: a mapped Go area without its context file" \
  '{}' 'backend/internal/auth/session.go' 'context/auth.md'

expect_reminder "reminds: an unreadable payload is treated as inactive" \
  'not json' 'backend/internal/auth/session.go' 'context/auth.md'

expect_reminder "reminds: a mapped web area without its context file" \
  '{}' 'web/src/app/App.tsx' 'context/web-client.md'

expect_silent "skips: the same missing update was already reported" \
  '{}' 'web/src/app/App.tsx'

work=$marker_dir/clone
git clone -q --shared . "$work" 2>/dev/null
git -C "$work" update-ref refs/remotes/origin/main HEAD
git -C "$work" config user.email reminder@example.com
git -C "$work" config user.name reminder
printf 'package auth\n' > "$work/backend/internal/auth/reminder_probe.go"
git -C "$work" add backend/internal/auth/reminder_probe.go
git -C "$work" -c core.hooksPath=/dev/null commit -qm change
output=$(printf '{}' | env -u CONTEXT_REMINDER_FILES -u CONTEXT_REMINDER_MARKER CLAUDE_PROJECT_DIR="$work" "$hook" 2>/dev/null)
if [[ $output == *'"decision": "block"'* && $output == *"context/auth.md"* ]]; then
  pass "reminds: a committed change without its context file"
else
  fail "reminds: a committed change without its context file (got: $output)"
fi

if ((failures > 0)); then
  printf '%d of %d checks failed\n' "$failures" "$checks" >&2
  exit 1
fi

printf '%d checks passed\n' "$checks"
