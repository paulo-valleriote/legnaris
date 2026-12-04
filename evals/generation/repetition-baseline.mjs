import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';

const [round1Dir, round2Dir, outputDir] = process.argv.slice(2);
if (!round1Dir || !round2Dir || !outputDir) {
  process.stderr.write('usage: repetition-baseline.mjs <round-1-dir> <round-2-dir> <output-dir>\n');
  process.exit(2);
}

function readReport(dir) {
  const path = join(dir, 'repetition-report.json');
  if (!existsSync(path)) {
    throw new Error(`missing ${path}`);
  }
  return JSON.parse(readFileSync(path, 'utf8'));
}

function metric(first, second) {
  if (typeof first === 'number' && typeof second === 'number') {
    return { average: (first + second) / 2, noise: Math.abs(first - second) };
  }
  if (typeof first === 'number') {
    return { average: first, noise: null };
  }
  if (typeof second === 'number') {
    return { average: second, noise: null };
  }
  return { average: null, noise: null };
}

function combineCategory(first, second) {
  return {
    mean_jaccard: metric(first?.mean_jaccard, second?.mean_jaccard),
    repeated_name_rate: metric(first?.repeated_name_rate, second?.repeated_name_rate),
  };
}

function combineCategories(first, second, keys) {
  return Object.fromEntries(keys.map((key) => [key, combineCategory(first?.[key], second?.[key])]));
}

function roundSummary(report) {
  return {
    commit: report.commit,
    cost_cap_usd: report.cost_cap_usd,
    blocks: Object.fromEntries((report.blocks ?? []).map((block) => [
      block.id,
      {
        valid_samples: block.valid_samples,
        expected_samples: block.expected_samples,
        failures: block.failures,
        prompt_version: block.prompt_version,
        model: block.model,
        cost: block.cost,
      },
    ])),
  };
}

function formatNumber(value) {
  return typeof value === 'number' ? value.toFixed(3) : 'n/a';
}

function formatRate(value) {
  return typeof value === 'number' ? `${(value * 100).toFixed(1)}%` : 'n/a';
}

function formatCost(value) {
  return typeof value === 'number' ? value.toFixed(4) : 'n/a';
}

const first = readReport(round1Dir);
const second = readReport(round2Dir);
if (first.commit !== second.commit) {
  throw new Error(`the rounds used different commits: ${first.commit} and ${second.commit}`);
}
if (!first.commit || first.commit === 'unknown') {
  throw new Error('the round report has no commit');
}
if (Number(first.cost_cap_usd) !== Number(second.cost_cap_usd)) {
  throw new Error('the rounds used different cost caps');
}
if ((first.blocks ?? []).length === 0) {
  throw new Error('the round report has no blocks');
}
if ((first.blocks ?? []).length !== (second.blocks ?? []).length) {
  throw new Error('the rounds have different block counts');
}

const baselineBlocks = {};
const promptVersions = {};
for (const block of first.blocks ?? []) {
  const other = (second.blocks ?? []).find((candidate) => candidate.id === block.id);
  if (!other) {
    throw new Error(`block ${block.id} is missing from the second round`);
  }
  if (block.prompt_version !== other.prompt_version) {
    throw new Error(`block ${block.id} used different prompt versions`);
  }
  if (block.model !== other.model) {
    throw new Error(`block ${block.id} used different models`);
  }
  if (block.prompt_version === 'unknown' || block.model === 'unknown') {
    throw new Error(`block ${block.id} has no prompt version or model`);
  }
  if (block.failures > 0 || other.failures > 0) {
    throw new Error(`block ${block.id} has failed samples`);
  }
  promptVersions[block.id] = block.prompt_version;
  const categoryKeys = Object.keys(block.categories ?? {});
  const languageNames = [...new Set([...Object.keys(block.languages ?? {}), ...Object.keys(other.languages ?? {})])].sort();
  const languages = {};
  for (const language of languageNames) {
    const firstCategories = block.languages?.[language]?.categories ?? {};
    const secondCategories = other.languages?.[language]?.categories ?? {};
    const keys = [...new Set([...Object.keys(firstCategories), ...Object.keys(secondCategories)])];
    languages[language] = {
      categories: combineCategories(firstCategories, secondCategories, keys),
    };
  }
  baselineBlocks[block.id] = {
    concepts: Math.max(block.concepts ?? 0, other.concepts ?? 0),
    samples: Math.max(block.samples ?? 0, other.samples ?? 0),
    categories: combineCategories(block.categories, other.categories, categoryKeys),
    languages,
  };
}

const baseline = {
  schema_version: 1,
  generated_at: new Date().toISOString(),
  commit: first.commit,
  model: first.blocks?.[0]?.model ?? 'unknown',
  prompt_versions: promptVersions,
  cost_cap_usd: first.cost_cap_usd,
  target_jaccard_change: -0.2,
  rounds: {
    round_1: roundSummary(first),
    round_2: roundSummary(second),
  },
  blocks: baselineBlocks,
};

const lines = [
  '# Repetition baseline',
  '',
  `Commit: ${baseline.commit}`,
  '',
  `Model: ${baseline.model}`,
  '',
  `Cost cap: US$ ${Number(baseline.cost_cap_usd).toFixed(2)} per block`,
  '',
  'Target Jaccard change: -20%',
  '',
  '| Block | Prompt version |',
  '| --- | --- |',
];
for (const block of first.blocks ?? []) {
  lines.push(`| ${block.id} | ${block.prompt_version} |`);
}
lines.push(
  '',
  '## Averages and noise',
  '',
  '| Block | Category | Mean Jaccard | Jaccard noise | Repeated names | Repeated-name noise |',
  '| --- | --- | --- | --- | --- | --- |',
);
for (const block of first.blocks ?? []) {
  for (const category of Object.keys(block.categories ?? {})) {
    const result = baselineBlocks[block.id].categories[category];
    lines.push(`| ${block.id} | ${category} | ${formatNumber(result.mean_jaccard.average)} | ${formatNumber(result.mean_jaccard.noise)} | ${formatRate(result.repeated_name_rate.average)} | ${formatRate(result.repeated_name_rate.noise)} |`);
  }
}
lines.push(
  '',
  '## By language',
  '',
  '| Block | Language | Category | Mean Jaccard | Jaccard noise | Repeated names | Repeated-name noise |',
  '| --- | --- | --- | --- | --- | --- | --- |',
);
for (const block of first.blocks ?? []) {
  for (const language of Object.keys(baselineBlocks[block.id].languages).sort()) {
    for (const category of Object.keys(baselineBlocks[block.id].languages[language].categories)) {
      const result = baselineBlocks[block.id].languages[language].categories[category];
      lines.push(`| ${block.id} | ${language} | ${category} | ${formatNumber(result.mean_jaccard.average)} | ${formatNumber(result.mean_jaccard.noise)} | ${formatRate(result.repeated_name_rate.average)} | ${formatRate(result.repeated_name_rate.noise)} |`);
    }
  }
}
lines.push(
  '',
  '## Rounds',
  '',
  '| Round | Block | Samples | Failures | Cost (USD) |',
  '| --- | --- | --- | --- | --- |',
);
for (const [round, report] of [['round-1', first], ['round-2', second]]) {
  for (const block of report.blocks ?? []) {
    lines.push(`| ${round} | ${block.id} | ${block.valid_samples}/${block.expected_samples} | ${block.failures} | ${formatCost(block.cost?.total)} |`);
  }
}
const markdown = `${lines.join('\n')}\n`;

mkdirSync(outputDir, { recursive: true });
writeFileSync(join(outputDir, 'baseline.json'), `${JSON.stringify(baseline, null, 2)}\n`);
writeFileSync(join(outputDir, 'baseline.md'), markdown);
writeFileSync(join(outputDir, 'round-1.json'), `${JSON.stringify(first, null, 2)}\n`);
writeFileSync(join(outputDir, 'round-2.json'), `${JSON.stringify(second, null, 2)}\n`);
process.stdout.write(markdown);
