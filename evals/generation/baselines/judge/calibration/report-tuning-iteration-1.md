# Judge agreement — tuning

Labels: 20
Judge entries: 20 (0 not judged, 0 missing)
Model: deepseek/deepseek-v4.1-flash-1017
Rubric: rubric-v1+1302db90426c
Prompt: prompt-v1+01c90761e7c4
Cost: US$ 0.0311

| Criterion | Judged | Exact | Exact % | 2-point | 2-point % | Human 1/2/3 | Judge 1/2/3 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Fidelity | 20 | 6 | 30.0% | 0 | 0.0% | 0/3/17 | 1/15/4 |
| Coherence | 20 | 14 | 70.0% | 0 | 0.0% | 14/5/1 | 14/5/1 |
| Specificity | 20 | 8 | 40.0% | 0 | 0.0% | 0/4/16 | 0/12/8 |
| Language | 20 | 16 | 80.0% | 0 | 0.0% | 0/5/15 | 4/1/15 |

## By suite

| Suite | Criterion | Judged | Exact % | 2-point % |
| --- | --- | --- | --- | --- |
| fifth_character_v1 | Fidelity | 7 | 57.1% | 0.0% |
| fifth_character_v1 | Coherence | 7 | 100.0% | 0.0% |
| fifth_character_v1 | Specificity | 7 | 28.6% | 0.0% |
| fifth_character_v1 | Language | 7 | 85.7% | 0.0% |
| fifth_enemy_v1 | Fidelity | 6 | 33.3% | 0.0% |
| fifth_enemy_v1 | Coherence | 6 | 50.0% | 0.0% |
| fifth_enemy_v1 | Specificity | 6 | 50.0% | 0.0% |
| fifth_enemy_v1 | Language | 6 | 83.3% | 0.0% |
| fifth_stat_block_v1 | Fidelity | 7 | 0.0% | 0.0% |
| fifth_stat_block_v1 | Coherence | 7 | 57.1% | 0.0% |
| fifth_stat_block_v1 | Specificity | 7 | 42.9% | 0.0% |
| fifth_stat_block_v1 | Language | 7 | 71.4% | 0.0% |

## Calibration thresholds

Per criterion: exact agreement >= 70% and 2-point divergence <= 5%.

- Fidelity: FAIL (30.0% exact, 0.0% 2-point, n=20)
- Coherence: PASS (70.0% exact, 0.0% 2-point, n=20)
- Specificity: FAIL (40.0% exact, 0.0% 2-point, n=20)
- Language: PASS (80.0% exact, 0.0% 2-point, n=20)
