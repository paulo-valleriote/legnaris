# Judge v3 plan — LGN-588

Status: executed once on 2026-12-05; no further iteration. Only the 20 tuning labels were used to
change the coherence anchors; the reserved labels are validation only and were not used to adjust
v3.

## What changes

- `rubric-v3.md` keeps the v2 fidelity, specificity and language anchors and tightens only
  coherence: a displayed number that contradicts its own source values is a clear contradiction
  (1), not a minor issue (2).
- `prompt-v3.md` adds the same coherence rule and keeps the v2 guidance.
- `run.mjs` raises `max_tokens` from 2500 to 4000 and records `finish_reason`,
  `completion_tokens` and `reasoning_tokens` when content is empty.

## R01 investigation

`R01` returned no content on all three attempts. Its input is about 982 estimated tokens, smaller
than several cases that were judged, so input size alone does not explain it. The runner did not
record `finish_reason` or completion token counts. The likely cause is the reasoning budget
consuming the 2500 completion tokens before the visible JSON. The v3 runner records those fields
and allows 4000 completion tokens; this is a mitigation and diagnostic, not confirmed until the
authorized run.

## Run plan

| Step | Sheets | Calls (judged) | Worst calls (3 attempts) | Cap |
| --- | --- | --- | --- | --- |
| Tuning | 20 (7 character, 7 stat-block, 6 enemy) | 20 | 60 | US$ 0.18 |
| Reserved | 10 (3 character, 3 stat-block, 4 enemy) | 10 | 30 | US$ 0.10 |
| Total | 30 | 30 | 90 | US$ 0.28 |

All 30 sheets run with v3. Tuning IDs: A01–A20 (character A04, A05, A08, A11, A12, A16, A19;
stat-block A02, A06, A07, A09, A14, A17, A18; enemy A01, A03, A10, A13, A15, A20). Reserved IDs:
R01–R10 (character R02, R06, R08; stat-block R01, R04, R05; enemy R03, R07, R09, R10). The 10
reserved sheets must all be re-judged with v3: keeping the five v2 scores would mix rubric versions,
and `R01` is not judged while the four reserved enemy sheets never ran. Tuning runs first; if any
case is `not_judged`, a cost is unknown, the provider fails, or the cap is hit, stop and report
without starting the reserved run. If R01 still has no content, stop and report the new
`finish_reason`/token diagnostics. No manual retry of a failed run; the runner's two retries per
case are the only retries.

## Cost

The two completed iterations used 58 known API calls for US$ 0.078899: mean US$ 0.00136 per call,
maximum US$ 0.002764 per call. Iteration 2 tuning cost US$ 0.034956 for 20 cases (US$ 0.001748
per case); the partial reserved run cost US$ 0.012807 for five judged cases (US$ 0.002561 per
case).

- Expected v3: 20 tuning at about US$ 0.00175 plus 10 reserved at about US$ 0.00256, around
  **US$ 0.06**; allow US$ 0.05–0.07 with the observed retry rate.
- Worst case with the observed maximum: 90 calls × US$ 0.002764 = **US$ 0.249**.
- With the 4000-token allowance, a conservative worst case is 90 calls × US$ 0.0035 =
  **US$ 0.315**; the US$ 0.28 cap stops the run before that.
- The key balance is **US$ 0.3510**. The US$ 0.28 cap leaves **US$ 0.0710** before the balance;
  the runner checks the cap after each call, so one overshooting call still leaves a margin.

## Reports

Run tuning and reserved as separate invocations with one ledger per split. Report both splits with
`report.mjs` and keep the JSONL, ledgers and reports under
`evals/generation/baselines/judge/calibration/iteration-3/`.

## Result

All 30 cases were judged; `not_judged` was 0 and `R01` was judged on its first attempt with the
4000-token allowance, so the new `finish_reason` diagnostic was not triggered.

| Split | Fidelity | Coherence | Specificity | Language |
| --- | --- | --- | --- | --- |
| Tuning (20) | 80.0% / 0.0% | 70.0% / 5.0% | 60.0% / 0.0% | 80.0% / 0.0% |
| Reserved (10) | 80.0% / 0.0% | 100.0% / 0.0% | 80.0% / 0.0% | 80.0% / 0.0% |

Each cell is exact agreement / 2-point divergence. Tuning specificity missed the 70% target; by
user decision specificity is informational, and v3 is accepted for fidelity, coherence and language.
The reserved set met every criterion. Spend was US$ 0.027878 tuning plus
US$ 0.018582 reserved, US$ 0.046460 total; the key balance after the run was US$ 0.303109.
