import { fireEvent, render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { message, messageWith } from '../l10n/strings';
import {
  HeroSheet,
  HP_MAX,
  HP_START,
  SLOTS_MAX,
  SLOTS_START,
  STRENGTH_MAX,
  STRENGTH_MIN,
  changedRowIds,
  deriveFromStrength,
  heroTitleLines,
  signed,
} from '../landing/hero_sheet';

describe('deriveFromStrength', () => {
  it.each([
    ['Edge: the lowest Strength gives a negative modifier', STRENGTH_MIN, -1, 1, 120],
    ['Edge: an odd score rounds the modifier down', 17, 3, 5, 255],
    ['Edge: the highest Strength', STRENGTH_MAX, 5, 7, 300],
    ['Edge: a score of 9 floors toward negative', 9, -1, 1, 135],
    ['Happy path: the starting Strength', 12, 1, 3, 180],
  ])('%s', (_name, strength, modifier, attack, carry) => {
    expect(deriveFromStrength(strength)).toEqual({ modifier, attack, carry });
  });
});

describe('signed', () => {
  it.each([
    ['Edge: zero is shown as positive', 0, '+0'],
    ['Edge: negatives keep their sign', -2, '-2'],
    ['Happy path: positives gain a plus', 3, '+3'],
  ])('%s', (_name, value, text) => {
    expect(signed(value)).toBe(text);
  });
});

describe('heroTitleLines', () => {
  it('Happy path: the title splits after the first sentence', () => {
    expect(heroTitleLines('Change one number. Watch the rest follow.')).toEqual([
      'Change one number.',
      'Watch the rest follow.',
    ]);
  });

  it('Edge: a title with no sentence break stays on one line', () => {
    expect(heroTitleLines('One line only')).toEqual(['One line only', '']);
  });
});

describe('HeroSheet', () => {
  const renderSheet = () => render(<HeroSheet />);

  const sheet = () => screen.getByRole('group', { name: message('landing.heroSheetLabel') });
  const raise = () =>
    fireEvent.click(screen.getByRole('button', { name: message('landing.heroSheetRaise') }));
  const lower = () =>
    fireEvent.click(screen.getByRole('button', { name: message('landing.heroSheetLower') }));
  const filledPips = () =>
    screen
      .getAllByTestId('landing-hero-sheet-pip')
      .filter((pip) => pip.getAttribute('data-filled') === 'true');
  const spendSlotButton = (slots: number) =>
    screen.getByRole('button', {
      name: messageWith('landing.heroSheetSlotSpend', { slots, slotsMax: SLOTS_MAX }),
    });

  it('Happy path: the sheet opens on the invented cleric with every starting value', () => {
    renderSheet();

    expect(within(sheet()).getByText(message('landing.heroSheetCharacter'))).toBeVisible();
    expect(within(sheet()).getByText(message('landing.heroSheetLevel'))).toBeVisible();
    expect(
      within(sheet()).getByRole('list', { name: message('landing.heroSheetAbilitiesLabel') }),
    ).toBeInTheDocument();
    expect(within(sheet()).getAllByRole('listitem')).toHaveLength(6);
    expect(screen.getByTestId('landing-hero-sheet-ability-str')).toHaveAttribute(
      'data-selected',
      'true',
    );
    expect(screen.getByTestId('landing-hero-sheet-ability-str')).toHaveTextContent('12');
    expect(screen.getByTestId('landing-hero-sheet-save')).toHaveTextContent('+1');
    expect(screen.getByTestId('landing-hero-sheet-athletics')).toHaveTextContent('+1');
    expect(screen.getByTestId('landing-hero-sheet-attack')).toHaveTextContent('+3');
    expect(screen.getByTestId('landing-hero-sheet-carry')).toHaveTextContent('180 lb');
    expect(screen.getByTestId('landing-hero-sheet-hp')).toHaveTextContent('17');
    expect(within(sheet()).getByText('/ 24')).toBeVisible();
    expect(filledPips()).toHaveLength(3);
    expect(spendSlotButton(3)).not.toHaveAttribute('aria-disabled');
  });

  it('Happy path: raising Strength recalculates every derived value', () => {
    renderSheet();

    raise();
    raise();

    expect(screen.getByTestId('landing-hero-sheet-ability-str')).toHaveTextContent('14');
    expect(screen.getByTestId('landing-hero-sheet-save')).toHaveTextContent('+2');
    expect(screen.getByTestId('landing-hero-sheet-athletics')).toHaveTextContent('+2');
    expect(screen.getByTestId('landing-hero-sheet-attack')).toHaveTextContent('+4');
    expect(screen.getByTestId('landing-hero-sheet-carry')).toHaveTextContent('210 lb');
  });

  it('Edge: Strength stops at the maximum and disables raising', () => {
    renderSheet();

    for (let index = 0; index < 20; index += 1) {
      raise();
    }

    expect(screen.getByTestId('landing-hero-sheet-ability-str')).toHaveTextContent(
      String(STRENGTH_MAX),
    );
    expect(screen.getByRole('button', { name: message('landing.heroSheetRaise') })).toHaveAttribute(
      'aria-disabled',
      'true',
    );
    expect(screen.getByTestId('landing-hero-sheet-carry')).toHaveTextContent('300 lb');
  });

  it('Edge: Strength stops at the minimum and disables lowering', () => {
    renderSheet();

    for (let index = 0; index < 20; index += 1) {
      lower();
    }

    expect(screen.getByTestId('landing-hero-sheet-ability-str')).toHaveTextContent(
      String(STRENGTH_MIN),
    );
    expect(screen.getByRole('button', { name: message('landing.heroSheetLower') })).toHaveAttribute(
      'aria-disabled',
      'true',
    );
    expect(screen.getByTestId('landing-hero-sheet-save')).toHaveTextContent('-1');
    expect(screen.getByTestId('landing-hero-sheet-attack')).toHaveTextContent('+1');
    expect(screen.getByTestId('landing-hero-sheet-carry')).toHaveTextContent('120 lb');
  });

  it('Happy path: damage moves the total and announces hit points and slots', () => {
    renderSheet();

    fireEvent.click(screen.getByRole('button', { name: message('landing.heroSheetDamage5') }));

    expect(screen.getByTestId('landing-hero-sheet-hp')).toHaveTextContent('12');
    expect(screen.getByRole('status')).toHaveTextContent(
      messageWith('landing.heroSheetAnnounce', {
        hp: 12,
        max: HP_MAX,
        slots: 3,
        slotsMax: SLOTS_MAX,
      }),
    );
  });

  it('Edge: hit points stop at zero and disable the damage buttons', () => {
    renderSheet();

    for (let index = 0; index < 4; index += 1) {
      fireEvent.click(screen.getByRole('button', { name: message('landing.heroSheetDamage5') }));
    }

    expect(screen.getByTestId('landing-hero-sheet-hp')).toHaveTextContent('0');
    expect(
      screen.getByRole('button', { name: message('landing.heroSheetDamage5') }),
    ).toHaveAttribute('aria-disabled', 'true');
    expect(
      screen.getByRole('button', { name: message('landing.heroSheetDamage1') }),
    ).toHaveAttribute('aria-disabled', 'true');
  });

  it('Edge: healing stops at the maximum and disables the heal buttons', () => {
    renderSheet();

    fireEvent.click(screen.getByRole('button', { name: message('landing.heroSheetHeal5') }));
    fireEvent.click(screen.getByRole('button', { name: message('landing.heroSheetHeal5') }));

    expect(screen.getByTestId('landing-hero-sheet-hp')).toHaveTextContent(String(HP_MAX));
    expect(screen.getByRole('button', { name: message('landing.heroSheetHeal1') })).toHaveAttribute(
      'aria-disabled',
      'true',
    );
    expect(screen.getByRole('button', { name: message('landing.heroSheetHeal5') })).toHaveAttribute(
      'aria-disabled',
      'true',
    );
  });

  it('Edge: a limit-reached control keeps keyboard focus instead of dropping to the page', () => {
    renderSheet();

    for (let index = 0; index < 20; index += 1) {
      raise();
    }

    const raiseButton = screen.getByRole('button', { name: message('landing.heroSheetRaise') });
    raiseButton.focus();

    expect(raiseButton).toHaveFocus();
    fireEvent.click(raiseButton);
    expect(screen.getByTestId('landing-hero-sheet-ability-str')).toHaveTextContent(
      String(STRENGTH_MAX),
    );
  });

  it('Edge: spending every slot empties the pips and marks the button aria-disabled', () => {
    renderSheet();

    for (let remaining = SLOTS_START; remaining > 0; remaining -= 1) {
      fireEvent.click(spendSlotButton(remaining));
    }

    const spend = spendSlotButton(0);
    expect(filledPips()).toHaveLength(0);
    expect(spend).toHaveAttribute('aria-disabled', 'true');
    fireEvent.click(spend);
    expect(filledPips()).toHaveLength(0);
  });

  it('Edge: the slot button name states how many slots remain', () => {
    renderSheet();

    expect(spendSlotButton(SLOTS_START)).toHaveAccessibleName(
      messageWith('landing.heroSheetSlotSpend', {
        slots: SLOTS_START,
        slotsMax: SLOTS_MAX,
      }),
    );

    fireEvent.click(spendSlotButton(SLOTS_START));

    expect(spendSlotButton(SLOTS_START - 1)).toBeInTheDocument();
  });

  it('Happy path: spending a slot announces the remaining slots', () => {
    renderSheet();

    fireEvent.click(spendSlotButton(SLOTS_START));

    expect(screen.getByRole('status')).toHaveTextContent(
      messageWith('landing.heroSheetAnnounce', {
        hp: HP_START,
        max: HP_MAX,
        slots: SLOTS_START - 1,
        slotsMax: SLOTS_MAX,
      }),
    );
  });

  it('Happy path: a long rest restores hit points and every spell slot', () => {
    renderSheet();

    fireEvent.click(screen.getByRole('button', { name: message('landing.heroSheetDamage5') }));
    fireEvent.click(spendSlotButton(SLOTS_START));
    fireEvent.click(spendSlotButton(SLOTS_START - 1));
    fireEvent.click(screen.getByRole('button', { name: message('landing.heroSheetLongRest') }));

    expect(screen.getByTestId('landing-hero-sheet-hp')).toHaveTextContent(String(HP_MAX));
    expect(filledPips()).toHaveLength(SLOTS_MAX);
    expect(spendSlotButton(SLOTS_MAX)).not.toHaveAttribute('aria-disabled');
    expect(screen.getByRole('status')).toHaveTextContent(
      messageWith('landing.heroSheetAnnounce', {
        hp: HP_MAX,
        max: HP_MAX,
        slots: SLOTS_MAX,
        slotsMax: SLOTS_MAX,
      }),
    );
  });

  it('Edge: the derived list is a polite live region that flashes nothing before a change', () => {
    renderSheet();

    expect(screen.getByTestId('landing-hero-sheet-follows')).toHaveAttribute('aria-live', 'polite');

    for (const id of ['save', 'athletics', 'attack', 'carry']) {
      expect(screen.getByTestId(`landing-hero-sheet-${id}`)).not.toHaveClass(
        'lg-hero-sheet__row-value--flash',
      );
    }
  });

  it('Edge: a step that changes only carrying capacity flashes only that row', () => {
    renderSheet();

    raise();

    expect(screen.getByTestId('landing-hero-sheet-carry')).toHaveClass(
      'lg-hero-sheet__row-value--flash',
    );
    for (const id of ['save', 'athletics', 'attack']) {
      expect(screen.getByTestId(`landing-hero-sheet-${id}`)).not.toHaveClass(
        'lg-hero-sheet__row-value--flash',
      );
    }
  });

  it('Edge: a row that changes again replays its flash', () => {
    renderSheet();

    raise();
    const carryAfterFirstStep = screen.getByTestId('landing-hero-sheet-carry');
    raise();

    expect(screen.getByTestId('landing-hero-sheet-carry')).not.toBe(carryAfterFirstStep);
    expect(screen.getByTestId('landing-hero-sheet-carry')).toHaveClass(
      'lg-hero-sheet__row-value--flash',
    );
    expect(screen.getByTestId('landing-hero-sheet-save')).toHaveClass(
      'lg-hero-sheet__row-value--flash',
    );
  });
});

describe('changedRowIds', () => {
  it.each([
    [
      'Edge: an odd step keeps the modifier and attack, so only carrying capacity changes',
      12,
      13,
      ['carry'],
    ],
    [
      'Edge: a step across the modifier boundary changes every row',
      13,
      14,
      ['save', 'athletics', 'attack', 'carry'],
    ],
    ['Edge: an unchanged score changes nothing', 12, 12, []],
  ])('%s', (_name, from, to, expected) => {
    expect(changedRowIds(from, to)).toEqual(expected);
  });
});
