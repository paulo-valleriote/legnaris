import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync, readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { defaultScoreTolerance, judgeCriteria, judgeOverallStatus, pairedCriterionRow, readExpectedCases, readJudgedSide } from './judge/paired.mjs';

const here = dirname(fileURLToPath(import.meta.url));
const repo = resolve(here, '../..');
const args = process.argv.slice(2);
const arg = (name, fallback = '') => {
  const index = args.indexOf(name);
  return index >= 0 && index + 1 < args.length ? args[index + 1] : fallback;
};

const work = arg('--work');
const cap = Number(arg('--cap', '0.60'));
const repetitionBaselinePath = arg('--repetition-baseline', join(here, 'baselines/repetition/baseline.json'));
const judgeCasesPath = arg('--judge-cases', join(here, 'judge/cases.jsonl'));
const judgeScoreTolerance = Number(arg('--judge-score-tolerance', String(defaultScoreTolerance)));
const jaccardDecision = 'Jaccard is informative in all blocks (user decision 11/12): the model stays free, the optimal-choice floor is accepted, and the C7 verdict does not use it.';
const repetitionCasesPath = arg('--repetition-cases', join(here, 'repetition/cases.json'));
const controlCommit = arg('--control-commit', 'unknown');
const costScope = arg('--cost-scope', 'total');
const outMd = arg('--out-md', join(work, 'c7-report.md'));
const outJson = arg('--out-json', join(work, 'c7-summary.json'));
if (!work) {
  process.stderr.write('c7-report.mjs needs --work <artifact-dir>\n');
  process.exit(2);
}
if (costScope !== 'total' && costScope !== 'standard') {
  process.stderr.write('c7-report.mjs --cost-scope must be total or standard\n');
  process.exit(2);
}

const suites = ['fifth_character_v1', 'fifth_stat_block_v1', 'fifth_enemy_v1'];
mkdirSync(join(work, 'candidate', 'judge'), { recursive: true });
const blocks = ['character', 'npc', 'enemy'];
const readJSON = (path) => JSON.parse(readFileSync(path, 'utf8'));
const readJSONL = (path) => readFileSync(path, 'utf8').split('\n').filter((line) => line.trim() !== '').map((line) => JSON.parse(line));
const pct = (value) => (typeof value === 'number' ? value.toFixed(1) : 'n/a');
const num = (value) => (typeof value === 'number' ? value.toFixed(3) : 'n/a');
const money = (value) => (typeof value === 'number' ? value.toFixed(4) : 'n/a');

function reportMetrics(pass, suite, capValue) {
  const root = join(work, pass);
  const path = join(root, 'standard', `report-${suite}.json`);
  if (!existsSync(path)) {
    return null;
  }
  return readJSON(path);
}

function ensureControlMetrics(suite) {
  const root = join(work, 'control', 'standard');
  const metrics = join(root, `report-${suite}.json`);
  if (existsSync(metrics)) return;
  const results = join(root, `results-${suite}.json`);
  const ledger = join(root, `cost-${suite}.jsonl`);
  const info = join(root, `info-${suite}.json`);
  const trace = join(root, `trace-${suite}.jsonl`);
  if (!existsSync(results) || !existsSync(ledger) || !existsSync(info) || !existsSync(trace)) return;
  try {
    execFileSync('node', [
      join(here, 'report.mjs'),
      results,
      ledger,
      readFileSync(info, 'utf8').trim(),
      String(cap),
      trace,
      metrics,
    ], { cwd: repo, stdio: 'ignore' });
  } catch {
    if (!existsSync(metrics)) return;
  }
}

function countSampleFiles(root) {
  if (!existsSync(root)) {
    return 0;
  }
  let count = 0;
  for (const entry of readdirSync(root, { withFileTypes: true })) {
    const full = join(root, entry.name);
    if (entry.isDirectory()) {
      count += countSampleFiles(full);
    } else if (/^sample-\d+\.json$/.test(entry.name)) {
      count++;
    }
  }
  return count;
}

function expectedRepetitionSamples(block) {
  try {
    const cases = readJSON(repetitionCasesPath);
    const entry = cases.blocks?.find((item) => item.id === block);
    return entry ? Number(entry.samples ?? 0) * (entry.concepts?.length ?? 0) : null;
  } catch {
    return null;
  }
}

function controlRepetitionReport(block) {
  const dir = join(work, 'control', `repetition-${block}`);
  const path = join(dir, 'repetition-report.json');
  if (!existsSync(dir)) {
    return { report: null, source: 'committed baseline', reason: 'no same-day control' };
  }
  const current = existsSync(path) ? readJSON(path) : null;
  const samples = join(dir, 'samples');
  if (!existsSync(samples)) {
    return { report: current, source: 'control unavailable', reason: 'control samples are missing' };
  }
  const expected = expectedRepetitionSamples(block);
  const actual = countSampleFiles(samples);
  if (expected === null || actual !== expected) {
    return {
      report: current,
      source: 'control sample count mismatch',
      reason: `control has ${actual} samples, manifest expects ${expected ?? 'unknown'}`,
    };
  }
  const recalculated = join(dir, 'recalculated');
  try {
    execFileSync('node', [join(here, 'repetition.mjs'), repetitionCasesPath, samples, recalculated, block, String(cap)], { cwd: repo, stdio: 'ignore' });
  } catch {
    return { report: current, source: 'control recalculation failed', reason: 'recalculation failed; the old report is not used' };
  }
  const recalculatedPath = join(recalculated, 'repetition-report.json');
  if (!existsSync(recalculatedPath)) {
    return { report: current, source: 'control recalculation failed', reason: 'recalculated report is missing; the old report is not used' };
  }
  return { report: readJSON(recalculatedPath), source: 'same-day control' };
}

function arraysEqual(left, right) {
  return left.length === right.length && left.every((value, index) => value === right[index]);
}

function jaccardRows() {
  const baseline = readJSON(repetitionBaselinePath);
  const targetChange = typeof baseline.target_jaccard_change === 'number' ? baseline.target_jaccard_change : -0.2;
  const rows = [];
  for (const block of blocks) {
    const baselineBlock = baseline.blocks?.[block];
    if (!baselineBlock) continue;
    const candidatePath = join(work, 'candidate', `repetition-${block}`, 'repetition-report.json');
    const candidate = existsSync(candidatePath) ? readJSON(candidatePath) : null;
    const candidateBlock = candidate?.blocks?.find((item) => item.id === block);
    const control = controlRepetitionReport(block);
    const controlBlock = control.report?.blocks?.find((item) => item.id === block);
    const countsMatch = typeof candidateBlock?.valid_samples !== 'number' || typeof controlBlock?.valid_samples !== 'number'
      ? true
      : candidateBlock.valid_samples === controlBlock.valid_samples;
    const candidateDetails = Array.isArray(candidateBlock?.details) ? candidateBlock.details.map((item) => item.id).sort() : [];
    const controlDetails = Array.isArray(controlBlock?.details) ? controlBlock.details.map((item) => item.id).sort() : [];
    const conceptsMatch = candidateDetails.length === 0 || controlDetails.length === 0
      ? true
      : arraysEqual(candidateDetails, controlDetails);
    for (const [category, baselineCategory] of Object.entries(baselineBlock.categories ?? {})) {
      const average = baselineCategory?.mean_jaccard?.average;
      const noise = baselineCategory?.mean_jaccard?.noise;
      const candidateCategory = candidateBlock?.categories?.[category] ?? {};
      const controlCategory = controlBlock?.categories?.[category] ?? {};
      const candidateValue = candidateCategory.mean_jaccard;
      const controlValue = controlCategory.mean_jaccard;
      const n = typeof candidateCategory.concepts === 'number' ? candidateCategory.concepts : null;
      const controlN = typeof controlCategory.concepts === 'number' ? controlCategory.concepts : null;
      const sameDay = control.source === 'same-day control' && countsMatch && conceptsMatch && typeof controlValue === 'number';
      let referenceSource = sameDay ? 'same-day control' : control.source;
      if (control.source === 'same-day control' && !countsMatch) {
        referenceSource = 'control sample count mismatch';
      } else if (control.source === 'same-day control' && !conceptsMatch) {
        referenceSource = 'control concept mismatch';
      }
      const reference = sameDay ? controlValue : (control.source === 'committed baseline' ? average : undefined);
      const target = typeof reference === 'number' ? reference * (1 + targetChange) : null;
      const delta = typeof reference === 'number' && typeof candidateValue === 'number' ? candidateValue - reference : null;
      const mismatchDetail = !countsMatch
        ? `candidate has ${candidateBlock?.valid_samples} samples, control has ${controlBlock?.valid_samples}`
        : (!conceptsMatch ? 'candidate and control concepts differ' : control.reason);
      const candidateEmpty = typeof candidateValue !== 'number' && candidateCategory.concepts === 0;
      const controlEmpty = typeof controlValue !== 'number' && controlCategory.concepts === 0;
      const matchedControl = control.source === 'same-day control' && countsMatch && conceptsMatch;
      let detail;
      if (matchedControl && candidateEmpty && controlEmpty) {
        detail = 'no free choices on either side';
      } else if (matchedControl && candidateEmpty) {
        detail = 'candidate has no free choices';
      } else if (matchedControl && controlEmpty) {
        detail = 'control has no free choices';
      } else if (sameDay) {
        if (typeof candidateValue !== 'number') {
          detail = 'missing value';
        } else if (controlValue === 0) {
          detail = 'same-day control zero';
        } else {
          detail = 'informative by user decision 11/12';
        }
      } else if (control.source === 'committed baseline') {
        detail = 'informative; committed baseline (no matched control)';
      } else {
        detail = mismatchDetail || 'no matched control';
      }
      rows.push({
        block, category, candidate: typeof candidateValue === 'number' ? candidateValue : null, n, control_n: controlN,
        baseline: typeof reference === 'number' ? reference : null, committed_baseline: average,
        reference_source: referenceSource, reference_detail: detail, target, noise, delta, status: 'info', detail,
      });
    }
  }
  return rows;
}

function judgeRows() {
  const expected = readExpectedCases(judgeCasesPath);
  const rows = [];
  for (const split of ['tuning', 'reserved']) {
    const cases = expected.filter((item) => item.split === split);
    const candidate = readJudgedSide(join(work, 'candidate', 'judge'), split);
    const control = readJudgedSide(join(work, 'control', 'judge'), split);
    for (const criterion of judgeCriteria) {
      const row = pairedCriterionRow({ split, criterion, expected: cases, candidate: candidate.rows, control: control.rows, tolerance: judgeScoreTolerance });
      if (!candidate.measured || !control.measured) {
        const side = !candidate.measured ? 'candidate' : 'control';
        row.detail = `${side} has no judge output for this split; ${row.detail}`.replace(/; $/, '');
        if (!row.informative) row.status = 'not measured';
      }
      rows.push(row);
    }
  }
  return rows;
}

function standardRows() {
  return suites.map((suite) => {
    ensureControlMetrics(suite);
    const candidate = reportMetrics('candidate', suite, cap);
    const control = reportMetrics('control', suite, cap);
    return { suite, candidate, control };
  });
}

function repetitionCost(pass) {
  let total = 0;
  let measured = true;
  for (const block of blocks) {
    const path = join(work, pass, `repetition-${block}`, 'repetition-report.json');
    if (!existsSync(path)) {
      measured = false;
      continue;
    }
    const report = readJSON(path);
    const entry = report.blocks?.find((item) => item.id === block);
    if (!entry || typeof entry.cost?.total !== 'number') {
      measured = false;
      continue;
    }
    total += entry.cost.total;
  }
  return { total, measured };
}

const standard = standardRows();
const passRateRows = standard.map((row) => {
  const value = row.candidate?.pass_rate;
  const status = typeof value !== 'number' ? 'not measured' : (value >= 90 ? 'pass' : 'fail');
  return { suite: row.suite, value: typeof value === 'number' ? value : null, status };
});
const passRateMeasured = passRateRows.every((row) => row.status !== 'not measured');
const passRateLabel = passRateMeasured ? 'info' : 'not measured';
const jaccard = jaccardRows();
const judge = judgeRows();
const candidateCharacter = standard.find((row) => row.suite === 'fifth_character_v1')?.candidate ?? null;
const deliveredRows = standard.map((row) => row.candidate).filter((candidate) => candidate && typeof candidate.delivered_cases === 'number');
const deliveredCases = deliveredRows.reduce((sum, candidate) => sum + candidate.delivered_cases, 0);
const deliveredIllegal = deliveredRows.reduce((sum, candidate) => sum + candidate.delivered_illegal, 0);
const deliveredExpected = standard.reduce((sum, row) => sum + (row.candidate?.cases ?? 0), 0);
const deliveredMeasured = deliveredRows.length === standard.length
  && deliveredRows.every((candidate) => candidate.delivered_cases === candidate.cases);
const deliveredStatus = deliveredMeasured && deliveredCases > 0 && deliveredIllegal === 0 ? 'pass' : 'fail';
const deliveredDetail = deliveredMeasured
  ? `${deliveredCases}/${deliveredExpected} sheets, ${deliveredIllegal} illegal`
  : 'candidate reports missing delivered data';
const modelError = candidateCharacter
  ? `${pct(candidateCharacter.model_error_rate)}% (${candidateCharacter.corrected_sheets}/${candidateCharacter.model_sheets} corrected sheets, ${candidateCharacter.extra_attempts} extra attempts)`
  : 'not measured';

const standardMeasured = standard.every((row) => row.candidate && row.control);
const candidateRepetitionCost = costScope === 'standard' ? { total: 0, measured: true } : repetitionCost('candidate');
const controlRepetitionCost = costScope === 'standard' ? { total: 0, measured: true } : repetitionCost('control');
const candidateStandardCost = standard.reduce((sum, row) => sum + (row.candidate?.cost_usd ?? 0), 0);
const controlStandardCost = standard.reduce((sum, row) => sum + (row.control?.cost_usd ?? 0), 0);
const candidateCost = candidateStandardCost + candidateRepetitionCost.total;
const controlCost = controlStandardCost + controlRepetitionCost.total;
const costLimited = controlCost > 0 ? controlCost * 1.3 : null;
const costMeasured = standardMeasured && (costScope === 'standard' || (candidateRepetitionCost.measured && controlRepetitionCost.measured));
const costStatus = !costMeasured ? 'not measured' : (controlCost > 0 && candidateCost <= costLimited ? 'pass' : 'fail');

const latencyRows = standard.map((row) => {
  const candidate = row.candidate;
  const control = row.control;
  const check = (key) => {
    if (!candidate || !control || typeof candidate[key] !== 'number' || typeof control[key] !== 'number') return { value: candidate?.[key] ?? null, control: control?.[key] ?? null, pass: false, measured: false };
    return { value: candidate[key], control: control[key], limit: control[key] * 1.2, pass: candidate[key] <= control[key] * 1.2, measured: true };
  };
  const failure = candidate && control && typeof candidate.final_failure_rate === 'number' && typeof control.final_failure_rate === 'number'
    ? { value: candidate.final_failure_rate, control: control.final_failure_rate, pass: candidate.final_failure_rate <= control.final_failure_rate + 0.1, measured: true }
    : { value: candidate?.final_failure_rate ?? null, control: control?.final_failure_rate ?? null, pass: false, measured: false };
  return { suite: row.suite, p50: check('latency_p50_ms'), p95: check('latency_p95_ms'), failure };
});
const latencyMeasured = latencyRows.every((row) => row.p50.measured && row.p95.measured && row.failure.measured);
const latencyStatus = !latencyMeasured ? 'not measured' : (latencyRows.every((row) => row.p50.pass && row.p95.pass) ? 'pass' : 'fail');
const failureStatus = !latencyMeasured ? 'not measured' : (latencyRows.every((row) => row.failure.pass) ? 'pass' : 'fail');

const jaccardStatus = 'info';
const judgeStatus = judgeOverallStatus(judge);
const statuses = [deliveredStatus, judgeStatus, costStatus, latencyStatus, failureStatus];
const overall = statuses.every((status) => status === 'pass') ? 'pass' : (statuses.some((status) => status === 'not measured') ? 'not measured' : 'fail');

const lines = [
  '# C7 gate',
  '',
  `Artifacts: ${work}`,
  `Cap: US$ ${money(cap)}`,
  `Control: ${controlCommit}`,
  '',
  '| Criterion | Value | Limit | Status |',
  '| --- | --- | --- | --- |',
  `| Delivered legality | ${deliveredDetail} | 100% | ${deliveredStatus.toUpperCase()} |`,
  `| Jaccard | informative in all blocks; values, n, matched control and decision below | user decision 11/12 | INFO |`,
  `| Judge F/C/L | ${judgeStatus === 'pass' ? 'within tolerance' : judgeStatus} | paired mean >= control - ${judgeScoreTolerance.toFixed(2)} (fidelity, coherence, language) | ${judgeStatus.toUpperCase()} |`,
  `| Cost (${costScope}) | US$ ${money(candidateCost)} (standard ${money(candidateStandardCost)}, repetition ${money(candidateRepetitionCost.total)}) | US$ ${money(costLimited)} (+30% vs US$ ${money(controlCost)}) | ${costStatus.toUpperCase()} |`,
  `| p50/p95 | ${latencyStatus} | +20% per suite | ${latencyStatus.toUpperCase()} |`,
  `| Final failure rate | ${failureStatus} | not above control | ${failureStatus.toUpperCase()} |`,
  `| Standard pass rate | ${passRateRows.map((row) => `${row.suite} ${pct(row.value)}%`).join(', ')} | informative (90% target) | ${passRateLabel.toUpperCase()} |`,
  `| Model error rate | ${modelError} | informative | INFO |`,
  '',
  `Overall: ${overall.toUpperCase()}`,
  '',
  '## Jaccard by block/category',
  '',
  '| Block | Category | Candidate | n | Reference | n control | Target | Noise | Status |',
  '| --- | --- | --- | --- | --- | --- | --- | --- | --- |',
];
for (const row of jaccard) {
  lines.push(`| ${row.block} | ${row.category} | ${num(row.candidate)} | ${row.n ?? 'n/a'} | ${num(row.baseline)} (${row.reference_source ?? 'baseline'}) | ${row.control_n ?? 'n/a'} | ${num(row.target)} | ${num(row.noise)} | ${row.status}${row.detail ? ` (${row.detail})` : ''} |`);
}
lines.push('', jaccardDecision);
lines.push('', '## Judge F/C/L (paired by case: candidate vs control, same run)', '', `Rule: mean(candidate) >= mean(control) - ${judgeScoreTolerance.toFixed(2)} on each gating criterion; only cases judged on both sides count; a missing pair is not measured. Specificity is informative. Scores are 1 to 3.`, '', '| Split | Criterion | Pairs / expected | Candidate mean | Control mean | Delta | Better / worse / equal | Status |', '| --- | --- | --- | --- | --- | --- | --- | --- |');
for (const row of judge) {
  const mean = (value) => (typeof value === 'number' ? value.toFixed(2) : 'n/a');
  const delta = typeof row.delta === 'number' ? (row.delta >= 0 ? `+${row.delta.toFixed(2)}` : row.delta.toFixed(2)) : 'n/a';
  lines.push(`| ${row.split} | ${row.criterion} | ${row.pairs} / ${row.expected} | ${mean(row.candidateMean)} | ${mean(row.controlMean)} | ${delta} | ${row.better} / ${row.worse} / ${row.equal} | ${row.status}${row.detail ? ` (${row.detail})` : ''} |`);
}
lines.push('', '## Standard suites', '', '| Suite | Candidate cost | Control cost | Candidate p50/p95 | Control p50/p95 | Candidate failure | Control failure | Candidate pass rate |', '| --- | --- | --- | --- | --- | --- | --- | --- |');
for (const row of standard) {
  const candidate = row.candidate;
  const control = row.control;
  lines.push(`| ${row.suite} | ${money(candidate?.cost_usd)} | ${money(control?.cost_usd)} | ${candidate?.latency_p50_ms ?? 'n/a'}/${candidate?.latency_p95_ms ?? 'n/a'} | ${control?.latency_p50_ms ?? 'n/a'}/${control?.latency_p95_ms ?? 'n/a'} | ${pct(candidate?.final_failure_rate)}% | ${pct(control?.final_failure_rate)}% | ${pct(candidate?.pass_rate)}% |`);
}
lines.push('', '## Latency and final failure gates', '', '| Suite | p50 | p95 | Final failure |', '| --- | --- | --- | --- |');
for (const row of latencyRows) {
  lines.push(`| ${row.suite} | ${row.p50.value ?? 'n/a'} / ${row.p50.control ?? 'n/a'} (${row.p50.pass ? 'PASS' : 'FAIL'}) | ${row.p95.value ?? 'n/a'} / ${row.p95.control ?? 'n/a'} (${row.p95.pass ? 'PASS' : 'FAIL'}) | ${row.failure.value ?? 'n/a'} / ${row.failure.control ?? 'n/a'} (${row.failure.pass ? 'PASS' : 'FAIL'}) |`);
}
lines.push('', 'A criterion with no measurement is never a pass.', '');
const markdown = `${lines.join('\n')}\n`;
const summary = {
  schema_version: 1,
  artifacts: work,
  cap_usd: cap,
  control_commit: controlCommit,
  overall,
  delivered: { status: deliveredStatus, detail: deliveredDetail },
  jaccard: { status: jaccardStatus, decision: jaccardDecision, rows: jaccard },
  judge: { status: judgeStatus, rule: 'paired mean >= control - tolerance', tolerance: judgeScoreTolerance, rows: judge },
  cost: { status: costStatus, scope: costScope, candidate_usd: candidateCost, control_usd: controlCost, candidate_standard_usd: candidateStandardCost, control_standard_usd: controlStandardCost, candidate_repetition_usd: candidateRepetitionCost.total, control_repetition_usd: controlRepetitionCost.total, limit_usd: costLimited },
  latency: { status: latencyStatus, rows: latencyRows },
  final_failure: { status: failureStatus },
  standard_pass_rate: { status: passRateLabel, rows: passRateRows },
  model_error_rate: modelError,
  standard,
};
mkdirSync(dirname(outMd), { recursive: true });
writeFileSync(outMd, markdown);
writeFileSync(outJson, `${JSON.stringify(summary, null, 2)}\n`);
process.stdout.write(markdown);
process.exit(overall === 'pass' ? 0 : 1);
