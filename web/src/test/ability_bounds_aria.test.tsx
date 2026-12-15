import { describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { PresetAbilityGridPiece } from '../sheet/preset/compose/types';
import { AbilityGrid } from '../sheet/preset/compose/ability_grid';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import {
  fifthCharacterSheet,
  fifthCharacterSheetData,
  fifthCharacterTemplate,
} from './fifth_fixtures';
import { renderPreset } from './preset_fixtures';

function abilityPiece(): PresetAbilityGridPiece {
  const piece = fifthCharacterConfig.pieces.find(
    (candidate): candidate is PresetAbilityGridPiece =>
      candidate.kind === 'abilityGrid' && candidate.key === 'abilities',
  );
  if (piece === undefined) {
    throw new Error('the character config has no ability grid');
  }
  return piece;
}

function strengthOutOfRange() {
  const data = fifthCharacterSheetData();
  const abilities = data.abilities as Record<string, Record<string, number>>;
  return fifthCharacterSheet({
    data: {
      ...data,
      abilities: { ...abilities, strength: { ...abilities.strength, score: 999 } },
    },
  });
}

describe('an out-of-range ability score', () => {
  it('Edge: a stored score that is already out of range shows no error until it is edited', () => {
    renderPreset(<AbilityGrid piece={abilityPiece()} />, {
      template: fifthCharacterTemplate(),
      sheet: strengthOutOfRange(),
    });

    expect(screen.queryByRole('alert')).toBeNull();
    const control = screen.getByRole('button', { name: /^Strength, 999$/ });
    expect(control).not.toHaveAttribute('aria-describedby');
  });

  it('Happy path: a user edit to an out-of-range score announces the error and points at it', async () => {
    const user = userEvent.setup();
    renderPreset(<AbilityGrid piece={abilityPiece()} />, {
      template: fifthCharacterTemplate(),
      sheet: fifthCharacterSheet(),
      editing: true,
    });

    await user.click(screen.getByRole('button', { name: /^Strength, \d+$/ }));
    const input = screen.getByRole('textbox', { name: 'Strength' });
    await user.clear(input);
    await user.type(input, '999{Enter}');

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Strength must be between 1 and 30.');
    expect(alert.id).not.toBe('');

    const control = screen.getByRole('button', { name: /^Strength, 999$/ });
    expect(control).toHaveAttribute('aria-describedby', alert.id);
  });
});
