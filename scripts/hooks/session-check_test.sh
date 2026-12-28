#!/usr/bin/env bash
# Exercises scripts/hooks/session-check.sh: silent when every tool and the git
# hook are in place, one line per gap otherwise, and never a failing exit.
# Run by `make hooks-test` and the CI go-lint job.
set -uo pipefail

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
hook="$script_dir/session-check.sh"

if [[ ! -x $hook ]]; then
  printf 'session-check_test: %s is not executable\n' "$hook" >&2
  exit 1
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
repo=$work/repo
mkdir -p "$repo/web/node_modules"
git -C "$repo" init -q
git -C "$repo" config core.hooksPath .githooks

checks=0
failures=0
all_tools=(go golangci-lint gitleaks npm python3 jq)

run_without() {
  local missing=" $1 " bin tool
  bin=$(mktemp -d "$work/bin.XXXXXX")
  for tool in bash git; do
    ln -s "$(command -v "$tool")" "$bin/$tool"
  done
  for tool in "${all_tools[@]}"; do
    [[ $missing == *" $tool "* ]] && continue
    printf '#!/bin/sh\nexit 0\n' > "$bin/$tool"
    chmod +x "$bin/$tool"
  done
  status=0
  output=$(env PATH="$bin" CLAUDE_PROJECT_DIR="$repo" "$hook" </dev/null 2>&1) || status=$?
}

expect() {
  local name=$1 missing=$2 needle=$3 matched=0
  run_without "$missing"
  checks=$((checks + 1))
  if [[ -z $needle ]]; then
    [[ -z $output ]] && matched=1
  elif [[ $output == *"$needle"* ]]; then
    matched=1
  fi
  if ((status == 0 && matched)); then
    printf 'ok: %s\n' "$name"
  else
    printf 'not ok: %s (exit %s, output: %s)\n' "$name" "$status" "$output" >&2
    failures=$((failures + 1))
  fi
}

expect "Happy path: a complete checkout stays silent" "" ""
expect "Edge: jq alone is enough for the secret guard" "python3" ""
expect "Edge: python3 alone is enough for the secret guard" "jq" ""
expect "Error: missing go is reported" "go" "go is not on PATH"
expect "Error: missing golangci-lint is reported" "golangci-lint" "golangci-lint is not on PATH"
expect "Error: missing gitleaks is reported" "gitleaks" "gitleaks is not on PATH"
expect "Error: missing npm is reported" "npm" "npm is not on PATH"
expect "Error: no JSON reader turns the secret guard off" "python3 jq" "the secret guard is off"

git -C "$repo" config core.hooksPath "$repo/.githooks"
expect "Edge: an absolute hooks path is accepted" "" ""
git -C "$repo" config core.hooksPath .husky
expect "Error: another hooks path is reported" "" "run make setup"
git -C "$repo" config --unset core.hooksPath
expect "Error: an unset hooks path is reported" "" "run make setup"
git -C "$repo" config core.hooksPath .githooks
rm -rf "$repo/web/node_modules"
expect "Error: missing web dependencies are reported" "" "run npm ci"

if ((failures > 0)); then
  printf '%d of %d checks failed\n' "$failures" "$checks" >&2
  exit 1
fi

printf '%d checks passed\n' "$checks"
