# Generation: Evals

Part of [Generation](../generation.md).

### Prompt evals

`evals/generation` holds the prompt evals. Each active Template with generatable fields has at
least one suite under `evals/generation/suites/<suite>/`: `suite.json` names the template, the
sheet kind and the assertion file, and `dataset.json` holds the concepts. The 5E Character suite
keeps the synthetic dataset of 79 concepts across classes, species, backgrounds, levels,
multiclass, out-of-SRD, non-English and edge cases; the 5E Stat Block suite has its own NPC
dataset and assertion, and the 5E Enemy suite reuses the Stat Block template with kind `enemy`
and 12 concepts split evenly across SRD, out-of-SRD and original creatures, each with an expected
challenge rating or range. Every suite keeps about 25% of its concepts in pt-BR with translated
game terms; the other language cases stay in English, Spanish, French and German.
`backend/cmd/geneval` is the bridge: `--template` and `--kind` select the Template and
sheet kind, and it builds the same system prompt, output schema, validation and assembly as the
worker, sends temperature 1.0 (`generation.Temperature`) and prints the assembled sheet. It retries an invalid output twice
with the problems, like production. The runner `./evals/generation/run.sh` runs every suite, or
only the one named by `EVAL_SUITE` (or the first argument). Each suite has its own cost ledger and
summary row; the ledger records each call's `usage.cost`, and a missing cost or a total above
`EVAL_MAX_COST_USD` (US$ 1.00 by default, per suite) writes a block file and aborts that suite,
never treating unknown as zero. Every suite uses the same 90% gate over its cases: the JSON,
structural-coherence and per-case adherence assertions; the 5E Character dataset states the
expected class, species and background wherever the concept does, and always an expected level,
defaulting to 1 when the concept names none. An execution with no cases fails. A test in
`backend/cmd/geneval` fails when an active Template with generatable fields has no suite, checks
that every case declares its language and that pt-BR stays near 25% per suite, and checks the
enemy CR expectations. The runner prints a summary per suite with the suite label (template and
kind), prompt version, model, counts, pass rate and cost, a per-language table with cases, passed,
failed, errors and pass rate, and lists each failed case with its assertion reason. It also writes
one JSONL trace entry per attempt with the commit, prompt version, catalog version, model, raw
output, assembled sheet, latency, cost, finish reason, provider, prompt/completion/reasoning
tokens and, for the C7 character path, the corrected-choice count
as `mechanical_violations` plus the independent delivered-sheet violations as
`delivered_violations`; the report adds cost per sheet, latency p50/p95, repair rate, final
failure rate, structural legality (the `is-json` assertion) and delivered legality, with the
model error rate (corrected sheets and extra attempts) shown as information. A transient provider
error such as an empty completion is retried once; the failed attempt is a `retry` trace entry with
its finish reason, provider, tokens and cost, and the ledger/cap apply to both attempts. The delivered check
inspects the character against the catalog (identity, saves, skills and expertise, spells,
features, size, languages and tools) and the stat block against its derived math; any nonzero
count fails the gate. A corrected sheet that is legal passes but stays in the model error rate. C7 runs the new path with
`EVAL_CHARACTER_BUILD=1`; `run.sh` sets it by default. The
character build prompt varies by selection, so its ledger entries carry one stable suite version
(`CharacterBuildPromptVersion`, template ID plus `CharacterBuildPromptRevision`) while the trace
keeps the per-selection prompt hash; the single-version gate still applies. Bump
`CharacterBuildPromptRevision` when the build prompt or schema changes.
`evals/generation/baselines/` holds the committed synthetic baseline; other runs are uploaded as
the `generation-eval-<run_id>` CI artifact from `evals/generation/.artifacts/`. The workflow pins
`LLM_REASONING_EFFORT=none`: without it the default reasoning consumed the 8000-token completion
budget (the 2026-12-02 scheduled run 46781678968 scored 31/60 with 29 errors and cost US$
0.1045). The app's own default is also `none`, so a worker without the variable does not fall back
to the provider default. The monthly cron (`0 6 1 * *`) is kept by decision; a manual dispatch needs authorization,
and no pull request triggers it. The workflow refuses an empty `vars.LLM_EVAL_MODEL` and a missing
`OPENROUTER_API_KEY`. Each suite keeps its own US$ 1.00 cap and the job has a 60-minute timeout;
the 5E Character suite takes about 13 minutes and the stat block about 2, so both fit, and a
normal monthly run costs about US$ 0.08-0.11, well under the cap. The 90% gate is unchanged.
Locally, export `LLM_API_KEY` (or put it in `.env`) and run `./evals/generation/run.sh [suite]`;
`LLM_MODEL` overrides the model and `EVAL_MAX_COST_USD` the cap. The workflow reads the
`OPENROUTER_API_KEY` secret and fails with a clear message when it is absent.

### Tools and local runs (LGN-751)

`EVAL_GENERATION_TOOLS=1` makes the 5E Character build offer `lookup_catalog` and `validate_draft`
through `OfferCharacterTools` and `NewCharacterBudget`, the functions the worker uses; the other
suites never offer tools, like production. Unset, the requests, the call budget and the prompt
version are unchanged; set, the version carries `+tools=1`. A call the model spends on tools is a
`tool_round` trace entry with `tool_calls` (name, plus the error code of a refused call), and the
report adds tool calls per sheet.

A local rehearsal costs nothing: export `LLM_BASE_URL=http://localhost:11434/v1`,
`LLM_MODEL=legnaris-local`, `LLM_API_KEY=local`, `LLM_REASONING_EFFORT=none` and `LLM_TIMEOUT=6m` (promptfoo stops a case at 7 minutes),
then run the suite. Only that model on a loopback address may report no cost (the report shows
`unknown`, never zero): another local address may be a paid proxy, and Ollama also serves paid
cloud models. Limit: with Ollama the model never calls a tool while the request carries the strict
`json_schema` the worker always sends, so a local run with tools only checks the pipeline. The
judge needs a reported cost and does not run locally. `validate_draft` takes the output schema as its
parameters, so tools on sends it twice; a concept that names no class is then too long for the
16,384-token context of `legnaris-local`, and Ollama refuses it with status 400.

### Repetition evals

`evals/generation/repetition/cases.json` holds the on-demand repetition dataset: 10 Character
concepts (half vague, half specific) at 10 samples each, 5 NPC concepts and 5 Enemy concepts,
each tagged with its language. `./evals/generation/repetition.sh` sets
`EVAL_CHARACTER_BUILD=1` by default, so its character block runs on the build path; the committed
baseline is legacy, so C7 compares the candidate against the legacy baseline. Set
`EVAL_CHARACTER_BUILD=0` to reproduce the legacy path, and a new two-round paid baseline is only
needed to measure round-to-round noise on the build path. It builds `geneval`, keeps one cost
ledger and the US$ 1.00 cap per block, writes every sample under
`evals/generation/.artifacts/repetition-<timestamp>/samples/`, and runs `repetition.mjs`.
`REPETITION_BLOCKS` selects `all`, `character`, `npc` or `enemy` and
`REPETITION_MAX_COST_USD` changes the cap. `REPETITION_RESUME=1` reuses non-empty sample files
and only fills the missing ones; `REPETITION_BASELINE_RESUME_DIR` points the baseline runner at
an existing two-round artifact directory for that retry. The report computes pairwise Jaccard
over the free choices per category (Character: spells, skills, features and equipment; stat
block: skills, features/traits, actions and resources). Jaccard is informative in all blocks (user decision of 11/12): the model stays free and the
optimal-choice floor is accepted, so it does not decide the C7 verdict. The report shows the values,
the `n` of each category, the matched same-day control, the noise and a line recording the decision.
A category with no free choices on either side is `info` with that reason; a category empty on only
one side, a missing control or an unmatched control is also `info` with an explicit detail. Nothing
in Jaccard is a pass or a fail. The control repetition pass runs the
branch `repetition.sh`/`repetition.mjs` and the branch `cases.json` in the `origin/main` worktree, so
the metric and the sample count are the same as the candidate. It sets `REPETITION_NO_SEED=1`
because the `origin/main` `geneval` predates the `--seed` flag; the control still generates with the
main code, only the eval script and manifest come from the branch. A control report is used only after a
successful recalculation with a matching sample count; a stale report, a missing sample or a count
mismatch makes the row `not measured` with an explicit `reference_source` instead of silently
reusing the old report. For the character it also excludes the
fixed parts derived from the catalog for that sheet's class, subclass, species, background and
level: the feature entries the builder adds, every item of both class and background equipment
package options (A and B, not only the chosen one), the tool aliases and the always-prepared
spells granted by the subclass, species or lineage; the same rule applies to the candidate, the
control and any baseline rerun. The full metric without
that catalog exclusion stays in the JSON as `full_mean_jaccard` and in a separate informative
table. Names fixed by the concept or declared in the dataset's `fixed` lists are excluded in both
views. The report also shows the repeated-name rate by suite and language. It has no quality gate:
a nonzero exit means a sample failed to generate, not that a metric crossed a threshold. The
committed baseline predates the catalog exclusion, so it stays informative and the NPC/enemy gate
requires a same-day control; the fixed-floor evidence is the A08 sample (12 of its 14 feature names and 9 of
its 12 equipment names are catalog/package entries and leave the gated metric). `./evals/generation/repetition-baseline.sh` runs the block twice (400 generations)
after `REPETITION_BASELINE_CONFIRM=1`, and writes `evals/generation/baselines/repetition/` with
the Jaccard averages and round-to-round noise by suite and language, commit, prompt versions,
model, cost and the -20% target. The committed baseline data lives under
`evals/generation/baselines/`: `standard/baseline.json` and `repetition/baseline.json` hold the
two rounds, gate results and noise, and `spend.json` records the task spend. The `Repetition evals` workflow is `workflow_dispatch` only and
is never scheduled or triggered by a pull request.

`./evals/generation/c7.sh` runs the paid C7 round: the three standard suites and the
repetition blocks on the build path for the candidate, the same suites from a fetched
`origin/main` for the same-day control (the control commit is recorded), and the v4 judge on the
candidate sheets for each suite and split, under one `C7_MAX_COST_USD` cap (US$ 0.60 by
default). `C7_CONFIRM=1` is required before spending; `c7.sh` exports
`LLM_REASONING_EFFORT=none` unless set, because the provider default reasoning consumes the
completion budget. It
stops when the summed ledgers reach the cap and writes `c7-spend.json`; `spend.mjs` totals the
ledgers without treating an unknown cost as zero. `C7_CONTROL_ROOT` points at an existing main
worktree, and `C7_SUITES`, `C7_BLOCKS`, `C7_CONTROL`, `C7_SKIP_JUDGE`, `C7_SKIP_REPETITION` and
`C7_COST_SCOPE` narrow a no-cost smoke run. `C7_COST_SCOPE=standard` measures cost and the verdict
over the standard candidate and control runs only; it is the supported way to skip repetition
without leaving cost `not measured`. The default `total` still sums standard plus repetition. `judge/candidate-cases.mjs` replaces the committed judge sheets with
the candidate's assembled sheets for the same concepts. `c7-report.mjs` writes
`c7-report.md` and `c7-summary.json` with delivered legality across the character, stat block
and enemy suites, Jaccard information for every block (not a gate), the F/C/L paired judge gate (LGN-644, below), cost
(standard plus repetition by default, or standard only), p50/p95 and final failure
rate. The standard pass rate (90% target)
is shown as information, not a gate; an unmeasured official criterion is never a pass. The control `run.sh` is copied before the cost
ledger/report patch, so a supplied worktree is not modified.

### C7 harness comparison (LGN-618)

- The C7 control is judged with the same rubric (v4) on the same datasets and assertions as the candidate; the baseline is the same-day control. Without a same-day control judged with v4, the judge gate is not measured; the committed v3 calibration is not used.
- The judge gate is paired (LGN-644), not agreement with human labels. For each split (tuning, reserved) and each of fidelity, coherence and language, the candidate mean must be at least the control mean minus 0.10 over the cases judged on both sides of the same round (`judge/paired.mjs`, `c7-report.mjs`). Specificity is informative only. Only cases with a score on both sides count; a missing pair against an expected case is `not measured`, never a pass. Human-label agreement (`judge/report.mjs`) stays only as calibration of the judge on the original labeled sheets and is not part of the C7 verdict.
- `extra_attempts` counts model calls per case minus one (not per trace record). The judge row records `finish_reason`.
- Still open: the rotulagem labels for A05/A11/R06 and the Oath of Devotion spell text need a QA/PO decision.

### Judge calibration

`evals/generation/judge` prepares the four-criterion LLM judge without running it in CI:
fidelity, internal coherence, specificity and language, each 1–3 with English anchors and a
justification before the score. The judge gets only the concept and the assembled sheet; it never
gets the category, prompt version, human labels or result. It uses the same
`deepseek/deepseek-v4.1-flash-1017` model with reasoning `medium` (override
`JUDGE_REASONING_EFFORT`) and temperature `0`, a `JUDGE_MAX_TOKENS` budget (default 8000, which
fixes the earlier 4000-token length stop), two retries for an invalid response and then
`not_judged`, its own ledger and a US$ 1.00 cap per suite. Rubric v4 records the 2026-12-09 user
decision: English catalog names are acceptable in a pt-BR request and concept items outside the
fixed package may live in `identity.conceptNotes`; a baseline re-evaluation under v4 is a paid
judge run planned separately.
`evals/generation/baselines/judge/` holds Paulo's 20 tuning labels and 10 reserved labels; only
the tuning labels may change the rubric or prompt, and the reserved ones are validation only.
`run.mjs` records the model, rubric, prompt, iteration, scores and cost; `report.mjs` reports
exact agreement, 2-point divergence and the score distribution per criterion. The calibration
rule is ≥70% exact and ≤5% 2-point divergence per criterion; it is reported, not a product gate.
The 2026-12-05 calibration used v1 for iteration 1 and v2 for iteration 2; v2 met fidelity,
specificity and language on tuning but coherence fell to 60%, and the partial reserved check
showed a 20% coherence 2-point divergence, so v2 is not accepted. The authorized v3 run judged
all 30 sheets with 0 `not_judged`; tuning fidelity, coherence and language passed but specificity
was 60%, while reserved met all four criteria (coherence 100%). v3 is accepted for fidelity,
coherence and language; specificity is informational and uncalibrated, and no further iteration was
run. `report.mjs` has no calibrated-criteria flag and still prints the threshold result for all
four criteria, so the acceptance is recorded in the calibration README. `rubric-v3.md` tightens only the coherence anchors;
`run.mjs` allows 4000 completion tokens and records the finish and token counts when content is
empty. `run.mjs --rubric` and `--prompt` select a candidate; the plan, raw notes, ledgers and
reports are under `evals/generation/baselines/judge/calibration/`.

**Level-up eval.** `evals/levelup/cases.json` holds 48 level-ups, four per class in `en` and `pt-BR`, whose sheets ask every kind of choice that
needs no earlier pick; `land` and `ability_increase` are asked only when a pick opens them. Each case sheet is seeded and recalculated through the 5E Character DAG, carries its class and level inputs and starts at full hit points, so derived values such as ability modifiers, saves, armor class, speed, hit point maximums and spell save DC are calculated when `level_up_simulate` reads the sheet.
`eval.Meter` wraps the provider client: one run at a time holds the ledger file and each call books a reservation before it is sent, for a
cap of at most US$ 1.00 across runs. A call without a price keeps its reservation. The reservation assumes the provider bills at most
US$ 1 per million input tokens and US$ 4 per million output tokens; nothing in the request enforces that price, and a call billed above
its reservation stops the run. Its raw counts are ids not offered, passage ids no search returned, unreadable and refused answers.
`eval.Report` checks the delivered advice against the sheet again, leaves jobs with an unpriced call out of the p50 and max (their known spend still
counts in the worst case), and passes only a
complete run with every delivered job priced, with no illegal option or invalid
citation, at most 10% of jobs failed, and a monthly worst case (the costliest job, 310 times) of at most 15% of US$ 6.79.
`make eval-level-up` takes the `LLM_*` settings of `.env` or the shell, runs the cases through `assistant.Advisor` on the default model
only and stops at the cap; three provider refusals in a
row stop it too. `OLLAMA=<url>` searches rules with embeddings, as in production; a run with text search, even for one question, never passes.
