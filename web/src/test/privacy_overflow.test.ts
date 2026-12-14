import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const css = readFileSync(
  path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../legal/privacy.css'),
  'utf8',
);

describe('the licence page body', () => {
  it('Happy path: long licence URLs wrap instead of widening the page', () => {
    const rule = /\.lg-privacy__body \{([^}]*)\}/.exec(css);
    expect(rule).not.toBeNull();
    expect(rule?.[1]).toMatch(/overflow-wrap: anywhere;/);
  });
});
