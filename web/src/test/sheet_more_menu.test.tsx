import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { message } from '../l10n/strings';
import { SheetMoreMenu } from '../sheet/sheet_more_menu';

const EXPORT = message('sheet.export');
const DUPLICATE = message('sheet.duplicate');

function renderMenu(options: { readonly busy?: boolean; readonly disabled?: boolean } = {}) {
  const onExport = vi.fn();
  const onDuplicate = vi.fn();
  render(
    <SheetMoreMenu
      busy={options.busy ?? false}
      actions={[
        { id: 'export', label: EXPORT, disabled: false, onSelect: onExport },
        {
          id: 'duplicate',
          label: DUPLICATE,
          disabled: options.disabled ?? false,
          onSelect: onDuplicate,
        },
      ]}
    />,
  );
  return { onExport, onDuplicate, user: userEvent.setup() };
}

const trigger = () => screen.getByRole('button', { name: message('sheet.more') });

describe('sheet More menu (LGN-450)', () => {
  it('Happy path: the trigger names the menu and starts closed', () => {
    renderMenu();

    expect(trigger()).toHaveAttribute('aria-haspopup', 'menu');
    expect(trigger()).toHaveAttribute('aria-expanded', 'false');
    expect(screen.queryByRole('menu')).toBeNull();
  });

  it('Happy path: opening moves focus to the first item and Escape returns it to the trigger', async () => {
    const { user } = renderMenu();

    await user.click(trigger());

    expect(screen.getByRole('menu')).toBeInTheDocument();
    expect(screen.getByRole('menuitem', { name: EXPORT })).toHaveFocus();
    expect(trigger()).toHaveAttribute('aria-expanded', 'true');

    await user.keyboard('{Escape}');

    expect(screen.queryByRole('menu')).toBeNull();
    expect(trigger()).toHaveFocus();
    expect(trigger()).toHaveAttribute('aria-expanded', 'false');
  });

  it('Edge: Arrow keys, Home and End move between the items and wrap around', async () => {
    const { user } = renderMenu();
    await user.click(trigger());

    await user.keyboard('{ArrowDown}');
    expect(screen.getByRole('menuitem', { name: DUPLICATE })).toHaveFocus();
    await user.keyboard('{ArrowDown}');
    expect(screen.getByRole('menuitem', { name: EXPORT })).toHaveFocus();
    await user.keyboard('{ArrowUp}');
    expect(screen.getByRole('menuitem', { name: DUPLICATE })).toHaveFocus();
    await user.keyboard('{Home}');
    expect(screen.getByRole('menuitem', { name: EXPORT })).toHaveFocus();
    await user.keyboard('{End}');
    expect(screen.getByRole('menuitem', { name: DUPLICATE })).toHaveFocus();
  });

  it('Edge: a disabled item is skipped by the arrow keys', async () => {
    const { user } = renderMenu({ disabled: true });
    await user.click(trigger());

    await user.keyboard('{ArrowDown}');

    expect(screen.getByRole('menuitem', { name: EXPORT })).toHaveFocus();
    expect(screen.getByRole('menuitem', { name: DUPLICATE })).toBeDisabled();
  });

  it('Happy path: choosing an item runs it once and closes the menu', async () => {
    const { user, onExport, onDuplicate } = renderMenu();
    await user.click(trigger());

    await user.click(screen.getByRole('menuitem', { name: EXPORT }));

    expect(onExport).toHaveBeenCalledTimes(1);
    expect(onDuplicate).not.toHaveBeenCalled();
    expect(screen.queryByRole('menu')).toBeNull();
  });

  it('Edge: Tab closes the menu so focus leaves it', async () => {
    const { user } = renderMenu();
    await user.click(trigger());

    await user.keyboard('{Tab}');

    expect(screen.queryByRole('menu')).toBeNull();
  });

  it('Edge: a press outside closes the menu without running an item', async () => {
    const { user, onExport } = renderMenu();
    await user.click(trigger());

    await user.click(document.body);

    expect(screen.queryByRole('menu')).toBeNull();
    expect(onExport).not.toHaveBeenCalled();
  });

  it('Edge: while the action runs the trigger is busy and cannot open the menu', async () => {
    renderMenu({ busy: true });

    expect(trigger()).toBeDisabled();
    expect(trigger()).toHaveAttribute('aria-busy', 'true');
  });
});
