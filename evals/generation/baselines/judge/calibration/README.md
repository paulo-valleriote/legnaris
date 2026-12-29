# Judge calibration — 2026-12-05

Authorized run after #429 merged at `4c76d11c`. The model was
`deepseek/deepseek-v4.1-flash-1017` with reasoning `medium` and temperature `0`; the cap was
US$ 1.00 per suite per execution. Only the 20 tuning labels adjusted the rubric and prompt. The 10
reserved labels were used only for validation, and only after iteration 2 was fixed.

## Iteration 1 — rubric v1 / prompt v1 (tuning, n=20)

| Criterion | Exact | Exact % | 2-point | 2-point % |
| --- | --- | --- | --- | --- |
| Fidelity | 6/20 | 30.0% | 0/20 | 0.0% |
| Coherence | 14/20 | 70.0% | 0/20 | 0.0% |
| Specificity | 8/20 | 40.0% | 0/20 | 0.0% |
| Language | 16/20 | 80.0% | 0/20 | 0.0% |

Cost: US$ 0.0311. Fidelity and specificity were below the 70% exact target; the judge treated
secondary descriptors and implied details as material omissions.

## Iteration 2 — rubric v2 / prompt v2 (tuning, n=20)

| Criterion | Exact | Exact % | 2-point | 2-point % |
| --- | --- | --- | --- | --- |
| Fidelity | 17/20 | 85.0% | 0/20 | 0.0% |
| Coherence | 12/20 | 60.0% | 0/20 | 0.0% |
| Specificity | 14/20 | 70.0% | 0/20 | 0.0% |
| Language | 17/20 | 85.0% | 0/20 | 0.0% |

Cost: US$ 0.0350. Fidelity, specificity and language met the target; coherence fell below it.

## Reserved validation — rubric v2 (partial, 5 of 10)

`R01` returned no content after three attempts and was recorded as `not_judged`; the stat-block
suite continued with R04 and R05, and the four reserved enemy cases were not started. Only the
three character and two stat-block cases with a judged score are included.

| Criterion | Judged | Exact | Exact % | 2-point | 2-point % |
| --- | --- | --- | --- | --- | --- |
| Fidelity | 5 | 3 | 60.0% | 0 | 0.0% |
| Coherence | 5 | 3 | 60.0% | 1 | 20.0% |
| Specificity | 5 | 4 | 80.0% | 0 | 0.0% |
| Language | 5 | 4 | 80.0% | 0 | 0.0% |

Cost: US$ 0.0128. This is a partial validation and is not representative of the full reserved set.

## Iteration 3 — rubric v3 (tuning n=20, reserved n=10)

Tuning:

| Criterion | Exact | Exact % | 2-point | 2-point % |
| --- | --- | --- | --- | --- |
| Fidelity | 16/20 | 80.0% | 0/20 | 0.0% |
| Coherence | 14/20 | 70.0% | 1/20 | 5.0% |
| Specificity | 12/20 | 60.0% | 0/20 | 0.0% |
| Language | 16/20 | 80.0% | 0/20 | 0.0% |

Reserved:

| Criterion | Exact | Exact % | 2-point | 2-point % |
| --- | --- | --- | --- | --- |
| Fidelity | 8/10 | 80.0% | 0/10 | 0.0% |
| Coherence | 10/10 | 100.0% | 0/10 | 0.0% |
| Specificity | 8/10 | 80.0% | 0/10 | 0.0% |
| Language | 8/10 | 80.0% | 0/10 | 0.0% |

Cost: US$ 0.0279 tuning + US$ 0.0186 reserved = US$ 0.0465. All 30 cases were judged;
`R01` was judged on its first attempt with the 4000-token allowance, so the new `finish_reason`
diagnostic was not triggered.

## Outcome

Rubric v3 meets fidelity, coherence and language on tuning and all four criteria on reserved, but
tuning specificity falls to 60% (12/20), below the 70% exact target. The single authorized v3
execution is complete. The user accepted v3 for fidelity, coherence and language; specificity
remains informational and uncalibrated. No further iteration was run.

## Acceptance

On 2026-12-05 the user accepted v3 for fidelity, coherence and language. Specificity is
informational only: 60.0% exact on tuning and 80.0% on reserved. `report.mjs` has no
calibrated-criteria flag and still prints the threshold result for all four criteria; the
acceptance is recorded here and in `context/generation/evals.md`.

## Spend

| Item | US$ |
| --- | --- |
| Iteration 1 tuning | 0.0311 |
| Iteration 2 tuning | 0.0350 |
| Iteration 2 reserved partial | 0.0128 |
| Iteration 3 tuning | 0.0279 |
| Iteration 3 reserved | 0.0186 |
| Ledger total | 0.1254 |
| Key usage delta | 0.1221 |
| Key balance after | 0.3031 |

The key usage went from US$ 0.574754117 to US$ 0.696891006. The US$ 0.0032 difference from the
ledgers is provider usage update and rounding. The per-call notes and ledgers are in
`iteration-1/`, `iteration-2/` and `iteration-3/`.
