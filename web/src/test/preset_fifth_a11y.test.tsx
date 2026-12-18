import { openTabHolding } from './preset_tabs';
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it, vi } from 'vitest';
import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { parseSheet, valueAtPath } from '../api/models/sheet';
import { message, messageWith } from '../l10n/strings';
import type { TemplateDetail } from '../api/models/template';
import { parseTemplateDetail } from '../api/models/template';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import type { PresetConfig } from '../sheet/preset/compose/types';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import { fifthStatBlockConfig } from '../sheet/preset/compose/configs/fifth_stat_block';
import type { PresetResetBinding } from '../sheet/preset/preset_context';
import { PresetPlayView } from '../sheet/preset/play_view';
import { renderPreset } from './preset_fixtures';
import goldenCharacter from '../../../testdata/templates/fifth_character_v1.json';
import goldenStatBlock from '../../../testdata/templates/fifth_stat_block_v1.json';

vi.setConfig({ testTimeout: 60_000 });

const COMPOSE_CSS = readFileSync(
  path.resolve(process.cwd(), 'src/sheet/preset/compose/compose.css'),
  'utf8',
);

const ABILITIES = [
  'strength',
  'dexterity',
  'constitution',
  'intelligence',
  'wisdom',
  'charisma',
] as const;

const SKILLS = [
  'acrobatics',
  'animalHandling',
  'arcana',
  'athletics',
  'deception',
  'history',
  'insight',
  'intimidation',
  'investigation',
  'medicine',
  'nature',
  'perception',
  'performance',
  'persuasion',
  'religion',
  'sleightOfHand',
  'stealth',
  'survival',
] as const;

const RECORD_ID = 'r0123456789abcdef0123456789abcdef';

const CONDITIONS = [
  'blinded',
  'charmed',
  'deafened',
  'frightened',
  'grappled',
  'incapacitated',
  'invisible',
  'paralyzed',
  'petrified',
  'poisoned',
  'prone',
  'restrained',
  'stunned',
  'unconscious',
] as const;

function abilityData() {
  return Object.fromEntries(ABILITIES.map((ability) => [ability, { score: 14, mod: 2 }]));
}

function saveData() {
  return Object.fromEntries(ABILITIES.map((ability) => [ability, { prof: 0, misc: 0, total: 2 }]));
}

function skillData() {
  return Object.fromEntries(SKILLS.map((skill) => [skill, { rank: 0, misc: 0, total: 2 }]));
}

function characterTemplate(): TemplateDetail {
  return parseTemplateDetail(goldenCharacter.data);
}

function statBlockTemplate(): TemplateDetail {
  return parseTemplateDetail(goldenStatBlock.data);
}

function characterSheet() {
  return parseSheet({
    id: '01a14236-21c9-7546-945e-40c46d1fcd80',
    template_id: 'fifth_character_v1',
    kind: 'character',
    name: 'Brenna',
    data: {
      identity: { name: 'Brenna', class: 'Ranger' },
      combat: { hp: { current: 20, max: 30, temp: 0 } },
      abilities: abilityData(),
      saves: saveData(),
      skills: skillData(),
      status: {
        conditions: Object.fromEntries(CONDITIONS.map((condition) => [condition, 0])),
        deathSaves: { successes: 0, failures: 0 },
      },
      exhaustion: { level: 0, penalty: 0 },
      hitDice: { primary: { spent: 0, count: 3 } },
      inventory: { items: { [RECORD_ID]: { name: 'Rope', quantity: 1, position: 0 } } },
    },
    created_at: '2026-10-01T21:38:54.635Z',
    updated_at: '2026-10-02T09:00:00.000Z',
  });
}

function statBlockSheet() {
  return parseSheet({
    id: '01a14236-21c9-7546-945e-40c46d1fcd81',
    template_id: 'fifth_stat_block_v1',
    kind: 'npc',
    name: 'Owlbear',
    data: {
      identity: { name: 'Owlbear', challengeRating: 3 },
      hitPoints: { current: 40, maximum: 59, temp: 0 },
      abilities: abilityData(),
      saves: saveData(),
      skills: skillData(),
      exhaustion: { level: 0, penalty: 0 },
      details: {
        resistances: 'None',
        immunities: 'None',
        senses: 'Darkvision 60 ft.',
        languages: 'None',
      },
      traits: { [RECORD_ID]: { name: 'Amorphous', text: 'Squeezes through gaps.', position: 0 } },
      actions: { [RECORD_ID]: { name: 'Pseudopod', damage: '1d6', position: 0 } },
    },
    created_at: '2026-10-01T21:38:54.635Z',
    updated_at: '2026-10-02T09:00:00.000Z',
  });
}

function stubReset(): PresetResetBinding {
  return {
    run: () => Promise.resolve({}),
    onApplied: () => undefined,
    refresh: () => Promise.resolve(),
  };
}

function interactiveElements(root: HTMLElement): HTMLElement[] {
  return Array.from(
    root.querySelectorAll<HTMLElement>(
      'button, input, select, textarea, summary, a[href], [tabindex]:not([tabindex="-1"])',
    ),
  ).filter(
    (element) =>
      !element.hasAttribute('disabled') &&
      element.getAttribute('tabindex') !== '-1' &&
      element.closest('[aria-hidden="true"]') === null &&
      element.closest('[inert]') === null,
  );
}

function renderConfig(
  config: PresetConfig,
  template: TemplateDetail,
  sheet: ReturnType<typeof characterSheet> | ReturnType<typeof statBlockSheet>,
) {
  const preset = presetFromConfig(config);
  return renderPreset(
    <>
      <preset.Header />
      <PresetPlayView preset={preset} />
    </>,
    { template, sheet, reset: stubReset() },
  );
}

async function tabThrough(root: HTMLElement): Promise<HTMLElement[]> {
  const user = userEvent.setup({ delay: null });
  const expected = interactiveElements(root);
  const reached: HTMLElement[] = [];
  const cap = expected.length + 5;
  for (let index = 0; index < cap; index += 1) {
    await user.tab();
    const active = document.activeElement;
    if (!(active instanceof HTMLElement) || !root.contains(active)) {
      if (reached.length > 0) {
        break;
      }
      continue;
    }
    if (reached.length > 0 && active === reached[0]) {
      break;
    }
    reached.push(active);
  }
  return reached;
}

function press(element: HTMLElement, key: 'Enter' | ' ') {
  const user = userEvent.setup();
  element.focus();
  return user.keyboard(key === ' ' ? ' ' : `{${key}}`);
}

const configs = [
  {
    name: 'the fifth-edition character config',
    config: fifthCharacterConfig,
    template: characterTemplate,
    sheet: characterSheet,
    hasConditionChip: true,
    hasResetBar: true,
    recordList: 'Items',
    hpPath: 'combat.hp.current',
  },
  {
    name: 'the fifth-edition stat block config',
    config: fifthStatBlockConfig,
    template: statBlockTemplate,
    sheet: statBlockSheet,
    hasConditionChip: false,
    hasResetBar: false,
    recordList: 'Actions',
    hpPath: 'hitPoints.current',
  },
] as const;

describe.each(configs)(
  '$name accessibility',
  ({ config, template, sheet, hasConditionChip, hasResetBar, recordList, hpPath }) => {
    it('Happy path: every interactive element in Play has an accessible name', () => {
      const { container } = renderConfig(config, template(), sheet());

      const interactive = interactiveElements(container);
      expect(interactive.length).toBeGreaterThan(0);
      for (const element of interactive) {
        expect(element).toHaveAccessibleName();
      }
    });

    it('Happy path: every interactive element in Play is reachable by Tab', async () => {
      const { container } = renderConfig(config, template(), sheet());
      act(() => {
        container
          .querySelectorAll<HTMLButtonElement>('[data-testid="compose-conditions-toggle"]')
          .forEach((toggle) => toggle.click());
        container.querySelectorAll<HTMLDetailsElement>('details').forEach((details) => {
          details.open = true;
          details.dispatchEvent(new Event('toggle', { bubbles: true }));
        });
      });

      const expected = interactiveElements(container);
      const reached = await tabThrough(container);

      expect(new Set(reached)).toEqual(new Set(expected));
    });

    it('Happy path: a pip toggles with Enter and Space', async () => {
      const { container } = renderConfig(config, template(), sheet());
      const pip = container.querySelector<HTMLButtonElement>('button.lg-compose-pip');

      expect(pip).not.toBeNull();
      expect(pip).toHaveAttribute('aria-pressed', 'false');
      await press(pip as HTMLElement, 'Enter');
      expect(pip).toHaveAttribute('aria-pressed', 'true');
      await press(pip as HTMLElement, ' ');
      expect(pip).toHaveAttribute('aria-pressed', 'false');
    });

    it('Happy path: a save proficiency toggle works with Enter and Space', async () => {
      const { container } = renderConfig(config, template(), sheet());
      const flag = container.querySelector<HTMLButtonElement>('button.lg-compose-flag');

      expect(flag).not.toBeNull();
      expect(flag).toHaveAttribute('aria-pressed', 'false');
      await press(flag as HTMLElement, 'Enter');
      expect(flag).toHaveAttribute('aria-pressed', 'true');
      await press(flag as HTMLElement, ' ');
      expect(flag).toHaveAttribute('aria-pressed', 'false');
    });

    it('Happy path: a skill rank cycles with Enter and Space', async () => {
      const { container } = renderConfig(config, template(), sheet());
      const rank = container.querySelector<HTMLButtonElement>('button.lg-compose-rank');

      expect(rank).not.toBeNull();
      const before = rank?.getAttribute('aria-label');
      await press(rank as HTMLElement, 'Enter');
      expect(rank?.getAttribute('aria-label')).not.toBe(before);
      const afterEnter = rank?.getAttribute('aria-label');
      await press(rank as HTMLElement, ' ');
      expect(rank?.getAttribute('aria-label')).not.toBe(afterEnter);
    });

    it('Happy path: the Roll mode buttons toggle with Enter and Space', async () => {
      const { container } = renderConfig(config, template(), sheet());

      const advantage = within(container).getByRole('button', {
        name: message('dice.mode.advantage'),
      });
      await press(advantage, 'Enter');
      expect(advantage).toHaveAttribute('aria-pressed', 'true');

      const normal = within(container).getByRole('button', { name: message('dice.mode.normal') });
      await press(normal, ' ');
      expect(normal).toHaveAttribute('aria-pressed', 'true');
    });

    it('Happy path: HP Damage and Heal work with Enter and Space', async () => {
      const user = userEvent.setup();
      const { container, store } = renderConfig(config, template(), sheet());
      const amount = within(container).getByRole('textbox', { name: message('sheet.play.amount') });
      const before = valueAtPath(store.getState().data, hpPath) as number;

      await user.type(amount, '5');
      await press(
        within(container).getByRole('button', { name: message('sheet.play.damage') }),
        'Enter',
      );
      expect(valueAtPath(store.getState().data, hpPath)).toBe(before - 5);

      await user.type(amount, '5');
      await press(within(container).getByRole('button', { name: message('sheet.play.heal') }), ' ');
      expect(valueAtPath(store.getState().data, hpPath)).toBe(before);
    });

    it('Happy path: the Record Add and Remove work with Enter and Space', async () => {
      const { container } = renderConfig(config, template(), sheet());
      openTabHolding('inventory');
      const rows = () => container.querySelectorAll('[data-testid="compose-record-row"]').length;
      const before = rows();

      await press(
        within(container).getByRole('button', {
          name: messageWith('record.add', { list: recordList }),
        }),
        'Enter',
      );
      expect(rows()).toBe(before + 1);

      await press(
        within(container).getAllByRole('button', {
          name: `Remove ${recordList} 1`,
        })[0] as HTMLElement,
        ' ',
      );
      expect(rows()).toBe(before);
    });

    it.runIf(hasResetBar)('Happy path: the Reset bar runs from Enter and Space', async () => {
      const run = vi.fn(async () => ({}));
      const preset = presetFromConfig(config);
      const { container } = renderPreset(
        <>
          <preset.Header />
          {preset.Toolbar === undefined ? null : <preset.Toolbar />}
          <PresetPlayView preset={preset} />
        </>,
        {
          template: template(),
          sheet: sheet(),
          reset: {
            run,
            onApplied: vi.fn(),
            refresh: vi.fn(async () => undefined),
          },
        },
      );

      const longRest = within(container).getByRole('button', { name: 'Long rest' });
      await press(longRest, 'Enter');
      expect(run).toHaveBeenCalledTimes(1);
      await waitFor(() => expect(longRest).not.toHaveAttribute('aria-disabled', 'true'));
      await press(within(container).getByRole('button', { name: 'Long rest' }), ' ');
      expect(run).toHaveBeenCalledTimes(2);
    });

    it.runIf(hasConditionChip)(
      'Happy path: a condition chip toggles with Enter and Space',
      async () => {
        const { container } = renderConfig(config, template(), sheet());
        act(() => {
          container
            .querySelector<HTMLButtonElement>('[data-testid="compose-conditions-toggle"]')
            ?.click();
        });
        const chip = container.querySelector<HTMLButtonElement>('button.lg-compose-condition');

        expect(chip).not.toBeNull();
        expect(chip).toHaveAttribute('aria-pressed', 'false');
        await press(chip as HTMLElement, ' ');
        expect(chip).toHaveAttribute('aria-pressed', 'true');
        await press(chip as HTMLElement, 'Enter');
        expect(chip).toHaveAttribute('aria-pressed', 'false');
      },
    );
  },
);

function reducedMotionBlock(): string {
  const match = /@media \(prefers-reduced-motion: reduce\) \{([\s\S]*?)\n\}/.exec(COMPOSE_CSS);
  expect(match).not.toBeNull();
  return match?.[1] ?? '';
}

function transitionSelectors(css: string): string[] {
  const selectors = new Set<string>();
  for (const rule of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    const selector = rule[1].trim();
    const body = rule[2];
    if (selector.startsWith('@') || !/transition\s*:/.test(body)) {
      continue;
    }
    if (/transition\s*:\s*none/.test(body)) {
      continue;
    }
    for (const part of selector.split(',')) {
      selectors.add(part.trim());
    }
  }
  return [...selectors];
}

describe('the composable pieces under prefers-reduced-motion', () => {
  it('Happy path: every animated selector is turned off inside the reduced-motion block', () => {
    const reduced = reducedMotionBlock();
    const selectors = transitionSelectors(COMPOSE_CSS);

    expect(selectors.length).toBeGreaterThan(0);
    for (const selector of selectors) {
      expect(reduced).toContain(selector);
    }
  });

  it('Happy path: no piece declares a keyframe animation', () => {
    expect(COMPOSE_CSS).not.toMatch(/@keyframes\s/);
    expect(COMPOSE_CSS).not.toMatch(/animation\s*:/);
  });

  it('Happy path: both configs render every piece with reduced motion requested', () => {
    const original = window.matchMedia;
    window.matchMedia = ((media: string) => {
      const query = original(media);
      if (media.includes('prefers-reduced-motion')) {
        return { ...query, matches: true } as MediaQueryList;
      }
      return query;
    }) as typeof window.matchMedia;

    try {
      for (const entry of configs) {
        const { container, unmount } = renderConfig(entry.config, entry.template(), entry.sheet());
        expect(within(container).getByTestId('sheet-play')).toBeInTheDocument();
        expect(document.getAnimations?.() ?? []).toHaveLength(0);
        unmount();
      }
    } finally {
      window.matchMedia = original;
    }

    expect(screen.queryByTestId('sheet-play')).not.toBeInTheDocument();
  });
});
