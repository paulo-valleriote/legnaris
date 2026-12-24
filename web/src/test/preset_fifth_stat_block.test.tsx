import { describe, expect, it } from 'vitest';
import { cleanup, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { message } from '../l10n/strings';
import { parseSheet } from '../api/models/sheet';
import { parseTemplateDetail } from '../api/models/template';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { configPathErrors } from '../sheet/preset/compose/config_paths';
import { fifthStatBlockConfig } from '../sheet/preset/compose/configs/fifth_stat_block';
import { PresetPlayView } from '../sheet/preset/play_view';
import { presetFor } from '../sheet/preset/registry';
import { NARROW_QUERY } from '../sheet/inline_edit';
import { createPresetRuntime, renderPreset } from './preset_fixtures';
import { PresetProvider } from '../sheet/preset/preset_context';
import { DiceProvider } from '../sheet/dice_row';
import type { Sheet } from '../api/models/sheet';
import type { TemplateDetail } from '../api/models/template';
import statBlockGolden from '../../../testdata/templates/fifth_stat_block_v1.json';

const TEMPLATE_ID = 'fifth_stat_block_v1';
const SHEET_ID = '01a14236-21c9-7546-945e-40c46d1fcd43';
const ACTION_ID = 'r0123456789abcdef0123456789abcdef';

const template = parseTemplateDetail(statBlockGolden.data);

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

function play(sheet = statBlockSheet(), editing = true) {
  const preset = presetFromConfig(fifthStatBlockConfig);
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
    expect(screen.getAllByText('Passive Perception').length).toBeGreaterThan(0);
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
      'Initiative score',
      'Walk',
      'Proficiency bonus',
      'Passive Perception',
    ]);
    expect(
      within(screen.getByTestId('sheet-status-board')).getByTestId('compose-hit-points'),
    ).toBeInTheDocument();
  });

  it('Edge: zero Fly, Swim, Climb and Burrow speeds hide their pills while Walk always shows', () => {
    play();

    const labels = statusLabels();
    expect(labels).toContain('Walk');
    for (const hidden of ['Fly', 'Swim', 'Climb', 'Burrow']) {
      expect(labels).not.toContain(hidden);
    }
    expect(pillFor('Walk')).toHaveTextContent('10');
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

  it('Happy path: the roll mode sits in the header, not among the sections', () => {
    play();

    expect(screen.getByTestId('compose-roll-mode').closest('[data-preset-section]')).toBeNull();
  });

  it('Happy path: a phone puts the status panel first and Actions right after it', () => {
    const restore = stubNarrowViewport(true);
    try {
      play();

      const order = sectionOrder();
      expect(order.slice(0, 3)).toEqual(['combat', 'hitPoints', 'actions']);
      expect(order.indexOf('traits')).toBeLessThan(order.indexOf('abilities'));
      expect(order.indexOf('skills')).toBeLessThan(order.indexOf('details'));
    } finally {
      restore();
    }
  });

  it('Edge: the locked read-only view draws the same order as the editable one', () => {
    const { unmount } = play(statBlockSheet(), true);
    const editable = sectionOrder();
    unmount();

    play(statBlockSheet(), false);
    expect(sectionOrder()).toEqual(editable);
  });
});

function actionRecord(overrides: Record<string, unknown> = {}) {
  return {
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
    saveStrength: 0,
    saveDexterity: 0,
    saveConstitution: 0,
    saveIntelligence: 0,
    saveWisdom: 0,
    saveCharisma: 0,
    saveMisc: 0,
    saveDC: 0,
    position: 0,
    ...overrides,
  };
}

function actionsSheet(action: Record<string, unknown>, extra: Record<string, unknown> = {}) {
  return statBlockSheet({ actions: { [ACTION_ID]: action }, ...extra });
}

function actionRow(): HTMLElement {
  return within(screen.getByRole('group', { name: 'Actions' })).getByTestId('compose-record-row');
}

describe('the 5E Stat Block records outside Edit sheet', () => {
  it('Happy path: an action row shows name, to hit, damage and save in play', () => {
    play(actionsSheet(actionRecord({ saveStrength: 1, saveDC: 13, notes: 'Reach 5 ft.' })), false);

    const row = actionRow();
    expect(within(row).getByText('Pseudopod')).toBeInTheDocument();
    expect(within(row).getByText('STR DC 13')).toBeInTheDocument();
    expect(within(row).getByText('Reach 5 ft.')).toBeInTheDocument();
  });

  it('Edge: an action with no save shows a dash and no empty notes line', () => {
    play(actionsSheet(actionRecord({ saveDC: 0 })), false);

    const row = actionRow();
    expect(within(row).getByText(message('sheet.play.noValue'))).toBeInTheDocument();
    expect(row.querySelector('.lg-compose-record__cell--full')).toBeNull();
  });

  it('Edge: a save with no ability selected shows a dash, not a DC', () => {
    play(actionsSheet(actionRecord({ saveDC: 13 })), false);

    expect(within(actionRow()).queryByText(/DC/)).toBeNull();
  });

  it('Edge: edit-only setup fields are hidden in play and kept in Edit sheet', () => {
    play(actionsSheet(actionRecord({ saveStrength: 1, saveDC: 13 })), false);
    expect(within(actionRow()).queryByText('Misc')).toBeNull();
    expect(within(actionRow()).queryByText('Proficient')).toBeNull();
    cleanup();

    play(actionsSheet(actionRecord({ saveStrength: 1, saveDC: 13 })), true);
    const row = actionRow();
    expect(within(row).getByText('Misc')).toBeInTheDocument();
    expect(within(row).getByText('Proficient')).toBeInTheDocument();
    expect(within(row).getByText('Save misc')).toBeInTheDocument();
  });

  it('Edge: an empty trait list is hidden in play, but Actions keeps its heading', () => {
    play(actionsSheet(actionRecord(), { traits: {} }), false);

    expect(screen.queryByRole('group', { name: 'Traits' })).toBeNull();
    expect(screen.getByRole('group', { name: 'Actions' })).toBeInTheDocument();
  });

  it('Edge: an empty trait list is still shown in Edit sheet', () => {
    play(actionsSheet(actionRecord(), { traits: {} }), true);

    expect(screen.getByRole('group', { name: 'Traits' })).toBeInTheDocument();
  });

  it('Happy path: a trait draws its name and text without a table header or row number', () => {
    play(actionsSheet(actionRecord()), false);

    const traits = screen.getByRole('group', { name: 'Traits' });
    expect(traits.querySelector('.lg-compose-record__header')).toBeNull();
    expect(within(traits).getByText('Amorphous')).toBeInTheDocument();
    expect(within(traits).getByText(/narrow as 1 inch/)).toBeInTheDocument();
    expect(within(traits).queryByText(/Traits 1/)).toBeNull();
  });

  it('Happy path: resources in play show name, used, max and recharge, not remaining', () => {
    play(
      actionsSheet(actionRecord(), {
        resources: {
          [ACTION_ID]: {
            name: 'Cinder Breath',
            max: 1,
            used: 0,
            remaining: 1,
            recharge: 'Recharge 5-6',
            position: 0,
          },
        },
      }),
      false,
    );

    const resources = screen.getByRole('group', { name: 'Resources' });
    expect(within(resources).getByText('Cinder Breath')).toBeInTheDocument();
    expect(within(resources).getByText('Recharge 5-6')).toBeInTheDocument();
    expect(within(resources).queryByText('Remaining')).toBeNull();
    expect(within(resources).getByDisplayValue('0')).toBeInTheDocument();
  });

  it('Edge: an empty resource list is hidden in play', () => {
    play(actionsSheet(actionRecord()), false);

    expect(screen.queryByRole('group', { name: 'Resources' })).toBeNull();
  });

  it('Happy path: Edit sheet keeps five resource columns including remaining', () => {
    play(
      actionsSheet(actionRecord(), {
        resources: {
          [ACTION_ID]: {
            name: 'Cinder Breath',
            max: 1,
            used: 0,
            remaining: 1,
            recharge: 'Recharge 5-6',
            position: 0,
          },
        },
      }),
      true,
    );

    const resources = screen.getByRole('group', { name: 'Resources' });
    expect(within(resources).getAllByText('Remaining').length).toBeGreaterThan(0);
    expect(within(resources).getAllByText('Max').length).toBeGreaterThan(0);
  });
});

function playWith(detail: TemplateDetail, sheet: Sheet, editing: boolean, readOnly = false) {
  const preset = presetFromConfig(fifthStatBlockConfig);
  const runtime = createPresetRuntime(detail, sheet);
  return render(
    <PresetProvider {...runtime.preset} editing={editing} readOnly={readOnly}>
      <DiceProvider value={runtime.dice}>
        <preset.Header />
        <PresetPlayView preset={preset} />
      </DiceProvider>
    </PresetProvider>,
  );
}

function templateWithSaveNone(): TemplateDetail {
  const clone = structuredClone(statBlockGolden.data);
  const shape = clone.fields.actions.list.shape as Record<string, { schema: object }>;
  const charisma = shape['saveCharisma'] as { schema: Record<string, unknown> };
  shape['saveNone'] = { schema: { ...charisma.schema, label: 'Save', option_label: 'No save' } };
  return parseTemplateDetail(clone);
}

const LONG_NAME = 'Breath of the Ancient Drake Sovereigns of the Sunken Coast K';
const LONG_NOTE =
  'Recharges when the drake lands on a hoard of gold, and every creature within 30 feet must make the save or be burned. ok';

describe('the 5E Stat Block records: saves, read-only and long text', () => {
  it('Happy path: an action with a save reads STR DC 15 in play', () => {
    play(actionsSheet(actionRecord({ saveStrength: 1, saveDC: 15 })), false);

    expect(within(actionRow()).getByText('STR DC 15')).toBeInTheDocument();
  });

  it('Edge: a saveNone record shows the dash and never NONE DC', () => {
    playWith(
      templateWithSaveNone(),
      actionsSheet(actionRecord({ saveNone: 1, saveDC: 13 })),
      false,
    );

    const row = actionRow();
    expect(within(row).getByText(message('sheet.play.noValue'))).toBeInTheDocument();
    expect(within(row).queryByText(/DC/)).toBeNull();
  });

  it('Edge: Edit sheet shows one no-save choice, not a second None', () => {
    playWith(templateWithSaveNone(), actionsSheet(actionRecord()), true);

    expect(screen.queryByText('No save')).toBeNull();
  });

  it('Edge: an old record without any save field shows the dash', () => {
    const old = {
      name: 'Pseudopod',
      toHit: 3,
      damage: '1d6 + 1',
      notes: '',
      position: 0,
    };
    play(actionsSheet(old), false);

    expect(within(actionRow()).getByText(message('sheet.play.noValue'))).toBeInTheDocument();
  });

  it('Happy path: the read-only sheet shows the action rows with no roll or edit control', () => {
    playWith(
      fifthStatBlockTemplateDetail(),
      actionsSheet(actionRecord({ saveStrength: 1, saveDC: 15, notes: 'Reach 5 ft.' })),
      false,
      true,
    );

    const row = actionRow();
    expect(within(row).getByText('STR DC 15')).toBeInTheDocument();
    expect(within(row).queryAllByRole('button')).toHaveLength(0);
    expect(within(row).queryAllByRole('textbox')).toHaveLength(0);
  });

  it('Edge: a 60-character name and a 120-character note draw in full as wrapping text', () => {
    play(actionsSheet(actionRecord({ name: LONG_NAME, notes: LONG_NOTE })), false);

    const row = actionRow();
    const name = within(row).getByText(LONG_NAME);
    expect(name).toHaveClass('lg-compose-record__text');
    expect(name.textContent).toHaveLength(60);
    expect(within(row).getByText(LONG_NOTE)).toHaveClass('lg-compose-record__text');
    expect(LONG_NOTE).toHaveLength(120);
  });

  it('Edge: play draws no Add button under an empty Actions list', () => {
    play(actionsSheet(actionRecord(), { actions: {} }), false);

    expect(
      screen.getByRole('group', { name: 'Actions' }).querySelector('.lg-compose-record__add'),
    ).toBeNull();
  });
});

function fifthStatBlockTemplateDetail(): TemplateDetail {
  return template;
}
