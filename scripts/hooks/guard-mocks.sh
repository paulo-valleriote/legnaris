#!/usr/bin/env bash
# Claude Code PreToolUse guard for Edit, Write and MultiEdit: generated mocks
# must not be hand-edited, because the next `make mocks` overwrites them.
# Wired in the versioned .claude/settings.json.
set -uo pipefail

payload=$(cat)
[[ -n ${payload//[[:space:]]/} ]] || exit 0

file_path=""
if command -v python3 >/dev/null 2>&1; then
  file_path=$(printf '%s' "$payload" | python3 -c 'import json, sys
try:
    data = json.load(sys.stdin)
except Exception:
    raise SystemExit(0)
value = data.get("tool_input")
if isinstance(value, dict):
    path = value.get("file_path")
    if isinstance(path, str):
        sys.stdout.write(path)' 2>/dev/null || true)
elif command -v jq >/dev/null 2>&1; then
  file_path=$(printf '%s' "$payload" | jq -r '.tool_input.file_path? // empty' 2>/dev/null || true)
elif command -v node >/dev/null 2>&1; then
  file_path=$(printf '%s' "$payload" | node -e 'let s="";process.stdin.on("data",c=>s+=c).on("end",()=>{try{const j=JSON.parse(s);process.stdout.write((j.tool_input&&j.tool_input.file_path)||"")}catch{}})' 2>/dev/null || true)
fi

[[ -n $file_path ]] || exit 0

case $file_path in
  */mocks/mock_*.go | mocks/mock_*.go) ;;
  *) exit 0 ;;
esac

printf 'guard-mocks: %s is generated; run "make mocks" after changing the interface instead of editing it\n' "$file_path" >&2
exit 2
