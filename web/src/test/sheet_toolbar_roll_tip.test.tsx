import { describe, expect, it } from 'vitest';
import { fireEvent, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { message } from '../l10n/strings';
import FifthDemoSheet from '../landing/fifth_demo_sheet';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import { InfoTip } from '../ui/info_tip';
import { createApiClient } from '../api/client';
import { createFakeTransport, successOutcome } from './fake_transport';
import {
  FIFTH_CHARACTER_SHEET_ID,
  fifthCharacterSheetPayload,
  fifthCharacterTemplatePayload,
} from './fifth_fixtures';
import { renderApp } from './render';
import { DiceProvider } from '../sheet/dice_row';
import { PresetProvider } from '../sheet/preset/preset_context';
import { createPresetRuntime, renderPreset } from './preset_fixtures';

const TIP_LABEL = 'What this does';
const TIP_TEXT = 'It explains the control.';

function renderTip() {
  render(
    <>
      <InfoTip label={TIP_LABEL} text={TIP_TEXT} />
      <button type="button">Elsewhere</button>
    </>,
  );
  return {
    user: userEvent.setup(),
    button: screen.getByRole('button', { name: TIP_LABEL }),
    bubble: () => screen.getByText(TIP_TEXT),
  };
}

describe('InfoTip', () => {
  it('Happy path: the bubble is hidden until asked and describes the button', () => {
    const { button, bubble } = renderTip();
    expect(bubble()).not.toBeVisible();
    expect(bubble()).toHaveAttribute('role', 'tooltip');
    expect(button).toHaveAttribute('aria-describedby', bubble().id);
    expect(button).toHaveAttribute('aria-expanded', 'false');
  });

  it('Happy path: hovering shows it and leaving hides it', () => {
    const { button, bubble } = renderTip();
    fireEvent.pointerEnter(button.parentElement as HTMLElement);
    expect(bubble()).toBeVisible();
    fireEvent.pointerLeave(button.parentElement as HTMLElement);
    expect(bubble()).not.toBeVisible();
  });

  it('Happy path: keyboard focus shows it and Tab away hides it', async () => {
    const { user, bubble } = renderTip();
    await user.tab();
    expect(bubble()).toBeVisible();
    await user.tab();
    expect(bubble()).not.toBeVisible();
  });

  it('Edge: Escape hides it while focus stays on the button', async () => {
    const { user, button, bubble } = renderTip();
    await user.tab();
    await user.keyboard('{Escape}');
    expect(bubble()).not.toBeVisible();
    expect(button).toHaveFocus();
  });

  it('Edge: a tap toggles it, and a second tap closes it', () => {
    const { button, bubble } = renderTip();
    fireEvent.click(button);
    expect(bubble()).toBeVisible();
    fireEvent.click(button);
    expect(bubble()).not.toBeVisible();
  });

  it('Edge: a pinned tip closes on a pointer down outside it', () => {
    const { button, bubble } = renderTip();
    fireEvent.click(button);
    fireEvent.pointerDown(screen.getByRole('button', { name: 'Elsewhere' }));
    expect(bubble()).not.toBeVisible();
  });
});

describe('the roll mode bar', () => {
  const renderHeader = (readOnly = false) => {
    const preset = presetFromConfig(fifthCharacterConfig);
    if (!readOnly) {
      return renderPreset(<preset.Header />);
    }
    const runtime = createPresetRuntime();
    return render(
      <PresetProvider {...runtime.preset} readOnly>
        <DiceProvider value={runtime.dice}>
          <preset.Header />
        </DiceProvider>
      </PresetProvider>,
    );
  };

  it('Happy path: a visible Roll mode label and an info tip explain the three modes', () => {
    renderHeader();
    expect(screen.getByText(message('preset.rollMode.label'))).toBeInTheDocument();
    const tip = screen.getByRole('button', { name: message('preset.rollMode.helpLabel') });
    expect(tip).toHaveAccessibleDescription(message('preset.rollMode.help'));
    expect(message('preset.rollMode.help')).toMatch(/next d20 roll/);
    expect(message('preset.rollMode.help')).toMatch(/higher/);
    expect(message('preset.rollMode.help')).toMatch(/lower/);
  });

  it('Edge: the group keeps its accessible name and the pressed mode', () => {
    renderHeader();
    const group = screen.getByRole('group', { name: message('preset.rollMode.group') });
    expect(
      within(group).getByRole('button', { name: message('dice.mode.normal') }),
    ).toHaveAttribute('aria-pressed', 'true');
  });

  it('Edge: a read-only sheet draws neither the label nor the tip', () => {
    renderHeader(true);
    expect(screen.queryByText(message('preset.rollMode.label'))).toBeNull();
    expect(screen.queryByRole('button', { name: message('preset.rollMode.helpLabel') })).toBeNull();
  });
});

describe('the demo sheet toolbar', () => {
  it('Happy path: rests open the row, then Edit sheet, Help and More actions on the right', () => {
    render(<FifthDemoSheet onInteract={() => undefined} />);
    const tools = document.querySelector('.lg-demo-sheet__tools') as HTMLElement;
    const start = tools.querySelector('.lg-demo-sheet__tools-start') as HTMLElement;
    const end = tools.querySelector('.lg-demo-sheet__tools-end') as HTMLElement;

    expect(within(start).getByRole('button', { name: 'Long rest' })).toBeInTheDocument();
    expect(within(start).getByRole('button', { name: 'Short rest' })).toBeInTheDocument();
    expect(
      within(end)
        .getAllByRole('button')
        .map((button) => button.getAttribute('aria-label') ?? button.textContent),
    ).toEqual([message('sheet.edit'), message('sheet.help'), message('sheet.more')]);
    expect(start.compareDocumentPosition(end) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it('Edge: the Actions tab no longer repeats the rest buttons', async () => {
    const user = userEvent.setup();
    render(<FifthDemoSheet onInteract={() => undefined} />);
    await user.click(screen.getByRole('tab', { name: message('sheet.tabs.actions') }));
    expect(screen.getAllByRole('button', { name: 'Long rest' })).toHaveLength(1);
  });
});

describe('the 5E sheet page toolbar', () => {
  async function open() {
    const fake = createFakeTransport(
      successOutcome(fifthCharacterSheetPayload()),
      successOutcome(fifthCharacterTemplatePayload()),
      successOutcome({}),
    );
    renderApp(`/sheets/${FIFTH_CHARACTER_SHEET_ID}`, {
      client: createApiClient({ baseUrl: 'http://api.test', transport: fake.transport }),
    });
    await screen.findByTestId('sheet-play');
  }

  it('Happy path: the header keeps sheet management and the play bar keeps the rests', async () => {
    await open();
    const group = screen.getByTestId('sheet-header-actions');
    const labels = within(group)
      .getAllByRole('button')
      .map((button) => button.getAttribute('aria-label') ?? button.textContent);
    expect(labels).toEqual([message('sheet.edit'), message('sheet.help'), message('sheet.more')]);

    const rest = screen.getByRole('button', { name: 'Long rest' });
    expect(group).not.toContainElement(rest);
    expect(rest.closest('.lg-sheet__play-bar')).toContainElement(
      screen.getByRole('group', { name: message('preset.rollMode.group') }),
    );
    expect(group.compareDocumentPosition(rest) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it('Edge: the rests appear once on the page, never again inside a tab', async () => {
    await open();
    await userEvent.setup().click(screen.getByRole('tab', { name: message('sheet.tabs.actions') }));
    expect(screen.getAllByRole('button', { name: 'Long rest' })).toHaveLength(1);
  });
});
