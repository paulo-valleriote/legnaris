#!/usr/bin/env bash
# Exercises the classification, cache and skip behaviour of
# scripts/hooks/stop-verify.sh. Run by `make hooks-test` and the CI go-lint job.
set -uo pipefail

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
hook="$script_dir/stop-verify.sh"

if [[ ! -x $hook ]]; then
  printf 'stop-verify_test: %s is not executable\n' "$hook" >&2
  exit 1
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

root=$work/dry-run
mkdir -p "$root/backend/api" "$root/backend/internal/sheet" "$root/web/src" "$root/web/src/test" "$root/web/e2e" "$root/web/public"

checks=0
failures=0

fail() {
  printf 'not ok: %s\n' "$1" >&2
  failures=$((failures + 1))
}

pass() {
  printf 'ok: %s\n' "$1"
}

expect() {
  local name=$1 payload=$2 files=$3 expected=$4 output status=0
  output=$(printf '%s' "$payload" | env -u STOP_VERIFY_CACHE CLAUDE_PROJECT_DIR="$root" STOP_VERIFY_DRY_RUN=1 STOP_VERIFY_BASE=origin/main STOP_VERIFY_FILES="$files" "$hook" 2>/dev/null) || status=$?
  checks=$((checks + 1))
  if ((status != 0)); then
    fail "$name (want exit 0, got $status)"
    return
  fi
  if [[ $output != "$expected" ]]; then
    fail "$name (unexpected plan)"
    diff -u <(printf '%s\n' "$expected") <(printf '%s\n' "$output") | sed 's/^/    /' >&2
    return
  fi
  pass "$name"
}

lint="golangci-lint run --new-from-rev=origin/main"
english="go run ./backend/cmd/english-check"

go_plan=$lint$'\n''go test ./backend/api/... ./backend/internal/sheet/...'$'\n'"$english"
web_plan=$english$'\n''cd web && npm run lint'$'\n''cd web && npm run typecheck'$'\n''cd web && npx --no-install vitest related --passWithNoTests src/App.tsx src/test/App.test.tsx'
both_plan=$lint$'\n''go test ./backend/api/...'$'\n'"$web_plan"

expect "skips: no changes at all" \
  '{}' "" ""

expect "skips: only unrelated files" \
  '{}' $'README.md\ndocs/TDD.md\nscripts/dev.sh' ""

expect "plans: stop_hook_active still verifies" \
  '{"stop_hook_active": true}' 'backend/api/handler.go' \
  $'golangci-lint run --new-from-rev=origin/main\ngo test ./backend/api/...\n'"$english"

expect "skips: stop_hook_active with an empty file list" \
  '{"stop_hook_active": true}' "" ""

expect "plans: Go files only, one package per directory" \
  '{}' $'backend/internal/sheet/b.go\nbackend/api/a.go\nbackend/internal/sheet/a.go' "$go_plan"

expect "plans: a root-level Go file tests the whole module" \
  '{}' $'main.go\nbackend/api/a.go' \
  $'golangci-lint run --new-from-rev=origin/main\ngo test ./... ./backend/api/...\n'"$english"

expect "plans: a deleted Go directory drops go test and adds go build" \
  '{}' $'backend/internal/gone/a.go' \
  $'golangci-lint run --new-from-rev=origin/main\ngo build ./...\n'"$english"

expect "plans: a deleted directory keeps the surviving packages" \
  '{}' $'backend/api/a.go\nbackend/internal/gone/b.go' \
  $'golangci-lint run --new-from-rev=origin/main\ngo test ./backend/api/...\ngo build ./...\n'"$english"

expect "plans: web files only, ignoring e2e for vitest" \
  '{}' $'web/package.json\nweb/public/logo.svg\nweb/e2e/flow.spec.ts\nweb/src/test/App.test.tsx\nweb/src/App.tsx' "$web_plan"

expect "skips: web assets without relevant extensions" \
  '{}' $'web/index.html\nweb/src/theme.css' ""

expect "plans: web JSON without sources skips vitest" \
  '{}' $'web/package.json' \
  "$english"$'\n''cd web && npm run lint'$'\n''cd web && npm run typecheck'

expect "plans: an e2e source runs the web checks without vitest" \
  '{}' $'web/e2e/flow.spec.ts' \
  "$english"$'\n''cd web && npm run lint'$'\n''cd web && npm run typecheck'

expect "plans: both Go and web changes" \
  '{}' $'backend/api/a.go\nweb/src/App.tsx\nweb/src/test/App.test.tsx' "$both_plan"

expect "plans: an unreadable payload is treated as inactive" \
  'not json' 'backend/api/a.go' \
  $'golangci-lint run --new-from-rev=origin/main\ngo test ./backend/api/...\n'"$english"

expect "plans: a payload without stop_hook_active is inactive" \
  '{"hook_event_name": "Stop"}' 'web/src/App.tsx' \
  "$english"$'\n''cd web && npm run lint'$'\n''cd web && npm run typecheck'$'\n''cd web && npx --no-install vitest related --passWithNoTests src/App.tsx'

repo=$work/cache-repo
mkdir -p "$repo/pkg"
printf 'module example.com/cache\n\ngo 1.21\n' > "$repo/go.mod"
printf 'package pkg\n' > "$repo/pkg/a.go"
git -C "$repo" init -q
git -C "$repo" config user.email stop-verify@example.com
git -C "$repo" config user.name stop-verify
git -C "$repo" add go.mod pkg/a.go
git -C "$repo" commit -qm init
git -C "$repo" update-ref refs/remotes/origin/main HEAD
base=$(git -C "$repo" rev-parse HEAD)
printf 'package pkg\n\nvar x = 1\n' > "$repo/pkg/a.go"

make_bin() {
  local dir=$1
  mkdir -p "$dir"
  local tool tool_path
  for tool in bash sh git awk sort sha256sum shasum cat mkdir dirname rm python3 jq; do
    tool_path=$(command -v "$tool" 2>/dev/null || true)
    [[ -n $tool_path ]] && ln -s "$tool_path" "$dir/$tool"
  done
  cat > "$dir/go" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
  chmod +x "$dir/go"
}

bin_no_lint=$work/bin-no-lint
make_bin "$bin_no_lint"
bin_with_lint=$work/bin-with-lint
make_bin "$bin_with_lint"
cat > "$bin_with_lint/golangci-lint" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
chmod +x "$bin_with_lint/golangci-lint"

run_repo() {
  local bin=$1 cache=$2 dry=$3 status=0
  local -a envargs=(-u STOP_VERIFY_CACHE -u STOP_VERIFY_DRY_RUN -u STOP_VERIFY_BASE -u STOP_VERIFY_FILES)
  envargs+=(CLAUDE_PROJECT_DIR="$repo" PATH="$bin")
  if [[ -n $cache ]]; then
    envargs+=(STOP_VERIFY_CACHE="$cache")
  fi
  if [[ $dry == 1 ]]; then
    envargs+=(STOP_VERIFY_DRY_RUN=1 STOP_VERIFY_BASE="$base" STOP_VERIFY_FILES=pkg/a.go)
  fi
  printf '' | env "${envargs[@]}" "$hook" >"$work/stdout" 2>"$work/stderr" || status=$?
  printf '%s' "$status"
}

cache_a=$work/cache-a.sha
status=$(run_repo "$bin_no_lint" "$cache_a" 0)
checks=$((checks + 1))
if [[ $status -eq 0 && ! -e $cache_a ]] && grep -q 'golangci-lint not found' "$work/stderr"; then
  pass "cache: a skipped lint check does not write the cache"
else
  fail "cache: a skipped lint check must not write the cache (exit $status)"
fi

cache_b=$work/cache-b.sha
status=$(run_repo "$bin_with_lint" "$cache_b" 0)
checks=$((checks + 1))
if [[ $status -eq 0 && -f $cache_b ]]; then
  pass "cache: a fully passing run writes the cache"
else
  fail "cache: a fully passing run must write the cache (exit $status)"
fi

status=$(run_repo "$bin_with_lint" "$cache_b" 0)
checks=$((checks + 1))
if [[ $status -eq 0 ]] && grep -qF 'stop-verify: unchanged since last successful run' "$work/stderr"; then
  pass "cache: an unchanged plan skips the checks"
else
  fail "cache: an unchanged plan must skip the checks (exit $status)"
fi

printf 'package pkg\n\nvar x = 2\n' > "$repo/pkg/a.go"
status=$(run_repo "$bin_with_lint" "$cache_b" 0)
checks=$((checks + 1))
if [[ $status -eq 0 ]] && ! grep -qF 'unchanged since last successful run' "$work/stderr"; then
  pass "cache: a content change invalidates the cache"
else
  fail "cache: a content change must invalidate the cache (exit $status)"
fi

mkdir -p "$repo/pkg/testdata"
printf 'one\n' > "$repo/pkg/testdata/a.golden"
run_repo "$bin_with_lint" "$cache_b" 0 >/dev/null
printf 'two\n' > "$repo/pkg/testdata/a.golden"
status=$(run_repo "$bin_with_lint" "$cache_b" 0)
checks=$((checks + 1))
if [[ $status -eq 0 ]] && ! grep -qF 'unchanged since last successful run' "$work/stderr"; then
  pass "cache: a non-source change invalidates the cache"
else
  fail "cache: a non-source change must invalidate the cache (exit $status)"
fi
rm -rf "$repo/pkg/testdata"
run_repo "$bin_with_lint" "$cache_b" 0 >/dev/null

status=$(run_repo "$bin_with_lint" "" 0)
default_cache=$(cd "$repo" && git rev-parse --git-path stop-verify.sha)
[[ $default_cache = /* ]] || default_cache=$repo/$default_cache
checks=$((checks + 1))
if [[ $status -eq 0 && -f $default_cache ]]; then
  pass "cache: the default git path receives the hash"
else
  fail "cache: the default git path must receive the hash (exit $status)"
fi

status=$(run_repo "$bin_with_lint" "" 1)
checks=$((checks + 1))
if [[ $status -eq 0 ]] && grep -q 'go test' "$work/stdout"; then
  pass "cache: dry-run without STOP_VERIFY_CACHE ignores the default cache"
else
  fail "cache: dry-run without STOP_VERIFY_CACHE must print the plan (exit $status)"
fi

status=$(run_repo "$bin_with_lint" "$cache_b" 1)
checks=$((checks + 1))
if [[ $status -eq 0 && ! -s $work/stdout ]] && grep -qF 'unchanged since last successful run' "$work/stderr"; then
  pass "cache: dry-run with STOP_VERIFY_CACHE reads the matching hash"
else
  fail "cache: dry-run with STOP_VERIFY_CACHE must read the matching hash (exit $status)"
fi

bin_failing=$work/bin-failing
make_bin "$bin_failing"
printf '#!/usr/bin/env bash\necho lint-broke\nexit 1\n' > "$bin_failing/golangci-lint"
chmod +x "$bin_failing/golangci-lint"
printf 'package pkg\n\nvar x = 3\n' > "$repo/pkg/a.go"

stop_with() {
  local bin=$1 active=$2
  status=0
  output=$(printf '{"stop_hook_active": %s}' "$active" |
    env -u STOP_VERIFY_DRY_RUN STOP_VERIFY_CACHE="$work/attempts.sha" CLAUDE_PROJECT_DIR="$repo" PATH="$bin" "$hook" 2>/dev/null) || status=$?
}

expect_stop() {
  local name=$1 bin=$2 active=$3 want=$4 reject=${5:-}
  stop_with "$bin" "$active"
  checks=$((checks + 1))
  if [[ $status -eq 0 && $output == *"$want"* ]] && [[ -z $reject || $output != *"$reject"* ]]; then
    pass "$name"
  else
    fail "$name (exit $status, output: $output)"
  fi
}

expect_stop "attempts: the first failure blocks" "$bin_failing" false '"decision": "block"' "last automatic retry"
expect_stop "attempts: the second failure blocks" "$bin_failing" true '"decision": "block"' "last automatic retry"
expect_stop "attempts: the third failure asks for a report" "$bin_failing" true "last automatic retry"
expect_stop "attempts: the fourth failure lets go and warns the user" "$bin_failing" true '"systemMessage"' '"decision"'
expect_stop "attempts: a new turn starts over" "$bin_failing" false '"decision": "block"' "last automatic retry"
printf 'garbage\n' > "$repo/.git/stop-verify.attempts"
expect_stop "attempts: an unreadable counter lets go" "$bin_failing" true '"systemMessage"' '"decision"'
stop_with "$bin_with_lint" true
checks=$((checks + 1))
if [[ $status -eq 0 && -z $output ]]; then
  pass "attempts: a fixed change stops cleanly"
else
  fail "attempts: a fixed change must stop cleanly (exit $status, output: $output)"
fi

printf 'go.sum\n' > "$repo/.git/info/exclude"
printf 'one\n' > "$repo/go.sum"
run_repo "$bin_with_lint" "$cache_b" 0 >/dev/null
printf 'two\n' > "$repo/go.sum"
status=$(run_repo "$bin_with_lint" "$cache_b" 0)
checks=$((checks + 1))
if [[ $status -eq 0 ]] && ! grep -qF 'unchanged since last successful run' "$work/stderr"; then
  pass "cache: a go.sum change invalidates the cache"
else
  fail "cache: a go.sum change must invalidate the cache (exit $status)"
fi

if ((failures > 0)); then
  printf '%d of %d checks failed\n' "$failures" "$checks" >&2
  exit 1
fi

printf '%d checks passed\n' "$checks"
