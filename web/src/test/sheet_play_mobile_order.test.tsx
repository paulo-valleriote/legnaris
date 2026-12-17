import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import { createApiClient } from '../api/client';
import { message } from '../l10n/strings';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import type { PresetLayoutBlock } from '../sheet/preset/types';
import {
  FIFTH_CHARACTER_SHEET_ID,
  fifthCharacterSheetPayload,
  fifthCharacterTemplatePayload,
} from './fifth_fixtures';
import { createFakeTransport, successOutcome } from './fake_transport';
import { setViewportWidth } from './match_media';
import { renderApp } from './render';
import { openTab } from './preset_tabs';

const BASE_URL = 'http://api.test';
const here = path.dirname(fileURLToPath(import.meta.url));
const presetCss = readFileSync(path.resolve(here, '../sheet/preset/preset.css'), 'utf8');

function tabSections(blocks: readonly PresetLayoutBlock[]): string[] {
  return blocks.flatMap((block) =>
    'columns' in block ? block.columns.flat() : [...block.sections],
  );
}

async function openFifth(width: number) {
  setViewportWidth(width);
  const fake = createFakeTransport(
    successOutcome(fifthCharacterSheetPayload()),
    successOutcome(fifthCharacterTemplatePayload()),
    successOutcome({}),
  );
  renderApp(`/sheets/${FIFTH_CHARACTER_SHEET_ID}`, {
    client: createApiClient({ baseUrl: BASE_URL, transport: fake.transport }),
  });
  await screen.findByTestId('sheet-name');
  return { fake };
}

function sectionOrder(): string[] {
  return [...document.querySelectorAll<HTMLElement>('[data-preset-section]')]
    .filter((element) => element.childElementCount > 0)
    .map((element) => element.dataset.presetSection ?? '');
}

describe('the mobile preset section order', () => {
  it('Happy path: phone DOM order follows each tab as one column', async () => {
    await openFifth(390);

    for (const tab of fifthCharacterConfig.tabs ?? []) {
      openTab(message(tab.label));
      expect(sectionOrder()).toEqual(tabSections(tab.blocks));
    }
  });

  it('Happy path: keyboard tab order follows the mobile visual order', async () => {
    await openFifth(390);

    const sections = [...document.querySelectorAll<HTMLElement>('[data-preset-section]')];
    const position = new Map(sections.map((section, index) => [section, index]));
    const body = screen.getByTestId('sheet-play');
    const focusables = [
      ...body.querySelectorAll<HTMLElement>('button, input, select, textarea, a[href], [tabindex]'),
    ].filter(
      (element) =>
        !element.hasAttribute('disabled') &&
        element.getAttribute('tabindex') !== '-1' &&
        element.closest('[hidden]') === null &&
        element.closest('[role="tablist"]') === null,
    );

    const reached = focusables.map((element) => {
      const section = element.closest<HTMLElement>('[data-preset-section]');
      return section === null ? -1 : (position.get(section) ?? -1);
    });

    expect(focusables.length).toBeGreaterThan(0);
    expect(reached.filter((index) => index < 0)).toEqual([]);
    expect(reached).toEqual([...reached].sort((a, b) => a - b));
    expect(focusables.some((element) => Number(element.getAttribute('tabindex')) > 0)).toBe(false);
  });

  it('Edge: 1440 Overview draws the status board above the ability and skill columns', async () => {
    await openFifth(1440);

    expect(document.querySelectorAll('[data-preset-section]').length).toBeGreaterThan(0);
    const columns = [...document.querySelectorAll<HTMLElement>('.lg-preset__column')];
    expect(columns).toHaveLength(2);
    expect(sectionOrder().slice(0, 3)).toEqual(['hitPoints', 'vitals', 'conditionsSummary']);
    expect(sectionOrder().indexOf('conditions')).toBeGreaterThan(
      sectionOrder().indexOf('hitPoints'),
    );
    expect(document.querySelector('[data-preset-section="abilities"]')).not.toBeNull();
    expect(document.querySelector('[data-preset-section="skills"]')).not.toBeNull();

    openTab(message('sheet.tabs.magic'));
    expect(document.querySelector('[data-preset-section="spells"]')).not.toBeNull();
  });

  it('Edge: 1100 keeps the column blocks and their narrower track rule', async () => {
    await openFifth(1100);

    expect(document.querySelectorAll('[data-preset-section]').length).toBeGreaterThan(0);
    expect(document.querySelectorAll('.lg-preset__column')).toHaveLength(2);
    expect(presetCss.slice(presetCss.indexOf('@media (max-width: 68.75rem)'))).toMatch(
      /grid-template-columns:\s*180px minmax\(0, 1fr\)/,
    );
  });
});
