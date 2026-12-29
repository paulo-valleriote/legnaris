#!/usr/bin/env bash
set -euo pipefail

payload=$(cat)
file_path=""

if command -v jq >/dev/null 2>&1; then
  file_path=$(printf '%s' "$payload" | jq -r '.tool_input.file_path // empty' || true)
elif command -v python3 >/dev/null 2>&1; then
  file_path=$(printf '%s' "$payload" | python3 -c 'import json, sys
try:
    data = json.load(sys.stdin)
except Exception:
    raise SystemExit(0)
value = data.get("tool_input") if isinstance(data, dict) else None
path = value.get("file_path") if isinstance(value, dict) else None
if isinstance(path, str):
    sys.stdout.write(path)' || true)
elif command -v node >/dev/null 2>&1; then
  file_path=$(printf '%s' "$payload" | node -e 'let s="";process.stdin.on("data",c=>s+=c).on("end",()=>{try{const j=JSON.parse(s);process.stdout.write((j.tool_input&&j.tool_input.file_path)||"")}catch{}})' || true)
fi

[[ -n "$file_path" ]] || exit 0

case "$file_path" in
  *.go|*.ts|*.tsx) ;;
  *) exit 0 ;;
esac

[[ -f "$file_path" ]] || exit 0
[[ "$file_path" = /* ]] || file_path="$PWD/$file_path"

cd "$(dirname "$file_path")"
root=$(git rev-parse --show-toplevel 2>/dev/null || true)
if [[ -n "$root" ]]; then
  cd "$root"
fi
while [[ ! -f go.mod && "$PWD" != "/" ]]; do
  cd ..
done
[[ -f go.mod ]] || exit 0

set +e
output=$(go run ./backend/cmd/nocomments -- "$file_path" 2>&1)
status=$?
set -e

case "$status" in
  0)
    exit 0
    ;;
  1)
    printf '%s\n' "$output" | grep -v '^exit status ' >&2 || true
    exit 2
    ;;
  *)
    printf 'nocomments: scanner could not run: %s\n' "$output" >&2
    exit 1
    ;;
esac
