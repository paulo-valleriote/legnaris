import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it, vi } from 'vitest';
import { act, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { message } from '../l10n/strings';
import { parseSheet } from '../api/models/sheet';
import { parseTemplateDetail } from '../api/models/template';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { configPathErrors } from '../sheet/preset/compose/config_paths';
import { fifthStatBlockConfig } from '../sheet/preset/compose/configs/fifth_stat_block';
import { PresetPlayView } from '../sheet/preset/play_view';
import { PresetProvider } from '../sheet/preset/preset_context';
import { DiceProvider } from '../sheet/dice_row';
import { presetFor } from '../sheet/preset/registry';
import { NARROW_QUERY } from '../sheet/inline_edit';
import { renderPreset } from './preset_fixtures';
import statBlockGolden from '../../../testdata/templates/fifth_stat_block_v1.json';

const TEMPLATE_ID = 'fifth_stat_block_v1';
const SHEET_ID = '01a14236-21c9-7546-945e-40c46d1fcd43';
const ACTION_ID = 'r0123456789abcdef0123456789abcdef';

const template = parseTemplateDetail(statBlockGolden.data);
const PRESET_CSS = readFileSync(path.resolve(process.cwd(), 'src/sheet/preset/preset.css'), 'utf8');

function statBlockSheet(overrides: Record<string, unknown> = {}) {
  return parseSheet({
    id: SHEET_ID,
    template_id: TEMPLATE_ID,
    kind: 'npc',
    name: 'Gray Ooze',
    data: {
      identity: { name: 'Gray Ooze', challengeRating: 2, proficiencyBonus: 2 },
      abilities: {
        strength: { score: 12, mod: 1 },
        dexterity: { score: 8, mod: -1 },
        constitution: { score: 16, mod: 3 },
        intelligence: { score: 1, mod: -5 },
        wisdom: { score: 6, mod: -2 },
        charisma: { score: 2, mod: -4 },
      },
      saves: {
        strength: { prof: 0, misc: 0, total: 1 },
        dexterity: { prof: 0, misc: 0, total: -1 },
        constitution: { prof: 1, misc: 0, total: 5 },
        intelligence: { prof: 0, misc: 0, total: -5 },
        wisdom: { prof: 0, misc: 0, total: -2 },
        charisma: { prof: 0, misc: 0, total: -4 },
      },
      skills: {
        perception: { rank: 0, misc: 0, total: -2 },
        stealth: { rank: 1, misc: 0, total: 1 },
      },
      exhaustion: { level: 0, penalty: 0 },
      passive: { perception: 8 },
      armor: { armorClass: 8 },
      experience: { xp: 450 },
      hitPoints: { count: 2, size: 20, conBonus: 0, maximum: 9, current: 7, temp: 0 },
      initiative: { modifier: -1, score: 9 },
      speed: {
        walk: 10,
        walkTotal: 10,
        fly: 0,
        flyTotal: 0,
        swim: 0,
        swimTotal: 0,
        climb: 0,
        climbTotal: 0,
        burrow: 0,
        burrowTotal: 0,
      },
      details: {
        resistances: 'Acid, cold',
        immunities: '',
        senses: 'Blindsight 60 ft.',
        languages: 'None',
      },
      traits: {
        [ACTION_ID]: {
          name: 'Amorphous',
          text: 'It can move through a space as narrow as 1 inch.',
          position: 0,
        },
      },
      actions: {
        [ACTION_ID]: {
          name: 'Pseudopod',
          abilityStrength: 1,
          abilityDexterity: 0,
          abilityConstitution: 0,
          abilityIntelligence: 0,
          abilityWisdom: 0,
          abilityCharisma: 0,
          proficient: 1,
          misc: 0,
          toHit: 3,
          damage: '1d6 + 1',
          notes: '',
          position: 0,
        },
      },
      bonusActions: {},
      reactions: {},
      legendaryActions: {},
      resources: {},
      ...overrides,
    },
    created_at: '2026-11-20T10:00:00Z',
    updated_at: '2026-11-20T10:00:00Z',
  });
}

const creaturePreset = presetFromConfig(fifthStatBlockConfig);

function play(sheet = statBlockSheet(), editing = true) {
  const preset = creaturePreset;
  return renderPreset(
    <>
      <preset.Header />
      <PresetPlayView preset={preset} />
    </>,
    { template, sheet, editing },
  );
}

function stubNarrowViewport(narrow: boolean): () => void {
  const original = window.matchMedia;
  window.matchMedia = ((media: string) => ({
    matches: narrow && media === NARROW_QUERY,
    media,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  })) as unknown as typeof window.matchMedia;
  return () => {
    window.matchMedia = original;
  };
}

function stubSheetWidth(initial: number): {
  readonly resize: (width: number) => void;
  readonly restore: () => void;
} {
  const original = globalThis.ResizeObserver;
  let notify: ((width: number) => void) | undefined;
  class StubResizeObserver {
    private target: Element | undefined;
    constructor(
      private readonly callback: (entries: { contentRect: { width: number } }[]) => void,
    ) {}
    observe(element: Element) {
      if (!element.classList.contains('lg-preset')) {
        return;
      }
      this.target = element;
      notify = (width) => this.callback([{ contentRect: { width } }]);
      notify(initial);
    }
    disconnect() {
      if (this.target !== undefined) {
        notify = undefined;
      }
      this.target = undefined;
    }
    unobserve() {
      this.disconnect();
    }
  }
  globalThis.ResizeObserver = StubResizeObserver as unknown as typeof ResizeObserver;
  return {
    resize: (width) => act(() => notify?.(width)),
    restore: () => {
      globalThis.ResizeObserver = original;
    },
  };
}

function statusLabels(): string[] {
  return Array.from(
    screen.getByTestId('sheet-status-board').querySelectorAll('.lg-compose-stat__label'),
    (label) => label.textContent ?? '',
  );
}

function sectionOrder(): string[] {
  return Array.from(
    document.querySelectorAll('[data-preset-section]'),
    (section) => section.getAttribute('data-preset-section') ?? '',
  );
}

function columnSections(index: number): string[] {
  const column = document.querySelectorAll('.lg-preset__column')[index];
  return Array.from(
    column?.querySelectorAll(':scope > [data-preset-section]') ?? [],
    (section) => section.getAttribute('data-preset-section') ?? '',
  );
}

function pillFor(label: string): HTMLElement {
  return within(screen.getByTestId('sheet-status-board'))
    .getByText(label, { selector: '.lg-compose-stat__label' })
    .closest('li') as HTMLElement;
}

describe('the 5E Stat Block preset config', () => {
  it('Happy path: every bound path exists in the decoded golden', () => {
    expect(configPathErrors(fifthStatBlockConfig, template)).toEqual([]);
  });

  it('Happy path: the registry resolves the golden Template id to the config', () => {
    expect(presetFor(template)?.templateId).toBe(TEMPLATE_ID);
  });

  it('Happy path: Play mode draws the header and every placed piece', () => {
    play();

    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Gray Ooze');
    expect(screen.getByText('Challenge rating')).toBeInTheDocument();
    expect(screen.getByText('Experience points')).toBeInTheDocument();
    expect(screen.getAllByText('Armor class').length).toBeGreaterThan(0);
    expect(screen.getAllByText('Passive').length).toBeGreaterThan(0);
    expect(screen.getByTestId('compose-fields-identity')).toBeInTheDocument();
    expect(screen.getByTestId('compose-fields-combatSetup')).toBeInTheDocument();
    expect(screen.getByTestId('compose-fields-hitPointsSetup')).toBeInTheDocument();
    expect(screen.getByTestId('compose-dice-formulas')).toBeInTheDocument();
    expect(screen.getByTestId('compose-hit-points')).toBeInTheDocument();
    expect(screen.getByTestId('compose-ability-grid')).toBeInTheDocument();
    expect(screen.getByTestId('compose-save-list')).toBeInTheDocument();
    expect(screen.getByTestId('compose-skill-list')).toBeInTheDocument();
    expect(screen.getByTestId('compose-conditions')).toBeInTheDocument();
    expect(screen.getByTestId('compose-text-fields')).toBeInTheDocument();
    expect(screen.getByRole('group', { name: 'Traits' })).toBeInTheDocument();
    expect(screen.getByRole('group', { name: 'Actions' })).toBeInTheDocument();
    expect(screen.getByRole('group', { name: 'Bonus actions' })).toBeInTheDocument();
    expect(screen.getByRole('group', { name: 'Reactions' })).toBeInTheDocument();
    expect(screen.getByRole('group', { name: 'Legendary actions' })).toBeInTheDocument();
    expect(screen.getByRole('group', { name: 'Resources' })).toBeInTheDocument();
    expect(screen.getByTestId('compose-roll-mode')).toBeInTheDocument();
    expect(document.querySelector('.lg-preset__columns--compose')).not.toBeNull();
  });

  it('Edge: the hit point maximum roll offers no Roll mode', () => {
    play();

    const maximum = within(screen.getByTestId('compose-hit-points')).getByRole('button', {
      name: /^Roll Hit points/,
    });

    expect(maximum).not.toHaveAttribute('aria-haspopup', 'dialog');
    expect(screen.getByRole('button', { name: /^Roll Initiative score/ })).toHaveAttribute(
      'aria-haspopup',
      'dialog',
    );
  });

  it('Edge: a non-d20 roll keeps the chosen Roll mode', async () => {
    const user = userEvent.setup();
    play();

    const advantage = screen.getByRole('button', { name: message('dice.mode.advantage') });
    await user.click(advantage);
    expect(advantage).toHaveAttribute('aria-pressed', 'true');

    await user.click(
      within(screen.getByTestId('compose-hit-points')).getByRole('button', {
        name: /^Roll Hit points/,
      }),
    );

    expect(document.querySelector('.lg-dice-panel')).not.toBeNull();
    expect(advantage).toHaveAttribute('aria-pressed', 'true');
  });

  it('Happy path: an ability modifier rolls from its bound Row', async () => {
    const user = userEvent.setup();
    play();

    await user.click(
      within(screen.getByTestId('compose-ability-abilities.dexterity.score')).getByRole('button', {
        name: /^Roll Dexterity modifier/,
      }),
    );

    expect(document.querySelector('.lg-dice-panel')).not.toBeNull();
  });

  it('Happy path: a save total rolls from its bound Row', async () => {
    const user = userEvent.setup();
    play();

    await user.click(
      within(screen.getByTestId('compose-save-saves.dexterity.total')).getByRole('button', {
        name: /^Roll Dexterity save/,
      }),
    );

    expect(document.querySelector('.lg-dice-panel')).not.toBeNull();
  });

  it('Happy path: a skill total rolls from its bound Row', async () => {
    const user = userEvent.setup();
    play();

    await user.click(
      within(screen.getByTestId('compose-skill-skills.perception.rank')).getByRole('button', {
        name: /^Roll Perception/,
      }),
    );

    expect(document.querySelector('.lg-dice-panel')).not.toBeNull();
  });

  it('Happy path: an action Record rolls its to-hit from the action name', async () => {
    const user = userEvent.setup();
    play();

    const actions = screen.getByRole('group', { name: 'Actions' });
    const roll = within(actions).getByRole('button', { name: /^Attack roll, / });
    await user.click(roll);

    expect(document.querySelector('.lg-dice-panel')).not.toBeNull();
    expect(roll).toHaveAttribute('aria-haspopup', 'dialog');
  });
});

describe('the 5E Stat Block layout', () => {
  it('Happy path: the status panel holds the vitals, then hit points', () => {
    play();

    expect(statusLabels()).toEqual([
      'CR',
      'Armor class',
      'Initiative',
      'Speed',
      'Proficiency',
      'Passive',
    ]);
    expect(
      within(screen.getByTestId('sheet-status-board')).getByTestId('compose-hit-points'),
    ).toBeInTheDocument();
  });

  it('Edge: zero Fly, Swim, Climb and Burrow speeds hide their pills while Walk always shows', () => {
    play();

    const labels = statusLabels();
    expect(labels).toContain('Speed');
    for (const hidden of ['Fly', 'Swim', 'Climb', 'Burrow']) {
      expect(labels).not.toContain(hidden);
    }
    expect(pillFor('Speed')).toHaveTextContent('10');
  });

  it('Edge: a speed reduced to 0 by exhaustion stays visible when the entered speed is above 0', () => {
    play(
      statBlockSheet({
        speed: {
          walk: 10,
          walkTotal: 10,
          fly: 30,
          flyTotal: 0,
          swim: 0,
          swimTotal: 0,
          climb: 0,
          climbTotal: 0,
          burrow: 0,
          burrowTotal: 0,
        },
      }),
    );

    expect(statusLabels()).toContain('Fly');
    expect(pillFor('Fly')).toHaveTextContent('0');
  });

  it.each([
    [0.125, '1/8'],
    [0.25, '1/4'],
    [0.5, '1/2'],
    [2, '2'],
  ])('Edge: challenge rating %s reads %s in the status panel', (rating, text) => {
    play(
      statBlockSheet({
        identity: { name: 'Gray Ooze', challengeRating: rating, proficiencyBonus: 2 },
      }),
    );

    expect(pillFor('CR')).toHaveTextContent(text);
  });

  it('Edge: a creature without actions still starts the right column with Actions', () => {
    play(statBlockSheet({ actions: {} }));

    expect(columnSections(0)).toEqual(['abilities', 'saves', 'skills']);
    expect(columnSections(1).slice(0, 2)).toEqual(['actions', 'bonusActions']);
  });

  it('Happy path: abilities, saves and skills share the left column and actions the right one', () => {
    play();

    expect(columnSections(0)).toEqual(['abilities', 'saves', 'skills']);
    expect(columnSections(1)).toEqual([
      'actions',
      'bonusActions',
      'reactions',
      'legendaryActions',
      'resources',
      'conditions',
      'traits',
      'details',
    ]);
  });

  it('Happy path: the setup groups come after every other section', () => {
    play();

    const order = sectionOrder();
    const lastPlayed = Math.max(
      ...['details', 'traits', 'conditions', 'skills'].map((key) => order.indexOf(key)),
    );
    const setups = [
      'identity',
      'combatSetup',
      'movementSetup',
      'hitPointsSetup',
      'savesSetup',
      'skillsSetup',
      'diceFormulas',
    ];
    for (const setup of setups) {
      expect(order.indexOf(setup)).toBeGreaterThan(lastPlayed);
    }
  });

  it('Happy path: the fourteen conditions draw in the conditions section with exhaustion', () => {
    play();

    const section = screen.getByTestId('compose-conditions');
    expect(section.querySelectorAll('.lg-compose-conditions__item')).toHaveLength(14);
    expect(section).toHaveTextContent('Exhaustion level');
  });

  it('Happy path: an active condition appears in the phone summary right after the status panel', () => {
    const restore = stubNarrowViewport(true);
    try {
      play(statBlockSheet({ conditions: { blinded: 1 } }));

      const summary = document.querySelector('.lg-compose-conditions-summary');
      expect(summary).toHaveTextContent('Blinded');
      expect(summary?.closest('[data-preset-section]')?.getAttribute('data-preset-section')).toBe(
        'activeConditions',
      );
    } finally {
      restore();
    }
  });

  it('Happy path: a sheet wide enough draws the columns with a 5 to 7 proportion', () => {
    const observers = stubSheetWidth(1000);
    try {
      play();

      const columns = document.querySelector<HTMLElement>('.lg-preset__columns--proportioned');
      expect(columns?.style.getPropertyValue('--lg-columns-fractions')).toBe(
        'minmax(0, 5fr) minmax(0, 7fr)',
      );
      expect(columnSections(1)[0]).toBe('actions');
    } finally {
      observers.restore();
    }
  });

  it('Edge: a sheet narrower than the threshold draws the phone order at any viewport', () => {
    const restore = stubNarrowViewport(false);
    const observers = stubSheetWidth(600);
    try {
      play();

      expect(document.querySelector('.lg-preset__columns--proportioned')).toBeNull();
      expect(sectionOrder().slice(0, 4)).toEqual([
        'combat',
        'hitPoints',
        'activeConditions',
        'actions',
      ]);
    } finally {
      observers.restore();
      restore();
    }
  });

  it('Edge: the layout switches at the threshold without flickering back at 24 pixels above it', () => {
    const observers = stubSheetWidth(900);
    try {
      play();
      expect(document.querySelector('.lg-preset__columns--proportioned')).not.toBeNull();

      observers.resize(820);
      expect(document.querySelector('.lg-preset__columns--proportioned')).toBeNull();

      observers.resize(840);
      expect(document.querySelector('.lg-preset__columns--proportioned')).toBeNull();

      observers.resize(860);
      expect(document.querySelector('.lg-preset__columns--proportioned')).not.toBeNull();
    } finally {
      observers.restore();
    }
  });

  it('Edge: a sheet without ResizeObserver falls back to the viewport width', () => {
    const restore = stubNarrowViewport(true);
    try {
      play();

      expect(document.querySelector('.lg-preset__columns--proportioned')).toBeNull();
    } finally {
      restore();
    }
  });

  it('Edge: the preset CSS sets no container on the sheet root', () => {
    expect(PRESET_CSS).not.toMatch(/container:\s*lg-preset/);
    expect(PRESET_CSS).not.toMatch(/overflow-x:\s*auto/);
  });

  it('Happy path: a phone puts the status panel first and Actions right after it', () => {
    const restore = stubNarrowViewport(true);
    try {
      play();

      const order = sectionOrder();
      expect(order.slice(0, 4)).toEqual(['combat', 'hitPoints', 'activeConditions', 'actions']);
      expect(order.indexOf('traits')).toBeLessThan(order.indexOf('abilities'));
      expect(order.indexOf('skills')).toBeLessThan(order.indexOf('details'));
    } finally {
      restore();
    }
  });

  it('Edge: the locked read-only view never draws setup and keeps the play order', () => {
    const setup = [
      'identity',
      'combatSetup',
      'movementSetup',
      'hitPointsSetup',
      'savesSetup',
      'skillsSetup',
      'diceFormulas',
    ];
    const { unmount } = play(statBlockSheet(), true);
    const editable = sectionOrder();
    unmount();

    play(statBlockSheet(), false);
    expect(sectionOrder()).toEqual(editable.filter((key) => !setup.includes(key)));
    expect(screen.queryByTestId('compose-fields-combatSetup')).toBeNull();
    expect(screen.queryByTestId('compose-dice-formulas')).toBeNull();
  });
});

const SETUP_KEYS = [
  'identity',
  'combatSetup',
  'movementSetup',
  'hitPointsSetup',
  'savesSetup',
  'skillsSetup',
  'diceFormulas',
];

function miscField(): HTMLInputElement | null {
  return document.querySelector<HTMLInputElement>('[data-field-path="armor.misc"] input');
}

function editTree(result: ReturnType<typeof play>, editing: boolean, review = false) {
  return (
    <PresetProvider {...result.preset} editing={editing} review={review}>
      <DiceProvider value={result.dice}>
        <>
          <creaturePreset.Header />
          <PresetPlayView preset={creaturePreset} />
        </>
      </DiceProvider>
    </PresetProvider>
  );
}

describe('the 5E Stat Block setup in Edit sheet', () => {
  it('Happy path: the setup groups sit in two columns after every other section on a wide sheet', () => {
    const observers = stubSheetWidth(1000);
    try {
      play();

      expect(columnSections(2)).toEqual(['identity', 'combatSetup', 'hitPointsSetup']);
      expect(columnSections(3)).toEqual([
        'movementSetup',
        'savesSetup',
        'skillsSetup',
        'diceFormulas',
      ]);
    } finally {
      observers.restore();
    }
  });

  it('Happy path: the setup groups open by default on a wide sheet and stay closed on a phone', () => {
    const wide = stubSheetWidth(1000);
    try {
      const result = play();
      expect((screen.getByTestId('compose-fields-combatSetup') as HTMLDetailsElement).open).toBe(
        true,
      );
      result.unmount();
    } finally {
      wide.restore();
    }

    const restore = stubNarrowViewport(true);
    const narrow = stubSheetWidth(600);
    try {
      play();
      expect((screen.getByTestId('compose-fields-combatSetup') as HTMLDetailsElement).open).toBe(
        false,
      );
    } finally {
      narrow.restore();
      restore();
    }
  });

  it('Happy path: the generation review shows setup while its values are editable', () => {
    renderPreset(<PresetPlayView preset={presetFromConfig(fifthStatBlockConfig)} />, {
      template,
      sheet: statBlockSheet(),
      editing: true,
      review: true,
    });

    for (const key of SETUP_KEYS) {
      expect(sectionOrder()).toContain(key);
    }
  });

  it('Edge: a play view that is not editable never draws setup, even outside read-only', () => {
    play(statBlockSheet(), false);

    expect(sectionOrder().filter((key) => SETUP_KEYS.includes(key))).toEqual([]);
  });

  it('Happy path: a setup change kept after leaving Edit sheet is still named by the pending card', () => {
    const result = play();
    act(() => {
      result.store.setPath('armor.misc', 2);
    });

    result.rerender(editTree(result, false));

    expect(sectionOrder().filter((key) => SETUP_KEYS.includes(key))).toEqual([]);
    expect(document.querySelector('.lg-pending-card')).toHaveTextContent('Armor class misc');
  });

  it('Happy path: focus returns to a setup field when Edit sheet draws the groups again', () => {
    const result = play();

    act(() => miscField()?.focus());
    result.rerender(editTree(result, false));
    expect(miscField()).toBeNull();
    result.rerender(editTree(result, true));

    expect(miscField()).not.toBeNull();
    expect(document.activeElement).toBe(miscField());
  });

  it('Edge: a field left on purpose does not take focus back when the groups reappear', async () => {
    const result = play();

    act(() => miscField()?.focus());
    act(() => miscField()?.blur());
    await act(async () => {
      await Promise.resolve();
    });
    result.rerender(editTree(result, false));
    result.rerender(editTree(result, true));

    expect(document.activeElement).not.toBe(miscField());
  });

  it('Edge: a sheet narrowed by the chat draws the phone order on its first paint', () => {
    const measure = vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
      width: 600,
      height: 0,
      top: 0,
      left: 0,
      right: 600,
      bottom: 0,
      x: 0,
      y: 0,
      toJSON: () => ({}),
    } as DOMRect);
    try {
      play();

      expect(document.querySelector('.lg-preset__columns--proportioned')).toBeNull();
      expect(sectionOrder().slice(0, 4)).toEqual([
        'combat',
        'hitPoints',
        'activeConditions',
        'actions',
      ]);
    } finally {
      measure.mockRestore();
    }
  });
});
