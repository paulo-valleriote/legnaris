import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { fieldTabDeclarations, tabsOfField } from '../sheet/preset/compose/piece_paths';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import type { PresetLayoutBlock } from '../sheet/preset/types';
import { installMatchMedia, setViewportWidth } from './match_media';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { PresetPlayView } from '../sheet/preset/play_view';
import { parseTemplateDetail } from '../api/models/template';
import { parseSheet } from '../api/models/sheet';
import { message } from '../l10n/strings';
import { renderPreset } from './preset_fixtures';
import { openTab } from './preset_tabs';
import goldenCharacter from '../../../testdata/templates/fifth_character_v1.json';

const OPEN_SETUP_KEYS = ['armorSetup', 'movementSetup', 'hitPointsSetup', 'savesSetup'];
const CLOSED_SETUP_KEYS = ['skillsSetup', 'spellcastingSetup'];
const SETUP_KEYS = [...OPEN_SETUP_KEYS, ...CLOSED_SETUP_KEYS];

function tabBlocks(id: string): readonly PresetLayoutBlock[] {
  const tab = fifthCharacterConfig.tabs?.find((entry) => entry.id === id);
  if (tab === undefined) {
    throw new Error(`missing tab ${id}`);
  }
  return tab.blocks;
}

function tabKeys(id: string): readonly string[] {
  return tabBlocks(id).flatMap((block) =>
    'columns' in block ? block.columns.flat() : block.sections,
  );
}

beforeEach(() => {
  installMatchMedia();
});

afterEach(() => {
  setViewportWidth(1280);
});

describe('LGN-664 layout', () => {
  it('Happy path: bio opens with the progress strip, then identity beside features', () => {
    expect(tabBlocks('bio')).toEqual([
      { sections: ['xp', 'progress'] },
      { columns: [['identity'], ['features']] },
    ]);
  });

  it('Happy path: config splits the setup groups into two columns', () => {
    expect(tabBlocks('config')).toEqual([
      {
        columns: [
          ['armorSetup', 'hitPointsSetup', 'spellcastingSetup'],
          ['movementSetup', 'savesSetup', 'skillsSetup', 'diceFormulas'],
        ],
      },
    ]);
  });

  it('Edge: no setup group or dice formulas disappears from the config tab', () => {
    const keys = tabKeys('config');
    for (const key of [...SETUP_KEYS, 'diceFormulas']) {
      expect(keys).toContain(key);
    }
    expect(keys).toHaveLength(SETUP_KEYS.length + 1);
  });

  it('Happy path: the long setup groups start closed and summarise their headline value', () => {
    const summaries: Record<string, string> = {
      skillsSetup: 'passive.perception',
      spellcastingSetup: 'spellcasting.saveDC',
    };
    for (const key of CLOSED_SETUP_KEYS) {
      const piece = fifthCharacterConfig.pieces.find((entry) => entry.key === key);
      expect(piece?.kind).toBe('fields');
      if (piece?.kind === 'fields') {
        expect(piece.openWide).toBeUndefined();
        expect(piece.open).toBeUndefined();
        expect(piece.summary).toBe(summaries[key]);
      }
    }
  });

  it('Edge: setup groups open on wide viewports only, except the long ones', () => {
    for (const key of ['identity', ...OPEN_SETUP_KEYS]) {
      const piece = fifthCharacterConfig.pieces.find((entry) => entry.key === key);
      expect(piece).toBeDefined();
      expect(piece && 'openWide' in piece ? piece.openWide : undefined).toBe(true);
    }
  });
});

describe('LGN-664 field to tab index', () => {
  it('Happy path: setup paths still map to the config tab only', () => {
    const declarations = fieldTabDeclarations(
      fifthCharacterConfig.tabs ?? [],
      fifthCharacterConfig.pieces,
    );
    expect(tabsOfField(declarations, 'combat.hp.base')).toEqual(['config']);
    expect(tabsOfField(declarations, 'armor.shield')).toEqual(['config']);
    expect(tabsOfField(declarations, 'spellcasting.saveDC')).toEqual(['config']);
  });
});

function renderConfig(width: number) {
  setViewportWidth(width);
  const sheet = parseSheet({
    id: '01a14236-21c9-7546-945e-40c46d1fcd71',
    template_id: 'fifth_character_v1',
    kind: 'character',
    name: 'Brenna',
    data: { identity: { name: 'Brenna', level: 5 } },
    created_at: '2026-11-20T10:00:00Z',
    updated_at: '2026-11-20T10:00:00Z',
  });
  renderPreset(<PresetPlayView preset={presetFromConfig(fifthCharacterConfig)} />, {
    template: parseTemplateDetail(goldenCharacter.data),
    sheet,
  });
  openTab(message('sheet.tabs.config'));
}

describe('LGN-664 rendering', () => {
  it('Happy path: short setup groups are open on a wide viewport, long ones closed', () => {
    renderConfig(1280);
    for (const key of SETUP_KEYS) {
      const group = document.querySelector<HTMLDetailsElement>(
        `[data-testid="compose-fields-${key}"]`,
      );
      expect(group?.open).toBe(OPEN_SETUP_KEYS.includes(key));
    }
  });

  it('Edge: setup groups start closed on a narrow viewport', () => {
    renderConfig(390);
    for (const key of SETUP_KEYS) {
      const group = document.querySelector<HTMLDetailsElement>(
        `[data-testid="compose-fields-${key}"]`,
      );
      expect(group?.open).toBe(false);
    }
  });
});
