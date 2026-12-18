import { describe, expect, it } from 'vitest';
import { within } from '@testing-library/react';
import { message } from '../l10n/strings';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { fieldTabDeclarations, piecePaths, tabsOfField } from '../sheet/preset/compose/piece_paths';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import { PresetPlayView } from '../sheet/preset/play_view';
import type { PresetLayoutBlock } from '../sheet/preset/types';
import { renderPreset } from './preset_fixtures';
import { openTab } from './preset_tabs';
import { parseTemplateDetail } from '../api/models/template';
import { parseSheet } from '../api/models/sheet';
import goldenCharacter from '../../../testdata/templates/fifth_character_v1.json';

function tabBlocks(id: string): readonly PresetLayoutBlock[] {
  const tab = fifthCharacterConfig.tabs?.find((entry) => entry.id === id);
  if (tab === undefined) {
    throw new Error(`missing tab ${id}`);
  }
  return tab.blocks;
}

function renderFifth(spellcasting: Record<string, unknown> = {}) {
  const sheet = parseSheet({
    id: '01a14236-21c9-7546-945e-40c46d1fcd71',
    template_id: 'fifth_character_v1',
    kind: 'character',
    name: 'Brenna',
    data: { identity: { name: 'Brenna', level: 5 }, spellcasting, coins: { gp: 12 } },
    created_at: '2026-11-20T10:00:00Z',
    updated_at: '2026-11-20T10:00:00Z',
  });
  const preset = presetFromConfig(fifthCharacterConfig);
  return renderPreset(<PresetPlayView preset={preset} />, {
    template: parseTemplateDetail(goldenCharacter.data),
    sheet,
  });
}

describe('LGN-663 layout', () => {
  it('Happy path: actions stack attacks, resources, then death saves and Hit Dice in one panel', () => {
    expect(tabBlocks('actions')).toEqual([
      { sections: ['attacks'] },
      { sections: ['resources'] },
      {
        columns: [
          ['deathSavesSuccesses', 'deathSavesFailures'],
          ['hitDicePrimary', 'hitDiceD6', 'hitDiceD8', 'hitDiceD10', 'hitDiceD12'],
        ],
        panel: true,
      },
    ]);
  });

  it('Happy path: magic opens with a readout panel, then slots, then spells', () => {
    expect(tabBlocks('magic')).toEqual([
      { sections: ['spellcastingReadout'], panel: true },
      { sections: ['spellSlots'] },
      { sections: ['spells'] },
    ]);
  });

  it('Happy path: gear opens with the coins panel above the inventory', () => {
    expect(tabBlocks('gear')).toEqual([
      { sections: ['coins'], panel: true },
      { sections: ['inventory'] },
    ]);
  });
});

describe('LGN-663 readout paths', () => {
  it('Edge: the readout declares no paths for the field tab index', () => {
    const readout = fifthCharacterConfig.pieces.find(
      (piece) => piece.key === 'spellcastingReadout',
    );
    expect(readout).toBeDefined();
    expect(piecePaths(readout!).paths).toEqual([]);
  });

  it('Happy path: readout paths still map to the setup tab only', () => {
    const declarations = fieldTabDeclarations(
      fifthCharacterConfig.tabs ?? [],
      fifthCharacterConfig.pieces,
    );
    expect(tabsOfField(declarations, 'spellcasting.saveDC')).toEqual(['config']);
    expect(tabsOfField(declarations, 'spellcasting.attack')).toEqual(['config']);
  });
});

describe('LGN-663 rendering', () => {
  it('Happy path: the magic readout shows the spellcasting values as read-only text', () => {
    const { container } = renderFifth({ saveDC: 14, attack: 6, abilityMod: 3, preparedLimit: 4 });
    openTab(message('sheet.tabs.magic'));
    const readout = container.querySelector('[data-testid="compose-readout"]') as HTMLElement;
    expect(readout).not.toBeNull();
    expect(within(readout).getByText('14')).toBeDefined();
    expect(within(readout).getByText('6')).toBeDefined();
    expect(readout.querySelector('[data-field-path]')).toBeNull();
    expect(readout.querySelector('button, input')).toBeNull();
  });

  it('Edge: the magic readout has no field path, so the setup editor is the only one', () => {
    const { container } = renderFifth({ saveDC: 14 });
    openTab(message('sheet.tabs.magic'));
    expect(container.querySelectorAll('[data-field-path="spellcasting.saveDC"]')).toHaveLength(0);
  });

  it('Happy path: gear renders the coins panel with its fields once', () => {
    const { container } = renderFifth();
    openTab(message('sheet.tabs.gear'));
    const panel = container.querySelector('.lg-preset__panel') as HTMLElement;
    expect(panel).not.toBeNull();
    expect(panel.querySelectorAll('[data-field-path="coins.gp"]')).toHaveLength(1);
    expect(container.querySelectorAll('[data-field-path="coins.gp"]')).toHaveLength(1);
  });
});
