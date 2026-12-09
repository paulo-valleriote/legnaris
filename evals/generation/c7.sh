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
  printf 'LLM_API_KEY is not set. Export it or add it to .env before running C7.\n' >&2
  exit 1
fi
if [[ "${C7_CONFIRM:-}" != "1" ]]; then
  printf 'set C7_CONFIRM=1 after the paid round is authorized.\n' >&2
  exit 1
fi

cap="${C7_MAX_COST_USD:-0.40}"
control="${C7_CONTROL:-1}"
work="${C7_ARTIFACT_DIR:-$root/evals/generation/.artifacts/c7-$(date -u +%Y%m%dT%H%M%SZ)}"
if ! node -e 'const cap = Number(process.argv[1]); process.exit(Number.isFinite(cap) && cap > 0 ? 0 : 1)' "$cap"; then
  printf 'C7_MAX_COST_USD must be a positive number, got %s\n' "$cap" >&2
  exit 1
fi
if [[ "$control" != "0" && "$control" != "1" ]]; then
  printf 'C7_CONTROL must be 0 or 1, got %s\n' "$control" >&2
  exit 1
fi
suites=(fifth_character_v1 fifth_stat_block_v1 fifth_enemy_v1)
blocks=(character npc enemy)
if [[ -n "${C7_SUITES:-}" ]]; then
  IFS=',' read -r -a suites <<<"$C7_SUITES"
fi
if [[ -n "${C7_BLOCKS:-}" ]]; then
  IFS=',' read -r -a blocks <<<"$C7_BLOCKS"
fi
mkdir -p "$work"

total_spend() {
  local spend
  spend="$(node evals/generation/spend.mjs "$work")"
  node -e 'process.stdout.write(String(JSON.parse(process.argv[1]).total))' "$spend"
}

unknown_spend() {
  local spend
  spend="$(node evals/generation/spend.mjs "$work")"
  node -e 'process.stdout.write(String(JSON.parse(process.argv[1]).unknown))' "$spend"
}

remaining() {
  node -e 'const cap = Number(process.argv[1]); const total = Number(process.argv[2]); process.stdout.write(Math.max(0, cap - total).toFixed(6))' "$cap" "$(total_spend)"
}

write_summary() {
  local status="$1"
  node -e '
const fs = require("node:fs");
const [path, cap, total, unknown, status, control] = process.argv.slice(1);
fs.writeFileSync(path, `${JSON.stringify({ schema_version: 1, cap_usd: Number(cap), total_usd: Number(total), unknown: Number(unknown), status, control: control === "1" }, null, 2)}\n`);
' "$work/c7-summary.json" "$cap" "$(total_spend)" "$(unknown_spend)" "$status" "$control"
}

stop_if_capped() {
  local total unknown rem
  total="$(total_spend)"
  unknown="$(unknown_spend)"
  if [[ "$unknown" != "0" ]]; then
    printf 'c7: the spend ledger has unknown costs; stopping at US$ %s\n' "$total" >&2
    write_summary unknown-cost
    exit 1
  fi
  if node -e 'process.exit(Number(process.argv[1]) >= Number(process.argv[2]) ? 0 : 1)' "$total" "$cap"; then
    printf 'c7: cap US$ %s reached at US$ %s; stopping\n' "$cap" "$total" >&2
    write_summary capped
    exit 1
  fi
  rem="$(node -e 'process.stdout.write(Math.max(0, Number(process.argv[1]) - Number(process.argv[2])).toFixed(6))' "$cap" "$total")"
  if node -e 'process.exit(Number(process.argv[1]) < 0.005 ? 0 : 1)' "$rem"; then
    printf 'c7: only US$ %s left under the cap; stopping\n' "$rem" >&2
    write_summary capped
    exit 1
  fi
}

run_standard() {
  local pass="$1"
  local suite rem
  mkdir -p "$work/$pass/standard"
  for suite in "${suites[@]}"; do
    stop_if_capped
    rem="$(remaining)"
    if ! EVAL_MAX_COST_USD="$rem" EVAL_ARTIFACT_DIR="$work/$pass/standard" ./evals/generation/run.sh "$suite"; then
      stop_if_capped
      write_summary stage-failed
      exit 1
    fi
    stop_if_capped
  done
}

run_repetition() {
  local pass="$1"
  local block rem
  for block in "${blocks[@]}"; do
    stop_if_capped
    rem="$(remaining)"
    if ! REPETITION_BLOCKS="$block" REPETITION_MAX_COST_USD="$rem" REPETITION_ARTIFACT_DIR="$work/$pass/repetition-$block" ./evals/generation/repetition.sh; then
      stop_if_capped
      write_summary stage-failed
      exit 1
    fi
    stop_if_capped
  done
}

run_judge() {
  local pass="$1"
  local suite split info cases rem
  mkdir -p "$work/$pass/judge"
  for suite in "${suites[@]}"; do
    for split in tuning reserved; do
      info="$(node evals/generation/judge/run.mjs --info --split "$split" --suite "$suite" 2>/dev/null || true)"
      cases="$(node -e 'try { process.stdout.write(String(JSON.parse(process.argv[1]).cases)) } catch { process.stdout.write("0") }' "$info")"
      if [[ "$cases" == "0" ]]; then
        continue
      fi
      stop_if_capped
      rem="$(remaining)"
      if ! node evals/generation/judge/run.mjs \
        --suite "$suite" --split "$split" --iteration 1 \
        --rubric ./rubric-v3.md --prompt ./prompt-v3.md \
        --output "$work/$pass/judge/$suite-$split.jsonl" \
        --ledger "$work/$pass/judge/cost-$suite-$split.jsonl" \
        --cap "$rem"; then
        stop_if_capped
        write_summary stage-failed
        exit 1
      fi
      stop_if_capped
    done
  done
}

if [[ "${C7_SKIP_JUDGE:-0}" == "1" ]]; then
  run_judge() { :; }
fi
if [[ "${C7_SKIP_REPETITION:-0}" == "1" ]]; then
  run_repetition() { :; }
fi

run_pass() {
  local pass="$1"
  local with_judge="$2"
  run_standard "$pass"
  run_repetition "$pass"
  if [[ "$with_judge" == "1" ]]; then
    run_judge "$pass"
  fi
}

printf 'c7: cap US$ %s, control %s, artifacts %s\n' "$cap" "$control" "$work"
run_pass candidate 1
if [[ "$control" == "1" ]]; then
  run_pass control 0
fi
final_total="$(total_spend)"
if node -e 'process.exit(Number(process.argv[1]) > Number(process.argv[2]) ? 0 : 1)' "$final_total" "$cap"; then
  printf 'c7: spent US$ %s above the cap US$ %s\n' "$final_total" "$cap" >&2
  write_summary over-cap
  exit 1
fi
write_summary complete
printf 'c7: complete at US$ %s of US$ %s; artifacts %s\n' "$final_total" "$cap" "$work"
