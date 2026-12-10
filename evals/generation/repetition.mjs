import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const SKILL_LABELS = {
  acrobatics: 'Acrobatics',
  animalHandling: 'Animal Handling',
  arcana: 'Arcana',
  athletics: 'Athletics',
  deception: 'Deception',
  history: 'History',
  insight: 'Insight',
  intimidation: 'Intimidation',
  investigation: 'Investigation',
  medicine: 'Medicine',
  nature: 'Nature',
  perception: 'Perception',
  performance: 'Performance',
  persuasion: 'Persuasion',
  religion: 'Religion',
  sleightOfHand: 'Sleight of Hand',
  stealth: 'Stealth',
  survival: 'Survival',
};

const here = dirname(fileURLToPath(import.meta.url));
const catalogDir = join(here, '../../backend/internal/sheet/catalog/data/srd-5.2.1+1');
let catalogCache;

function catalog() {
  if (catalogCache) {
    return catalogCache;
  }
  const read = (name) => JSON.parse(readFileSync(join(catalogDir, name), 'utf8'));
  catalogCache = {
    classes: read('classes.json').classes ?? [],
    species: read('species.json').species ?? [],
    lineages: read('species.json').lineages ?? [],
    backgrounds: read('backgrounds.json').backgrounds ?? [],
    subclasses: read('subclasses.json').subclasses ?? [],
    feats: read('feats.json').feats ?? [],
  };
  return catalogCache;
}

function catalogEntry(list, name) {
  const wanted = normalizeName(name ?? '');
  return list.find((entry) => normalizeName(entry.name) === wanted);
}

function catalogFixedFeatures(sheet) {
  const identity = sheet?.identity;
  if (!identity || typeof identity !== 'object') {
    return [];
  }
  const data = catalog();
  const level = Number(identity.level) || 1;
  const names = new Set();
  const classEntry = catalogEntry(data.classes, identity.class);
  if (classEntry) {
    for (const row of classEntry.levels ?? []) {
      if (Number(row.level) <= level) {
        for (const feature of row.features ?? []) {
          names.add(feature);
        }
      }
    }
  }
  const subclass = catalogEntry(data.subclasses, identity.subclass);
  if (subclass) {
    names.add(subclass.name);
    for (const feature of subclass.features ?? []) {
      if (Number(feature.level) <= level) {
        names.add(feature.name);
      }
    }
  }
  const species = catalogEntry(data.species, identity.species);
  if (species) {
    for (const trait of species.traits ?? []) {
      if (Number(trait.level) <= level) {
        names.add(trait.name);
      }
    }
    for (const option of species.options ?? []) {
      names.add(option.name);
    }
    for (const lineage of data.lineages) {
      if (lineage.species_id === species.id) {
        names.add(lineage.name);
      }
    }
  }
  const background = catalogEntry(data.backgrounds, identity.background);
  if (background) {
    const feat = data.feats.find((entry) => entry.id === background.feat_id);
    if (feat) {
      names.add(feat.name);
    }
  }
  for (const feat of data.feats) {
    if (feat.name) {
      names.add(feat.name);
    }
  }
  return [...names];
}

function packageTexts(sheet) {
  const identity = sheet?.identity;
  if (!identity || typeof identity !== 'object') {
    return [];
  }
  const data = catalog();
  const texts = [];
  const classEntry = catalogEntry(data.classes, identity.class);
  for (const equipment of classEntry?.starting_equipment ?? []) {
    if (equipment.text) {
      texts.push(normalizeName(equipment.text));
    }
  }
  const background = catalogEntry(data.backgrounds, identity.background);
  for (const equipment of background?.equipment ?? []) {
    if (equipment.text) {
      texts.push(normalizeName(equipment.text));
    }
  }
  return texts;
}

function catalogFixedSpells(sheet) {
  const identity = sheet?.identity;
  if (!identity || typeof identity !== 'object') {
    return [];
  }
  const data = catalog();
  const level = Number(identity.level) || 1;
  const names = new Set();
  const species = catalogEntry(data.species, identity.species);
  if (species) {
    for (const spell of species.spells ?? []) {
      if (spell.always_prepared && Number(spell.level) <= level) {
        names.add(spell.name);
      }
    }
    for (const lineage of data.lineages) {
      if (lineage.species_id !== species.id) {
        continue;
      }
      for (const spell of lineage.spells ?? []) {
        if (spell.always_prepared && Number(spell.level) <= level) {
          names.add(spell.name);
        }
      }
    }
  }
  const subclass = catalogEntry(data.subclasses, identity.subclass);
  if (subclass) {
    for (const prepared of subclass.prepared_spells ?? []) {
      if (Number(prepared.class_level) <= level && (prepared.option ?? '') === '') {
        names.add(prepared.name);
      }
    }
  }
  return [...names];
}

function toolNames(sheet) {
  const text = sheet?.identity?.tools;
  if (typeof text !== 'string') {
    return [];
  }
  return text.split(',').map((value) => value.trim()).filter((value) => value !== '');
}

function packageTextWords(text) {
  return new Set(normalizeName(text).replace(/[^\p{L}\p{N}' ]/gu, ' ').split(/\s+/).filter(Boolean));
}

function stemCandidates(word) {
  const candidates = new Set([word]);
  if (word.endsWith('ies')) {
    candidates.add(`${word.slice(0, -3)}y`);
  }
  if (word.endsWith('s')) {
    candidates.add(word.slice(0, -1));
  }
  if (word.endsWith('es')) {
    candidates.add(word.slice(0, -2));
  }
  return candidates;
}

function packageContains(texts, name) {
  const words = normalizeName(name).replace(/[^\p{L}\p{N}' ]/gu, ' ').split(/\s+/).filter(Boolean).map(stemCandidates);
  for (const text of texts) {
    const textWords = new Set();
    for (const word of packageTextWords(text)) {
      for (const candidate of stemCandidates(word)) {
        textWords.add(candidate);
      }
    }
    if (words.length > 0 && words.every((candidates) => [...candidates].some((candidate) => textWords.has(candidate)))) {
      return true;
    }
  }
  return false;
}

function freeEquipmentNames(names, fixed, concept, sheet) {
  const texts = packageTexts(sheet);
  const tools = toolNames(sheet).map(normalizeName);
  return names.filter((name) => {
    const normalized = normalizeName(name);
    if (fixed.some((value) => normalized === value || normalized.includes(value))) {
      return false;
    }
    if (tools.some((tool) => normalized === tool || normalized.includes(tool) || tool.includes(normalized))) {
      return false;
    }
    if (packageContains(texts, name)) {
      return false;
    }
    return !appearsInConcept(name, concept);
  });
}

const CATEGORIES = {
  character: [
    { key: 'spells', label: 'Spells', extract: (sheet) => recordNames(sheet?.spells?.list) },
    { key: 'skills', label: 'Skills', extract: (sheet) => skillNames(sheet?.skills) },
    { key: 'features', label: 'Features', extract: (sheet) => recordNames(sheet?.features?.list) },
    { key: 'equipment', label: 'Equipment', extract: (sheet) => recordNames(sheet?.inventory?.items) },
  ],
  npc: [
    { key: 'skills', label: 'Skills', extract: (sheet) => skillNames(sheet?.skills) },
    { key: 'features', label: 'Features', extract: (sheet) => recordNames(sheet?.traits) },
    { key: 'actions', label: 'Actions', extract: (sheet) => recordNames(sheet?.actions) },
    { key: 'resources', label: 'Resources', extract: (sheet) => recordNames(sheet?.resources) },
  ],
  enemy: [
    { key: 'skills', label: 'Skills', extract: (sheet) => skillNames(sheet?.skills) },
    { key: 'features', label: 'Features', extract: (sheet) => recordNames(sheet?.traits) },
    { key: 'actions', label: 'Actions', extract: (sheet) => recordNames(sheet?.actions) },
    { key: 'resources', label: 'Resources', extract: (sheet) => recordNames(sheet?.resources) },
  ],
};

function recordNames(value) {
  if (!value || typeof value !== 'object') {
    return [];
  }
  let records;
  if (Array.isArray(value)) {
    records = value;
  } else if (value.list && typeof value.list === 'object') {
    records = Object.values(value.list);
  } else {
    records = Object.values(value);
  }
  return records
    .map((record) => record?.name)
    .filter((name) => typeof name === 'string' && name.trim() !== '');
}

function skillNames(skills) {
  if (!skills || typeof skills !== 'object') {
    return [];
  }
  return Object.entries(skills)
    .filter(([, value]) => Number(value?.rank) > 0)
    .map(([key]) => SKILL_LABELS[key] ?? key);
}

function normalizeName(value) {
  return String(value).trim().toLowerCase().replace(/\s+/g, ' ');
}

function appearsInConcept(name, concept) {
  const escaped = name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  return new RegExp(`(^|[^\\p{L}\\p{N}])${escaped}([^\\p{L}\\p{N}]|$)`, 'iu').test(concept);
}

function fixedNames(fixed, key) {
  const values = fixed?.[key];
  return Array.isArray(values) ? values.map(normalizeName).filter((value) => value !== '') : [];
}

function freeNames(names, fixed, concept) {
  return names.filter((name) => {
    const normalized = normalizeName(name);
    if (fixed.some((value) => normalized === value || normalized.includes(value))) {
      return false;
    }
    return !appearsInConcept(name, concept);
  });
}

function jaccard(left, right) {
  const first = new Set(left.map(normalizeName));
  const second = new Set(right.map(normalizeName));
  if (first.size === 0 && second.size === 0) {
    return null;
  }
  let intersection = 0;
  for (const value of first) {
    if (second.has(value)) {
      intersection++;
    }
  }
  const union = first.size + second.size - intersection;
  return union === 0 ? null : intersection / union;
}

function summarizeSets(sets) {
  const pairs = [];
  for (let left = 0; left < sets.length; left++) {
    for (let right = left + 1; right < sets.length; right++) {
      const value = jaccard(sets[left], sets[right]);
      if (value !== null) {
        pairs.push(value);
      }
    }
  }
  const occurrences = sets.flat();
  const unique = new Set(occurrences.map(normalizeName)).size;
  return {
    jaccard: pairs.length > 0 ? pairs.reduce((sum, value) => sum + value, 0) / pairs.length : null,
    pairs: pairs.length,
    repeated_name_rate: occurrences.length > 0 ? (occurrences.length - unique) / occurrences.length : null,
    occurrences: occurrences.length,
    unique_names: unique,
  };
}

function aggregate(concepts, key) {
  const jaccards = concepts
    .map((concept) => concept.categories[key].jaccard)
    .filter((value) => typeof value === 'number');
  const repeats = concepts
    .map((concept) => concept.categories[key].repeated_name_rate)
    .filter((value) => typeof value === 'number');
  const fullJaccards = concepts
    .map((concept) => concept.categories[key].full_mean_jaccard)
    .filter((value) => typeof value === 'number');
  const fullRepeats = concepts
    .map((concept) => concept.categories[key].full_repeated_name_rate)
    .filter((value) => typeof value === 'number');
  return {
    concepts: jaccards.length,
    mean_jaccard: jaccards.length > 0 ? jaccards.reduce((sum, value) => sum + value, 0) / jaccards.length : null,
    repeated_name_rate: repeats.length > 0 ? repeats.reduce((sum, value) => sum + value, 0) / repeats.length : null,
    full_mean_jaccard: fullJaccards.length > 0 ? fullJaccards.reduce((sum, value) => sum + value, 0) / fullJaccards.length : null,
    full_repeated_name_rate: fullRepeats.length > 0 ? fullRepeats.reduce((sum, value) => sum + value, 0) / fullRepeats.length : null,
  };
}

function readSheet(path) {
  if (!existsSync(path)) {
    return null;
  }
  try {
    const parsed = JSON.parse(readFileSync(path, 'utf8'));
    return parsed && typeof parsed === 'object' && !Array.isArray(parsed) ? parsed : null;
  } catch {
    return null;
  }
}

function readInfo(path) {
  if (!existsSync(path)) {
    return {};
  }
  try {
    return JSON.parse(readFileSync(path, 'utf8'));
  } catch {
    return {};
  }
}

function ledgerCost(path) {
  if (!existsSync(path)) {
    return { known: 0, unknown: 0, total: 0 };
  }
  let known = 0;
  let unknown = 0;
  let total = 0;
  for (const line of readFileSync(path, 'utf8').split('\n')) {
    if (line.trim() === '') {
      continue;
    }
    try {
      const entry = JSON.parse(line);
      if (entry.known === true && typeof entry.cost_usd === 'number') {
        known++;
        total += entry.cost_usd;
      } else {
        unknown++;
      }
    } catch {
      unknown++;
    }
  }
  return { known, unknown, total };
}

function formatRate(value) {
  return value === null ? 'n/a' : `${(value * 100).toFixed(1)}%`;
}

function formatJaccard(value) {
  return value === null ? 'n/a' : value.toFixed(3);
}

function formatCost(cost) {
  if (cost.known === 0 && cost.unknown === 0) {
    return 'n/a';
  }
  const base = cost.total.toFixed(4);
  return cost.unknown > 0 ? `${base} (+${cost.unknown} unknown)` : base;
}

const manifestPath = process.argv[2];
const samplesDir = process.argv[3];
const outputDir = process.argv[4] ?? process.cwd();
const blocksFilter = process.argv[5] ?? 'all';
const capArg = process.argv[6];
if (!manifestPath || !samplesDir) {
  process.stderr.write('usage: repetition.mjs <cases.json> <samples-dir> [output-dir] [blocks] [cap-usd]\n');
  process.exit(2);
}

const manifest = JSON.parse(readFileSync(manifestPath, 'utf8'));
const selectedBlocks = new Set(String(blocksFilter).split(',').map((value) => value.trim()).filter(Boolean));
const blocks = (manifest.blocks ?? []).filter((block) => selectedBlocks.has('all') || selectedBlocks.has(block.id));
if (blocks.length === 0) {
  throw new Error(`no blocks match ${JSON.stringify(blocksFilter)}`);
}
const cap = capArg !== undefined && capArg !== '' ? Number(capArg) : Number(manifest.cost_cap_usd ?? 1);
if (!Number.isFinite(cap) || cap <= 0) {
  throw new Error(`invalid cost cap ${JSON.stringify(capArg ?? manifest.cost_cap_usd)}`);
}
const blockResults = [];
let failedSamples = 0;

for (const block of blocks) {
  const categories = CATEGORIES[block.kind];
  if (!categories) {
    throw new Error(`unknown block kind ${JSON.stringify(block.kind)}`);
  }
  const concepts = [];
  let validSamples = 0;
  const expectedSamples = (block.concepts?.length ?? 0) * Number(block.samples ?? 0);
  for (const concept of block.concepts ?? []) {
    const sheets = [];
    let failures = 0;
    for (let sample = 1; sample <= Number(block.samples ?? 0); sample++) {
      const path = join(samplesDir, block.id, concept.id, `sample-${String(sample).padStart(2, '0')}.json`);
      const sheet = readSheet(path);
      if (sheet === null) {
        failures++;
        continue;
      }
      sheets.push(sheet);
    }
    validSamples += sheets.length;
    const result = {
      id: concept.id,
      concept: concept.concept,
      profile: concept.profile ?? '',
      language: concept.language ?? 'en',
      samples: Number(block.samples ?? 0),
      valid_samples: sheets.length,
      failures,
      categories: {},
    };
    for (const category of categories) {
      const fixed = fixedNames(concept.fixed, category.key);
      const sets = sheets.map((sheet) => {
        if (category.key === 'equipment') {
          return freeEquipmentNames(category.extract(sheet), fixed, concept.concept, sheet);
        }
        if (category.key === 'features') {
          return freeNames(category.extract(sheet), [...fixed, ...catalogFixedFeatures(sheet).map(normalizeName)], concept.concept);
        }
        if (category.key === 'spells') {
          return freeNames(category.extract(sheet), [...fixed, ...catalogFixedSpells(sheet).map(normalizeName)], concept.concept);
        }
        return freeNames(category.extract(sheet), fixed, concept.concept);
      });

      const fullSets = sheets.map((sheet) => freeNames(category.extract(sheet), fixed, concept.concept));
      const full = summarizeSets(fullSets);
      result.categories[category.key] = {
        ...summarizeSets(sets),
        full_mean_jaccard: full.jaccard,
        full_repeated_name_rate: full.repeated_name_rate,
      };
    }
    concepts.push(result);
  }
  failedSamples += expectedSamples - validSamples;
  const cost = ledgerCost(join(outputDir, `cost-${block.id}.jsonl`));
  const info = readInfo(join(outputDir, `info-${block.id}.json`));
  const languageNames = [...new Set(concepts.map((concept) => concept.language))].sort();
  const languages = Object.fromEntries(languageNames.map((language) => {
    const subset = concepts.filter((concept) => concept.language === language);
    return [language, {
      concepts: subset.length,
      categories: Object.fromEntries(categories.map((category) => [category.key, aggregate(subset, category.key)])),
    }];
  }));
  blockResults.push({
    id: block.id,
    template_id: block.template_id,
    kind: block.kind,
    samples: Number(block.samples ?? 0),
    concepts: concepts.length,
    expected_samples: expectedSamples,
    valid_samples: validSamples,
    failures: expectedSamples - validSamples,
    cost,
    prompt_version: info.prompt_version ?? 'unknown',
    model: info.model ?? 'unknown',
    categories: Object.fromEntries(categories.map((category) => [category.key, aggregate(concepts, category.key)])),
    languages,
    details: concepts,
  });
}

const commit = process.env.EVAL_COMMIT ?? 'unknown';
const lines = [
  '## Repetition evals (Jaccard)',
  '',
  `Commit: ${commit}`,
  '',
  `Blocks: ${blockResults.map((block) => block.id).join(', ')}`,
  '',
  '| Block | Concepts | Samples | Failed samples | Cost (USD) | Cap (USD) |',
  '| --- | --- | --- | --- | --- | --- |',
];
for (const block of blockResults) {
  lines.push(`| ${block.id} | ${block.concepts} | ${block.valid_samples}/${block.expected_samples} | ${block.failures} | ${formatCost(block.cost)} | ${cap.toFixed(2)} |`);
}
lines.push('', '| Block | Prompt version | Model |', '| --- | --- | --- |');
for (const block of blockResults) {
  lines.push(`| ${block.id} | ${block.prompt_version} | ${block.model} |`);
}
lines.push(
  '',
  '| Block | Category | Concepts | Mean Jaccard | Repeated names |',
  '| --- | --- | --- | --- | --- |',
);
for (const block of blockResults) {
  for (const category of CATEGORIES[block.kind]) {
    const result = block.categories[category.key];
    lines.push(`| ${block.id} | ${category.label} | ${result.concepts} | ${formatJaccard(result.mean_jaccard)} | ${formatRate(result.repeated_name_rate)} |`);
  }
}
lines.push(
  '',
  '| Block | Language | Category | Concepts | Mean Jaccard | Repeated names |',
  '| --- | --- | --- | --- | --- | --- |',
);
for (const block of blockResults) {
  for (const language of Object.keys(block.languages).sort()) {
    for (const category of CATEGORIES[block.kind]) {
      const result = block.languages[language].categories[category.key];
      lines.push(`| ${block.id} | ${language} | ${category.label} | ${result.concepts} | ${formatJaccard(result.mean_jaccard)} | ${formatRate(result.repeated_name_rate)} |`);
    }
  }
}
lines.push(
  '',
  '| Block | Category | Full mean Jaccard (informative) |',
  '| --- | --- | --- |',
);
for (const block of blockResults) {
  for (const category of CATEGORIES[block.kind]) {
    const result = block.categories[category.key];
    lines.push(`| ${block.id} | ${category.label} | ${formatJaccard(result.full_mean_jaccard)} |`);
  }
}
if (failedSamples > 0) {
  lines.push('', `Failed samples: ${failedSamples}. See the sample-*.error files under the artifact directory.`);
}
const report = `${lines.join('\n')}\n`;

mkdirSync(outputDir, { recursive: true });
writeFileSync(join(outputDir, 'repetition-report.md'), report);
writeFileSync(join(outputDir, 'repetition-report.json'), `${JSON.stringify({ schema_version: 1, commit, cost_cap_usd: cap, blocks: blockResults }, null, 2)}\n`);
process.stdout.write(report);
process.exitCode = failedSamples > 0 ? 1 : 0;
