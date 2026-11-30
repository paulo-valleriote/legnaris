#!/usr/bin/env bash
# Claude Code Stop hook: remind the agent when changed areas have no matching
# context/<feature>.md update. It never blocks: it prints a systemMessage and
# always exits 0. Wired in the versioned .claude/settings.json.
set -uo pipefail

payload=""
if [[ ! -t 0 ]]; then
  payload=$(cat)
fi

stop_hook_active=false
if [[ -n ${payload//[[:space:]]/} ]]; then
  parsed=""
  if command -v python3 >/dev/null 2>&1; then
    parsed=$(printf '%s' "$payload" | python3 -c 'import json, sys
try:
    data = json.load(sys.stdin)
except Exception:
    raise SystemExit(1)
print("true" if data.get("stop_hook_active") is True else "false")' 2>/dev/null) || parsed=""
  elif command -v jq >/dev/null 2>&1; then
    parsed=$(printf '%s' "$payload" | jq -r 'if .stop_hook_active == true then "true" else "false" end' 2>/dev/null) || parsed=""
  elif [[ $payload =~ \"stop_hook_active\"[[:space:]]*:[[:space:]]*true ]]; then
    parsed=true
  fi
  [[ $parsed == true ]] && stop_hook_active=true
fi

if [[ $stop_hook_active == true ]]; then
  exit 0
fi

root=${CLAUDE_PROJECT_DIR:-}
if [[ -z $root ]]; then
  root=$(git rev-parse --show-toplevel 2>/dev/null || true)
fi
[[ -n $root ]] || root=$PWD
cd "$root" 2>/dev/null || exit 0

files=()
if [[ -n ${CONTEXT_REMINDER_FILES+x} ]]; then
  while IFS= read -r line; do
    line=${line%$'\r'}
    [[ -n $line ]] && files+=("$line")
  done < <(printf '%s\n' "${CONTEXT_REMINDER_FILES}")
else
  while IFS= read -r line; do
    [[ -n $line ]] || continue
    path=${line:3}
    path=${path#* -> }
    if [[ $path == \"*\" ]]; then
      path=${path#\"}
      path=${path%\"}
    fi
    [[ -n $path ]] && files+=("$path")
  done < <(git status --porcelain=v1 -uall 2>/dev/null || true)
fi

((${#files[@]} > 0)) || exit 0
command -v go >/dev/null 2>&1 || exit 0

base_args=()
if git rev-parse --verify --quiet HEAD >/dev/null 2>&1; then
  base_args=(-base HEAD)
fi

runner=(go run ./backend/cmd/context-check -root .)
if command -v timeout >/dev/null 2>&1; then
  runner=(timeout 30 "${runner[@]}")
fi

output=$(printf '%s\n' "${files[@]}" | "${runner[@]}" "${base_args[@]}" 2>/dev/null) || status=$?
status=${status:-0}
((status == 1)) || exit 0
[[ $output == *"Missing context updates:"* ]] || exit 0

message=$'The changed areas have no matching context update yet.\n\n'"$output"

if command -v python3 >/dev/null 2>&1; then
  MESSAGE=$message python3 -c 'import json, os; print(json.dumps({"systemMessage": os.environ["MESSAGE"]}))'
elif command -v jq >/dev/null 2>&1; then
  printf '%s' "$message" | jq -Rsc '{systemMessage: .}'
else
  printf '{"systemMessage":"'
  printf '%s' "$message" | awk 'BEGIN { ORS = "" } NR > 1 { print "\\n" } { gsub(/\\/, "\\\\"); gsub(/"/, "\\\""); print }'
  printf '"}\n'
fi

exit 0
