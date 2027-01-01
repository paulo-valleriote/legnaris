#!/usr/bin/env bash
# Verifies that the app, web and rabbitmq images published for a commit exist in
# GHCR, so the VPS is never asked to pull an image the Images workflow did not
# build and scan. Packages are public, so no registry login is needed. Each image
# is tried IMAGE_CHECK_ATTEMPTS times, IMAGE_CHECK_INTERVAL seconds apart, each
# try capped at IMAGE_CHECK_TIMEOUT seconds.
set -euo pipefail

SHA="${1:-}"
if [[ ! "$SHA" =~ ^[0-9a-f]{40}$ ]]; then
  echo "usage: check-images.sh <40-hex sha>" >&2
  exit 64
fi

OWNER="${IMAGE_OWNER-paulo-valleriote}"
if [[ ! "$OWNER" =~ ^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?$ ]]; then
  echo "usage: IMAGE_OWNER must be a GitHub owner name" >&2
  exit 64
fi
ATTEMPTS="${IMAGE_CHECK_ATTEMPTS-5}"
INTERVAL="${IMAGE_CHECK_INTERVAL-10}"
TIMEOUT="${IMAGE_CHECK_TIMEOUT-30}"
if [[ ! "$ATTEMPTS" =~ ^[1-9][0-9]*$ || ! "$INTERVAL" =~ ^[0-9]+$ || ! "$TIMEOUT" =~ ^[1-9][0-9]*$ ]]; then
  echo "usage: IMAGE_CHECK_ATTEMPTS and IMAGE_CHECK_TIMEOUT must be positive integers, IMAGE_CHECK_INTERVAL a non-negative one" >&2
  exit 64
fi

missing=()
for name in app web rabbitmq; do
  image="ghcr.io/${OWNER}/legnaris-${name}:sha-${SHA}"
  for ((attempt = 1; attempt <= ATTEMPTS; attempt++)); do
    if error="$(timeout "$TIMEOUT" docker manifest inspect "$image" 2>&1 >/dev/null)"; then
      continue 2
    else
      status=$?
    fi
    if (( status == 124 )); then
      error="timed out after ${TIMEOUT}s"
    fi
    error="${error:-docker exited with status $status}"
    echo "attempt $attempt/$ATTEMPTS failed for $image: $error" >&2
    if (( attempt < ATTEMPTS )); then
      sleep "$INTERVAL"
    fi
  done
  missing+=("$image (last error: $error)")
done

if (( ${#missing[@]} > 0 )); then
  printf 'missing image: %s\n' "${missing[@]}" >&2
  exit 1
fi
echo "all images present for $SHA"
