#!/usr/bin/env bash
# Claude Code Stop hook: lint and test the packages touched since the merge
# base with origin/main, and block the stop with the failure output so the
# agent keeps working. After MAX_ATTEMPTS blocks in one turn the stop goes
# through and the user is told the checks still fail. A successful run is cached by a hash of the plan and the
# relevant file contents. Wired in the versioned .claude/settings.json.
set -uo pipefail

readonly LIMIT=4000
readonly MAX_ATTEMPTS=3
readonly DRY_RUN=${STOP_VERIFY_DRY_RUN:-0}
HOOK_PATH=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/$(basename "${BASH_SOURCE[0]}")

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

root=${CLAUDE_PROJECT_DIR:-}
if [[ -z $root ]]; then
  root=$(git rev-parse --show-toplevel 2>/dev/null || true)
fi
[[ -n $root ]] || root=$PWD
cd "$root" || exit 0

attempts_file=""
attempts=0
if [[ $DRY_RUN != 1 ]]; then
  attempts_file=$(git rev-parse --git-path stop-verify.attempts 2>/dev/null || true)
  if [[ $stop_hook_active == true ]]; then
    if [[ -n $attempts_file && -f $attempts_file ]]; then
      attempts=$(cat "$attempts_file" 2>/dev/null || true)
      [[ $attempts =~ ^[0-9]$ ]] || attempts=$MAX_ATTEMPTS
    fi
  elif [[ -n $attempts_file ]]; then
    rm -f -- "$attempts_file"
  fi
fi

files=()
base=""

if [[ $DRY_RUN == 1 ]]; then
  base=${STOP_VERIFY_BASE:-origin/main}
  while IFS= read -r line; do
    line=${line%$'\r'}
    [[ -n $line ]] && files+=("$line")
  done < <(printf '%s\n' "${STOP_VERIFY_FILES:-}")
else
  base=$(git merge-base HEAD origin/main 2>/dev/null || true)
  if [[ -z $base ]]; then
    base=$(git merge-base HEAD main 2>/dev/null || true)
  fi
  if [[ -n $base ]]; then
    while IFS= read -r line; do
      [[ -n $line ]] && files+=("$line")
    done < <(git diff --name-only --diff-filter=ACMRT "$base"...HEAD 2>/dev/null || true)
  fi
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

go_files=()
web_files=()
if ((${#files[@]} > 0)); then
  mapfile -t files < <(printf '%s\n' "${files[@]}" | awk 'NF' | sort -u)
  for file in "${files[@]}"; do
    case $file in
      *.go) go_files+=("$file") ;;
    esac
    case $file in
      web/*) web_files+=("$file") ;;
    esac
  done
fi

if ((${#go_files[@]} == 0 && ${#web_files[@]} == 0)); then
  printf 'stop-verify: no Go or web changes to verify\n' >&2
  exit 0
fi

go_dirs=()
declare -A seen_dirs=()
for file in "${go_files[@]}"; do
  dir=${file%/*}
  [[ $dir == "$file" ]] && dir=.
  [[ -n ${seen_dirs[$dir]:-} ]] && continue
  seen_dirs[$dir]=1
  go_dirs+=("$dir")
done
if ((${#go_dirs[@]} > 0)); then
  mapfile -t go_dirs < <(printf '%s\n' "${go_dirs[@]}" | sort)
fi

go_pkgs=()
dropped_dirs=0
for dir in "${go_dirs[@]}"; do
  if [[ ! -d $dir ]]; then
    dropped_dirs=1
    continue
  fi
  if [[ $dir == . ]]; then
    go_pkgs+=("./...")
  else
    go_pkgs+=("./$dir/...")
  fi
done

web_relevant=0
web_sources=()
for file in "${web_files[@]}"; do
  rel=${file#web/}
  case $rel in
    *.ts | *.tsx | *.js | *.jsx | *.mjs | *.cjs | *.json) web_relevant=1 ;;
  esac
  case $rel in
    e2e/*) continue ;;
    *.ts | *.tsx | *.js | *.jsx | *.mjs | *.cjs) web_sources+=("$rel") ;;
  esac
done
if ((${#web_sources[@]} > 0)); then
  mapfile -t web_sources < <(printf '%s\n' "${web_sources[@]}" | sort -u)
fi

plan=()
if ((${#go_files[@]} > 0)); then
  plan+=("golangci-lint run --new-from-rev=$base")
  if ((${#go_pkgs[@]} > 0)); then
    plan+=("go test ${go_pkgs[*]}")
  fi
  if ((dropped_dirs)); then
    plan+=("go build ./...")
  fi
fi
if ((${#go_files[@]} > 0 || web_relevant)); then
  plan+=("go run ./backend/cmd/english-check")
fi
if ((web_relevant)); then
  plan+=("cd web && npm run lint")
  plan+=("cd web && npm run typecheck")
  if ((${#web_sources[@]} > 0)); then
    plan+=("cd web && npx --no-install vitest related --passWithNoTests ${web_sources[*]}")
  fi
fi

if ((${#plan[@]} == 0)); then
  printf 'stop-verify: no Go or relevant web changes to verify\n' >&2
  exit 0
fi

hasher=()
if command -v sha256sum >/dev/null 2>&1; then
  hasher=(sha256sum)
elif command -v shasum >/dev/null 2>&1; then
  hasher=(shasum -a 256)
fi

cache_files=("${files[@]}" go.mod go.sum web/package.json web/package-lock.json .golangci.yml)

file_digest() {
  local path=$1 digest
  if [[ -f $path && ${#hasher[@]} -gt 0 ]]; then
    digest=$("${hasher[@]}" -- "$path" 2>/dev/null | awk '{print $1}')
    printf '%s' "${digest:-deleted}"
    return
  fi
  printf 'deleted'
}

compute_cache_hash() {
  local file
  {
    printf 'stop-verify plan\n'
    printf '%s\n' "${plan[@]}"
    for file in "${cache_files[@]}"; do
      printf '%s ' "$file"
      file_digest "$root/$file"
      printf '\n'
    done
    printf 'hook '
    file_digest "$HOOK_PATH"
    printf '\n'
  } | "${hasher[@]}" | awk '{print $1}'
}

cache_file=""
if [[ -n ${STOP_VERIFY_CACHE:-} ]]; then
  cache_file=$STOP_VERIFY_CACHE
elif [[ $DRY_RUN != 1 ]]; then
  cache_file=$(git rev-parse --git-path stop-verify.sha 2>/dev/null || true)
fi

current_hash=""
if [[ -n $cache_file && ${#hasher[@]} -gt 0 ]]; then
  current_hash=$(compute_cache_hash)
  if [[ -f $cache_file ]]; then
    stored=$(cat "$cache_file" 2>/dev/null || true)
    if [[ -n $stored && $stored == "$current_hash" ]]; then
      printf 'stop-verify: unchanged since last successful run\n' >&2
      exit 0
    fi
  fi
fi

if [[ $DRY_RUN == 1 ]]; then
  printf '%s\n' "${plan[@]}"
  exit 0
fi

failures=()
skipped=0
run_check() {
  local label=$1 dir=$2
  shift 2
  local output status=0
  output=$(cd "$dir" && "$@" 2>&1) || status=$?
  if ((status != 0)); then
    printf 'stop-verify: %s failed (exit %d)\n' "$label" "$status" >&2
    failures+=("$label (exit $status)"$'\n'"$output")
  else
    printf 'stop-verify: %s passed\n' "$label" >&2
  fi
}

if ((${#go_files[@]} > 0)); then
  lint_base=$base
  [[ -n $lint_base ]] || lint_base=HEAD
  if command -v golangci-lint >/dev/null 2>&1; then
    run_check "golangci-lint run --new-from-rev=$lint_base" "$root" golangci-lint run --new-from-rev="$lint_base"
  else
    printf 'stop-verify: golangci-lint not found; skipping the lint check\n' >&2
    skipped=1
  fi
  if ((${#go_pkgs[@]} > 0)); then
    run_check "go test ${go_pkgs[*]}" "$root" go test "${go_pkgs[@]}"
  fi
  if ((dropped_dirs)); then
    run_check "go build ./..." "$root" go build ./...
  fi
fi

if ((${#go_files[@]} > 0 || web_relevant)); then
  if command -v go >/dev/null 2>&1; then
    run_check "go run ./backend/cmd/english-check" "$root" go run ./backend/cmd/english-check
  else
    printf 'stop-verify: go not found; skipping the English check\n' >&2
    skipped=1
  fi
fi

if ((web_relevant)); then
  if ! command -v npm >/dev/null 2>&1; then
    printf 'stop-verify: npm not found; skipping the web checks\n' >&2
    skipped=1
  elif [[ ! -d $root/web/node_modules ]]; then
    printf 'stop-verify: web/node_modules is missing; run npm ci in web/ to enable the web checks\n' >&2
    skipped=1
  else
    run_check "npm run lint" "$root/web" npm run lint
    run_check "npm run typecheck" "$root/web" npm run typecheck
    existing=()
    for rel in "${web_sources[@]}"; do
      [[ -e $root/web/$rel ]] && existing+=("$rel")
    done
    if ((${#existing[@]} > 0)); then
      run_check "vitest related ${existing[*]}" "$root/web" npx --no-install vitest related --passWithNoTests "${existing[@]}"
    fi
  fi
fi

if ((${#failures[@]} > 0)); then
  reason=""
  for failure in "${failures[@]}"; do
    if [[ -n $reason ]]; then
      reason+=$'\n\n'
    fi
    reason+=$failure
  done
  reason=${reason%$'\n'}
  if ((${#reason} > LIMIT)); then
    reason="...${reason: -LIMIT}"
  fi

  attempts=$((attempts + 1))
  if ((attempts > MAX_ATTEMPTS)) || [[ -z $attempts_file ]] || ! printf '%s\n' "$attempts" 2>/dev/null > "$attempts_file"; then
    printf '{"systemMessage":"stop-verify: lint or tests still fail; the agent stopped without a green run."}\n'
    exit 0
  fi
  if ((attempts == MAX_ATTEMPTS)); then
    reason+=$'\n\n'"This is the last automatic retry. If you cannot fix it, tell the user exactly which checks still fail and why; do not weaken a test or a lint rule to pass."
  fi

  if command -v python3 >/dev/null 2>&1; then
    REASON=$reason python3 -c 'import json, os; print(json.dumps({"decision": "block", "reason": os.environ["REASON"]}))'
  elif command -v jq >/dev/null 2>&1; then
    printf '%s' "$reason" | jq -Rsc '{decision: "block", reason: .}'
  else
    printf '{"decision":"block","reason":"'
    printf '%s' "$reason" | awk 'BEGIN { ORS = "" } NR > 1 { print "\\n" } { gsub(/\\/, "\\\\"); gsub(/"/, "\\\""); print }'
    printf '"}\n'
  fi
  exit 0
fi

if ((skipped == 0)) && [[ -n $cache_file && ${#hasher[@]} -gt 0 ]]; then
  if [[ -z $current_hash ]]; then
    current_hash=$(compute_cache_hash)
  fi
  mkdir -p -- "$(dirname -- "$cache_file")" 2>/dev/null || true
  printf '%s\n' "$current_hash" > "$cache_file" 2>/dev/null || true
fi

exit 0
