import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const css = readFileSync(
  path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../landing/demo_page.css'),
  'utf8',
);

describe('the demo page header', () => {
  it('Happy path: the landing bar stays in flow so the title sits below it', () => {
    const rule = /\.lg-demo \.lg-landing__bar \{([^}]*)\}/.exec(css);
    expect(rule).not.toBeNull();
    expect(rule?.[1]).toMatch(/position: static;/);
    expect(rule?.[1]).toMatch(/width: 100%;/);
  });
});
