import { existsSync, readFileSync, writeFileSync } from 'node:fs';

const args = process.argv.slice(2);
const getArg = (name, fallback = '') => {
  const index = args.indexOf(name);
  return index >= 0 && index + 1 < args.length ? args[index + 1] : fallback;
};
const labelsPath = getArg('--labels');
const split = getArg('--split', 'tuning');
const iteration = getArg('--iteration', '');
const judgePaths = getArg('--judges').split(',').map((value) => value.trim()).filter(Boolean);
const outputPath = getArg('--output');
const jsonPath = getArg('--json');
if (!labelsPath || judgePaths.length === 0) {
  process.stderr.write('report.mjs needs --labels <csv> --split <tuning|reserved> --judges <a.jsonl,b.jsonl>\n');
  process.exit(2);
}

function parseCSV(text) {
  const rows = [];
  let row = [];
  let field = '';
  let quoted = false;
  for (let index = 0; index < text.length; index++) {
    const char = text[index];
    if (quoted) {
      if (char === '"' && text[index + 1] === '"') { field += '"'; index++; }
      else if (char === '"') quoted = false;
      else field += char;
    } else if (char === '"') quoted = true;
    else if (char === ';') { row.push(field); field = ''; }
    else if (char === '\n') { row.push(field); rows.push(row); row = []; field = ''; }
    else if (char !== '\r') field += char;
  }
  if (field !== '' || row.length > 0) { row.push(field); rows.push(row); }
  return rows.filter((items) => items.some((item) => item !== ''));
}

const labelRows = parseCSV(readFileSync(labelsPath, 'utf8').replace(/^\uFEFF/, ''));
const header = labelRows.shift();
const labels = new Map();
for (const row of labelRows) {
  const item = {};
  header.forEach((key, index) => { item[key] = row[index] || ''; });
  labels.set(item.ficha_id, item);
}
if (labels.size !== (split === 'tuning' ? 20 : 10)) {
  process.stderr.write(`expected ${split === 'tuning' ? 20 : 10} labels for ${split}, got ${labels.size}\n`);
  process.exit(2);
}

const entries = [];
for (const path of judgePaths) {
  for (const line of readFileSync(path, 'utf8').split('\n')) {
    if (line.trim() === '') continue;
    const item = JSON.parse(line);
    if (item.split !== split) continue;
    if (iteration !== '' && String(item.iteration) !== String(iteration)) continue;
    entries.push(item);
  }
}
const criteria = [
  ['fidelity', 'fidelidade_1_3', 'Fidelity'],
  ['coherence', 'coerencia_1_3', 'Coherence'],
  ['specificity', 'especificidade_1_3', 'Specificity'],
  ['language', 'idioma_1_3', 'Language'],
];
const byId = new Map(entries.map((entry) => [entry.id, entry]));
const overall = criteria.map(([key, column, label]) => {
  let judged = 0;
  let exact = 0;
  let divergence = 0;
  const human = { 1: 0, 2: 0, 3: 0 };
  const judge = { 1: 0, 2: 0, 3: 0 };
  for (const [id, labelRow] of labels) {
    const entry = byId.get(id);
    if (!entry || entry.status !== 'judged' || !entry.scores || !entry.scores[key]) continue;
    const humanScore = Number(labelRow[column]);
    const judgeScore = Number(entry.scores[key].score);
    if (![1, 2, 3].includes(humanScore) || ![1, 2, 3].includes(judgeScore)) continue;
    judged++;
    if (humanScore === judgeScore) exact++;
    if (Math.abs(humanScore - judgeScore) === 2) divergence++;
    human[humanScore]++;
    judge[judgeScore]++;
  }
  const exactRate = judged > 0 ? (exact * 100) / judged : 0;
  const divergenceRate = judged > 0 ? (divergence * 100) / judged : 0;
  return { key, label, judged, exact, divergence, exactRate, divergenceRate, human, judge };
});
const suites = [...new Set(entries.map((entry) => entry.suite))].sort();
const suiteTables = [];
for (const suite of suites) {
  const suiteEntries = new Map(entries.filter((entry) => entry.suite === suite).map((entry) => [entry.id, entry]));
  const rows = criteria.map(([key, column, label]) => {
    let judged = 0;
    let exact = 0;
    let divergence = 0;
    for (const [id, labelRow] of labels) {
      const entry = suiteEntries.get(id);
      if (!entry || entry.status !== 'judged' || !entry.scores || !entry.scores[key]) continue;
      const humanScore = Number(labelRow[column]);
      const judgeScore = Number(entry.scores[key].score);
      if (![1, 2, 3].includes(humanScore) || ![1, 2, 3].includes(judgeScore)) continue;
      judged++;
      if (humanScore === judgeScore) exact++;
      if (Math.abs(humanScore - judgeScore) === 2) divergence++;
    }
    return { label, judged, exact, divergence, exactRate: judged ? (exact * 100) / judged : 0, divergenceRate: judged ? (divergence * 100) / judged : 0 };
  });
  suiteTables.push({ suite, rows });
}

const notJudged = entries.filter((entry) => entry.status !== 'judged').length;
const missing = [...labels.keys()].filter((id) => !byId.has(id)).length;
const models = [...new Set(entries.map((entry) => entry.model).filter(Boolean))];
const rubrics = [...new Set(entries.map((entry) => entry.rubric_version).filter(Boolean))];
const prompts = [...new Set(entries.map((entry) => entry.prompt_version).filter(Boolean))];
const cost = entries.reduce((sum, entry) => sum + (typeof entry.cost_usd === 'number' ? entry.cost_usd : 0), 0);

const lines = [
  `# Judge agreement — ${split}`,
  '',
  `Labels: ${labels.size}`,
  `Judge entries: ${entries.length} (${notJudged} not judged, ${missing} missing)`,
  `Model: ${models.join(', ') || 'n/a'}`,
  `Rubric: ${rubrics.join(', ') || 'n/a'}`,
  `Prompt: ${prompts.join(', ') || 'n/a'}`,
  `Cost: US$ ${cost.toFixed(4)}`,
  '',
  '| Criterion | Judged | Exact | Exact % | 2-point | 2-point % | Human 1/2/3 | Judge 1/2/3 |',
  '| --- | --- | --- | --- | --- | --- | --- | --- |',
];
for (const result of overall) {
  lines.push(`| ${result.label} | ${result.judged} | ${result.exact} | ${result.exactRate.toFixed(1)}% | ${result.divergence} | ${result.divergenceRate.toFixed(1)}% | ${result.human[1]}/${result.human[2]}/${result.human[3]} | ${result.judge[1]}/${result.judge[2]}/${result.judge[3]} |`);
}
lines.push('', '## By suite', '', '| Suite | Criterion | Judged | Exact % | 2-point % |', '| --- | --- | --- | --- | --- |');
for (const table of suiteTables) {
  for (const row of table.rows) {
    lines.push(`| ${table.suite} | ${row.label} | ${row.judged} | ${row.exactRate.toFixed(1)}% | ${row.divergenceRate.toFixed(1)}% |`);
  }
}
lines.push('', '## Calibration thresholds', '', 'Per criterion: exact agreement >= 70% and 2-point divergence <= 5%.', '');
for (const result of overall) {
  const passed = result.judged > 0 && result.exactRate >= 70 && result.divergenceRate <= 5;
  lines.push(`- ${result.label}: ${passed ? 'PASS' : 'FAIL'} (${result.exactRate.toFixed(1)}% exact, ${result.divergenceRate.toFixed(1)}% 2-point, n=${result.judged})`);
}
const report = `${lines.join('\n')}\n`;
const summary = {
  split,
  labels: labels.size,
  entries: entries.length,
  not_judged: notJudged,
  missing,
  models,
  rubrics,
  prompts,
  cost_usd: cost,
  overall,
  suites: suiteTables,
  thresholds: { exact_rate: 70, divergence_rate: 5 },
};
process.stdout.write(report);
if (outputPath) writeFileSync(outputPath, report);
if (jsonPath) writeFileSync(jsonPath, `${JSON.stringify(summary, null, 2)}\n`);
