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
export LLM_REASONING_EFFORT="${LLM_REASONING_EFFORT:-none}"
if [[ "${C7_CONFIRM:-}" != "1" ]]; then
  printf 'set C7_CONFIRM=1 after the paid round is authorized.\n' >&2
  exit 1
fi

cap="${C7_MAX_COST_USD:-0.60}"
control="${C7_CONTROL:-1}"
cost_scope="${C7_COST_SCOPE:-total}"
if [[ "$cost_scope" != "total" && "$cost_scope" != "standard" ]]; then
  printf 'C7_COST_SCOPE must be total or standard, got %s\n' "$cost_scope" >&2
  exit 1
fi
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

control_root="${C7_CONTROL_ROOT:-}"
control_cleanup=0
control_commit="none"
control_run=""
if [[ "$control" == "1" ]]; then
  if [[ -z "$control_root" ]]; then
    if ! git fetch origin main --quiet; then
      printf 'c7: cannot fetch origin/main for the control\n' >&2
      exit 1
    fi
    control_root="$(mktemp -d "${TMPDIR:-/tmp}/legnaris-c7-control.XXXXXX")"
    rmdir "$control_root"
    if ! git worktree add --detach "$control_root" origin/main >/dev/null; then
      printf 'c7: cannot create the control worktree from origin/main\n' >&2
      exit 1
    fi
    control_cleanup=1
  fi
  if ! control_commit="$(git -C "$control_root" rev-parse HEAD 2>/dev/null)"; then
    printf 'c7: cannot read the control commit from %s\n' "$control_root" >&2
    exit 1
  fi
  control_run="$control_root/evals/generation/run.sh.c7"
  cp "$root/evals/generation/repetition.sh" "$control_root/evals/generation/repetition.sh"
  cp "$root/evals/generation/repetition.mjs" "$control_root/evals/generation/repetition.mjs"
  # Freeze the eval inputs: control runs the same datasets and assertions as the candidate, not main's older copies.
  cp -R "$root/evals/generation/suites/." "$control_root/evals/generation/suites/"
  cp -R "$root/evals/generation/assertions/." "$control_root/evals/generation/assertions/"
  cp "$control_root/evals/generation/run.sh" "$control_run"
  python3 - "$control_run" <<'PY'
import sys
path = sys.argv[1]
text = open(path).read()
needle = '  info="$("$GENEVAL_BIN" --template "$template_id" --kind "$kind" -info)"\n'
if needle not in text:
    raise SystemExit('control run.sh: info line not found')
text = text.replace(needle, needle + '  printf \'%s\\n\' "$info" >"$artifact_dir/info-$suite.json"\n')
needle = '  cp "$EVAL_TRACE_PATH" "$artifact_dir/trace-$suite.jsonl" 2>/dev/null || true\n'
if needle not in text:
    raise SystemExit('control run.sh: trace copy line not found')
text = text.replace(needle, needle + '  cp "$EVAL_COST_LEDGER" "$artifact_dir/cost-$suite.jsonl" 2>/dev/null || true\n  cp "$EVAL_COST_LEDGER.blocked" "$artifact_dir/cost-$suite.jsonl.blocked" 2>/dev/null || true\n')
open(path, 'w').write(text)
PY
fi
cleanup() {
  if [[ -n "$control_run" && -f "$control_run" ]]; then
    rm -f "$control_run"
  fi
  if [[ "$control_cleanup" == "1" ]]; then
    git worktree remove --force "$control_root" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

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

write_spend() {
  local status="$1"
  node -e '
const fs = require("node:fs");
const [path, cap, total, unknown, status, control] = process.argv.slice(1);
fs.writeFileSync(path, `${JSON.stringify({ schema_version: 1, cap_usd: Number(cap), total_usd: Number(total), unknown: Number(unknown), status, control: control === "1" }, null, 2)}\n`);
' "$work/c7-spend.json" "$cap" "$(total_spend)" "$(unknown_spend)" "$status" "$control"
}

stop_if_capped() {
  local total unknown rem
  total="$(total_spend)"
  unknown="$(unknown_spend)"
  if [[ "$unknown" != "0" ]]; then
    printf 'c7: the spend ledger has unknown costs; stopping at US$ %s\n' "$total" >&2
    write_spend unknown-cost
    exit 1
  fi
  if node -e 'process.exit(Number(process.argv[1]) >= Number(process.argv[2]) ? 0 : 1)' "$total" "$cap"; then
    printf 'c7: cap US$ %s reached at US$ %s; stopping\n' "$cap" "$total" >&2
    write_spend capped
    exit 1
  fi
  rem="$(node -e 'process.stdout.write(Math.max(0, Number(process.argv[1]) - Number(process.argv[2])).toFixed(6))' "$cap" "$total")"
  if node -e 'process.exit(Number(process.argv[1]) < 0.005 ? 0 : 1)' "$rem"; then
    printf 'c7: only US$ %s left under the cap; stopping\n' "$rem" >&2
    write_spend capped
    exit 1
  fi
}

stop_if_blocked() {
  local file="$1"
  if [[ -f "$file" ]] && grep -qi 'unknown' "$file"; then
    write_spend unknown-cost
    exit 1
  fi
  stop_if_capped
  write_spend capped
  exit 1
}

run_standard() {
  local pass="$1"
  local suite rem stage_root
  local build=1
  if [[ "$pass" == "control" ]]; then
    stage_root="$control_root"
    build=0
  else
    stage_root="$root"
  fi
  mkdir -p "$work/$pass/standard"
  for suite in "${suites[@]}"; do
    stop_if_capped
    rem="$(remaining)"
    local run_script="evals/generation/run.sh"
    if [[ "$pass" == "control" ]]; then
      run_script="evals/generation/run.sh.c7"
    fi
    if ! (cd "$stage_root" && EVAL_CHARACTER_BUILD="$build" EVAL_MAX_COST_USD="$rem" EVAL_ARTIFACT_DIR="$work/$pass/standard" bash "$run_script" "$suite"); then
      if [[ -f "$work/$pass/standard/cost-$suite.jsonl.blocked" ]]; then
        stop_if_blocked "$work/$pass/standard/cost-$suite.jsonl.blocked"
      fi
      if [[ ! -f "$work/$pass/standard/results-$suite.json" || ! -f "$work/$pass/standard/trace-$suite.jsonl" ]]; then
        write_spend stage-failed
        exit 1
      fi
    fi
    stop_if_capped
  done
}

run_repetition() {
  local pass="$1"
  local block rem stage_root
  local build=1
  if [[ "$pass" == "control" ]]; then
    stage_root="$control_root"
    build=0
  else
    stage_root="$root"
  fi
  local -a run_env
  for block in "${blocks[@]}"; do
    stop_if_capped
    rem="$(remaining)"
    run_env=(EVAL_CHARACTER_BUILD="$build" REPETITION_BLOCKS="$block" REPETITION_MAX_COST_USD="$rem" REPETITION_MANIFEST="$root/evals/generation/repetition/cases.json" REPETITION_ARTIFACT_DIR="$work/$pass/repetition-$block")
    if [[ "$pass" == "control" ]]; then
      run_env+=(REPETITION_NO_SEED=1)
    fi
    if ! (cd "$stage_root" && env "${run_env[@]}" ./evals/generation/repetition.sh); then
      if [[ -f "$work/$pass/repetition-$block/cost-$block.jsonl.blocked" ]]; then
        stop_if_blocked "$work/$pass/repetition-$block/cost-$block.jsonl.blocked"
      fi
      if [[ ! -f "$work/$pass/repetition-$block/repetition-report.json" ]]; then
        write_spend stage-failed
        exit 1
      fi
    fi
    stop_if_capped
  done
}

run_judge() {
  local pass="$1"
  local suite split info cases rem candidate_cases
  mkdir -p "$work/$pass/judge"
  for suite in "${suites[@]}"; do
    candidate_cases="$work/$pass/judge/cases-$suite.jsonl"
    node evals/generation/judge/candidate-cases.mjs \
      --cases evals/generation/judge/cases.jsonl \
      --trace "$work/$pass/standard/trace-$suite.jsonl" \
      --suite "$suite" \
      --out "$candidate_cases" >/dev/null
    for split in tuning reserved; do
      info="$(node evals/generation/judge/run.mjs --info --cases "$candidate_cases" --split "$split" --suite "$suite" 2>/dev/null || true)"
      cases="$(node -e 'try { process.stdout.write(String(JSON.parse(process.argv[1]).cases)) } catch { process.stdout.write("0") }' "$info")"
      if [[ "$cases" == "0" ]]; then
        continue
      fi
      stop_if_capped
      rem="$(remaining)"
      if ! node evals/generation/judge/run.mjs \
        --cases "$candidate_cases" \
        --suite "$suite" --split "$split" --iteration 1 \
        --rubric ./rubric-v4.md --prompt ./prompt-v4.md \
        --output "$work/$pass/judge/$suite-$split.jsonl" \
        --ledger "$work/$pass/judge/cost-$suite-$split.jsonl" \
        --cap "$rem"; then
        if [[ -f "$work/$pass/judge/cost-$suite-$split.jsonl.blocked" ]]; then
          stop_if_blocked "$work/$pass/judge/cost-$suite-$split.jsonl.blocked"
        fi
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
  run_pass control 1
fi
final_total="$(total_spend)"
if node -e 'process.exit(Number(process.argv[1]) > Number(process.argv[2]) ? 0 : 1)' "$final_total" "$cap"; then
  printf 'c7: spent US$ %s above the cap US$ %s\n' "$final_total" "$cap" >&2
  write_spend over-cap
  exit 1
fi
if ! node evals/generation/c7-report.mjs --work "$work" --cap "$cap" --control-commit "$control_commit" --cost-scope "$cost_scope" --out-md "$work/c7-report.md" --out-json "$work/c7-summary.json"; then
  write_spend gate-failed
  exit 1
fi
write_spend complete
printf 'c7: complete at US$ %s of US$ %s; gate PASS; artifacts %s\n' "$final_total" "$cap" "$work"
