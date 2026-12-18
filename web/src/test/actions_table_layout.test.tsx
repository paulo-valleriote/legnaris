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

function rowLabels(section: string): string[] {
  const firstRow = document.querySelector(
    `[data-preset-section="${section}"] .lg-compose-record__row`,
  );
  return [...(firstRow?.querySelectorAll('.lg-compose-record__label') ?? [])].map(
    (label) => label.textContent ?? '',
  );
}

function orderOf(section: string, child: number): number | undefined {
  const match = new RegExp(
    String.raw`\[data-preset-section='${section}'\] \.lg-compose-record__cell:nth-child\(${child}\) \{\s*order: (\d+);`,
  ).exec(compose);
  return match === null ? undefined : Number(match[1]);
}

function visualOrder(section: string): string[] {
  const labels = rowLabels(section);
  return labels
    .map((label, index) => ({ label, order: orderOf(section, index + 1) }))
    .sort((a, b) => (a.order ?? 0) - (b.order ?? 0))
    .map((entry) => entry.label);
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

  it('Happy path: resources read Name, Used, Max, Resource recharge', () => {
    renderActions(true);
    expect(visualOrder('resources')).toEqual(['Name', 'Used', 'Max', 'Resource recharge']);
  });

  it('Edge: every template column has an order, so a new column cannot land unplaced', () => {
    renderActions(false);
    for (const section of ['attacks', 'resources']) {
      const labels = rowLabels(section);
      expect(labels.length).toBeGreaterThan(0);
      labels.forEach((_label, index) => {
        expect(orderOf(section, index + 1)).toBeDefined();
      });
    }
  });

  it('Happy path: the attacks and resources tables span the full width, one above the other', () => {
    expect(compose).toMatch(
      /\.lg-preset__columns\.lg-preset__columns--compose:has\(\s*> \.lg-preset__column > \[data-preset-section='attacks'\]\s*\) \{\s*grid-template-columns: minmax\(0, 1fr\);/,
    );
  });

  it('Edge: in play mode the row actions column and its lead are gone', () => {
    expect(compose).toMatch(
      /\.lg-preset--locked\s*:is\(\[data-preset-section='attacks'\], \[data-preset-section='resources'\]\)\s*\.lg-compose-record__lead \{\s*display: none;/,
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
