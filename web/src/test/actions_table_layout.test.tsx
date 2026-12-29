import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { message } from '../l10n/strings';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import { PresetPlayView } from '../sheet/preset/play_view';
import { fifthCharacterSheet, fifthCharacterTemplate } from './fifth_fixtures';
import { renderPreset } from './preset_fixtures';
import { openTab } from './preset_tabs';

const here = path.dirname(fileURLToPath(import.meta.url));
const compose = readFileSync(path.resolve(here, '../sheet/preset/compose/compose.css'), 'utf8');

function renderActions(editing: boolean) {
  renderPreset(<PresetPlayView preset={presetFromConfig(fifthCharacterConfig)} />, {
    template: fifthCharacterTemplate(),
    sheet: fifthCharacterSheet(),
    editing,
  });
  openTab(message('sheet.tabs.actions'));
}

function visualOrder(section: string): string[] {
  const headers = [
    ...(document.querySelectorAll(
      `[data-preset-section="${section}"] .lg-compose-record__header .lg-compose-record__cell`,
    ) ?? []),
  ] as HTMLElement[];
  return headers
    .sort(
      (a, b) =>
        Number(a.style.getPropertyValue('--lg-cell-slot')) -
        Number(b.style.getPropertyValue('--lg-cell-slot')),
    )
    .map((cell) => cell.querySelector('.lg-compose-record__label')?.textContent ?? '');
}

describe('Actions as tables (desktop)', () => {
  it('Happy path: attacks read Name, Attack ability, Proficient, Misc, To hit, Damage, Damage bonus, Notes', () => {
    renderActions(true);
    expect(visualOrder('attacks')).toEqual([
      'Name',
      'Attack ability',
      'Proficient',
      'Misc',
      'To hit',
      'Damage',
      'Damage bonus',
      'Notes',
    ]);
  });

  it('Edge: the slot of a cell only reorders it through the desktop order rule', () => {
    expect(compose).toMatch(
      /@media \(min-width: 40\.01rem\) \{\s*\.lg-compose-record__cells > \.lg-compose-record__cell:not\(\.lg-compose-record__cell--full\) \{\s*order: var\(--lg-cell-slot, 0\);/,
    );
  });

  it('Happy path: resources read Name, Used, Max, Resource recharge', () => {
    renderActions(true);
    expect(visualOrder('resources')).toEqual(['Name', 'Used', 'Max', 'Resource recharge']);
  });

  it('Edge: every header column has a cell in each row, so a new column cannot land unplaced', () => {
    renderActions(false);
    for (const section of ['attacks', 'resources']) {
      const table = document.querySelector(`[data-preset-section="${section}"]`);
      const headerCells = table?.querySelectorAll(
        '.lg-compose-record__header .lg-compose-record__cell',
      );
      const row = table?.querySelector('.lg-compose-record__row');
      expect(headerCells?.length ?? 0).toBeGreaterThan(0);
      expect(row?.querySelectorAll('.lg-compose-record__cell')).toHaveLength(
        headerCells?.length ?? 0,
      );
    }
  });

  it('Happy path: the attacks and resources tables span the full width, one above the other', () => {
    expect(compose).toMatch(
      /\.lg-preset__columns\.lg-preset__columns--compose:has\(\s*> \.lg-preset__column > \[data-preset-section='attacks'\]\s*\) \{\s*grid-template-columns: minmax\(0, 1fr\);/,
    );
  });

  it('Edge: in play mode the row actions column and its lead are gone', () => {
    expect(compose).toMatch(
      /\.lg-preset--locked\s*\.lg-compose-record--tuned\s*\.lg-compose-record__lead \{\s*display: none;/,
    );
  });

  it('Happy path: every other row is striped', () => {
    expect(compose).toContain('.lg-compose-record__row:nth-child(even of .lg-compose-record__row)');
  });

  it('Edge: the stacked spec-list rules now apply to features only', () => {
    expect(compose).not.toContain(
      "[data-preset-section='attacks'],\n        [data-preset-section='resources'],\n        [data-preset-section='features']",
    );
  });
});
