import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import {
  fifthCharacterConfig,
  fifthDemoCharacterConfig,
} from '../sheet/preset/compose/configs/fifth_character';
import { presetFromConfig } from '../sheet/preset/compose/adapter';

const here = path.dirname(fileURLToPath(import.meta.url));
const read = (relative: string) => readFileSync(path.resolve(here, '..', relative), 'utf8');

function ruleBody(css: string, selector: string): string {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\>]/g, '\\$&');
  const match = new RegExp(`(?:^|\\n)\\s*${escaped}\\s*\\{([^}]*)\\}`).exec(css);
  return match?.[1] ?? '';
}

describe('sheet layout across the tabs', () => {
  const tests: { name: string; file: string; selector: string; expected: RegExp }[] = [
    {
      name: 'Happy path: the tab bar scrolls sideways only, so no vertical scrollbar appears',
      file: 'ui/ui.css',
      selector: '.lg-tab-bar',
      expected: /overflow-y:\s*hidden/,
    },
    {
      name: 'Happy path: sections in a sheet column are separated by 24',
      file: 'sheet/preset/preset.css',
      selector: '.lg-preset__column',
      expected: /gap:\s*var\(--lg-space-24\)/,
    },
    {
      name: 'Edge: the sheet body keeps its tight 8 between blocks',
      file: 'sheet/preset/preset.css',
      selector: '.lg-preset__body',
      expected: /gap:\s*var\(--lg-space-8\)/,
    },
    {
      name: 'Happy path: the status board leads with the vitals strip above hit points',
      file: 'sheet/preset/preset.css',
      selector: ".lg-preset__status > [data-preset-section='vitals']",
      expected: /order:\s*-1/,
    },
    {
      name: 'Edge: the vitals strip takes its column count from the content',
      file: 'sheet/preset/preset.css',
      selector: '.lg-preset__status .lg-compose-stats',
      expected: /repeat\(auto-fit,\s*minmax\(min\(100%,\s*8rem\),\s*1fr\)\)/,
    },
    {
      name: 'Edge: a long vital label stays on one line',
      file: 'sheet/preset/preset.css',
      selector: '.lg-preset__status .lg-compose-stat__label',
      expected: /white-space:\s*nowrap/,
    },
    {
      name: 'Happy path: a roll button in a record keeps its own width instead of floating centred',
      file: 'sheet/preset/compose/compose.css',
      selector: '.lg-compose-record__control > .lg-compose-record__roll',
      expected: /flex:\s*0 0 auto/,
    },
    {
      name: 'Happy path: on desktop a read-only record row leads with its number in a narrow column',
      file: 'sheet/preset/compose/compose.css',
      selector: '.lg-preset--locked .lg-compose-record__name::before',
      expected: /content:\s*counter\(lg-record\)/,
    },
    {
      name: 'Edge: hidden row actions take no room in a read-only row',
      file: 'sheet/preset/compose/compose.css',
      selector: '.lg-preset--locked .lg-compose-record__actions',
      expected: /display:\s*none/,
    },
    {
      name: 'Happy path: calculated totals in a panel read as tiles',
      file: 'sheet/preset/compose/compose.css',
      selector: '.lg-preset__panel .lg-compose-fields__row--derived',
      expected: /background:\s*var\(--lg-color-inset\)/,
    },
    {
      name: 'Edge: calculated rows outside a panel keep the hairline row',
      file: 'sheet/preset/compose/compose.css',
      selector: '.lg-compose-fields__row--derived',
      expected: /border-block-end:\s*var\(--lg-size-hairline\) solid var\(--lg-color-border\)/,
    },
  ];

  for (const testCase of tests) {
    it(testCase.name, () => {
      expect(ruleBody(read(testCase.file), testCase.selector)).toMatch(testCase.expected);
    });
  }

  it('Edge: a missing selector reads as an empty rule', () => {
    expect(ruleBody('.lg-a { color: red; }', '.lg-b')).toBe('');
  });

  it('Error: the new record and field rules use no literal colours or pixel values', () => {
    const css = read('sheet/preset/compose/compose.css');
    const block = css.slice(
      css.indexOf('.lg-compose-record__control > .lg-compose-record__roll'),
      css.indexOf('.lg-compose-record__empty'),
    );
    expect(block).not.toMatch(/#[0-9a-f]{3,8}\b|\b\d+px\b|rgb\(/i);
  });
});

describe('Actions tab order and tracker', () => {
  const css = read('sheet/preset/preset.css');

  it('Happy path: death saves and hit dice open below a hairline divider', () => {
    expect(
      ruleBody(
        css,
        ".lg-preset__body > .lg-preset__columns:has([data-preset-section='deathSavesSuccesses'])",
      ),
    ).toMatch(/border-block-start:\s*var\(--lg-size-hairline\)/);
  });

  it('Happy path: the XP row spans its column', () => {
    expect(
      ruleBody(read('sheet/preset/compose/xp.css'), "[data-preset-section='xp'] .lg-xp"),
    ).toMatch(/inline-size:\s*100%/);
  });
});

describe('rests live in the sheet toolbar', () => {
  const tabSections = (config: typeof fifthCharacterConfig) =>
    (config.tabs ?? []).flatMap((tab) =>
      tab.blocks.flatMap((block) => ('sections' in block ? block.sections : block.columns.flat())),
    );

  it.each([
    ['Happy path: the character sheet', fifthCharacterConfig],
    ['Edge: the demo character inherits it', fifthDemoCharacterConfig],
  ])('%s puts the rests in the header toolbar and no tab', (_name, config) => {
    expect(config.header.toolbar).toBe('rests');
    expect(tabSections(config)).not.toContain('rests');
  });

  it('Happy path: the preset exposes the toolbar and keeps it out of the section list', () => {
    const preset = presetFromConfig(fifthCharacterConfig);
    expect(preset.Toolbar).toBeDefined();
    expect(preset.sections.map((section) => section.key)).not.toContain('rests');
  });

  it('Edge: a config without a toolbar key exposes no toolbar', () => {
    const preset = presetFromConfig({
      ...fifthCharacterConfig,
      header: { ...fifthCharacterConfig.header, toolbar: undefined },
    });
    expect(preset.Toolbar).toBeUndefined();
  });

  it('Edge: a toolbar key that names no piece exposes no toolbar', () => {
    const preset = presetFromConfig({
      ...fifthCharacterConfig,
      header: { ...fifthCharacterConfig.header, toolbar: 'missing' },
    });
    expect(preset.Toolbar).toBeUndefined();
  });
});

describe('read-only text boxes in play', () => {
  const css = read('sheet/preset/compose/compose.css');

  it('Happy path: a read-only textarea drops the field fill like a read-only input', () => {
    const start = css.indexOf('.lg-preset--locked input.lg-field:disabled,');
    const rule = css.slice(start, css.indexOf('}', start));
    expect(rule).toContain('.lg-preset--locked textarea.lg-field[readonly]');
    expect(rule).toMatch(/background-color:\s*transparent/);
  });

  it('Edge: a read-only textarea shows no resize handle', () => {
    expect(ruleBody(css, '.lg-preset--locked textarea.lg-field[readonly]')).toMatch(
      /resize:\s*none/,
    );
  });
});

describe('play-mode values in records', () => {
  const css = read('sheet/preset/compose/compose.css');

  it('Happy path: a locked toggle keeps full strength instead of the dimmed disabled look', () => {
    expect(ruleBody(css, '.lg-preset--locked .lg-field__toggle:disabled')).toMatch(/opacity:\s*1/);
  });

  it('Happy path: an editable number in a stacked record is a compact box at the end of the row', () => {
    const start = css.indexOf('> .lg-field__slot:has(.lg-field--numeric-wrapper)');
    const rule = css.slice(start, css.indexOf('}', start));
    expect(rule).toMatch(/flex:\s*0 0 6rem/);
    expect(rule).toMatch(/margin-inline-start:\s*auto/);
  });

  it('Edge: a choice shown as a select lines up with the other values on the right', () => {
    const start = css.indexOf(
      'select.lg-field {',
      css.indexOf('.lg-compose-record__cell\n    select.lg-field'),
    );
    const rule = css.slice(start, css.indexOf('}', start));
    expect(rule).toMatch(/text-align-last:\s*end/);
  });
});

describe('fills removed from the tab bar and ability modifiers', () => {
  const ui = read('ui/ui.css');
  const compose = read('sheet/preset/compose/compose.css');

  it('Happy path: the tab bar takes the page background, so it reads as part of the page', () => {
    expect(ruleBody(ui, '.lg-tab-bar')).toMatch(/background:\s*var\(--lg-color-bg\)/);
  });

  it('Edge: the overflow fade ends on the same page background', () => {
    expect(ruleBody(ui, '.lg-tab-bar::after')).toContain('var(--lg-color-bg)');
  });

  it('Happy path: an ability modifier has no fill at rest and a hover fill as its roll cue', () => {
    expect(ruleBody(compose, '.lg-compose-ability .lg-compose-ability__modifier')).toMatch(
      /background-color:\s*transparent/,
    );
    expect(
      ruleBody(compose, '.lg-compose-ability .lg-compose-ability__modifier:hover:not(:disabled)'),
    ).toMatch(/background-color:\s*var\(--lg-color-surface-hover\)/);
  });
});

describe('hit points inside the status board', () => {
  const compose = read('sheet/preset/compose/compose.css');

  it('Happy path: the hit points card draws no border of its own and lines up with the vitals', () => {
    const rule = ruleBody(compose, '.lg-preset .lg-compose-hp');
    expect(rule).toMatch(/border:\s*var\(--lg-size-hairline\) solid transparent/);
    expect(rule).toMatch(/padding:\s*var\(--lg-space-12\)/);
  });

  it('Edge: at 0 hit points the danger outline still shows', () => {
    expect(ruleBody(compose, '.lg-preset .lg-compose-hp.lg-compose-hp--down')).toMatch(
      /border-color:\s*var\(--lg-color-danger\)/,
    );
  });
});
