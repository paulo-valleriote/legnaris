import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { message, messageWith } from '../l10n/strings';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { horrorConfig } from '../sheet/preset/compose/configs/horror';
import { PresetPlayView } from '../sheet/preset/play_view';
import { horrorSheet, horrorTemplate } from './horror_fixtures';
import { renderPreset } from './preset_fixtures';

function forceRoll(value: number): void {
  vi.spyOn(globalThis.crypto, 'getRandomValues').mockImplementation(((array: Uint32Array) => {
    array[0] = value - 1;
    return array;
  }) as typeof globalThis.crypto.getRandomValues);
}

afterEach(() => {
  vi.restoreAllMocks();
});

function renderHorror(editing = false) {
  return renderPreset(<PresetPlayView preset={presetFromConfig(horrorConfig)} />, {
    template: horrorTemplate(),
    sheet: horrorSheet(),
    editing,
  });
}

function panelText(): string {
  const panel = document.querySelector<HTMLElement>('.lg-dice-panel');
  if (panel === null) {
    throw new Error('the roll result panel is not drawn');
  }
  return panel.textContent ?? '';
}

describe('the horror preset (LGN-453)', () => {
  it('Happy path: it draws the derived values and the damage bonus from STR+SIZ', () => {
    renderHorror();

    const stats = screen.getByTestId('compose-stat-pills');
    expect(within(stats).getByText('13')).toBeInTheDocument();
    expect(within(stats).getByText('16')).toBeInTheDocument();
    expect(within(stats).getByText('80')).toBeInTheDocument();

    const bonus = screen.getByTestId('compose-damage-bonus');
    expect(bonus).toHaveTextContent(message('preset.horror.damageBonus'));
    expect(bonus).toHaveTextContent('+1D4');
  });

  it('Happy path: the twelve skills read their percentage and roll a d100', () => {
    renderHorror();

    const list = screen.getByTestId('compose-percent-skills');
    expect(within(list).getAllByRole('listitem')).toHaveLength(12);
    expect(within(list).getByRole('button', { name: /Spot/ })).toHaveTextContent('25');
  });

  it('Happy path: a roll under the twentieth of the skill reads Critical in the dice panel', async () => {
    forceRoll(2);
    const user = userEvent.setup();
    renderHorror();

    await user.click(screen.getByRole('button', { name: /Roll Spot/ }));

    expect(panelText()).toContain(message('preset.horror.critical'));
  });

  it('Happy path: the live announcement carries the outcome for a screen reader', async () => {
    forceRoll(2);
    const user = userEvent.setup();
    renderHorror();

    await user.click(screen.getByRole('button', { name: /Roll Spot/ }));

    expect(screen.getByRole('status')).toHaveTextContent(
      messageWith('dice.rolledVerdict', {
        label: 'Spot',
        total: 2,
        verdict: message('preset.horror.critical'),
      }),
    );
  });

  it('Edge: a 99 is a fumble whatever the skill', async () => {
    forceRoll(99);
    const user = userEvent.setup();
    renderHorror();

    await user.click(screen.getByRole('button', { name: /Roll Spot/ }));

    expect(panelText()).toContain(message('preset.horror.fumble'));
  });

  it('Happy path: three weapon groups draw their name, skill, damage and notes', () => {
    renderHorror();

    const weapons = screen.getByTestId('compose-weapons');
    expect(within(weapons).getAllByRole('listitem')).toHaveLength(3);
    expect(weapons).toHaveTextContent('Knife');
    expect(weapons).toHaveTextContent('1D4');
    const first = within(weapons).getAllByRole('listitem')[0];
    expect(within(first).getByRole('button', { name: /Skill/ })).toHaveTextContent('25');
  });

  it('Edge: in edit mode the skill percentage is an editable field and no Reset bar is drawn', () => {
    renderHorror(true);

    const list = screen.getByTestId('compose-percent-skills');
    expect(within(list).getAllByRole('button')).toHaveLength(12);
    expect(within(list).queryByRole('button', { name: /Roll/ })).toBeNull();
    expect(screen.queryByTestId('compose-reset-bar')).toBeNull();
    expect(screen.queryByRole('button', { name: /Reset/ })).toBeNull();
  });
});
