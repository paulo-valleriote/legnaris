import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { screen, within } from '@testing-library/react';
import { message } from '../l10n/strings';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import { RecordTable } from '../sheet/preset/compose/record_table';
import type { PresetConfig, PresetRecordTablePiece } from '../sheet/preset/compose/types';
import { PresetPlayView } from '../sheet/preset/play_view';
import {
  fifthCharacterSheet,
  fifthCharacterSheetData,
  fifthCharacterTemplate,
} from './fifth_fixtures';
import { installMatchMedia, setViewportWidth } from './match_media';
import { renderPreset } from './preset_fixtures';
import { openTab } from './preset_tabs';

const SPELL = 'r0123456789abcdef0123456789abcdef';

function spellsPiece(config: PresetConfig): PresetRecordTablePiece {
  const piece = config.pieces.find(
    (candidate): candidate is PresetRecordTablePiece =>
      candidate.kind === 'recordTable' && candidate.key === 'spells',
  );
  if (piece === undefined) {
    throw new Error('no spells table');
  }
  return piece;
}

function spellSheet(flags: Record<string, unknown>) {
  return fifthCharacterSheet({
    data: {
      ...fifthCharacterSheetData(),
      spells: {
        list: {
          [SPELL]: {
            name: 'Bless',
            level: 1,
            prepared: 1,
            concentration: 0,
            ritual: 0,
            notes: '',
            position: 0,
            ...flags,
          },
        },
      },
    },
  });
}

function renderSpells(
  flags: Record<string, unknown>,
  editing: boolean,
  piece = spellsPiece(fifthCharacterConfig),
) {
  return renderPreset(<RecordTable piece={piece} />, {
    template: fifthCharacterTemplate(),
    sheet: spellSheet(flags),
    editing,
  });
}

function spellRow(): HTMLElement {
  const row = document.querySelector<HTMLElement>('[data-testid="compose-record-row"]');
  if (row === null) {
    throw new Error('no spell row');
  }
  return row;
}

beforeEach(() => {
  installMatchMedia();
});

afterEach(() => {
  setViewportWidth(1280);
});

describe('spell flags in play mode', () => {
  it('Happy path: Prepared stays a live toggle while Concentration and Ritual read as marks', () => {
    renderSpells({ concentration: 1 }, false);
    const row = within(spellRow());

    expect(row.getByRole('checkbox', { name: 'Prepared' })).toBeEnabled();
    expect(
      row.getByRole('img', { name: `Concentration: ${message('record.on')}` }),
    ).toHaveAttribute('data-on', 'true');
    expect(row.getByRole('img', { name: `Ritual: ${message('record.off')}` })).toHaveAttribute(
      'data-on',
      'false',
    );
    expect(row.queryByRole('checkbox', { name: 'Concentration' })).toBeNull();
  });

  it('Edge: an on mark draws a check icon and an off mark draws none', () => {
    renderSpells({ concentration: 1 }, false);
    const row = within(spellRow());

    expect(
      row.getByRole('img', { name: `Concentration: ${message('record.on')}` }).querySelector('svg'),
    ).not.toBeNull();
    expect(
      row.getByRole('img', { name: `Ritual: ${message('record.off')}` }).querySelector('svg'),
    ).toBeNull();
  });

  it('Edge: a missing flag value reads as off', () => {
    renderSpells({ ritual: undefined }, false);

    expect(
      within(spellRow()).getByRole('img', { name: `Ritual: ${message('record.off')}` }),
    ).toBeInTheDocument();
  });

  it('Happy path: editing turns every flag back into a toggle', () => {
    renderSpells({}, true);
    const row = within(spellRow());

    for (const name of ['Prepared', 'Concentration', 'Ritual']) {
      expect(row.getByRole('checkbox', { name })).toBeEnabled();
    }
    expect(row.queryByRole('img')).toBeNull();
  });

  it('Edge: without play columns, Prepared is a mark too', () => {
    renderSpells({}, false, { kind: 'recordTable', key: 'spells', list: 'spells.list' });

    expect(
      within(spellRow()).getByRole('img', { name: `Prepared: ${message('record.on')}` }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('checkbox')).toBeNull();
  });
});

describe('the Actions status panel', () => {
  function renderActions(width: number) {
    setViewportWidth(width);
    renderPreset(<PresetPlayView preset={presetFromConfig(fifthCharacterConfig)} />, {
      template: fifthCharacterTemplate(),
      sheet: fifthCharacterSheet(),
    });
    openTab(message('sheet.tabs.actions'));
  }

  it('Happy path: death saves and Hit Dice share one panel in two columns', () => {
    renderActions(1280);
    const panel = document.querySelector<HTMLElement>('.lg-preset__panel');

    expect(panel).not.toBeNull();
    const columns = panel?.querySelector('.lg-preset__columns');
    expect(columns?.querySelectorAll(':scope > .lg-preset__column')).toHaveLength(2);
    expect(panel?.querySelector('[data-preset-section="deathSavesSuccesses"]')).not.toBeNull();
    expect(panel?.querySelector('[data-preset-section="hitDicePrimary"]')).not.toBeNull();
    expect(panel?.querySelector('[data-preset-section="attacks"]')).toBeNull();
  });

  it('Edge: a narrow viewport flattens the columns but keeps the panel', () => {
    renderActions(390);
    const panel = document.querySelector<HTMLElement>('.lg-preset__panel');

    expect(panel).not.toBeNull();
    expect(panel?.querySelector('.lg-preset__columns')).toBeNull();
    expect(panel?.querySelector('[data-preset-section="deathSavesFailures"]')).not.toBeNull();
    expect(panel?.querySelector('[data-preset-section="hitDicePrimary"]')).not.toBeNull();
  });
});
