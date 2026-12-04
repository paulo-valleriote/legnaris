# Repetition baseline

This directory is written by `./evals/generation/repetition-baseline.sh`. The runner executes the
LGN-586 block twice (200 generations per round, 10 samples per concept), keeps one ledger and the
US$ 1.00 cap per block, and writes:

- `baseline.json` — Jaccard averages and round-to-round noise by suite and language, plus commit,
  model, prompt versions, cost and the -20% target.
- `baseline.md` — the human-readable version of the same data.
- `round-1.json`, `round-2.json` — the two round reports.

Run it only after spend authorization, from a clean `main` checkout:

```bash
REPETITION_BASELINE_CONFIRM=1 \
LLM_API_KEY="$OPENROUTER_API_KEY" \
LLM_MODEL="deepseek/deepseek-v4.1-flash-1017" \
LLM_REASONING_EFFORT=none \
./evals/generation/repetition-baseline.sh
```

The current block is English (`language: en`); the report carries the language dimension so a
future pt-BR block can be added without changing the schema. Do not edit these files by hand.
