import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';

const root = process.argv[2];
if (!root) {
  process.stderr.write('usage: spend.mjs <artifact-dir>\n');
  process.exit(2);
}

let total = 0;
let unknown = 0;
let entries = 0;

function walk(directory) {
  if (!existsSync(directory)) {
    return;
  }
  for (const name of readdirSync(directory)) {
    const path = join(directory, name);
    let stat;
    try {
      stat = statSync(path);
    } catch {
      continue;
    }
    if (stat.isDirectory()) {
      walk(path);
      continue;
    }
    if (!/^cost-.*\.jsonl$/.test(name)) {
      continue;
    }
    for (const line of readFileSync(path, 'utf8').split('\n')) {
      if (line.trim() === '') {
        continue;
      }
      entries++;
      let entry;
      try {
        entry = JSON.parse(line);
      } catch {
        unknown++;
        continue;
      }
      if (entry.known === true && typeof entry.cost_usd === 'number') {
        total += entry.cost_usd;
      } else {
        unknown++;
      }
    }
  }
}

walk(root);
process.stdout.write(`${JSON.stringify({ total, unknown, entries })}\n`);
