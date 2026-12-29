#!/usr/bin/env bash
# Claude Code SessionStart hook: tell the agent which local checks cannot run,
# because a hook whose tool is missing lets the change through without a word.
# Prints plain text, which Claude Code adds to the context, and stays silent
# when everything is in place. Never blocks. Wired in .claude/settings.json.
set -uo pipefail

root=${CLAUDE_PROJECT_DIR:-}
if [[ -z $root ]]; then
  root=$(git rev-parse --show-toplevel 2>/dev/null || true)
fi
[[ -n $root ]] || root=$PWD
cd "$root" 2>/dev/null || exit 0

problems=()

has() {
  command -v "$1" >/dev/null 2>&1
}

has go || problems+=("go is not on PATH: the comment check, the markdown guard, the context reminder and the Go tests cannot run.")
has golangci-lint || problems+=("golangci-lint is not on PATH: the stop check skips the Go linter.")
has gitleaks || problems+=("gitleaks is not on PATH: the pre-commit hook refuses every commit once it is enabled.")
if ! has npm; then
  problems+=("npm is not on PATH: the web lint, typecheck and tests cannot run.")
elif [[ ! -d web/node_modules ]]; then
  problems+=("web/node_modules is missing: run npm ci in web/ to enable the web checks.")
fi
if ! has python3 && ! has jq; then
  problems+=("neither python3 nor jq is on PATH: the secret guard is off.")
fi

hooks_path=$(git config --get core.hooksPath 2>/dev/null || true)
case ${hooks_path%/} in
  .githooks | "$root/.githooks") ;;
  *) problems+=("core.hooksPath does not point at .githooks: the pre-commit hook is off; run make setup.") ;;
esac

((${#problems[@]} > 0)) || exit 0

printf 'Some local checks cannot run in this checkout:\n'
printf -- '- %s\n' "${problems[@]}"
printf 'Tell the user before relying on these checks, and never report a skipped check as passed.\n'
exit 0
