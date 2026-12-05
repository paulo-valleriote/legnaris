import { describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { PresetConfig, PresetFieldsPiece } from '../sheet/preset/compose/types';
import { FieldsGroup } from '../sheet/preset/compose/fields_group';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import { fifthStatBlockConfig } from '../sheet/preset/compose/configs/fifth_stat_block';
import { valueAtPath } from '../api/models/sheet';
import {
  fifthCharacterSheet,
  fifthCharacterTemplate,
  fifthStatBlockSheet,
  fifthStatBlockTemplate,
} from './fifth_fixtures';
import { renderPreset } from './preset_fixtures';

function fieldsPiece(config: PresetConfig, key: string): PresetFieldsPiece {
  const piece = config.pieces.find(
    (candidate): candidate is PresetFieldsPiece =>
      candidate.kind === 'fields' && candidate.key === key,
  );
  if (piece === undefined) {
    throw new Error(`the config has no ${key} fields piece`);
  }
  return piece;
}

function choiceGatedPaths(config: PresetConfig): readonly string[] {
  return config.pieces.flatMap((piece) =>
    piece.kind === 'fields'
      ? piece.fields.filter((entry) => entry.showWhen !== undefined).map((entry) => entry.path)
      : [],
  );
}

function baseRow(): Element | null {
  return document.querySelector('[data-field-path="armor.base"]');
}

function armorChoice(): HTMLSelectElement {
  return screen.getByRole('combobox', { name: 'Armor' }) as HTMLSelectElement;
}

describe('the armor base row', () => {
  it('Happy path: armor.base is the only choice-gated control in both presets', () => {
    expect(choiceGatedPaths(fifthCharacterConfig)).toEqual(['armor.base']);
    expect(choiceGatedPaths(fifthStatBlockConfig)).toEqual(['armor.base']);
  });

  it('Happy path: the character hides the base while no armor is worn', () => {
    renderPreset(<FieldsGroup piece={fieldsPiece(fifthCharacterConfig, 'armorSetup')} />, {
      template: fifthCharacterTemplate(),
      sheet: fifthCharacterSheet(),
    });

    expect(armorChoice()).toHaveValue('armor.choiceNone');
    expect(baseRow()).toBeNull();
  });

  it('Happy path: choosing light armor draws the base and a new base feeds the save', async () => {
    const user = userEvent.setup();
    const { store } = renderPreset(
      <FieldsGroup piece={fieldsPiece(fifthCharacterConfig, 'armorSetup')} />,
      { template: fifthCharacterTemplate(), sheet: fifthCharacterSheet() },
    );

    await user.selectOptions(armorChoice(), 'armor.choiceLight');

    const row = baseRow();
    expect(row).not.toBeNull();
    const input = screen.getByRole('textbox', { name: 'Armor class base' });
    expect(input).toHaveValue('10');

    await user.clear(input);
    await user.type(input, '15');

    expect(store.getPendingDelta()).toEqual({
      armor: { choiceNone: 0, choiceLight: 1, base: 15 },
    });
  });

  it('Edge: an armor choice that ignores the base hides it and keeps the base value', async () => {
    const user = userEvent.setup();
    const { store } = renderPreset(
      <FieldsGroup piece={fieldsPiece(fifthCharacterConfig, 'armorSetup')} />,
      { template: fifthCharacterTemplate(), sheet: fifthCharacterSheet() },
    );

    await user.selectOptions(armorChoice(), 'armor.choiceLight');
    const input = screen.getByRole('textbox', { name: 'Armor class base' });
    await user.clear(input);
    await user.type(input, '15');

    await user.selectOptions(armorChoice(), 'armor.choiceMonk');

    expect(baseRow()).toBeNull();
    expect(valueAtPath(store.getState().data, 'armor.base')).toBe(15);

    await user.selectOptions(armorChoice(), 'armor.choiceLight');
    expect(screen.getByRole('textbox', { name: 'Armor class base' })).toHaveValue('15');
  });

  it('Edge: the stat block draws the base for natural armor and hides it for none', async () => {
    const user = userEvent.setup();
    renderPreset(<FieldsGroup piece={fieldsPiece(fifthStatBlockConfig, 'combatSetup')} />, {
      template: fifthStatBlockTemplate(),
      sheet: fifthStatBlockSheet(),
    });

    expect(baseRow()).toBeNull();

    await user.selectOptions(armorChoice(), 'armor.choiceNatural');
    expect(baseRow()).not.toBeNull();

    await user.selectOptions(armorChoice(), 'armor.choiceBarbarian');
    expect(baseRow()).toBeNull();
  });
});
