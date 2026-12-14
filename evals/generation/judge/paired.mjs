import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';

export const judgeCriteria = ['fidelity', 'coherence', 'specificity', 'language'];
export const informativeCriteria = ['specificity'];
export const defaultScoreTolerance = 0.1;

const epsilon = 1e-9;

export function readExpectedCases(path) {
  if (!existsSync(path)) return [];
  return readFileSync(path, 'utf8')
    .split('\n')
    .filter((line) => line.trim() !== '')
    .map((line) => JSON.parse(line))
    .map((item) => ({ id: item.id, suite: item.suite, split: item.split }));
}

export function readJudgedSide(dir, split) {
  const rows = new Map();
  if (!existsSync(dir)) return { measured: false, rows };
  const files = readdirSync(dir).filter((name) => name.endsWith(`-${split}.jsonl`) && !name.startsWith('cost-')).sort();
  for (const name of files) {
    for (const line of readFileSync(join(dir, name), 'utf8').split('\n')) {
      if (line.trim() === '') continue;
      const entry = JSON.parse(line);
      if (entry.status !== 'judged' || !entry.scores) continue;
      rows.set(entry.id, entry.scores);
    }
  }
  return { measured: true, rows };
}

function scoreOf(scores, criterion) {
  const value = scores?.[criterion]?.score;
  return Number.isInteger(value) && value >= 1 && value <= 3 ? value : null;
}

function mean(values) {
  return values.length === 0 ? null : values.reduce((sum, value) => sum + value, 0) / values.length;
}

export function pairedCriterionRow({ split, criterion, expected, candidate, control, tolerance = defaultScoreTolerance }) {
  const informative = informativeCriteria.includes(criterion);
  const pairs = [];
  const missing = [];
  for (const item of expected) {
    const candidateScore = scoreOf(candidate.get(item.id), criterion);
    const controlScore = scoreOf(control.get(item.id), criterion);
    if (candidateScore === null || controlScore === null) {
      missing.push(item.id);
      continue;
    }
    pairs.push({ id: item.id, candidate: candidateScore, control: controlScore });
  }
  const candidateMean = mean(pairs.map((pair) => pair.candidate));
  const controlMean = mean(pairs.map((pair) => pair.control));
  const row = {
    split,
    criterion,
    expected: expected.length,
    pairs: pairs.length,
    candidateMean,
    controlMean,
    delta: candidateMean === null ? null : candidateMean - controlMean,
    better: pairs.filter((pair) => pair.candidate > pair.control).length,
    worse: pairs.filter((pair) => pair.candidate < pair.control).length,
    equal: pairs.filter((pair) => pair.candidate === pair.control).length,
    tolerance,
    informative,
  };
  if (expected.length === 0) {
    return { ...row, status: 'not measured', detail: 'no expected cases for this split' };
  }
  if (missing.length > 0) {
    const detail = `${missing.length} of ${expected.length} expected cases have no judged pair: ${missing.join(', ')}`;
    return { ...row, status: informative ? 'info' : 'not measured', detail };
  }
  if (informative) {
    return { ...row, status: 'info', detail: 'informative' };
  }
  const passed = candidateMean >= controlMean - tolerance - epsilon;
  return { ...row, status: passed ? 'pass' : 'fail', detail: '' };
}

export function judgeOverallStatus(rows) {
  const gating = rows.filter((row) => !row.informative);
  if (gating.length === 0 || gating.some((row) => row.status === 'not measured')) return 'not measured';
  return gating.every((row) => row.status === 'pass') ? 'pass' : 'fail';
}
