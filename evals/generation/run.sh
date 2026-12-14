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
  printf 'LLM_API_KEY is not set. In GitHub Actions create the OPENROUTER_API_KEY secret; locally export LLM_API_KEY or add it to .env.\n' >&2
  exit 1
fi

work="$(mktemp -d "${TMPDIR:-/tmp}/legnaris-geneval.XXXXXX")"
cleanup() {
  rm -rf "$work"
}
trap cleanup EXIT

go build -trimpath -o "$work/geneval" ./backend/cmd/geneval

export GENEVAL_BIN="$work/geneval"
export EVAL_CHARACTER_BUILD="${EVAL_CHARACTER_BUILD:-1}"
export EVAL_MAX_COST_USD="${EVAL_MAX_COST_USD:-1.00}"
export EVAL_COMMIT="${EVAL_COMMIT:-$(git rev-parse HEAD)}"
artifact_dir="${EVAL_ARTIFACT_DIR:-$root/evals/generation/.artifacts}"
mkdir -p "$artifact_dir"

suites=()
if [[ -n "${1:-${EVAL_SUITE:-}}" ]]; then
  suites+=("${1:-${EVAL_SUITE:-}}")
else
  for dir in "$root"/evals/generation/suites/*/; do
    [[ -d "$dir" ]] || continue
    suites+=("$(basename "$dir")")
  done
fi
if [[ "${#suites[@]}" -eq 0 ]]; then
  printf 'no eval suites found under evals/generation/suites\n' >&2
  exit 1
fi

status=0
for suite in "${suites[@]}"; do
  suite_dir="$root/evals/generation/suites/$suite"
  if [[ ! -f "$suite_dir/suite.json" || ! -f "$suite_dir/dataset.json" ]]; then
    printf 'eval suite %q needs suite.json and dataset.json\n' "$suite" >&2
    status=1
    continue
  fi

  manifest="$(node -e 'const s = require(process.argv[1]); process.stdout.write([s.template_id, s.kind, s.assertion].join("\t"));' "$suite_dir/suite.json")"
  IFS=$'\t' read -r template_id kind assertion <<<"$manifest"
  if [[ -z "$template_id" || -z "$kind" || -z "$assertion" ]]; then
    printf 'eval suite %q has an incomplete manifest\n' "$suite" >&2
    status=1
    continue
  fi

  export GENEVAL_TEMPLATE="$template_id"
  export GENEVAL_KIND="$kind"
  export GENEVAL_DATASET="$suite_dir/dataset.json"
  export EVAL_COST_LEDGER="$work/cost-$suite.jsonl"
  export EVAL_TRACE_PATH="$work/trace-$suite.jsonl"

  info="$("$GENEVAL_BIN" --template "$template_id" --kind "$kind" -info)"
  assertion_path="$suite_dir/$assertion"
  config="$work/promptfooconfig-$suite.yaml"
  cat >"$config" <<YAML
description: Legnaris generation evals - $suite
prompts:
  - '{{concept}}'
providers:
  - id: 'exec: $root/evals/generation/exec-provider.sh'
    label: legnaris-generation-$suite
tests: file://$suite_dir/dataset.json
defaultTest:
  assert:
    - type: is-json
    - type: javascript
      value: file://$assertion_path
evaluateOptions:
  cache: false
  maxConcurrency: 1
  timeoutMs: 420000
YAML

  set +e
  PROMPTFOO_PASS_RATE_THRESHOLD=90 npx --yes promptfoo@0.126.0 eval \
    -c "$config" \
    --no-cache --no-progress-bar --no-write --no-share -j 1 \
    -o "$work/results-$suite.json"
  eval_status=$?
  set -e

  printf '\n### Eval suite: %s (%s, %s)\n' "$suite" "$template_id" "$kind"
  report_path="$artifact_dir/report-$suite.md"
  set +e
  node evals/generation/report.mjs "$work/results-$suite.json" "$EVAL_COST_LEDGER" "$info" "$EVAL_MAX_COST_USD" "$EVAL_TRACE_PATH" "$artifact_dir/report-$suite.json" >"$report_path"
  report_status=$?
  set -e
  cat "$report_path"
  cp "$work/results-$suite.json" "$artifact_dir/results-$suite.json" 2>/dev/null || true
  cp "$EVAL_TRACE_PATH" "$artifact_dir/trace-$suite.jsonl" 2>/dev/null || true
  cp "$EVAL_COST_LEDGER" "$artifact_dir/cost-$suite.jsonl" 2>/dev/null || true
  cp "$EVAL_COST_LEDGER.blocked" "$artifact_dir/cost-$suite.jsonl.blocked" 2>/dev/null || true

  if [[ "$eval_status" -ne 0 || "$report_status" -ne 0 ]]; then
    status=1
  fi
done

exit "$status"
