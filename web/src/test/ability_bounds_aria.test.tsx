import { describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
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

describe('an out-of-range ability score', () => {
  it('Happy path: the error is announced and the score control points at it', () => {
    const data = fifthCharacterSheetData();
    const abilities = data.abilities as Record<string, Record<string, number>>;
    renderPreset(<AbilityGrid piece={abilityPiece()} />, {
      template: fifthCharacterTemplate(),
      sheet: fifthCharacterSheet({
        data: {
          ...data,
          abilities: { ...abilities, strength: { ...abilities.strength, score: 999 } },
        },
      }),
    });

    const alert = screen.getByRole('alert');
    expect(alert).toHaveTextContent('Strength must be between 1 and 30.');
    expect(alert.id).not.toBe('');

    const control = screen.getByRole('button', { name: /^Strength, 999$/ });
    expect(control).toHaveAttribute('aria-describedby', alert.id);
  });
});
