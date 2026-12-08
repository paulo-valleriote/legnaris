import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const here = path.dirname(fileURLToPath(import.meta.url));
const css = readFileSync(path.resolve(here, '../landing/landing.css'), 'utf8');
const baseCss = readFileSync(path.resolve(here, '../theme/base.css'), 'utf8');
const tokensCss = readFileSync(path.resolve(here, '../theme/tokens.css'), 'utf8');

function blockFor(selector: string): string {
  return blockIn(css, selector);
}

function blockIn(scope: string, selector: string): string {
  const start = scope.indexOf(selector);
  expect(start, `${selector} is declared`).toBeGreaterThanOrEqual(0);
  return scope.slice(start, scope.indexOf('}', start));
}

const wideCss = css.slice(css.indexOf('@media (min-width: 64rem)'));

describe('landing polish contract', () => {
  it('Happy path: the page only animates through the one global reduced-motion rule', () => {
    expect(css).toMatch(/animation:/);
    expect(css).not.toContain('prefers-reduced-motion');
    expect(baseCss).toContain('@media (prefers-reduced-motion: reduce)');
    expect(baseCss).toMatch(/animation-duration:\s*0\.01ms/);
    expect(baseCss).toMatch(/transition-duration:\s*0\.01ms/);
  });

  it('Edge: the page forces a dark colour scheme and canvas whatever the theme', () => {
    expect(blockFor(':root:has(.lg-landing)')).toContain('color-scheme: dark');
    expect(blockFor('body:has(.lg-landing)')).toContain('background-color: var(--lg-color-stage)');
  });

  it('Edge: the top-bar action keeps the full touch target', () => {
    expect(blockFor('.lg-landing__bar .lg-landing__cta')).not.toContain('min-height');
  });

  it('Edge: the top bar is inset to the content edges at every width', () => {
    expect(blockFor('\n.lg-landing__bar {')).toContain('inset-inline: var(--lg-space-24)');
    const from40 = css.slice(css.indexOf('@media (min-width: 40rem)'));
    expect(blockIn(from40, '.lg-landing__bar {')).toContain('inset-inline: var(--lg-space-48)');
    expect(blockIn(wideCss, '.lg-landing__bar {')).toContain('inset-inline: var(--lg-space-48)');
  });

  it('Edge: the sticky CTA sits at the viewport foot and leaves room on wide screens', () => {
    expect(blockFor('.lg-landing__sticky')).toContain('position: fixed');
    const wide = css.slice(css.indexOf('@media (min-width: 40rem)'));
    expect(wide).toMatch(/\.lg-landing__sticky\s*\{[^}]*display:\s*none/);
  });

  it('Happy path: section titles and the closing title take the same display size', () => {
    expect(tokensCss).toMatch(/--lg-type-display-sm:\s*clamp\(/);
    expect(blockFor('.lg-landing__title {')).toContain('font-size: var(--lg-type-display-sm)');
    expect(blockFor('.lg-landing__close-title {')).toContain(
      'font-size: var(--lg-type-display-sm)',
    );
    expect(blockFor('.lg-landing__lead {')).toContain('font-size: var(--lg-type-18)');
  });

  it('Edge: the close is compact with less vertical padding than the other sections', () => {
    const sectionCss = css.slice(css.indexOf('@media (min-width: 56rem)'));
    expect(blockFor('.lg-landing__section {')).toContain('padding: var(--lg-space-96)');
    expect(blockFor('.lg-landing__close {')).toContain('padding-block: var(--lg-space-64)');
    expect(sectionCss).toContain('.lg-landing__section {');
    expect(sectionCss).toContain('padding-block: var(--lg-space-128)');
    expect(sectionCss).toMatch(
      /\.lg-landing__close\s*\{[^}]*padding-block:\s*var\(--lg-space-64\)/,
    );
  });

  it('Edge: the stacked photograph keeps the castle in frame and fades into the stage', () => {
    const photo = blockFor('.lg-landing__photo {');
    expect(photo).toContain('object-position: 84% 40%');
    expect(photo).toContain('mask-image');
    expect(blockFor('.lg-landing__scrim {')).toContain('linear-gradient');
  });

  it('Happy path: the stacked hero keeps the primary action above the fold', () => {
    expect(blockFor('.lg-landing__hero {')).toContain(
      'padding: calc(var(--lg-space-128) + var(--lg-space-32))',
    );
    expect(blockFor('.lg-landing__hero-visual {')).toContain(
      'height: var(--lg-size-landing-hero-photo-narrow)',
    );
    expect(blockFor('.lg-landing__hero-body .lg-landing__cta--primary {')).toContain('width: 100%');
  });

  it('Edge: the wide hero puts the photograph behind the upper part and keeps the sheet in flow', () => {
    expect(blockIn(wideCss, '.lg-landing__hero {')).toContain(
      'padding: calc(var(--lg-space-128) + var(--lg-space-12))',
    );
    expect(blockIn(wideCss, '.lg-landing__hero-visual {')).toContain(
      'height: var(--lg-size-landing-hero-photo)',
    );
    expect(blockIn(wideCss, '.lg-landing__photo {')).toContain('object-position: 100% 40%');
    expect(blockIn(wideCss, '.lg-landing__scrim {')).toContain('linear-gradient');
  });

  it('Edge: the spell-slot button keeps the full touch target', () => {
    expect(blockFor('.lg-hero-sheet__pips {')).toContain('min-height: var(--lg-size-control)');
  });

  it('Edge: limit-reached controls keep their disabled look through aria-disabled', () => {
    expect(blockFor(".lg-hero-sheet__step[aria-disabled='true'] {")).toContain('opacity: 0.4');
    expect(blockFor(".lg-hero-sheet__hp-button[aria-disabled='true'] {")).toContain('opacity: 0.4');
    expect(blockFor(".lg-hero-sheet__pips[aria-disabled='true'] {")).toContain('opacity: 0.5');
    expect(blockFor(".lg-hero-sheet__step:hover:not([aria-disabled='true']) {")).toContain(
      'border-color',
    );
    expect(blockFor(".lg-hero-sheet__hp-button:hover:not([aria-disabled='true']) {")).toContain(
      'border-color',
    );
  });

  it('Happy path: the stacked hero sheet is one bordered panel with stacked blocks', () => {
    const sheet = blockFor('\n.lg-hero-sheet {');
    expect(sheet).toContain('grid-template-columns: minmax(0, 1fr)');
    expect(sheet).toContain('background-color: var(--lg-color-stage-band)');
    expect(sheet).toContain('border-top: var(--lg-size-border-accent)');
    expect(blockFor('.lg-hero-sheet__column + .lg-hero-sheet__column {')).toContain(
      'border-top: var(--lg-size-hairline)',
    );
    expect(blockFor('.lg-hero-sheet__step {')).toContain('width: var(--lg-size-control)');
  });

  it('Happy path: the wide hero sheet is three hairline-divided columns under one accent rule', () => {
    const sheet = blockIn(wideCss, '.lg-hero-sheet {');
    expect(sheet).toContain('grid-template-columns: 1.15fr 1fr 1fr');
    expect(sheet).toContain('border-radius: 0');
    expect(sheet).toContain('background: none');
    expect(blockIn(wideCss, '.lg-hero-sheet__column + .lg-hero-sheet__column {')).toContain(
      'border-inline-start: var(--lg-size-hairline)',
    );
    expect(css).toContain('@keyframes lg-hero-sheet-recalc');
  });

  it('Edge: the campaign block is one ruled table, not a card and not numbered steps', () => {
    const table = blockFor('\n.lg-gm-table {');
    expect(table).toContain('border-top: var(--lg-size-border-accent)');
    expect(table).not.toContain('border-radius');
    expect(css).not.toContain('lg-gm-preview');
    expect(css).not.toContain('lg-landing__steps');
    expect(css).not.toContain('counter-reset: lg-step');
  });

  it('Happy path: the wide campaign table is three hairline-divided columns with aligned captions', () => {
    expect(blockIn(wideCss, '.lg-gm-table {')).toContain('grid-template-columns: 1fr 1.15fr 1fr');
    const column = blockIn(wideCss, '.lg-gm-table__column {');
    expect(column).toContain('grid-row: span 3');
    expect(column).toContain('grid-template-rows: subgrid');
    expect(blockIn(wideCss, '.lg-gm-table__column + .lg-gm-table__column {')).toContain(
      'border-inline-start: var(--lg-size-hairline)',
    );
    expect(blockIn(wideCss, '.lg-gm-table__column:first-child {')).toContain(
      'padding-inline-start: 0',
    );
    expect(blockIn(wideCss, '.lg-gm-table__column:last-child {')).toContain(
      'padding-inline-end: 0',
    );
  });

  it('Edge: below 64rem the campaign columns stack under one accent rule', () => {
    const table = blockFor('\n.lg-gm-table {');
    expect(table).toContain('flex-direction: column');
    expect(blockFor('.lg-gm-table__column + .lg-gm-table__column {')).toContain(
      'border-top: var(--lg-size-hairline)',
    );
  });

  it('Edge: campaign names and their meta stay on one line', () => {
    expect(blockFor('\n.lg-gm-table__name {')).toContain('white-space: nowrap');
    expect(blockFor('.lg-gm-table__meta,')).toContain('white-space: nowrap');
  });

  it('Edge: campaign names grow monotonically, 18 below 80rem and 30 from 80rem', () => {
    expect(blockFor('\n.lg-gm-table__name {')).toContain('font-size: var(--lg-type-18)');
    const from80 = css.slice(css.indexOf('@media (min-width: 80rem)'));
    expect(blockIn(from80, '.lg-gm-table__name {')).toContain('font-size: var(--lg-type-30)');
    const below80 = css.slice(0, css.indexOf('@media (min-width: 80rem)'));
    expect(below80).not.toMatch(/\.lg-gm-table__name\s*\{[^}]*--lg-type-30/);
  });

  it('Happy path: the close is one compact strip with the title free to take one line', () => {
    const closeBody = blockFor('.lg-landing__close-body {');
    expect(closeBody).toContain('flex-direction: column');
    expect(closeBody).toContain('gap: var(--lg-space-24)');
    const from40 = css.slice(css.indexOf('@media (min-width: 40rem)'));
    const wideBody = blockIn(from40, '.lg-landing__close-body {');
    expect(wideBody).toContain('flex-direction: row');
    expect(wideBody).toContain('flex-wrap: wrap');
    expect(wideBody).toContain('align-items: center');
    expect(wideBody).toContain('justify-content: space-between');
    expect(blockFor('.lg-landing__close-title {')).not.toContain('max-width');
  });

  it('Edge: the derived values flash from the text colour back to the accent', () => {
    const recalc = css.slice(css.indexOf('@keyframes lg-hero-sheet-recalc'));
    const block = recalc.slice(0, recalc.indexOf('@keyframes', 1));
    expect(block).toContain('color: var(--lg-color-stage-text)');
    expect(block).toContain('color: var(--lg-color-stage-accent)');
  });

  it('Edge: the mounted demo inherits the stage world through the landing remap', () => {
    expect(tokensCss).toMatch(/:root:has\(\.lg-shell\),\s*:root:has\(\.lg-landing\)/);
  });
});
