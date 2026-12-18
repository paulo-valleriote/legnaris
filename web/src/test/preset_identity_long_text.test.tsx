import { describe, expect, it } from 'vitest';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { PresetFieldsPiece } from '../sheet/preset/compose/types';
import { FieldsGroup } from '../sheet/preset/compose/fields_group';
import {
  fifthCharacterConfig,
  fifthDemoCharacterConfig,
} from '../sheet/preset/compose/configs/fifth_character';
import { fifthCharacterSheet, fifthCharacterTemplate } from './fifth_fixtures';
import { renderPreset } from './preset_fixtures';

function identityPiece(config: typeof fifthCharacterConfig): PresetFieldsPiece {
  const piece = config.pieces.find(
    (candidate): candidate is PresetFieldsPiece =>
      candidate.kind === 'fields' && candidate.key === 'identity',
  );
  if (piece === undefined) {
    throw new Error('the config has no identity fields piece');
  }
  return piece;
}

function renderIdentity(editing: boolean, piece = identityPiece(fifthCharacterConfig)) {
  return renderPreset(<FieldsGroup piece={piece} />, {
    template: fifthCharacterTemplate(),
    sheet: fifthCharacterSheet(),
    editing,
  });
}

describe('the identity long text fields', () => {
  it('Happy path: training and choices draw multiline boxes in the wide band', () => {
    renderIdentity(true);

    const wide = [...document.querySelectorAll('.lg-compose-fields__wide')];
    expect(wide).not.toHaveLength(0);
    const inWide = (path: string) =>
      wide.some((band) => band.querySelector(`[data-field-path="${path}"]`) !== null);
    expect(inWide('identity.training')).toBe(true);
    expect(inWide('identity.pendingChoices')).toBe(true);
    expect(inWide('identity.size')).toBe(false);

    const choices = screen.getByRole('textbox', { name: 'Choices to make' });
    expect(choices.tagName).toBe('TEXTAREA');
    expect(screen.getByRole('textbox', { name: 'Training' }).tagName).toBe('TEXTAREA');
  });

  it('Happy path: concept notes draw a multiline box in the wide band', () => {
    renderIdentity(true);

    const notes = screen.getByRole('textbox', { name: 'Concept notes' });
    expect(notes.tagName).toBe('TEXTAREA');
    expect(document.querySelector('[data-field-path="identity.conceptNotes"]')).not.toBeNull();
  });

  it('Happy path: a typed choice list keeps its line breaks in the pending edit', async () => {
    const user = userEvent.setup();
    const { store } = renderIdentity(true);

    const choices = screen.getByRole('textbox', { name: 'Choices to make' });
    await user.clear(choices);
    await user.type(choices, 'Expertise: choose two skills.{enter}Weapon Mastery: choose two.');

    expect(store.getPendingDelta()).toEqual({
      identity: { pendingChoices: 'Expertise: choose two skills.\nWeapon Mastery: choose two.' },
    });
  });

  it('Edge: the play surface reads the choices as wrapped text, not an input', () => {
    renderIdentity(false);

    expect(screen.queryByRole('textbox', { name: 'Choices to make' })).toBeNull();
    const value = document
      .querySelector('[data-field-path="identity.pendingChoices"]')
      ?.querySelector('.lg-field__readonly--multiline .lg-field__value') as HTMLElement | null;
    expect(value).not.toBeNull();
    expect(value).toHaveTextContent('Skillful: choose one skill proficiency.');
  });

  it('Edge: the landing demo keeps training wide and draws no pending choices', () => {
    renderIdentity(true, identityPiece(fifthDemoCharacterConfig));

    expect(document.querySelector('[data-field-path="identity.training"]')).not.toBeNull();
    expect(document.querySelector('[data-field-path="identity.pendingChoices"]')).toBeNull();
  });
});
