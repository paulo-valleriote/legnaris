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
  printf 'LLM_API_KEY is not set. Export it or add it to .env before running the repetition eval.\n' >&2
  exit 1
fi

manifest="${REPETITION_MANIFEST:-$root/evals/generation/repetition/cases.json}"
if [[ ! -f "$manifest" ]]; then
  printf 'repetition manifest is missing: %s\n' "$manifest" >&2
  exit 1
fi

work="${REPETITION_ARTIFACT_DIR:-$root/evals/generation/.artifacts/repetition-$(date -u +%Y%m%dT%H%M%SZ)}"
mkdir -p "$work/samples"
cap="${REPETITION_MAX_COST_USD:-1.00}"
blocks="${REPETITION_BLOCKS:-all}"
export EVAL_CHARACTER_BUILD="${EVAL_CHARACTER_BUILD:-1}"
no_seed="${REPETITION_NO_SEED:-0}"

bin="$work/geneval"
go build -trimpath -o "$bin" ./backend/cmd/geneval

rows="$(mktemp "${TMPDIR:-/tmp}/legnaris-repetition.XXXXXX")"
cleanup() {
  rm -f "$rows"
}
trap cleanup EXIT

node -e '
const fs = require("node:fs");
const manifest = JSON.parse(fs.readFileSync(process.argv[1], "utf8"));
const selected = new Set(String(process.argv[2] || "all").split(",").map((value) => value.trim()).filter(Boolean));
for (const block of manifest.blocks || []) {
  if (!selected.has("all") && !selected.has(block.id)) {
    continue;
  }
  for (const concept of block.concepts || []) {
    process.stdout.write([block.id, block.template_id, block.kind, concept.id, concept.concept, block.samples].join("\t") + "\n");
  }
}
' "$manifest" "$blocks" >"$rows"

export EVAL_COMMIT="${EVAL_COMMIT:-$(git rev-parse HEAD)}"

while IFS=$'\t' read -r block template kind id concept samples; do
  if [[ -z "$block" ]]; then
    continue
  fi
  sample_dir="$work/samples/$block/$id"
  mkdir -p "$sample_dir"
  ledger="$work/cost-$block.jsonl"
  info="$work/info-$block.json"
  if [[ ! -f "$info" ]]; then
    "$bin" --template "$template" --kind "$kind" -info >"$info"
  fi
  for ((sample = 1; sample <= samples; sample++)); do
    output="$(printf '%s/sample-%02d.json' "$sample_dir" "$sample")"
    seed_file="$(printf '%s/sample-%02d.seed' "$sample_dir" "$sample")"
    if [[ "${REPETITION_RESUME:-0}" == "1" && -s "$output" ]]; then
      rm -f "$output.error"
      continue
    fi
    seed_args=()
    if [[ "$no_seed" != "1" ]]; then
      seed="$(od -An -N4 -tu4 /dev/urandom | tr -d ' \n')"
      printf '%s\n' "$seed" >"$seed_file"
      seed_args=(--seed "$seed")
    fi
    if EVAL_COST_LEDGER="$ledger" EVAL_MAX_COST_USD="$cap" "$bin" --template "$template" --kind "$kind" "${seed_args[@]}" "$concept" >"$output" 2>"$output.error"; then
      rm -f "$output.error"
    else
      rm -f "$output"
    fi
    if [[ -f "$ledger.blocked" ]]; then
      printf 'cost cap reached for block %s: %s\n' "$block" "$(cat "$ledger.blocked")" >&2
      break
    fi
  done
done <"$rows"

set +e
node evals/generation/repetition.mjs "$manifest" "$work/samples" "$work" "$blocks" "$cap"
status=$?
set -e
printf '\nRepetition artifacts: %s\n' "$work"
exit "$status"
