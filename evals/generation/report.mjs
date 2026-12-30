import { appendFileSync, existsSync, readFileSync, writeFileSync } from 'node:fs';

const [resultsPath, ledgerPath, infoJSON, capRaw, tracePath, metricsPath] = process.argv.slice(2);
const info = JSON.parse(infoJSON);
const cap = Number(capRaw);
const problems = [];

if (!Number.isFinite(cap) || cap <= 0) {
  problems.push(`invalid cost cap ${JSON.stringify(capRaw)}`);
}

let stats = { successes: 0, failures: 0, errors: 0 };
let evalResults = [];
if (existsSync(resultsPath)) {
  try {
    const results = JSON.parse(readFileSync(resultsPath, 'utf8'));
    stats = results?.results?.stats ?? stats;
    evalResults = results?.results?.results ?? [];
  } catch (err) {
    problems.push(`cannot read promptfoo results: ${err.message}`);
  }
} else {
  problems.push('promptfoo produced no results file');
}

const entries = [];
if (existsSync(ledgerPath)) {
  for (const line of readFileSync(ledgerPath, 'utf8').split('\n')) {
    if (line.trim() === '') {
      continue;
    }
    try {
      entries.push(JSON.parse(line));
    } catch (err) {
      problems.push(`cannot read cost ledger: ${err.message}`);
    }
  }
}

const traceEntries = [];
let traceMissing = false;
if (tracePath) {
  if (existsSync(tracePath)) {
    for (const line of readFileSync(tracePath, 'utf8').split('\n')) {
      if (line.trim() === '') {
        continue;
      }
      try {
        traceEntries.push(JSON.parse(line));
      } catch (err) {
        problems.push(`cannot read eval trace: ${err.message}`);
      }
    }
  } else {
    traceMissing = true;
  }
}

const traceCases = new Map();
for (const entry of traceEntries) {
  const key = entry.concept ?? `attempt-${entry.attempt ?? 0}`;
  let item = traceCases.get(key);
  if (!item) {
    item = { attempts: 0, latency: 0, success: false };
    traceCases.set(key, item);
  }
  item.attempts = Math.max(item.attempts, Number(entry.attempt ?? 0));
  item.latency += Number(entry.latency_ms ?? 0);
  if (entry.status === 'success') {
    item.success = true;
  }
}
const traceCasesList = [...traceCases.values()];
const successfulCases = traceCasesList.filter((item) => item.success).length;
const repairCases = traceCasesList.filter((item) => item.attempts > 1).length;
const failedCases = traceCasesList.filter((item) => !item.success).length;
const latencies = traceCasesList.map((item) => item.latency).sort((a, b) => a - b);
function percentile(values, p) {
  if (values.length === 0) {
    return null;
  }
  const index = Math.max(0, Math.ceil(p * values.length) - 1);
  return values[Math.min(index, values.length - 1)];
}

const cases = Number(stats.successes ?? 0) + Number(stats.failures ?? 0) + Number(stats.errors ?? 0);
const rate = cases > 0 ? (Number(stats.successes ?? 0) * 100) / cases : 0;
function structurallyValid(row) {
  const components = row?.gradingResult?.componentResults;
  if (!Array.isArray(components)) {
    return row?.success === true;
  }
  const component = components.find((item) => item?.assertion?.type === 'is-json');
  return component ? component.pass === true : row?.success === true;
}
const structuralCases = evalResults.length;
const structuralPassed = evalResults.filter(structurallyValid).length;
const structuralRate = structuralCases > 0 ? (structuralPassed * 100) / structuralCases : null;
const deliveredEntries = traceEntries.filter((entry) => entry.status === 'success' && typeof entry.delivered_violations === 'number');
const deliveredCases = deliveredEntries.length;
const deliveredPassed = deliveredEntries.filter((entry) => Number(entry.delivered_violations) === 0).length;
const deliveredRate = deliveredCases > 0 ? (deliveredPassed * 100) / deliveredCases : null;
const deliveredIllegal = deliveredEntries.filter((entry) => Number(entry.delivered_violations) > 0);
const mechanicalEntries = traceEntries.filter((entry) => entry.status === 'success' && typeof entry.mechanical_violations === 'number');
const mechanicalCases = mechanicalEntries.length;
const mechanicalPassed = mechanicalEntries.filter((entry) => Number(entry.mechanical_violations) === 0).length;
const mechanicalRate = mechanicalCases > 0 ? (mechanicalPassed * 100) / mechanicalCases : null;
const mechanicalIllegal = mechanicalEntries.filter((entry) => Number(entry.mechanical_violations) > 0);
const modelErrorRate = mechanicalCases > 0 ? (mechanicalIllegal.length * 100) / mechanicalCases : null;
// A trace has one record per model call and per repair, so count model calls per case and subtract one per case.
const callsPerConcept = new Map();
for (const entry of traceEntries) {
  if (typeof entry.raw_output !== 'string' || entry.raw_output === '') continue;
  callsPerConcept.set(entry.concept, (callsPerConcept.get(entry.concept) ?? 0) + 1);
}
const extraAttempts = [...callsPerConcept.values()].reduce((sum, calls) => sum + Math.max(0, calls - 1), 0);
const extraAttemptLabel = extraAttempts === 1 ? 'attempt' : 'attempts';
if (deliveredIllegal.length > 0) {
  problems.push(`${deliveredIllegal.length} delivered sheet(s) are illegal`);
} else if (deliveredCases === 0 && mechanicalIllegal.length > 0) {
  problems.push(`${mechanicalIllegal.length} mechanical-legality case(s) have corrected choices`);
}
const languageStats = new Map();
let missingLanguages = 0;
for (const row of evalResults) {
  const metadata = row?.testCase?.metadata;
  const language = typeof metadata?.language === 'string' && metadata.language !== '' ? metadata.language : '';
  if (language === '') {
    missingLanguages++;
    continue;
  }
  let item = languageStats.get(language);
  if (!item) {
    item = { cases: 0, passed: 0, failed: 0, errors: 0 };
    languageStats.set(language, item);
  }
  item.cases++;
  if (row?.success === true) {
    item.passed++;
    continue;
  }
  item.failed++;
  if (row?.error || row?.response?.error) {
    item.errors++;
  }
}
if (missingLanguages > 0) {
  problems.push(`${missingLanguages} case(s) have no language metadata`);
}
const known = entries.filter((entry) => entry.known === true && typeof entry.cost_usd === 'number');
const unknown = entries.filter((entry) => entry.known !== true);
const cost = known.reduce((sum, entry) => sum + entry.cost_usd, 0);
const models = [...new Set(entries.map((entry) => entry.model).filter(Boolean))];
const versions = [...new Set(entries.map((entry) => entry.prompt_version).filter(Boolean))];

if (cases === 0) {
  problems.push('the eval ran no cases');
}
// A local model reports no cost; geneval only marks one that runs on this machine.
const costUnknown = info.local_model === true && unknown.length > 0;
if (unknown.length > 0 && !costUnknown) {
  problems.push(`${unknown.length} provider call(s) returned an unknown cost`);
}
if (existsSync(`${ledgerPath}.blocked`)) {
  const reason = readFileSync(`${ledgerPath}.blocked`, 'utf8').trim();
  problems.push(`the eval was aborted: ${reason}`);
}
if (cases > 0 && entries.length === 0) {
  problems.push('the cost ledger has no entries for a completed eval');
}
if (known.length > 0 && cost > cap) {
  problems.push(`cost ${cost.toFixed(4)} USD exceeds the cap ${cap.toFixed(4)} USD`);
}
if (cases > 0 && rate < 90) {
  problems.push(`pass rate ${rate.toFixed(1)}% is below the 90% gate`);
}
if (versions.length > 1) {
  problems.push(`more than one prompt version was recorded: ${versions.join(', ')}`);
}

if (tracePath && traceMissing) {
  problems.push('the eval trace file is missing');
}
if (tracePath && traceEntries.length === 0 && cases > 0) {
  problems.push('the eval trace has no entries');
}
if (tracePath) {
  for (const entry of traceEntries) {
    if (entry.commit === 'unknown') {
      problems.push('the eval trace has no commit');
      break;
    }
  }
}

const gate = problems.length === 0 ? 'PASS' : 'FAIL';
const modelLabel = models.length > 0 ? models.join(', ') : info.model;
const versionLabel = versions.length > 0 ? versions.join(', ') : info.prompt_version;

function failureReason(row) {
  const parts = [];
  const components = row?.gradingResult?.componentResults;
  if (Array.isArray(components)) {
    for (const component of components) {
      if (component && component.pass === false) {
        parts.push(component.reason || `${component.assertion?.type ?? 'assertion'} failed`);
      }
    }
  }
  if (parts.length === 0 && row?.gradingResult?.reason) {
    parts.push(String(row.gradingResult.reason));
  }
  if (parts.length === 0 && row?.error) {
    parts.push(String(row.error));
  }
  if (parts.length === 0 && row?.response?.error) {
    parts.push(String(row.response.error));
  }
  if (parts.length === 0 && row?.failureReason) {
    parts.push(String(row.failureReason));
  }
  return parts.join('; ');
}

const failed = evalResults.filter((row) => row && row.success === false);
const suiteLabel = `${info.template_id} (${info.kind})`;
const lines = [
  '## Generation prompt evals',
  '',
  `Suite: ${suiteLabel}`,
  '',
  '| Prompt version | Model | Cases | Passed | Failed | Errors | Pass rate | Cost (USD) | Gate |',
  '| --- | --- | --- | --- | --- | --- | --- | --- | --- |',
  `| ${versionLabel} | ${modelLabel} | ${cases} | ${stats.successes ?? 0} | ${stats.failures ?? 0} | ${stats.errors ?? 0} | ${rate.toFixed(1)}% | ${costUnknown ? 'unknown' : cost.toFixed(4)} | ${gate} |`,
];
const toolCalls = traceEntries.reduce((sum, entry) => sum + (entry.tool_calls?.length ?? 0), 0);
const toolCallsPerSheet = info.tools === true && successfulCases > 0 ? toolCalls / successfulCases : null;
const costPerSheet = successfulCases > 0 && !costUnknown ? cost / successfulCases : null;
const repairRate = traceCasesList.length > 0 ? (repairCases * 100) / traceCasesList.length : null;
const failureRate = traceCasesList.length > 0 ? (failedCases * 100) / traceCasesList.length : null;
const latencyP50 = percentile(latencies, 0.5);
const latencyP95 = percentile(latencies, 0.95);
lines.push(
  '',
  '| Metric | Value |',
  '| --- | --- |',
  `| Cost per sheet (USD) | ${costPerSheet === null ? 'n/a' : costPerSheet.toFixed(4)} |`,
  `| Latency p50 (ms) | ${latencyP50 === null ? 'n/a' : latencyP50.toFixed(0)} |`,
  `| Latency p95 (ms) | ${latencyP95 === null ? 'n/a' : latencyP95.toFixed(0)} |`,
  `| Repair rate | ${repairRate === null ? 'n/a' : repairRate.toFixed(1) + '%'} |`,
  `| Final failure rate | ${failureRate === null ? 'n/a' : failureRate.toFixed(1) + '%'} |`,
  `| Structural legality | ${structuralRate === null ? 'n/a' : structuralRate.toFixed(1) + '%'} |`,
  `| Delivered legality | ${deliveredRate === null ? 'n/a' : deliveredRate.toFixed(1) + '%'} |`,
  `| Model error rate | ${modelErrorRate === null ? 'n/a' : `${modelErrorRate.toFixed(1)}% (${mechanicalIllegal.length}/${mechanicalCases} sheets, ${extraAttempts} extra ${extraAttemptLabel})`} |`,
);

if (toolCallsPerSheet !== null) {
  lines.push(`| Tool calls per sheet | ${toolCallsPerSheet.toFixed(2)} (${toolCalls} calls) |`);
}

const languageRows = [...languageStats.entries()].sort(([left], [right]) => left.localeCompare(right));
if (languageRows.length > 0) {
  lines.push(
    '',
    '| Language | Cases | Passed | Failed | Errors | Pass rate |',
    '| --- | --- | --- | --- | --- | --- |',
  );
  for (const [language, item] of languageRows) {
    const languageRate = item.cases > 0 ? (item.passed * 100) / item.cases : 0;
    lines.push(`| ${language} | ${item.cases} | ${item.passed} | ${item.failed} | ${item.errors} | ${languageRate.toFixed(1)}% |`);
  }
}
if (failed.length > 0) {
  lines.push('', 'Failures:');
  for (const row of failed) {
    const description = row.testCase?.description ?? row.testCase?.vars?.concept ?? `test ${row.testIdx}`;
    lines.push(`- ${description}: ${failureReason(row)}`);
  }
}
if (problems.length > 0) {
  lines.push('', `Gate failures: ${problems.join('; ')}.`);
}
const report = `${lines.join('\n')}\n`;

if (metricsPath) {
  const metrics = {
    suite: info.template_id,
    kind: info.kind,
    prompt_version: versionLabel,
    model: modelLabel,
    cases,
    passed: Number(stats.successes ?? 0),
    failed: Number(stats.failures ?? 0),
    errors: Number(stats.errors ?? 0),
    pass_rate: rate,
    cost_usd: costUnknown ? null : cost,
    tool_calls_per_sheet: toolCallsPerSheet,
    cost_cap_usd: cap,
    cost_per_sheet: costPerSheet,
    latency_p50_ms: latencyP50,
    latency_p95_ms: latencyP95,
    repair_rate: repairRate,
    final_failure_rate: failureRate,
    structural_legality: structuralRate,
    delivered_legality: deliveredRate,
    delivered_cases: deliveredCases,
    delivered_illegal: deliveredIllegal.length,
    model_error_rate: modelErrorRate,
    corrected_sheets: mechanicalIllegal.length,
    model_sheets: mechanicalCases,
    extra_attempts: extraAttempts,
    gate,
    problems,
  };
  writeFileSync(metricsPath, `${JSON.stringify(metrics, null, 2)}\n`);
}

process.stdout.write(report);
if (process.env.GITHUB_STEP_SUMMARY) {
  try {
    appendFileSync(process.env.GITHUB_STEP_SUMMARY, report);
  } catch (err) {
    process.stderr.write(`cannot write the step summary: ${err.message}\n`);
  }
}
if (problems.length > 0) {
  process.exit(1);
}
