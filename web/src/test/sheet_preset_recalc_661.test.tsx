import { describe, expect, it, vi } from 'vitest';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { message, messageWith } from '../l10n/strings';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { PendingChangesCard } from '../sheet/preset/pending_card';
import { PresetPlayView } from '../sheet/preset/play_view';
import { PresetProvider, type RecalculatedJump } from '../sheet/preset/preset_context';
import { DiceProvider } from '../sheet/dice_row';
import { createPresetRuntime } from './preset_fixtures';
import { fifthCharacterSheet, fifthCharacterTemplate } from './fifth_fixtures';

const preset = presetFromConfig(fifthCharacterConfig);

function runtimeWithPendingEdit() {
  const runtime = createPresetRuntime(fifthCharacterTemplate(), fifthCharacterSheet());
  runtime.store.setPath('combat.hp.current', 27);
  return runtime;
}

function renderCard(recalculated?: RecalculatedJump) {
  const runtime = runtimeWithPendingEdit();
  return render(
    <PresetProvider {...runtime.preset} recalculated={recalculated}>
      <DiceProvider value={runtime.dice}>
        <PendingChangesCard />
      </DiceProvider>
    </PresetProvider>,
  );
}

function renderTabs(options: {
  readonly tabCounts?: ReadonlyMap<string, number>;
  readonly onSelectTab?: (id: string) => void;
  readonly activeTab?: string;
}) {
  const runtime = createPresetRuntime(fifthCharacterTemplate(), fifthCharacterSheet());
  return render(
    <PresetProvider {...runtime.preset}>
      <DiceProvider value={runtime.dice}>
        <PresetPlayView
          preset={preset}
          activeTab={options.activeTab ?? 'overview'}
          onSelectTab={options.onSelectTab}
          tabCounts={options.tabCounts}
        />
      </DiceProvider>
    </PresetProvider>,
  );
}

describe('the Go to recalculated button (LGN-661)', () => {
  it('Edge: without a Preview result the button is not shown', () => {
    renderCard(undefined);
    expect(
      screen.queryByRole('button', { name: message('sheet.pending.goToRecalculated') }),
    ).toBeNull();
  });

  it('Edge: a count of zero shows no button', () => {
    renderCard({ count: 0, jump: vi.fn() });
    expect(
      screen.queryByRole('button', { name: message('sheet.pending.goToRecalculated') }),
    ).toBeNull();
  });

  it('Happy path: a count above zero shows the button with its label and calls jump once', async () => {
    const jump = vi.fn();
    renderCard({ count: 1, jump });
    const button = screen.getByRole('button', { name: 'Go to recalculated' });
    await userEvent.click(button);
    expect(jump).toHaveBeenCalledTimes(1);
  });
});

describe('the tab count point and tab keys (LGN-661)', () => {
  it('Edge: no counts, no point in any tab', () => {
    renderTabs({});
    const tabs = screen.getAllByRole('tab');
    for (const tab of tabs) {
      expect(within(tab).queryByText(/^\d+$/)).toBeNull();
    }
  });

  it('Edge: a count of zero for a tab shows no point in that tab', () => {
    renderTabs({ tabCounts: new Map([['config', 0]]) });
    const config = screen.getByRole('tab', { name: /^Config/ });
    expect(within(config).queryByText('0')).toBeNull();
    expect(config).not.toHaveTextContent('recalculated');
  });

  it('Edge: a count for an unknown tab id is ignored without error', () => {
    expect(() => renderTabs({ tabCounts: new Map([['ghost', 2]]) })).not.toThrow();
    expect(screen.getByRole('tab', { name: /^Overview/ })).not.toHaveTextContent('recalculated');
  });

  it('Happy path: a tab with recalculated rows shows its number and an accessible phrase', () => {
    renderTabs({ tabCounts: new Map([['config', 1]]) });
    const config = screen.getByRole('tab', { name: /Config, 1 recalculated/ });
    expect(within(config).getByText('1', { selector: '[aria-hidden="true"]' })).toBeVisible();
    expect(config).toHaveAccessibleName(
      new RegExp(messageWith('sheet.tabRecalculated', { label: 'Config', count: 1 })),
    );
    expect(screen.getByRole('tab', { name: /^Overview/ })).not.toHaveTextContent('recalculated');
  });

  it('Happy path: ArrowRight moves focus and selection to the next tab', async () => {
    const onSelectTab = vi.fn();
    renderTabs({ onSelectTab, activeTab: 'overview' });
    screen.getByRole('tab', { name: /^Overview/ }).focus();
    await userEvent.keyboard('{ArrowRight}');
    expect(onSelectTab).toHaveBeenCalledWith('actions');
    expect(screen.getByRole('tab', { name: /^Actions/ })).toHaveFocus();
  });

  it('Happy path: a click on a dotted tab only switches tabs and leaves focus on the tab', async () => {
    const onSelectTab = vi.fn();
    renderTabs({ onSelectTab, tabCounts: new Map([['config', 1]]) });
    const config = screen.getByRole('tab', { name: /Config, 1 recalculated/ });
    await userEvent.click(config);
    expect(onSelectTab).toHaveBeenCalledWith('config');
    expect(config).toHaveFocus();
  });

  it('Happy path: Enter on a focused dotted tab switches to it', async () => {
    const onSelectTab = vi.fn();
    renderTabs({ onSelectTab, tabCounts: new Map([['config', 1]]) });
    const config = screen.getByRole('tab', { name: /Config, 1 recalculated/ });
    config.focus();
    await userEvent.keyboard('{Enter}');
    expect(onSelectTab).toHaveBeenCalledWith('config');
  });
});
