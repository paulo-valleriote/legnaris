import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const css = readFileSync(
  path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../landing/demo_page.css'),
  'utf8',
);

describe('the demo page footer', () => {
  it('Happy path: the footer links are spaced by the 16 step token', () => {
    const rule = /\.lg-demo__footer \{([^}]*)\}/.exec(css);
    expect(rule).not.toBeNull();
    expect(rule?.[1]).toMatch(/display: flex;/);
    expect(rule?.[1]).toMatch(/gap: var\(--lg-space-16\);/);
  });
});
