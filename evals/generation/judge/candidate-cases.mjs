import { existsSync, readFileSync, writeFileSync } from 'node:fs';

const args = process.argv.slice(2);
const getArg = (name, fallback = '') => {
  const index = args.indexOf(name);
  return index >= 0 && index + 1 < args.length ? args[index + 1] : fallback;
};

const casesPath = getArg('--cases', new URL('./cases.jsonl', import.meta.url).pathname);
const tracePath = getArg('--trace');
const suite = getArg('--suite');
const outPath = getArg('--out');
if (!tracePath || !suite || !outPath) {
  process.stderr.write('candidate-cases.mjs needs --trace <trace.jsonl> --suite <suite> --out <cases.jsonl>\n');
  process.exit(2);
}

const sheets = new Map();
if (existsSync(tracePath)) {
  for (const line of readFileSync(tracePath, 'utf8').split('\n')) {
    if (line.trim() === '') continue;
    const entry = JSON.parse(line);
    if (entry.status !== 'success' || !entry.assembled_sheet) continue;
    sheets.set(entry.concept, entry.assembled_sheet);
  }
}

const rows = [];
for (const line of readFileSync(casesPath, 'utf8').split('\n')) {
  if (line.trim() === '') continue;
  const item = JSON.parse(line);
  if (item.suite !== suite) continue;
  const sheet = sheets.get(item.concept);
  if (!sheet) continue;
  rows.push({ ...item, sheet });
}

writeFileSync(outPath, rows.map((row) => JSON.stringify(row)).join('\n') + (rows.length > 0 ? '\n' : ''));
process.stdout.write(`${JSON.stringify({ suite, cases: rows.length })}\n`);
