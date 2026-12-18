import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { message } from '../l10n/strings';
import { presetFromConfig } from '../sheet/preset/compose/adapter';
import { fifthCharacterConfig } from '../sheet/preset/compose/configs/fifth_character';
import { RollModeMenuItems } from '../sheet/preset/roll_mode_menu';
import { SheetMoreMenu } from '../sheet/sheet_more_menu';
import { setViewportWidth } from './match_media';
import { renderPreset } from './preset_fixtures';

afterEach(() => {
  setViewportWidth(1280);
});

const here = path.dirname(fileURLToPath(import.meta.url));
const composeCss = readFileSync(path.resolve(here, '../sheet/preset/compose/compose.css'), 'utf8');

function renderMenu(onExport = vi.fn()) {
  renderPreset(
    <SheetMoreMenu
      busy={false}
      actions={[
        { id: 'export', label: message('sheet.export'), disabled: false, onSelect: onExport },
      ]}
      extraItems={<RollModeMenuItems />}
    />,
  );
  return { user: userEvent.setup() };
}

const trigger = () => screen.getByRole('button', { name: message('sheet.more') });
const modeItem = (mode: 'normal' | 'advantage' | 'disadvantage') =>
  screen.getByRole('menuitemradio', {
    name: message(
      mode === 'normal'
        ? 'dice.mode.normal'
        : mode === 'advantage'
          ? 'dice.mode.advantage'
          : 'dice.mode.disadvantage',
    ),
  });

describe('the Roll mode in the More menu on phones (LGN-667)', () => {
  it('Happy path: on a phone the More menu offers the three roll modes and choosing one checks it and closes the menu', async () => {
    setViewportWidth(390);
    const { user } = renderMenu();

    await user.click(trigger());
    expect(
      screen.getByRole('group', { name: message('preset.rollMode.label') }),
    ).toBeInTheDocument();
    expect(screen.getByText(message('preset.rollMode.label'), { selector: 'p' })).toBeVisible();
    expect(modeItem('normal')).toHaveAttribute('aria-checked', 'true');

    await user.click(modeItem('advantage'));

    expect(screen.queryByRole('menu')).toBeNull();
    expect(trigger()).toHaveFocus();
    await user.click(trigger());
    expect(modeItem('advantage')).toHaveAttribute('aria-checked', 'true');
    expect(modeItem('normal')).toHaveAttribute('aria-checked', 'false');
  });

  it('Happy path: the roll modes join the menu arrow-key order after Export', async () => {
    setViewportWidth(390);
    const { user } = renderMenu();

    await user.click(trigger());
    await user.keyboard('{ArrowDown}{ArrowDown}');

    expect(modeItem('advantage')).toHaveFocus();
  });

  it('Edge: on desktop the More menu shows no roll modes', async () => {
    setViewportWidth(1280);
    const { user } = renderMenu();

    await user.click(trigger());

    expect(screen.queryByRole('menuitemradio')).toBeNull();
    expect(screen.getByRole('menuitem', { name: message('sheet.export') })).toBeInTheDocument();
  });

  it('Edge: the phone header hides the roll bar in favour of the menu', () => {
    expect(composeCss).toMatch(
      /@media \(max-width: 39\.99rem\)\s*\{\s*\.lg-compose-roll-mode-field\s*\{\s*display:\s*none/,
    );
  });

  it('Edge: only the 5E Character preset declares a roll mode for the menu', () => {
    expect(presetFromConfig(fifthCharacterConfig).hasRollMode).toBe(true);
  });
});
