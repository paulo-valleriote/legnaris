# Judge calibration — LGN-588

This directory prepares the four-criterion judge without calling the model. The judge input is
only the concept and the assembled sheet; category, prompt version, human labels and results are
not sent. The 20 **tuning** sheets are the only ones used to adjust the rubric and prompt; the 10
**reserved** sheets are validation only.

## Files

- `rubric-v1.md` through `rubric-v4.md` — the four criteria and the 1–3 anchors, in English. Version 4 records the 2026-12-09 user decision: English catalog names are acceptable in a pt-BR request and concept items outside the fixed package may live in `identity.conceptNotes`.
- `prompt-v1.md` through `prompt-v4.md` — the evaluator instructions.
- `schema.json` — the strict JSON object: `fidelity`, `coherence`, `specificity` and `language`,
  each with `justification` then `score`.
- `cases.jsonl` — 30 blind cases with `id`, `suite`, `split`, `concept` and `sheet`. The runner
  sends only `concept` and `sheet`.
- `run.mjs` — calls the judge, records the ledger and writes one JSONL note per case. Invalid
  responses get 2 retries and then `not_judged`; a missing or unknown cost stops the run.
- `report.mjs` — computes exact agreement, 2-point divergence and score distributions.
- `../baselines/judge/rotulagem-ajuste.csv` and `rotulagem-reservadas.csv` — Paulo's labels,
  copied unchanged.
- `../baselines/judge/calibration/` — the 2026-12-05 calibration notes, ledgers, reports and
  spend; `rubric-v2` was not accepted because coherence stayed below the target. `plan-v3.md` and
  `iteration-3/` hold the authorized v3 run; v3 is accepted for fidelity, coherence and language,
  with specificity informational.

## Commands

The 2026-12-05 calibration was run with the model under the authorized cap; the result is in
`../baselines/judge/calibration/README.md`. The commands below reproduce it after spend
authorization:

```bash
node evals/generation/judge/run.mjs --info --split tuning

LLM_API_KEY="$OPENROUTER_API_KEY" node evals/generation/judge/run.mjs \
  --suite fifth_character_v1 --split tuning --iteration 1 \
  --output /tmp/judge-character-tuning.jsonl \
  --ledger /tmp/judge-character-tuning-cost.jsonl --cap 1.00

LLM_API_KEY="$OPENROUTER_API_KEY" node evals/generation/judge/run.mjs \
  --suite fifth_character_v1 --split tuning --iteration 2 \
  --rubric ./rubric-v2.md --prompt ./prompt-v2.md \
  --output /tmp/judge-character-tuning-v2.jsonl \
  --ledger /tmp/judge-character-tuning-v2-cost.jsonl --cap 1.00
```

`--rubric` and `--prompt` are relative to this directory and default to the v1 files. Repeat for
`fifth_stat_block_v1` and `fifth_enemy_v1` (and for `reserved` only after the tuning iteration is
settled).
Then:

```bash
node evals/generation/judge/report.mjs \
  --labels evals/generation/baselines/judge/rotulagem-ajuste.csv \
  --split tuning --iteration 2 \
  --judges /tmp/judge-character-tuning-v2.jsonl,/tmp/judge-statblock-tuning-v2.jsonl,/tmp/judge-enemy-tuning-v2.jsonl

node evals/generation/judge/report.mjs \
  --labels evals/generation/baselines/judge/rotulagem-reservadas.csv \
  --split reserved --iteration 2 \
  --judges /tmp/judge-character-reserved-v2.jsonl,/tmp/judge-statblock-reserved-v2.jsonl
```

The reserved enemy files are intentionally absent: `R01` was `not_judged` and the enemy suite was
not started, so the partial reserved report uses the two files that exist. For v3, run the tuning
split first and then the reserved split with `--rubric ./rubric-v4.md --prompt ./prompt-v4.md`;
`plan-v3.md` has the exact caps and stop conditions.

The model is `deepseek/deepseek-v4.1-flash-1017`, reasoning `medium`, temperature `0`. Each note
records the model, rubric version, prompt version, iteration, suite, scores, cost and status.

## Cost and limits

- Two iterations over 30 sheets = 60 judge calls; at the current OpenRouter price for this model
  that is roughly **US$ 0.02–0.05** total, plus a small retry margin. The hard cap is **US$ 1.00
  per suite per run**, with one ledger per suite. The calibration spent US$ 0.0789 in the ledgers
  and left about US$ 0.35 on the key; see `../baselines/judge/calibration/spend.json`. The v3 run
  used a 4000-token completion allowance and a US$ 0.28 total cap; it spent US$ 0.0465 and left
  US$ 0.3031 on the key.
- The runner stops on an unknown cost or when the ledger exceeds the cap; it never counts an
  unknown cost as zero.
- A generation that is missing from the case list is not judged; an invalid judge response is
  retried twice and then recorded as `not_judged`, never as a score.

## Agreement

For each criterion, the report shows exact agreement, 2-point divergence and the distribution of
human and judge scores. The calibration rule is **≥70% exact and ≤5% 2-point divergence per
criterion**. The 20 tuning labels guide rubric/prompt changes; the 10 reserved labels are checked
only in the final validation. The report is a calibration result, not a product gate. The
2026-12-05 v3 run judged all 30 cases; tuning specificity was 60%, below the target, while reserved
met all four criteria. By user decision specificity is informational, so v3 is accepted for
fidelity, coherence and language; no further iteration was run.
