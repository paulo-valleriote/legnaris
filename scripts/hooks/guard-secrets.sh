#!/usr/bin/env bash
# Claude Code PreToolUse guard for Bash. Reads the hook payload on stdin and
# denies commands that print .env or expand OPENCODE_PR into output, so a
# secret never reaches the transcript. Exit 2 blocks the tool call and shows
# stderr to the agent. It catches accidents, not intent: an interpreter that
# opens the file itself gets through. The Read deny rules in
# .claude/settings.json and the Bash sandbox are the enforcement layer.
set -euo pipefail

readonly SANCTIONED="Read OPENCODE_PR only into an Authorization header or a push URL, never into output."

readonly READER_COMMANDS=" cat bat batcat less more head tail nl tac xxd od strings grep rg egrep fgrep awk sed cut base64 sort uniq wc file "
readonly WRAPPER_COMMANDS=" sudo doas command nohup exec time env bash sh zsh dash eval xargs "

deny() {
  printf 'guard-secrets: %s\n' "$1" >&2
  printf 'guard-secrets: %s\n' "$SANCTIONED" >&2
  exit 2
}

is_listed() {
  local list=$1 word=$2
  [[ $list == *" $word "* ]]
}

is_reader() {
  is_listed "$READER_COMMANDS" "$1"
}

is_wrapper() {
  is_listed "$WRAPPER_COMMANDS" "$1"
}

is_dotenv_file() {
  local base=${1##*/}
  case $base in
    .env) return 0 ;;
    .env.example | .env.sample | .env.template | .env.dist | .env.defaults) return 1 ;;
    .env.*) return 0 ;;
    .*[*?[]*)
      # shellcheck disable=SC2053
      [[ .env == $base || .env.local == $base ]] && return 0
      ;;
  esac
  return 1
}

is_dotenv_glob() {
  local base=${1##*/}
  case $base in
    .env.example | .env.sample | .env.template | .env.dist | .env.defaults) return 1 ;;
    .env | .env.* | .env\* | .env\?) return 0 ;;
  esac
  return 1
}

has_count_flag() {
  local word
  for word in "$@"; do
    case $word in
      --count | --count=*) return 0 ;;
    esac
    if [[ $word =~ ^-[A-Za-z]*c[A-Za-z]*$ ]]; then
      return 0
    fi
  done
  return 1
}

counts_matches_only() {
  case $1 in
    grep | egrep | fgrep | rg) return 0 ;;
  esac
  return 1
}

check_copy_sources() {
  local -a operands=()
  local word target_dir=0 after_flags=0 skip_next=0
  for word in "$@"; do
    if ((skip_next)); then
      skip_next=0
      continue
    fi
    if ((after_flags == 0)); then
      case $word in
        --)
          after_flags=1
          continue
          ;;
        -t | --target-directory)
          target_dir=1
          skip_next=1
          continue
          ;;
        --target-directory=*)
          target_dir=1
          continue
          ;;
        -*)
          continue
          ;;
      esac
    fi
    operands+=("$word")
  done

  local -a sources=()
  if ((target_dir)); then
    sources=("${operands[@]}")
  elif ((${#operands[@]} >= 2)); then
    sources=("${operands[@]:0:${#operands[@]}-1}")
  fi
  for word in "${sources[@]}"; do
    if is_dotenv_file "$word"; then
      deny "refusing to copy $word: it holds live secrets"
    fi
  done
}

segment_is_sanctioned() {
  local segment=$1 occurrences
  occurrences=$(printf '%s' "$segment" | grep -o 'OPENCODE_PR' | wc -l | tr -d ' ')
  [[ $occurrences == 1 ]] || return 1
  if [[ $segment =~ (-H|--header)[[:space:]]+[\"\']?[^\"\']*[Aa]uthorization[^\"\']*OPENCODE_PR ]]; then
    return 0
  fi
  if [[ $segment =~ ://[^[:space:]]*OPENCODE_PR[^[:space:]]*@ ]]; then
    return 0
  fi
  return 1
}

split_segments() {
  printf '%s\n' "$1" | sed -E 's/(\|\||&&|[;|])/\n/g'
}

unquote() {
  local word=$1
  word=${word//\"/}
  word=${word//\'/}
  printf '%s' "$word"
}

check_input_redirect() {
  local rest=$1 word
  local -r pattern='(^|[^<])<[[:space:]]*([^[:space:]<>&]+)(.*)$'
  while [[ $rest =~ $pattern ]]; do
    rest=${BASH_REMATCH[3]}
    word=$(unquote "${BASH_REMATCH[2]}")
    if is_dotenv_file "$word"; then
      deny "refusing to redirect $word into a command: it holds live secrets"
    fi
  done
}

check_nested_reader() {
  local -a words
  local word cmd="" dotenv=""
  read -r -a words <<< "$1"
  for word in "${words[@]}"; do
    word=$(unquote "$word")
    if [[ -z $cmd ]]; then
      [[ $word =~ ^[A-Za-z_][A-Za-z0-9_]*= ]] && continue
      cmd=${word##*/}
    elif [[ -z $dotenv ]] && is_dotenv_file "$word"; then
      dotenv=$word
    fi
  done
  if [[ -z $dotenv ]] || ! is_reader "$cmd"; then
    return 0
  fi
  if counts_matches_only "$cmd" && has_count_flag "${words[@]}"; then
    return 0
  fi
  deny "refusing to read $dotenv: it holds live secrets"
}

check_environment_dump() {
  local -a words=()
  local word
  for word in "$@"; do
    word=$(unquote "$word")
    if [[ $word =~ ^[A-Za-z_][A-Za-z0-9_]*= ]]; then
      continue
    fi
    words+=("$word")
  done
  ((${#words[@]} > 0)) || return 0

  local command=${words[0]##*/}
  local length=${#words[@]}
  case $command in
    set | printenv)
      if ((length == 1)); then
        deny "refusing to dump the whole environment through $command"
      fi
      ;;
    env)
      local index=1 nested
      while ((index < length)) && [[ ${words[index]} == -* || ${words[index]} =~ ^[A-Za-z_][A-Za-z0-9_]*= ]]; do
        index=$((index + 1))
      done
      if ((index == length)); then
        deny "refusing to dump the whole environment through env"
      fi
      nested=${words[index]##*/}
      if ((index == length - 1)) && [[ $nested == printenv || $nested == set ]]; then
        deny "refusing to dump the whole environment through env $nested"
      fi
      ;;
  esac
}

check_segment() {
  local segment=$1 final=$2
  local -a words
  read -r -a words <<< "$segment"

  if ((${#words[@]} > 0)) && ((final)); then
    check_environment_dump "${words[@]}"
  fi

  local index=0 word cmd="" wrapped=0
  while ((index < ${#words[@]})); do
    word=$(unquote "${words[index]}")
    index=$((index + 1))
    if [[ $word =~ ^[A-Za-z_][A-Za-z0-9_]*= ]]; then
      continue
    fi
    if [[ $word == -* ]]; then
      continue
    fi
    if is_wrapper "${word##*/}"; then
      wrapped=1
      continue
    fi
    cmd=${word##*/}
    break
  done

  local -a args=()
  local dotenv=""
  while ((index < ${#words[@]})); do
    word=$(unquote "${words[index]}")
    index=$((index + 1))
    args+=("$word")
    if [[ -z $dotenv ]] && is_dotenv_file "$word"; then
      dotenv=$word
    fi
  done

  if [[ -n $dotenv && -n $cmd ]] && is_reader "$cmd"; then
    if counts_matches_only "$cmd" && ((${#args[@]} > 0)) && has_count_flag "${args[@]}"; then
      :
    else
      deny "refusing to read $dotenv: it holds live secrets"
    fi
  fi

  if [[ $cmd == source || $cmd == . ]]; then
    for word in "${args[@]}"; do
      if is_dotenv_file "$word"; then
        deny "refusing to source $word: it holds live secrets"
      fi
    done
  fi

  if [[ $cmd == cp ]]; then
    check_copy_sources "${args[@]}"
  fi

  if ((wrapped)); then
    local candidate=""
    for word in "${words[@]}"; do
      word=$(unquote "$word")
      if [[ -z $candidate ]] && is_reader "${word##*/}"; then
        candidate=${word##*/}
      fi
      if [[ -z $dotenv ]] && is_dotenv_file "$word"; then
        dotenv=$word
      fi
    done
    if [[ -n $candidate && -n $dotenv ]]; then
      if counts_matches_only "$candidate" && has_count_flag "${words[@]}"; then
        :
      else
        deny "refusing to read $dotenv: it holds live secrets"
      fi
    fi
  fi

  if [[ $segment == *OPENCODE_PR* ]] && ! segment_is_sanctioned "$segment"; then
    deny "refusing to expand OPENCODE_PR outside the sanctioned header or push URL"
  fi
}

encoder=""
if command -v python3 >/dev/null 2>&1; then
  encoder=python3
elif command -v jq >/dev/null 2>&1; then
  encoder=jq
else
  echo "guard-secrets: neither python3 nor jq is available; skipping the secret guard" >&2
  exit 0
fi

json_field() {
  local key=$1
  if [[ $encoder == python3 ]]; then
    printf '%s' "$payload" | python3 -c 'import json, sys
try:
    data = json.load(sys.stdin)
except Exception:
    raise SystemExit(0)
value = data
for part in sys.argv[1].split("."):
    if not isinstance(value, dict):
        raise SystemExit(0)
    value = value.get(part)
if isinstance(value, str):
    sys.stdout.write(value)' "$key" || true
    return
  fi
  printf '%s' "$payload" | jq -r --arg key "$key" \
    'try getpath($key | split(".")) catch null | if type == "string" then . else "" end' \
    2>/dev/null || true
}

payload=$(cat)
[[ -n ${payload//[[:space:]]/} ]] || exit 0

tool=$(json_field tool_name)
tool=${tool,,}

case $tool in
  read)
    target=$(json_field tool_input.file_path)
    if [[ -n $target ]] && is_dotenv_file "$target"; then
      deny "refusing to read $target: it holds live secrets"
    fi
    exit 0
    ;;
  grep)
    target=$(json_field tool_input.path)
    if [[ -n $target ]] && is_dotenv_file "$target"; then
      deny "refusing to search $target: it holds live secrets"
    fi
    target=$(json_field tool_input.glob)
    if [[ -n $target ]] && is_dotenv_glob "$target"; then
      deny "refusing to search $target: it holds live secrets"
    fi
    exit 0
    ;;
  bash | "") ;;
  *) exit 0 ;;
esac

cmd=$(json_field tool_input.command)
[[ -n ${cmd//[[:space:]]/} ]] || exit 0

segments=()
while IFS= read -r segment; do
  [[ -n ${segment//[[:space:]]/} ]] || continue
  segments+=("$segment")
done < <(split_segments "$cmd")

for segment in "${segments[@]}"; do
  check_input_redirect "$segment"
  while IFS= read -r nested; do
    [[ -n ${nested//[[:space:]]/} ]] || continue
    check_input_redirect "$nested"
    check_nested_reader "$nested"
  done < <(printf '%s\n' "$segment" | sed -E 's/[()`]/\n/g')
done

for index in "${!segments[@]}"; do
  if ((index == ${#segments[@]} - 1)); then
    check_segment "${segments[index]}" 1
  else
    check_segment "${segments[index]}" 0
  fi
done

exit 0
