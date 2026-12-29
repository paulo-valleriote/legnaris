import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { valueAtPath } from '../api/models/sheet';
import { message, messageWith } from '../l10n/strings';
import { createMemorySheetStore } from '../library/sheet_store';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { horrorConfig } from '../sheet/preset/compose/configs/horror';
import { createSheetEditStore } from '../sheet/sheet_edit';
import { PresetPlayView } from '../sheet/preset/play_view';
import { horrorSheet, horrorTemplate } from './horror_fixtures';
import { presetClient, renderPreset } from './preset_fixtures';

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
  it('Happy path: it draws the derived values and the damage bonus as their fourth item', () => {
    renderHorror();

    const stats = screen.getByTestId('compose-stat-pills');
    expect(within(stats).getByText('13')).toBeInTheDocument();
    expect(within(stats).getByText('16')).toBeInTheDocument();
    expect(within(stats).getByText('80')).toBeInTheDocument();

    const bonus = within(stats).getByTestId('compose-damage-bonus');
    expect(bonus).toHaveTextContent(message('preset.horror.damageBonus'));
    expect(bonus).toHaveTextContent('+1D4');
    expect(within(stats).getAllByRole('listitem')).toHaveLength(4);
  });

  it('Happy path: a numeric identity field reads its number and never shows an add prompt', () => {
    renderHorror();

    expect(screen.getByText('61')).toBeInTheDocument();
    expect(screen.queryByText(/Add Age/)).toBeNull();
  });

  it('Happy path: edit mode opens the numeric Age with its value, not an add prompt', () => {
    renderHorror(true);

    const identity = screen.getAllByTestId('compose-text-fields')[0];
    expect(identity).toHaveTextContent('61');
    expect(identity).not.toHaveTextContent(/Add Age/);
  });

  it('Happy path: the attributes section is open and its headings nest under the sheet title', () => {
    renderHorror();

    const attributes = screen.getByTestId('compose-fields-attributes') as HTMLDetailsElement;
    expect(attributes.open).toBe(true);
    expect(screen.getByText('Strength (STR)')).toBeInTheDocument();
    expect(
      screen.getByRole('heading', { level: 2, name: message('sheet.play.skills') }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole('heading', { level: 2, name: message('preset.horror.weapons') }),
    ).toBeInTheDocument();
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

  it('Happy path: a filled weapon draws its name once and an empty group stays out of Play', () => {
    renderHorror();

    const weapons = screen.getByTestId('compose-weapons');
    const rows = within(weapons).getAllByRole('listitem');

    expect(rows).toHaveLength(2);
    expect(within(weapons).getAllByText('Knife')).toHaveLength(1);
    expect(weapons).toHaveTextContent('1D4');
    expect(within(rows[0]).getByRole('button', { name: /Skill/ })).toHaveTextContent('25');
    expect(within(weapons).queryByText('Weapon 3')).toBeNull();
  });

  it('Edge: edit mode keeps the empty weapon group so it can be filled in', () => {
    renderHorror(true);

    const weapons = screen.getByTestId('compose-weapons');
    expect(within(weapons).getAllByRole('listitem')).toHaveLength(3);
    expect(weapons).toHaveTextContent('Weapon 3');
  });

  it('Edge: in edit mode the skill percentage is an editable field and no Reset bar is drawn', () => {
    renderHorror(true);

    const list = screen.getByTestId('compose-percent-skills');
    expect(within(list).getAllByRole('button')).toHaveLength(12);
    expect(within(list).queryByRole('button', { name: /Roll/ })).toBeNull();
    expect(screen.queryByTestId('compose-reset-bar')).toBeNull();
    expect(screen.queryByRole('button', { name: /Reset/ })).toBeNull();
  });

  it.each([
    { field: 'skills.spot' },
    { field: 'weapons.weapon1.skill' },
    { field: 'identity.age' },
  ])('Edge: an inline edit of $field stores a number', async ({ field }) => {
    const user = userEvent.setup();
    const { store } = renderHorror(true);
    const trigger = document.querySelector<HTMLElement>(`[data-edit-path="${field}"]`);
    if (trigger === null) {
      throw new Error(`no inline edit for ${field}`);
    }

    await user.click(trigger);
    const input = document.querySelector<HTMLInputElement>(`input[data-edit-path="${field}"]`);
    if (input === null) {
      throw new Error(`no input for ${field}`);
    }
    await user.clear(input);
    await user.type(input, '60{Enter}');

    expect(valueAtPath(store.getState().data, field)).toBe(60);
  });

  it.each(['', 'abc'])('Edge: an inline edit of "%s" keeps the stored number', async (typed) => {
    const user = userEvent.setup();
    const { store } = renderHorror(true);
    const field = 'skills.spot';

    await user.click(document.querySelector<HTMLElement>(`[data-edit-path="${field}"]`)!);
    const input = document.querySelector<HTMLInputElement>(`input[data-edit-path="${field}"]`)!;
    await user.clear(input);
    await user.type(input, `${typed}{Enter}`);

    expect(valueAtPath(store.getState().data, field)).toBe(25);
  });

  it.each([
    { name: 'Happy path: a draft holding numeric text restores a number', typed: '60', want: 60 },
    { name: 'Edge: a draft holding other text keeps the stored number', typed: 'abc', want: 25 },
  ])('$name', async ({ typed, want }) => {
    const sheetStore = createMemorySheetStore();
    const sheet = horrorSheet();
    await sheetStore.writeDraft(sheet.id, { skills: { spot: typed } });
    const store = createSheetEditStore(
      { template: horrorTemplate(), sheet },
      { client: presetClient(), store: sheetStore },
    );

    await store.restore();

    expect(valueAtPath(store.getState().data, 'skills.spot')).toBe(want);
  });
});
