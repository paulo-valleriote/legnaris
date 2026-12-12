import { createHash } from 'node:crypto';
import { appendFileSync, existsSync, readFileSync, writeFileSync } from 'node:fs';

const args = process.argv.slice(2);
const getArg = (name, fallback = '') => {
  const index = args.indexOf(name);
  return index >= 0 && index + 1 < args.length ? args[index + 1] : fallback;
};
const flag = (name) => args.includes(name);

const casesPath = getArg('--cases', new URL('./cases.jsonl', import.meta.url).pathname);
const split = getArg('--split', 'tuning');
const suite = getArg('--suite', '');
const model = getArg('--model', 'deepseek/deepseek-v4.1-flash-1017');
const iteration = getArg('--iteration', '1');
const cap = Number(getArg('--cap', '1.00'));
const outputPath = getArg('--output', '');
const ledgerPath = getArg('--ledger', '');
const responsesPath = getArg('--responses', '');
const rubricPath = new URL(getArg('--rubric', './rubric-v1.md'), import.meta.url);
const promptPath = new URL(getArg('--prompt', './prompt-v1.md'), import.meta.url);
const schemaPath = new URL('./schema.json', import.meta.url);
const baseURL = (process.env.LLM_BASE_URL || 'https://openrouter.ai/api/v1').replace(/\/$/, '');
const maxTokens = Number(process.env.JUDGE_MAX_TOKENS || '16000');
const reasoningEffort = process.env.JUDGE_REASONING_EFFORT || 'medium';

const rubric = readFileSync(rubricPath, 'utf8');
const prompt = readFileSync(promptPath, 'utf8');
const schema = JSON.parse(readFileSync(schemaPath, 'utf8'));
const hash = (value) => createHash('sha256').update(value).digest('hex').slice(0, 12);
const versionName = (url) => url.pathname.split('/').pop().replace(/\.md$/, '');
const rubricVersion = `${versionName(rubricPath)}+${hash(rubric)}`;
const promptVersion = `${versionName(promptPath)}+${hash(prompt)}`;
const system = `${prompt}\n\n## Rubric\n\n${rubric}\n\nReturn only JSON matching the supplied schema.`;

const cases = readFileSync(casesPath, 'utf8')
  .split('\n')
  .filter((line) => line.trim() !== '')
  .map((line) => JSON.parse(line))
  .filter((item) => item.split === split)
  .filter((item) => suite === '' || item.suite === suite);

if (flag('--info')) {
  const counts = {};
  for (const item of cases) counts[item.suite] = (counts[item.suite] || 0) + 1;
  process.stdout.write(`${JSON.stringify({ cases: cases.length, counts, split, suite: suite || 'all', model, rubric_version: rubricVersion, prompt_version: promptVersion, reasoning_effort: reasoningEffort, max_tokens: maxTokens, temperature: 0, cap }, null, 2)}\n`);
  process.exit(0);
}
if (!outputPath || !ledgerPath) {
  process.stderr.write('run.mjs needs --output and --ledger (or --info)\n');
  process.exit(2);
}
if (!Number.isFinite(cap) || cap <= 0) {
  process.stderr.write('run.mjs needs a positive --cap\n');
  process.exit(2);
}
if (cases.length === 0) {
  process.stderr.write(`run.mjs found no cases for split=${split} suite=${suite || 'all'}\n`);
  process.exit(2);
}

const apiKey = process.env.LLM_API_KEY || '';
if (!apiKey && !responsesPath) {
  process.stderr.write('LLM_API_KEY is not set\n');
  process.exit(2);
}

const responses = new Map();
if (responsesPath) {
  for (const line of readFileSync(responsesPath, 'utf8').split('\n')) {
    if (line.trim() === '') continue;
    const item = JSON.parse(line);
    responses.set(item.id, item);
  }
}

function ledgerEntries() {
  if (!existsSync(ledgerPath)) return [];
  return readFileSync(ledgerPath, 'utf8').split('\n').filter((line) => line.trim() !== '').map((line) => JSON.parse(line));
}
function ledgerTotal() {
  return ledgerEntries().filter((entry) => entry.known === true && typeof entry.cost_usd === 'number').reduce((sum, entry) => sum + entry.cost_usd, 0);
}
function ledgerHasUnknown() {
  return ledgerEntries().some((entry) => entry.known !== true);
}
function recordCost(cost, known) {
  appendFileSync(ledgerPath, `${JSON.stringify({ model, rubric_version: rubricVersion, prompt_version: promptVersion, known, cost_usd: known ? cost : undefined, at: new Date().toISOString() })}\n`);
}
function block(reason) {
  writeFileSync(`${ledgerPath}.blocked`, `${reason}\n`);
}
function validJudge(value) {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return false;
  const keys = Object.keys(value).sort();
  if (JSON.stringify(keys) !== JSON.stringify(['coherence', 'fidelity', 'language', 'specificity'])) return false;
  for (const key of keys) {
    const item = value[key];
    if (!item || typeof item !== 'object' || Array.isArray(item)) return false;
    if (typeof item.justification !== 'string' || item.justification.trim() === '') return false;
    if (!Number.isInteger(item.score) || item.score < 1 || item.score > 3) return false;
    if (Object.keys(item).sort().join(',') !== 'justification,score') return false;
  }
  return true;
}

async function callModel(item) {
  if (responsesPath) {
    const fixture = responses.get(item.id);
    if (!fixture) throw new Error(`missing fixture for ${item.id}`);
    return { choices: [{ message: { content: fixture.content } }], usage: fixture.usage, model: fixture.model || model };
  }
  const response = await fetch(`${baseURL}/chat/completions`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${apiKey}`, 'Content-Type': 'application/json' },
    body: JSON.stringify({
      model,
      provider: { require_parameters: true, allow_fallbacks: true },
      temperature: 0,
      max_tokens: maxTokens,
      reasoning: { effort: reasoningEffort },
      response_format: { type: 'json_schema', json_schema: { name: 'judge', strict: true, schema } },
      messages: [
        { role: 'system', content: system },
        { role: 'user', content: `Concept:\n${item.concept}\n\nAssembled sheet:\n${JSON.stringify(item.sheet, null, 2)}` },
      ],
    }),
  });
  if (!response.ok) throw new Error(`judge provider HTTP ${response.status}`);
  return response.json();
}

function extract(response) {
  const cost = response?.usage?.cost;
  if (typeof cost !== 'number' || !Number.isFinite(cost) || cost < 0) throw new Error('judge response has no known cost');
  const choice = response?.choices?.[0];
  const content = choice?.message?.content;
  if (typeof content !== 'string' || content.trim() === '') {
    const finish = choice?.finish_reason || 'unknown';
    const completion = response?.usage?.completion_tokens ?? 'unknown';
    const reasoning = response?.usage?.completion_tokens_details?.reasoning_tokens ?? 'unknown';
    const error = new Error(`judge response has no content (finish_reason=${finish}, completion_tokens=${completion}, reasoning_tokens=${reasoning})`);
    error.cost = cost;
    error.finishReason = choice?.finish_reason ?? null;
    throw error;
  }
  let parsed;
  const finishReason = choice?.finish_reason ?? null;
  try {
    parsed = JSON.parse(content);
  } catch (error) {
    error.cost = cost;
    error.finishReason = finishReason;
    throw error;
  }
  if (!validJudge(parsed)) {
    const error = new Error('judge response does not match the rubric schema');
    error.cost = cost;
    error.finishReason = finishReason;
    throw error;
  }
  return { parsed, cost, model: response.model || model, finishReason };
}

let failed = false;
for (const item of cases) {
  let lastError = '';
  let result = null;
  let totalCost = 0;
  let attempts = 0;
  let lastFinish = null;
  for (let attempt = 0; attempt <= 2; attempt++) {
    attempts = attempt + 1;
    if (ledgerHasUnknown()) {
      block('judge cost is unknown');
      lastError = 'judge cost is unknown';
      break;
    }
    if (ledgerTotal() > cap) {
      block(`judge cost cap ${cap} exceeded`);
      lastError = `cost cap ${cap} exceeded`;
      break;
    }
    const started = Date.now();
    try {
      const response = await callModel(item);
      const extracted = extract(response);
      totalCost += extracted.cost;
      recordCost(extracted.cost, true);
      result = { ...extracted, latency: Date.now() - started };
      break;
    } catch (error) {
      const response = error?.response;
      const cost = error?.cost ?? response?.usage?.cost;
      if (typeof cost === 'number' && Number.isFinite(cost)) {
        totalCost += cost;
        recordCost(cost, true);
      } else {
        recordCost(0, false);
      }
      lastError = error instanceof Error ? error.message : String(error);
      lastFinish = error?.finishReason ?? null;
    }
  }
  const entry = {
    id: item.id,
    suite: item.suite,
    split: item.split,
    iteration: Number(iteration),
    status: result ? 'judged' : 'not_judged',
    scores: result ? result.parsed : undefined,
    model: result ? result.model : model,
    rubric_version: rubricVersion,
    prompt_version: promptVersion,
    reasoning_effort: reasoningEffort,
    temperature: 0,
    attempts,
    finish_reason: result ? result.finishReason : lastFinish,
    cost_usd: totalCost,
    latency_ms: result ? result.latency : 0,
    at: new Date().toISOString(),
    error: result ? undefined : lastError,
  };
  appendFileSync(outputPath, `${JSON.stringify(entry)}\n`);
  if (!result) failed = true;
}
if (failed) process.exitCode = 1;
