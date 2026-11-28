#!/usr/bin/env bash
# Deploys one commit to the staging stack on the same VPS. Run by the staging
# CD workflow over the restricted SSH channel:
#   deploy/vps/deploy-staging.sh <40-hex commit sha>
#
# Staging lives in its own checkout (STAGING_ROOT, default "<prod root>-staging")
# and compose project `legnaris-staging`, with its environment file kept beside
# production's as deploy/.env.staging (mode 600, written by ssh-entry.sh).
# Unlike production the commit need not be on main: staging exists to try a
# pull request before it merges. There is no rollback: a failed staging deploy
# only leaves staging down, and the next labelled push replaces it.
set -euo pipefail

SHA="${1:-}"
if [[ ! "$SHA" =~ ^[0-9a-f]{40}$ ]]; then
  echo "usage: deploy-staging.sh <40-hex commit sha>" >&2
  exit 64
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
STAGING_ROOT="${STAGING_ROOT:-$ROOT-staging}"
ENV_FILE="$ROOT/deploy/.env.staging"
# Containers read the mounted configs as their own non-root users.
umask 022

if [[ ! -f "$ENV_FILE" ]]; then
  echo "missing $ENV_FILE: deploy with the env request first" >&2
  exit 65
fi

if [[ ! -d "$STAGING_ROOT/.git" ]]; then
  git clone --quiet --no-checkout "$(git -C "$ROOT" remote get-url origin)" "$STAGING_ROOT"
fi
cd "$STAGING_ROOT"

compose() {
  IMAGE_TAG="sha-$SHA" docker compose -p legnaris-staging \
    --project-directory "$STAGING_ROOT/deploy" --env-file "$ENV_FILE" \
    -f "$STAGING_ROOT/deploy/docker-compose.yml" \
    -f "$STAGING_ROOT/deploy/docker-compose.vps.yml" \
    -f "$STAGING_ROOT/deploy/docker-compose.staging.yml" "$@"
}

git fetch --quiet --depth 1 origin "$SHA"
git checkout --quiet --detach "$SHA"
git ls-files -z deploy | xargs -0 -r chmod a+rX

if [[ ! -f deploy/docker-compose.staging.yml ]]; then
  echo "$SHA has no deploy/docker-compose.staging.yml; rebase it on main" >&2
  exit 66
fi

# The production project creates the shared network; creating it here would
# leave it without compose's labels and break the next production deploy.
if ! docker network inspect legnaris-staging-edge >/dev/null 2>&1; then
  echo "network legnaris-staging-edge is missing: deploy production first" >&2
  exit 67
fi

compose pull
if ! compose up -d --remove-orphans --wait --wait-timeout 180; then
  echo "staging deploy of $SHA failed; inspect: docker compose -p legnaris-staging ps" >&2
  exit 1
fi
echo "$SHA" >"$STAGING_ROOT/deploy/.deployed_sha"
docker image prune -f >/dev/null
echo "deployed $SHA to staging"
