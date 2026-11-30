#!/usr/bin/env bash
# Exercises scripts/hooks/post-edit.sh: Go formatting outside mocks/, Prettier
# for web files, the repo boundary, and propagation of the comment check.
# Run by `make hooks-test` and the CI go-lint job.
set -uo pipefail

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
hook="$script_dir/post-edit.sh"

if [[ ! -x $hook ]]; then
  printf 'post-edit_test: %s is not executable\n' "$hook" >&2
  exit 1
fi

if command -v python3 >/dev/null 2>&1; then
  encoder=python3
elif command -v jq >/dev/null 2>&1; then
  encoder=jq
else
  echo "post-edit_test: python3 or jq is required to build the hook payload; skipping"
  exit 0
fi

root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
mkdir -p "$root/scripts" "$root/repo/pkg/mocks" "$root/repo/web/src" "$root/repo/web/node_modules/.bin"

cp "$hook" "$root/scripts/post-edit.sh"
chmod +x "$root/scripts/post-edit.sh"
cat > "$root/scripts/nocomments.sh" <<EOF
#!/usr/bin/env bash
cat >/dev/null
printf '%s' "\${NOCOMMENTS_STATUS:-0}" > "$root/nocomments_calls"
exit "\${NOCOMMENTS_STATUS:-0}"
EOF
chmod +x "$root/scripts/nocomments.sh"

checks=0
failures=0

make_payload() {
  local tool=$1 file=$2
  if [[ $encoder == python3 ]]; then
    python3 -c 'import json, sys
print(json.dumps({"hook_event_name": "PostToolUse", "tool_name": sys.argv[1], "tool_input": {"file_path": sys.argv[2]}}))' "$tool" "$file"
  else
    jq -nc --arg tool "$tool" --arg file "$file" '{hook_event_name: "PostToolUse", tool_name: $tool, tool_input: {file_path: $file}}'
  fi
}

pass() {
  checks=$((checks + 1))
  printf 'ok: %s\n' "$1"
}

fail() {
  checks=$((checks + 1))
  printf 'not ok: %s\n' "$1" >&2
  failures=$((failures + 1))
}

run_hook() {
  local payload=$1 status=0
  printf '%s' "$payload" | env CLAUDE_PROJECT_DIR="$root/repo" NOCOMMENTS_STATUS="${NOCOMMENTS_STATUS:-0}" "$root/scripts/post-edit.sh" >/dev/null 2>"$root/stderr" || status=$?
  printf '%s' "$status"
}

expect_status() {
  local name=$1 want=$2 got=$3
  if [[ $got -eq $want ]]; then
    pass "$name"
  else
    fail "$name (want exit $want, got $got)"
    sed -n '1,3p' "$root/stderr" | sed 's/^/    /' >&2
  fi
}

printf 'package pkg\n\nfunc  A() {}\n' > "$root/repo/pkg/a.go"
rm -f "$root/nocomments_calls"
status=$(run_hook "$(make_payload Edit "$root/repo/pkg/a.go")")
expect_status "Happy path: a Go edit runs the comment check" 0 "$status"
if [[ -f $root/nocomments_calls ]]; then
  pass "Happy path: the comment check received the payload"
else
  fail "Happy path: the comment check did not run"
fi
if command -v gofmt >/dev/null 2>&1; then
  if grep -q '^func A() {}' "$root/repo/pkg/a.go"; then
    pass "Happy path: gofmt formatted the Go file"
  else
    fail "Happy path: gofmt did not format the Go file"
  fi
fi

printf 'package mocks\n\nfunc  B() {}\n' > "$root/repo/pkg/mocks/mock_x.go"
status=$(run_hook "$(make_payload Edit "$root/repo/pkg/mocks/mock_x.go")")
expect_status "Edge: a generated mock edit skips formatting" 0 "$status"
if grep -q 'func  B()' "$root/repo/pkg/mocks/mock_x.go"; then
  pass "Edge: the mock file keeps its formatting"
else
  fail "Edge: the mock file was formatted"
fi

cat > "$root/repo/web/node_modules/.bin/prettier" <<EOF
#!/usr/bin/env bash
printf '%s\n' "\$@" > "$root/prettier_args"
exit 0
EOF
chmod +x "$root/repo/web/node_modules/.bin/prettier"
printf 'const x = 1;\n' > "$root/repo/web/src/app.ts"
status=$(run_hook "$(make_payload Write "$root/repo/web/src/app.ts")")
expect_status "Happy path: a web edit runs the comment check" 0 "$status"
if [[ -f $root/prettier_args ]] && grep -q -- '--write' "$root/prettier_args"; then
  pass "Happy path: Prettier received --write"
else
  fail "Happy path: Prettier was not invoked with --write"
fi
if [[ -f $root/prettier_args ]] && grep -qF "$root/repo/web/src/app.ts" "$root/prettier_args"; then
  pass "Happy path: Prettier received the edited file"
else
  fail "Happy path: Prettier did not receive the edited file"
fi

rm -f "$root/prettier_args" "$root/nocomments_calls"
rm -f "$root/repo/web/node_modules/.bin/prettier"
status=$(run_hook "$(make_payload Write "$root/repo/web/src/app.ts")")
expect_status "Edge: a missing Prettier is skipped quietly" 0 "$status"
if [[ -f $root/prettier_args ]]; then
  fail "Edge: Prettier ran without being installed"
else
  pass "Edge: no Prettier invocation without an install"
fi

printf 'package outside\n\nfunc  C() {}\n' > "$root/outside.go"
rm -f "$root/nocomments_calls"
status=$(run_hook "$(make_payload Edit "$root/outside.go")")
expect_status "Edge: a file outside the repository is ignored" 0 "$status"
if [[ -f $root/nocomments_calls ]]; then
  fail "Edge: the comment check ran for an outside file"
else
  pass "Edge: the comment check skipped the outside file"
fi
if grep -q 'func  C()' "$root/outside.go"; then
  pass "Edge: the outside file keeps its formatting"
else
  fail "Edge: the outside file was formatted"
fi

status=$(run_hook "$(make_payload Edit "$root/repo/pkg/missing.go")")
expect_status "Edge: a missing file is skipped quietly" 0 "$status"

status=$(NOCOMMENTS_STATUS=2 run_hook "$(make_payload Edit "$root/repo/pkg/a.go")")
expect_status "Error: the comment check status is propagated" 2 "$status"

status=$(run_hook 'not json')
expect_status "Edge: a malformed payload is ignored" 0 "$status"

status=$(run_hook '')
expect_status "Edge: an empty payload is ignored" 0 "$status"

if ((failures > 0)); then
  printf '%d of %d checks failed\n' "$failures" "$checks" >&2
  exit 1
fi

printf '%d checks passed\n' "$checks"
