#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$root"

if [[ -z "${LLM_API_KEY:-}" && -f .env ]]; then
  set -a
  . ./.env
  set +a
fi
if [[ -z "${LLM_API_KEY:-}" ]]; then
  printf 'LLM_API_KEY is not set. Export it or add it to .env before running the repetition baseline.\n' >&2
  exit 1
fi
if [[ "${REPETITION_BASELINE_CONFIRM:-}" != "1" ]]; then
  printf 'set REPETITION_BASELINE_CONFIRM=1 to run the paid repetition baseline.\n' >&2
  exit 1
fi
if [[ -n "$(git status --porcelain)" ]]; then
  printf 'the working tree is dirty; commit or stash before recording a baseline.\n' >&2
  exit 1
fi

if [[ -n "${REPETITION_BASELINE_RESUME_DIR:-}" ]]; then
  work="$REPETITION_BASELINE_RESUME_DIR"
  round1="$work/round-1"
  round2="$work/round-2"
  export REPETITION_RESUME=1
else
  stamp="$(date -u +%Y%m%dT%H%M%SZ)"
  work="$root/evals/generation/.artifacts/repetition-baseline-$stamp"
  round1="$work/round-1"
  round2="$work/round-2"
fi
mkdir -p "$round1" "$round2"

export REPETITION_BLOCKS=all
export REPETITION_MAX_COST_USD="${REPETITION_MAX_COST_USD:-1.00}"

REPETITION_ARTIFACT_DIR="$round1" ./evals/generation/repetition.sh
REPETITION_ARTIFACT_DIR="$round2" ./evals/generation/repetition.sh

output="${REPETITION_BASELINE_OUTPUT:-$root/evals/generation/baselines/repetition}"
node evals/generation/repetition-baseline.mjs "$round1" "$round2" "$output"
printf '\nRepetition baseline written to %s\n' "$output"
