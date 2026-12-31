#!/usr/bin/env bash
# Orca worktree setup (orca.yaml): enables the git hooks and installs the web
# dependencies, so the local checks can run. Safe to run again.
set -euo pipefail

root=$(git rev-parse --show-toplevel)
cd "$root"

# The git config is shared by every linked worktree: write only when it differs.
hooks_path=$(git config --get core.hooksPath || true)
case ${hooks_path%/} in
  .githooks | "$root/.githooks") ;;
  *) git config core.hooksPath .githooks ;;
esac

fail() {
  printf 'orca-setup: %s; the web checks cannot run. Fix it and run scripts/orca-setup.sh again.\n' "$1" >&2
  exit 1
}

command -v npm >/dev/null 2>&1 || fail "npm is not on PATH"

stamp=web/node_modules/.orca-setup
want=$(git hash-object web/package-lock.json)
if [[ -f $stamp && $(<"$stamp") == "$want" ]]; then
  printf 'orca-setup: web dependencies are up to date\n'
  exit 0
fi

# A partial node_modules would pass for installed in the session check.
trap 'rm -rf web/node_modules; exit 1' HUP INT TERM
if ! (cd web && npm ci); then
  rm -rf web/node_modules
  fail "npm ci failed in web/"
fi
mkdir -p web/node_modules
printf '%s\n' "$want" > "$stamp"
trap - HUP INT TERM
