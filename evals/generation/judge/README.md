# Judge calibration — LGN-588

This directory prepares the four-criterion judge without calling the model. The judge input is
only the concept and the assembled sheet; category, prompt version, human labels and results are
not sent. The 20 **tuning** sheets are the only ones used to adjust the rubric and prompt; the 10
**reserved** sheets are validation only.

## Files

- `rubric-v1.md` — the four criteria and the 1–3 anchors, in English.
- `prompt-v1.md` — the evaluator instructions.
- `schema.json` — the strict JSON object: `fidelity`, `coherence`, `specificity` and `language`,
  each with `justification` then `score`.
- `cases.jsonl` — 30 blind cases with `id`, `suite`, `split`, `concept` and `sheet`. The runner
  sends only `concept` and `sheet`.
- `run.mjs` — calls the judge, records the ledger and writes one JSONL note per case. Invalid
  responses get 2 retries and then `not_judged`; a missing or unknown cost stops the run.
- `report.mjs` — computes exact agreement, 2-point divergence and score distributions.
- `../baselines/judge/rotulagem-ajuste.csv` and `rotulagem-reservadas.csv` — Paulo's labels,
  copied unchanged.

## Commands

No command below was run with the model in this PR. After spend authorization:

```bash
node evals/generation/judge/run.mjs --info --split tuning

LLM_API_KEY="$OPENROUTER_API_KEY" node evals/generation/judge/run.mjs \
  --suite fifth_character_v1 --split tuning --iteration 1 \
  --output /tmp/judge-character-tuning.jsonl \
  --ledger /tmp/judge-character-tuning-cost.jsonl --cap 1.00
```

Repeat for `fifth_stat_block_v1` and `fifth_enemy_v1` (and for `reserved` only after the tuning iteration is settled).
Then:

```bash
node evals/generation/judge/report.mjs \
  --labels evals/generation/baselines/judge/rotulagem-ajuste.csv \
  --split tuning --iteration 1 \
  --judges /tmp/judge-character-tuning.jsonl,/tmp/judge-npc-tuning.jsonl,/tmp/judge-enemy-tuning.jsonl
```

The model is `deepseek/deepseek-v4.1-flash-1017`, reasoning `medium`, temperature `0`. Each note
records the model, rubric version, prompt version, iteration, suite, scores, cost and status.

## Cost and limits

- Two iterations over 30 sheets = 60 judge calls; at the current OpenRouter price for this model
  that is roughly **US$ 0.02–0.05** total, plus a small retry margin. The hard cap is **US$ 1.00
  per suite per run**, with one ledger per suite. The current key balance is about US$ 0.43.
- The runner stops on an unknown cost or when the ledger exceeds the cap; it never counts an
  unknown cost as zero.
- A generation that is missing from the case list is not judged; an invalid judge response is
  retried twice and then recorded as `not_judged`, never as a score.

## Agreement

For each criterion, the report shows exact agreement, 2-point divergence and the distribution of
human and judge scores. The calibration rule is **≥70% exact and ≤5% 2-point divergence per
criterion**. The 20 tuning labels guide rubric/prompt changes; the 10 reserved labels are checked
only in the final validation. The report is a calibration result, not a product gate.
