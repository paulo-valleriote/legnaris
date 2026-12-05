# Judge agreement — tuning

Labels: 20
Judge entries: 20 (0 not judged, 0 missing)
Model: deepseek/deepseek-v4.1-flash-1017
Rubric: rubric-v2+9eef325a499d
Prompt: prompt-v2+407196ca9088
Cost: US$ 0.0350

| Criterion | Judged | Exact | Exact % | 2-point | 2-point % | Human 1/2/3 | Judge 1/2/3 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Fidelity | 20 | 17 | 85.0% | 0 | 0.0% | 0/3/17 | 0/6/14 |
| Coherence | 20 | 12 | 60.0% | 0 | 0.0% | 14/5/1 | 12/7/1 |
| Specificity | 20 | 14 | 70.0% | 0 | 0.0% | 0/4/16 | 0/4/16 |
| Language | 20 | 17 | 85.0% | 0 | 0.0% | 0/5/15 | 3/2/15 |

## By suite

| Suite | Criterion | Judged | Exact % | 2-point % |
| --- | --- | --- | --- | --- |
| fifth_character_v1 | Fidelity | 7 | 71.4% | 0.0% |
| fifth_character_v1 | Coherence | 7 | 100.0% | 0.0% |
| fifth_character_v1 | Specificity | 7 | 71.4% | 0.0% |
| fifth_character_v1 | Language | 7 | 100.0% | 0.0% |
| fifth_enemy_v1 | Fidelity | 6 | 100.0% | 0.0% |
| fifth_enemy_v1 | Coherence | 6 | 16.7% | 0.0% |
| fifth_enemy_v1 | Specificity | 6 | 66.7% | 0.0% |
| fifth_enemy_v1 | Language | 6 | 83.3% | 0.0% |
| fifth_stat_block_v1 | Fidelity | 7 | 85.7% | 0.0% |
| fifth_stat_block_v1 | Coherence | 7 | 57.1% | 0.0% |
| fifth_stat_block_v1 | Specificity | 7 | 71.4% | 0.0% |
| fifth_stat_block_v1 | Language | 7 | 71.4% | 0.0% |

## Calibration thresholds

Per criterion: exact agreement >= 70% and 2-point divergence <= 5%.

- Fidelity: PASS (85.0% exact, 0.0% 2-point, n=20)
- Coherence: FAIL (60.0% exact, 0.0% 2-point, n=20)
- Specificity: PASS (70.0% exact, 0.0% 2-point, n=20)
- Language: PASS (85.0% exact, 0.0% 2-point, n=20)
