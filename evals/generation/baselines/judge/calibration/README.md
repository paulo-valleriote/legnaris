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

## Outcome

Rubric v2 improves fidelity (30% to 85%), specificity (40% to 70%) and language (80% to 85%), but
coherence regresses from 70% to 60% on tuning. The partial reserved check also shows a 20% 2-point
divergence on coherence, above the 5% target. Calibration is therefore **not accepted**; no v3
run or further paid calls were made. A third iteration focused on coherence is authorized;
`plan-v3.md` records the exact 30-sheet plan and the US$ 0.28 total cap, and no v3 paid call has
been made yet.

## Spend

| Item | US$ |
| --- | --- |
| Iteration 1 tuning | 0.0311 |
| Iteration 2 tuning | 0.0350 |
| Reserved partial | 0.0128 |
| Ledger total | 0.0789 |
| Key usage delta | 0.0743 |
| Key balance after | 0.3510 |

The key usage went from US$ 0.574754117 to US$ 0.649040151. The US$ 0.0046 difference from the
ledgers is provider usage update and rounding. The per-call notes and ledgers are in
`iteration-1/` and `iteration-2/`.
