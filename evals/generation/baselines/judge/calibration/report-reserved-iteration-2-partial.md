# Judge agreement — reserved

Labels: 10
Judge entries: 6 (1 not judged, 4 missing)
Model: deepseek/deepseek-v4.1-flash-1017
Rubric: rubric-v2+9eef325a499d
Prompt: prompt-v2+407196ca9088
Cost: US$ 0.0128

| Criterion | Judged | Exact | Exact % | 2-point | 2-point % | Human 1/2/3 | Judge 1/2/3 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Fidelity | 5 | 3 | 60.0% | 0 | 0.0% | 0/3/2 | 0/1/4 |
| Coherence | 5 | 3 | 60.0% | 1 | 20.0% | 3/0/2 | 4/1/0 |
| Specificity | 5 | 4 | 80.0% | 0 | 0.0% | 0/2/3 | 0/1/4 |
| Language | 5 | 4 | 80.0% | 0 | 0.0% | 0/2/3 | 1/1/3 |

## By suite

| Suite | Criterion | Judged | Exact % | 2-point % |
| --- | --- | --- | --- | --- |
| fifth_character_v1 | Fidelity | 3 | 66.7% | 0.0% |
| fifth_character_v1 | Coherence | 3 | 100.0% | 0.0% |
| fifth_character_v1 | Specificity | 3 | 66.7% | 0.0% |
| fifth_character_v1 | Language | 3 | 66.7% | 0.0% |
| fifth_stat_block_v1 | Fidelity | 2 | 50.0% | 0.0% |
| fifth_stat_block_v1 | Coherence | 2 | 0.0% | 50.0% |
| fifth_stat_block_v1 | Specificity | 2 | 100.0% | 0.0% |
| fifth_stat_block_v1 | Language | 2 | 100.0% | 0.0% |

## Calibration thresholds

Per criterion: exact agreement >= 70% and 2-point divergence <= 5%.

- Fidelity: FAIL (60.0% exact, 0.0% 2-point, n=5)
- Coherence: FAIL (60.0% exact, 20.0% 2-point, n=5)
- Specificity: PASS (80.0% exact, 0.0% 2-point, n=5)
- Language: PASS (80.0% exact, 0.0% 2-point, n=5)
