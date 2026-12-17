import { describe, expect, it } from 'vitest';
import { render, screen, within } from '@testing-library/react';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { PresetPlayView } from '../sheet/preset/play_view';
import { PresetProvider } from '../sheet/preset/preset_context';
import { DiceProvider } from '../sheet/dice_row';
import { createPresetRuntime } from './preset_fixtures';
import { fifthCharacterSheet, fifthCharacterTemplate } from './fifth_fixtures';

const preset = presetFromConfig(fifthCharacterConfig);

function renderOverview(activeCondition?: string) {
  const runtime = createPresetRuntime(fifthCharacterTemplate(), fifthCharacterSheet());
  if (activeCondition !== undefined) {
    runtime.store.setPath(activeCondition, 1);
  }
  const rendered = render(
    <PresetProvider {...runtime.preset}>
      <DiceProvider value={runtime.dice}>
        <PresetPlayView preset={preset} />
      </DiceProvider>
    </PresetProvider>,
  );
  return { ...rendered, board: () => screen.getByTestId('sheet-status-board') };
}

describe('the Overview status board (LGN-662)', () => {
  it('Happy path: hit points and the vitals sit in the status board, and the full conditions list stays outside it', () => {
    const { board } = renderOverview();

    const sections = Array.from(board().querySelectorAll('[data-preset-section]')).map((node) =>
      node.getAttribute('data-preset-section'),
    );
    expect(sections).toEqual(['hitPoints', 'conditionsSummary', 'vitals']);
    expect(board().querySelector('[data-preset-section="conditions"]')).toBeNull();
    expect(document.querySelector('[data-preset-section="conditions"]')).not.toBeNull();
  });

  it('Edge: an active condition shows once in the summary, aria-hidden, and stays editable in the full list', () => {
    const { board, container } = renderOverview('status.conditions.blinded');

    const summary = container.querySelector('.lg-compose-conditions-summary');
    expect(summary).not.toBeNull();
    expect(summary?.getAttribute('aria-hidden')).toBe('true');
    expect(summary?.querySelectorAll('li')).toHaveLength(1);
    expect(within(board()).getByText(/blinded|cego/i, { selector: 'li' })).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: /blinded|cego/i, pressed: true }),
    ).toBeInTheDocument();
  });

  it('Edge: with no active condition the summary is empty and its wrapper is not shown', () => {
    const { container } = renderOverview();

    const summary = container.querySelector('.lg-compose-conditions-summary');
    expect(summary?.querySelectorAll('li')).toHaveLength(0);
    const wrapper = container.querySelector('[data-preset-section="conditionsSummary"]');
    expect(wrapper?.querySelector('.lg-compose-conditions-summary:empty')).not.toBeNull();
  });

  it('Error: the summary is read-only: it has no buttons and no editable field paths', () => {
    const { container } = renderOverview('status.conditions.blinded');

    const wrapper = container.querySelector('[data-preset-section="conditionsSummary"]');
    expect(wrapper?.querySelectorAll('button, input, [data-field-path]')).toHaveLength(0);
  });
});
