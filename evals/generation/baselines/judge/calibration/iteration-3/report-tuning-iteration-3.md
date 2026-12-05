# Judge agreement — tuning

Labels: 20
Judge entries: 20 (0 not judged, 0 missing)
Model: deepseek/deepseek-v4.1-flash-1017
Rubric: rubric-v3+7b97ddfa258d
Prompt: prompt-v3+87d33c425a60
Cost: US$ 0.0279

| Criterion | Judged | Exact | Exact % | 2-point | 2-point % | Human 1/2/3 | Judge 1/2/3 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Fidelity | 20 | 16 | 80.0% | 0 | 0.0% | 0/3/17 | 0/5/15 |
| Coherence | 20 | 14 | 70.0% | 1 | 5.0% | 14/5/1 | 19/0/1 |
| Specificity | 20 | 12 | 60.0% | 0 | 0.0% | 0/4/16 | 0/4/16 |
| Language | 20 | 16 | 80.0% | 0 | 0.0% | 0/5/15 | 3/1/16 |

## By suite

| Suite | Criterion | Judged | Exact % | 2-point % |
| --- | --- | --- | --- | --- |
| fifth_character_v1 | Fidelity | 7 | 57.1% | 0.0% |
| fifth_character_v1 | Coherence | 7 | 100.0% | 0.0% |
| fifth_character_v1 | Specificity | 7 | 71.4% | 0.0% |
| fifth_character_v1 | Language | 7 | 100.0% | 0.0% |
| fifth_enemy_v1 | Fidelity | 6 | 83.3% | 0.0% |
| fifth_enemy_v1 | Coherence | 6 | 66.7% | 0.0% |
| fifth_enemy_v1 | Specificity | 6 | 50.0% | 0.0% |
| fifth_enemy_v1 | Language | 6 | 66.7% | 0.0% |
| fifth_stat_block_v1 | Fidelity | 7 | 100.0% | 0.0% |
| fifth_stat_block_v1 | Coherence | 7 | 42.9% | 14.3% |
| fifth_stat_block_v1 | Specificity | 7 | 57.1% | 0.0% |
| fifth_stat_block_v1 | Language | 7 | 71.4% | 0.0% |

## Calibration thresholds

Per criterion: exact agreement >= 70% and 2-point divergence <= 5%.

- Fidelity: PASS (80.0% exact, 0.0% 2-point, n=20)
- Coherence: PASS (70.0% exact, 5.0% 2-point, n=20)
- Specificity: FAIL (60.0% exact, 0.0% 2-point, n=20)
- Language: PASS (80.0% exact, 0.0% 2-point, n=20)
