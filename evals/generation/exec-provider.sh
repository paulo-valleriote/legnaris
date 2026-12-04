#!/usr/bin/env bash
set -euo pipefail

if [[ -z "${GENEVAL_BIN:-}" ]]; then
  printf 'GENEVAL_BIN is not set\n' >&2
  exit 2
fi
if [[ $# -lt 1 ]]; then
  printf 'a concept argument is required\n' >&2
  exit 2
fi

args=()
if [[ -n "${GENEVAL_TEMPLATE:-}" ]]; then
  args+=(--template "$GENEVAL_TEMPLATE")
fi
if [[ -n "${GENEVAL_KIND:-}" ]]; then
  args+=(--kind "$GENEVAL_KIND")
fi
exec "$GENEVAL_BIN" "${args[@]}" "$1"
