#!/usr/bin/env bash
# Exercises scripts/orca-setup.sh in a throwaway repository with a stub npm.
set -uo pipefail
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE

script=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/orca-setup.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
repo=$work/repo
mkdir -p "$repo/web" "$work/bin" "$work/nonpm"
git -C "$repo" init -q
echo v1 > "$repo/web/package-lock.json"
cat > "$work/bin/npm" <<'STUB'
#!/usr/bin/env bash
echo "$*" >> "$NPM_LOG"
mkdir -p node_modules
[[ -z ${NPM_SIGNAL:-} ]] || kill -s "$NPM_SIGNAL" "$PPID"
exit "${NPM_EXIT:-0}"
STUB
chmod +x "$work/bin/npm"
for tool in bash git; do ln -s "$(command -v "$tool")" "$work/nonpm/$tool"; done
export NPM_LOG=$work/npm.log
failures=0

run() {
  status=0
  output=$(cd "$repo/web" && env PATH="${1:-$work/bin:$PATH}" "$script" 2>&1) || status=$?
}

check() {
  local name=$1
  shift
  if "$@"; then
    printf 'ok: %s\n' "$name"
  else
    printf 'not ok: %s (exit %s, output: %s)\n' "$name" "$status" "$output" >&2
    failures=$((failures + 1))
  fi
}

installs() { [[ $(grep -c '^ci$' "$NPM_LOG") == "$1" ]]; }
reported() { [[ $status != 0 && $output == *"$1"* ]]; }

run
check "Happy path: a new checkout enables the hooks" test "$(git -C "$repo" config core.hooksPath)" = .githooks
check "Happy path: a new checkout installs the web dependencies" installs 1

before=$(cat "$repo/.git/config" "$repo/web/node_modules/.orca-setup")
run
check "Edge: a second run does not install again" installs 1
check "Edge: a second run changes nothing" test "$(cat "$repo/.git/config" "$repo/web/node_modules/.orca-setup")" = "$before"

git -C "$repo" config core.hooksPath "$repo/.githooks"
run
check "Edge: an absolute hooks path is kept" test "$(git -C "$repo" config core.hooksPath)" = "$repo/.githooks"

echo v2 > "$repo/web/package-lock.json"
run
check "Edge: a changed lockfile installs again" installs 2

echo v3 > "$repo/web/package-lock.json"
NPM_EXIT=1 run
check "Error: a failed install is reported" reported "npm ci failed"
check "Error: a failed install leaves no node_modules" test ! -e "$repo/web/node_modules"

run
check "Edge: the run after a failure installs" installs 4

echo v4 > "$repo/web/package-lock.json"
NPM_SIGNAL=TERM run
check "Error: an interrupted install leaves no node_modules" test ! -e "$repo/web/node_modules"

run "$work/nonpm"
check "Error: a missing npm is reported" reported "npm is not on PATH"

((failures == 0)) || exit 1
