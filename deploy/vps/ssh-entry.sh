#!/usr/bin/env bash
# Forced command for the CI key. The authorized_keys line runs this script with
# `restrict`, so the key can do nothing but the two requests below:
#   deploy <40-hex sha>                  deploy that commit to production
#   deploy <40-hex sha> env              replace deploy/.env with stdin, then deploy
#   deploy-staging <40-hex sha>          deploy that commit to staging
#   deploy-staging <40-hex sha> env      replace deploy/.env.staging, then deploy it
# SSH_ORIGINAL_COMMAND is only split into words and compared, never evaluated.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
DEPLOY_DIR="$ROOT/deploy"
SHA_PATTERN='^[0-9a-f]{40}$'

usage() {
  echo "usage: deploy|deploy-staging <40-hex sha> [env]" >&2
  exit 64
}

# parse_request sets the global words array to the validated request tokens.
parse_request() {
  local command="${SSH_ORIGINAL_COMMAND:-}"
  [[ "$command" != *$'\n'* ]] || usage
  read -r -a words <<<"$command"
  (( ${#words[@]} == 2 || ${#words[@]} == 3 )) || usage
  [[ "${words[0]}" == "deploy" || "${words[0]}" == "deploy-staging" ]] || usage
  [[ "${words[1]}" =~ $SHA_PATTERN ]] || usage
  if (( ${#words[@]} == 3 )); then
    [[ "${words[2]}" == "env" ]] || usage
  fi
}

# write_env replaces deploy/.env atomically: the new content goes to a temporary
# file in the same directory at mode 600 and is renamed over the old one, so a
# dropped connection never leaves a partial or world-readable file.
# The umask is restored before returning: deploy.sh runs in this process, and a
# 077 umask there makes the checked-out configs unreadable by the containers.
write_env() {
  local target="$1" tmp old_umask
  old_umask="$(umask)"
  umask 077
  tmp="$(mktemp "$target.XXXXXX")"
  trap 'rm -f "$tmp"' EXIT
  cat >"$tmp"
  if ! grep -q '[^[:space:]]' "$tmp"; then
    echo "refusing to replace .env with empty input" >&2
    exit 65
  fi
  chmod 600 "$tmp"
  mv -f "$tmp" "$target"
  trap - EXIT
  umask "$old_umask"
}

parse_request
if [[ "${words[0]}" == "deploy-staging" ]]; then
  env_file="$DEPLOY_DIR/.env.staging"
  script="$DEPLOY_DIR/vps/deploy-staging.sh"
else
  env_file="$DEPLOY_DIR/.env"
  script="$DEPLOY_DIR/vps/deploy.sh"
fi
if (( ${#words[@]} == 3 )); then
  write_env "$env_file"
fi
exec "$script" "${words[1]}"
