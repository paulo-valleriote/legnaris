import { message } from '../l10n/strings';
import { describe, expect, it } from 'vitest';
import type { PresetFieldsPiece } from '../sheet/preset/compose/types';
import { FieldsGroup } from '../sheet/preset/compose/fields_group';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import {
  fifthCharacterSheet,
  fifthCharacterSheetData,
  fifthCharacterTemplate,
} from './fifth_fixtures';
import { renderPreset } from './preset_fixtures';

const LONG_LANGUAGES =
  'Common, Elvish, Dwarvish, Halfling, Draconic, Gnomish, Infernal, Celestial, Sylvan, Undercommon, Orc, Goblin';

function identityPiece(): PresetFieldsPiece {
  const piece = fifthCharacterConfig.pieces.find(
    (candidate): candidate is PresetFieldsPiece =>
      candidate.kind === 'fields' && candidate.key === 'identity',
  );
  if (piece === undefined) {
    throw new Error('the character config has no identity piece');
  }
  return piece;
}

function renderReadOnly(): void {
  const data = fifthCharacterSheetData();
  const identity = data.identity as Record<string, unknown>;
  renderPreset(<FieldsGroup piece={identityPiece()} />, {
    template: fifthCharacterTemplate(),
    sheet: fifthCharacterSheet({
      data: { ...data, identity: { ...identity, languages: LONG_LANGUAGES } },
    }),
    editing: false,
  });
}

describe('the identity text on a locked sheet', () => {
  it('Happy path: a long text value reads as wrapping text, not a clipped input', () => {
    renderReadOnly();

    const row = document.querySelector('[data-field-path="identity.languages"]');
    expect(row).not.toBeNull();
    expect(row?.querySelector('input')).toBeNull();
    expect(row?.querySelector('.lg-field__readonly')).not.toBeNull();
    expect(row).toHaveTextContent(LONG_LANGUAGES);
  });

  it('Edge: an empty text value shows the quiet empty mark and drops the Not set copy', () => {
    const data = fifthCharacterSheetData();
    const identity = data.identity as Record<string, unknown>;
    renderPreset(<FieldsGroup piece={identityPiece()} />, {
      template: fifthCharacterTemplate(),
      sheet: fifthCharacterSheet({ data: { ...data, identity: { ...identity, languages: '' } } }),
      editing: false,
    });

    const row = document.querySelector('[data-field-path="identity.languages"]');
    expect(row).toHaveTextContent(message('sheet.play.noValue'));
    expect(row).not.toHaveTextContent(message('engine.notSet'));
  });
});
