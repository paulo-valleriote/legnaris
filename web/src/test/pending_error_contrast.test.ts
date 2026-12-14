import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const css = readFileSync(
  path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../sheet/preset/preset.css'),
  'utf8',
);

describe('the pending card error', () => {
  it('Happy path: it uses the danger colour that reads on the card', () => {
    const rule = /\.lg-pending-card__error \{([^}]*)\}/.exec(css);
    expect(rule).not.toBeNull();
    expect(rule?.[1]).toMatch(/color: var\(--lg-color-danger\);/);
  });
});
