import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const here = path.dirname(fileURLToPath(import.meta.url));
const read = (relative: string) => readFileSync(path.resolve(here, '..', relative), 'utf8');

function ruleBody(css: string, selector: string): string {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\>:]/g, '\\$&');
  const match = new RegExp(`(?:^|\\n)\\s*${escaped}\\s*\\{([^}]*)\\}`).exec(css);
  return match?.[1] ?? '';
}

describe('dialog fits the viewport (LGN-672)', () => {
  const ui = read('ui/ui.css');
  const privacy = read('legal/privacy.css');

  it('Happy path: the panel is a flex column bounded by the dynamic viewport minus the scrim inset', () => {
    const panel = ruleBody(ui, '.lg-dialog__panel');
    expect(panel).toMatch(/display:\s*flex/);
    expect(panel).toMatch(/flex-direction:\s*column/);
    expect(panel).toMatch(/max-block-size:\s*calc\(100vh - var\(--lg-space-32\)\)/);
    expect(panel).toMatch(/max-block-size:\s*calc\(100dvh - var\(--lg-space-32\)\)/);
  });

  it('Edge: the bottom placement uses the whole dynamic viewport because its scrim has no inset', () => {
    expect(ruleBody(ui, '.lg-dialog__scrim--bottom .lg-dialog__panel')).toMatch(
      /max-block-size:\s*100dvh/,
    );
  });

  it('Happy path: the body is the only scroll region', () => {
    const body = ruleBody(ui, '.lg-dialog__body');
    expect(body).toMatch(/flex:\s*1 1 auto/);
    expect(body).toMatch(/min-block-size:\s*0/);
    expect(body).toMatch(/overflow-y:\s*auto/);
    expect(body).toMatch(/overscroll-behavior:\s*contain/);
    expect(ruleBody(ui, '.lg-dialog__panel > *')).toMatch(/flex:\s*none/);
  });

  it('Edge: the body keeps a focus ring inside its scroll box', () => {
    expect(ruleBody(ui, '.lg-dialog__body')).toMatch(
      /padding:\s*calc\(var\(--lg-focus-width\) \+ var\(--lg-focus-offset\)\)/,
    );
    expect(ruleBody(ui, '.lg-dialog__body')).toMatch(
      /margin:\s*calc\(\(var\(--lg-focus-width\) \+ var\(--lg-focus-offset\)\) \* -1\)/,
    );
    expect(ruleBody(ui, '.lg-dialog__body:focus-visible')).toMatch(/outline:/);
  });

  it('Edge: the privacy document no longer runs its own scroll region inside the body', () => {
    expect(ruleBody(privacy, '.lg-privacy-dialog__panel')).not.toMatch(/max-height/);
    expect(ruleBody(privacy, '.lg-privacy-dialog__scroll')).not.toMatch(/overflow-y/);
    expect(ruleBody(privacy, '.lg-privacy-dialog__scroll')).not.toMatch(/min-height/);
  });
});
