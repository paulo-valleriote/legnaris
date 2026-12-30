#!/usr/bin/env bash
# Claude Code Stop hook: when the branch changes a screen (component, style,
# copy or 5E sheet layout under web/src) and scripts/capture-flow.sh has not recorded that exact
# state, block the stop once so the agent shows it. With --digest it prints the
# digest of the changed screens, which the recorder stores; with --screens, their paths. Wired in the
# versioned .claude/settings.json.
set -uo pipefail

root=${CLAUDE_PROJECT_DIR:-}
[[ -n $root && ${1:-} != --* ]] || root=$(git rev-parse --show-toplevel 2>/dev/null) || exit 0
cd "$root" 2>/dev/null || exit 0

base=$(git merge-base HEAD origin/main 2>/dev/null || git merge-base HEAD main 2>/dev/null) || exit 0
screens=$({
  git diff --name-only --no-renames "$base"
  git ls-files --others --exclude-standard -- web/src
} 2>/dev/null | grep -E '^web/src/(.*\.(tsx|css)|(l10n|theme|sheet/preset)/.*\.ts)$' | grep -vE '^web/src/test/|\.(test|spec)\.tsx?$' | sort -u)

if [[ ${1:-} == --screens ]]; then
  printf '%s' "${screens:+$screens$'\n'}"
  exit 0
fi

digest=none
if [[ -n $screens ]]; then
  digest=$(while IFS= read -r file; do
    printf '%s %s\n' "$file" "$(git hash-object -- "$file" 2>/dev/null || echo deleted)"
  done <<<"$screens" | git hash-object --stdin)
fi
if [[ ${1:-} == --digest ]]; then
  printf '%s\n' "$digest"
  exit 0
fi
[[ $digest != none ]] || exit 0

recorded=$(git rev-parse --git-path screen-capture.sha)
reminded=$(git rev-parse --git-path capture-reminder.seen)
for marker in "$recorded" "$reminded"; do
  [[ $(cat "$marker" 2>/dev/null) != "$digest" ]] || exit 0
done
printf '%s\n' "$digest" 2>/dev/null >"$reminded" || exit 0

printf '%s\n' '{"decision": "block", "reason": "A screen changed and this state was not recorded. Follow the capture-flow skill: record the flow and show the page and the videos to the user, or tell the user why nothing visible changed."}'
