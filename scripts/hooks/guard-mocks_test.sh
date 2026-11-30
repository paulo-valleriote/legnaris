#!/usr/bin/env bash
# Exercises scripts/hooks/guard-mocks.sh: a hand edit of a generated mock must
# exit 2 with a `make mocks` hint, every other path and tool must exit 0.
# Run by `make hooks-test` and the CI go-lint job.
set -uo pipefail

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
hook="$script_dir/guard-mocks.sh"
stderr_file=$(mktemp)
trap 'rm -f "$stderr_file"' EXIT

if [[ ! -x $hook ]]; then
  printf 'guard-mocks_test: %s is not executable\n' "$hook" >&2
  exit 1
fi

if command -v python3 >/dev/null 2>&1; then
  encoder=python3
elif command -v jq >/dev/null 2>&1; then
  encoder=jq
else
  echo "guard-mocks_test: python3 or jq is required to build the hook payload; skipping"
  exit 0
fi

checks=0
failures=0

make_payload() {
  local tool=$1 input=$2
  if [[ $encoder == python3 ]]; then
    python3 -c 'import json, sys
print(json.dumps({"hook_event_name": "PreToolUse", "tool_name": sys.argv[1], "tool_input": json.loads(sys.argv[2])}))' "$tool" "$input"
  else
    jq -nc --arg tool "$tool" --argjson input "$input" '{hook_event_name: "PreToolUse", tool_name: $tool, tool_input: $input}'
  fi
}

expect_status() {
  local want=$1 name=$2 payload=$3 status=0
  printf '%s' "$payload" | "$hook" >/dev/null 2>"$stderr_file" || status=$?
  checks=$((checks + 1))
  if [[ $status -ne $want ]]; then
    printf 'not ok: %s (want exit %d, got %d)\n' "$name" "$want" "$status" >&2
    sed -n '1,3p' "$stderr_file" | sed 's/^/    /' >&2
    failures=$((failures + 1))
    return
  fi
  if [[ $want -eq 2 ]] && ! grep -qF 'make mocks' "$stderr_file"; then
    printf 'not ok: %s (denial does not point to make mocks)\n' "$name" >&2
    failures=$((failures + 1))
    return
  fi
  printf 'ok: %s\n' "$name"
}

expect_status 2 "denies: a mock under a package" "$(make_payload Edit '{"file_path":"backend/internal/auth/mocks/mock_repo.go"}')"
expect_status 2 "denies: an absolute mock path" "$(make_payload Write '{"file_path":"/home/dev/legnaris/backend/internal/auth/mocks/mock_repo.go"}')"
expect_status 2 "denies: a root-level mock" "$(make_payload MultiEdit '{"file_path":"mocks/mock_repo.go"}')"
expect_status 2 "denies: a relative dotted mock path" "$(make_payload Edit '{"file_path":"./backend/shared/db/mocks/mock_store.go"}')"
expect_status 0 "allows: a regular helper in mocks/" "$(make_payload Edit '{"file_path":"backend/internal/auth/mocks/helper.go"}')"
expect_status 0 "allows: a non-generated file" "$(make_payload Edit '{"file_path":"backend/internal/auth/repo.go"}')"
expect_status 0 "allows: a mock-like name outside mocks/" "$(make_payload Write '{"file_path":"backend/internal/auth/mock_repo.go"}')"
expect_status 0 "allows: another tool" "$(make_payload Bash '{"command":"make mocks"}')"
expect_status 0 "allows: an empty payload" ""
expect_status 0 "allows: an unreadable payload" 'not json'

if ((failures > 0)); then
  printf '%d of %d checks failed\n' "$failures" "$checks" >&2
  exit 1
fi

printf '%d checks passed\n' "$checks"
