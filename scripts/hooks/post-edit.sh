#!/usr/bin/env bash
# Claude Code PostToolUse hook for Edit, Write and MultiEdit: formats the file
# (gofmt for Go outside mocks/, Prettier for web/) and then runs the comment
# check on the same payload. Hooks run in parallel, so formatting and checking
# live in one sequential script. Wired in the versioned .claude/settings.json.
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

root=${CLAUDE_PROJECT_DIR:-}
if [[ -z $root ]]; then
  root=$(git rev-parse --show-toplevel 2>/dev/null || true)
fi
[[ -n $root ]] || exit 0

if [[ $file_path != /* ]]; then
  file_path=$root/$file_path
fi

if command -v realpath >/dev/null 2>&1; then
  absolute=$(realpath -m -- "$file_path" 2>/dev/null || printf '%s' "$file_path")
  root_absolute=$(realpath -m -- "$root" 2>/dev/null || printf '%s' "$root")
else
  absolute=$file_path
  root_absolute=$root
fi

case $absolute in
  "$root_absolute"/*) ;;
  *) exit 0 ;;
esac

case $absolute in
  *.go)
    if [[ $absolute != */mocks/* && -f $absolute ]] && command -v gofmt >/dev/null 2>&1; then
      gofmt -w "$absolute" >/dev/null 2>&1 || true
    fi
    ;;
esac

case $absolute in
  "$root_absolute"/web/*)
    prettier=$root_absolute/web/node_modules/.bin/prettier
    if [[ -x $prettier && -f $absolute ]]; then
      (cd "$root_absolute/web" && "$prettier" --write --ignore-unknown -- "$absolute" >/dev/null 2>&1) || true
    fi
    ;;
esac

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
[[ -x $script_dir/nocomments.sh ]] || exit 0

printf '%s' "$payload" | "$script_dir/nocomments.sh"
exit $?
