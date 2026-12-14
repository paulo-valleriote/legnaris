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
if [[ -n "${GENEVAL_DATASET:-}" ]]; then
  IFS='|' read -r party_level threat <<< "$(node -e '
    const fs = require("fs");
    const cases = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
    const match = cases.find((testCase) => testCase.vars && testCase.vars.concept === process.argv[2]);
    const metadata = match && match.metadata ? match.metadata : {};
    const fields = [metadata.partyLevel, metadata.threat].map((value) => (value === undefined ? "" : String(value)));
    process.stdout.write(fields.join("|"));
  ' "$GENEVAL_DATASET" "$1")"
  if [[ -n "$party_level" ]]; then
    args+=(--party-level "$party_level")
  fi
  if [[ -n "$threat" ]]; then
    args+=(--threat "$threat")
  fi
fi
exec "$GENEVAL_BIN" "${args[@]}" "$1"
