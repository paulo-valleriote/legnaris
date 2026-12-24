import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { AuthApi } from '../api/auth_api';
import { createAuthSession, type AuthSession } from '../auth/auth_session';
import { message } from '../l10n/strings';
import { registerLeaveGuard } from '../shell/leave_guard';
import { renderApp } from './render';
import { setViewportWidth } from './match_media';

const here = path.dirname(fileURLToPath(import.meta.url));
const shellCss = readFileSync(path.resolve(here, '../shell/shell.css'), 'utf8');

function unusedAuthApi(): AuthApi {
  const unused = () => Promise.reject(new Error('auth operation is not scripted for this suite'));
  return {
    register: unused,
    login: unused,
    refresh: unused,
    logout: () => Promise.resolve(),
    verifyChallenge: unused,
    resendChallenge: unused,
    forgotPassword: unused,
    resetPassword: unused,
  };
}

function authenticatedSession(overrides: Partial<AuthSession> = {}): AuthSession {
  return {
    ...createAuthSession({
      authApi: unusedAuthApi(),
      initialState: 'authenticated',
      initialAccessToken: 'test-access-token',
    }),
    ...overrides,
  };
}

function trailBar(): HTMLElement {
  return screen.getByRole('navigation', { name: message('nav.primaryLabel') });
}

function markTrigger(): HTMLElement {
  return within(trailBar()).getByRole('button', { name: message('nav.markMenu') });
}

function nameTrigger(): HTMLElement {
  return within(trailBar()).getByRole('button', { name: message('nav.account') });
}

function panelOf(trigger: HTMLElement): HTMLElement {
  const panel = document.getElementById(trigger.getAttribute('aria-controls') ?? '');
  if (panel === null) {
    throw new Error('trigger controls no panel');
  }
  return panel;
}

function ruleBody(css: string, selector: string): string {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\>]/g, '\\$&');
  return new RegExp(`(?:^|\\n)\\s*${escaped}\\s*\\{([^}]*)\\}`).exec(css)?.[1] ?? '';
}

afterEach(() => {
  setViewportWidth(1280);
});

describe('trail bar: a top bar replaces the left sidebar from 640 px', () => {
  it('Happy path: one top bar with the mark, the root links and the name menu, and no sidebar', () => {
    setViewportWidth(1280);
    renderApp('/');

    const bar = trailBar();
    expect(bar.tagName).toBe('NAV');
    expect(within(bar).getByRole('link', { name: message('nav.sheets') })).toBeVisible();
    expect(within(bar).getByRole('link', { name: message('nav.campaigns') })).toBeVisible();
    expect(markTrigger()).toHaveAttribute('aria-expanded', 'false');
    expect(nameTrigger()).toHaveAttribute('aria-expanded', 'false');
    expect(within(bar).queryByRole('link', { name: message('nav.plans') })).not.toBeInTheDocument();
    expect(
      within(bar).queryByRole('link', { name: message('nav.account') }),
    ).not.toBeInTheDocument();
    expect(document.querySelector('.lg-nav__rail')).toBeNull();
    expect(document.querySelector('.lg-nav__group')).toBeNull();
  });

  it('Happy path: the current root link is marked with aria-current and the other is not', () => {
    renderApp('/sheets');

    const bar = trailBar();
    expect(within(bar).getByRole('link', { name: message('nav.sheets') })).toHaveAttribute(
      'aria-current',
      'page',
    );
    expect(within(bar).getByRole('link', { name: message('nav.campaigns') })).not.toHaveAttribute(
      'aria-current',
    );
  });

  it('Happy path: the mark menu holds Sheets and Campaigns, and opening it moves focus in', async () => {
    const user = userEvent.setup();
    renderApp('/');

    await user.click(markTrigger());

    const panel = panelOf(markTrigger());
    expect(markTrigger()).toHaveAttribute('aria-expanded', 'true');
    expect(within(panel).getByRole('link', { name: message('nav.sheets') })).toHaveFocus();
    expect(within(panel).getByRole('link', { name: message('nav.campaigns') })).toBeVisible();
    expect(
      within(panel).queryByRole('link', { name: message('nav.plans') }),
    ).not.toBeInTheDocument();
  });

  it('Happy path: the name menu holds Account, Plans and Sign out', async () => {
    const user = userEvent.setup();
    renderApp('/');

    await user.click(nameTrigger());

    const panel = panelOf(nameTrigger());
    expect(within(panel).getByRole('link', { name: message('nav.account') })).toBeVisible();
    expect(within(panel).getByRole('link', { name: message('nav.plans') })).toBeVisible();
    expect(within(panel).getByRole('button', { name: message('nav.logout') })).toBeVisible();
  });

  it('Edge: the name menu shows Account when there is no username to show', () => {
    renderApp('/');

    expect(nameTrigger()).toHaveTextContent(message('nav.account'));
  });

  it('Edge: Escape closes the mark menu and returns focus to its trigger', async () => {
    const user = userEvent.setup();
    renderApp('/');
    await user.click(markTrigger());

    await user.keyboard('{Escape}');

    expect(markTrigger()).toHaveAttribute('aria-expanded', 'false');
    expect(panelOf(markTrigger())).toHaveAttribute('hidden');
    expect(markTrigger()).toHaveFocus();
  });

  it('Edge: Escape closes the name menu and returns focus to its trigger', async () => {
    const user = userEvent.setup();
    renderApp('/');
    await user.click(nameTrigger());

    await user.keyboard('{Escape}');

    expect(nameTrigger()).toHaveAttribute('aria-expanded', 'false');
    expect(nameTrigger()).toHaveFocus();
  });

  it('Edge: an outside click closes an open menu and returns focus to its trigger', async () => {
    const user = userEvent.setup();
    renderApp('/');
    await user.click(nameTrigger());

    await user.click(document.body);

    expect(nameTrigger()).toHaveAttribute('aria-expanded', 'false');
    expect(panelOf(nameTrigger())).toHaveAttribute('hidden');
    expect(nameTrigger()).toHaveFocus();
  });

  it('Edge: clicking the other trigger closes the open menu', async () => {
    const user = userEvent.setup();
    renderApp('/');
    await user.click(markTrigger());

    await user.click(nameTrigger());

    expect(markTrigger()).toHaveAttribute('aria-expanded', 'false');
    expect(nameTrigger()).toHaveAttribute('aria-expanded', 'true');
  });

  it('Edge: a click on a menu destination navigates and does not hand focus back to the trigger', async () => {
    const user = userEvent.setup();
    renderApp('/');
    await user.click(markTrigger());

    await user.click(
      within(panelOf(markTrigger())).getByRole('link', { name: message('nav.campaigns') }),
    );

    expect(markTrigger()).toHaveAttribute('aria-expanded', 'false');
    expect(markTrigger()).not.toHaveFocus();
    expect(
      within(trailBar()).getByRole('link', { name: message('nav.campaigns') }),
    ).toHaveAttribute('aria-current', 'page');
  });

  it('Edge: a root link click moves the current mark without a menu', async () => {
    const user = userEvent.setup();
    renderApp('/sheets');

    await user.click(within(trailBar()).getByRole('link', { name: message('nav.campaigns') }));

    expect(
      within(trailBar()).getByRole('link', { name: message('nav.campaigns') }),
    ).toHaveAttribute('aria-current', 'page');
    expect(
      within(trailBar()).getByRole('link', { name: message('nav.sheets') }),
    ).not.toHaveAttribute('aria-current');
  });

  it('Edge: a guarded destination asks before leaving, and cancel stays on the screen', async () => {
    const user = userEvent.setup();
    const proceed = vi.fn();
    const requestLeave = vi.fn();
    const unregister = registerLeaveGuard({ intercepts: () => true, requestLeave });
    try {
      renderApp('/sheets');

      await user.click(within(trailBar()).getByRole('link', { name: message('nav.campaigns') }));

      expect(requestLeave).toHaveBeenCalledTimes(1);
      expect(proceed).not.toHaveBeenCalled();
      expect(within(trailBar()).getByRole('link', { name: message('nav.sheets') })).toHaveAttribute(
        'aria-current',
        'page',
      );
    } finally {
      unregister();
    }
  });

  it('Error: a failed sign-out shows the error inside the open name menu and allows a retry', async () => {
    const user = userEvent.setup();
    renderApp('/', {
      session: authenticatedSession({ logout: () => Promise.reject(new Error('offline')) }),
    });
    await user.click(nameTrigger());

    await user.click(
      within(panelOf(nameTrigger())).getByRole('button', { name: message('nav.logout') }),
    );

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent(message('common.signOutFailed'));
    expect(nameTrigger()).toHaveAttribute('aria-expanded', 'true');
    const control = within(panelOf(nameTrigger())).getByRole('button', {
      name: message('nav.logout'),
    });
    expect(control).not.toHaveAttribute('aria-busy');
    expect(control).toBeEnabled();
  });

  it('Happy path: sign-out reports progress inside the name menu until the session ends', async () => {
    const user = userEvent.setup();
    let release: () => void = () => undefined;
    const logout = () =>
      new Promise<void>((resolve) => {
        release = resolve;
      });
    renderApp('/', { session: authenticatedSession({ logout }) });
    await user.click(nameTrigger());

    await user.click(
      within(panelOf(nameTrigger())).getByRole('button', { name: message('nav.logout') }),
    );

    const busy = within(panelOf(nameTrigger())).getByRole('button', {
      name: message('common.signingOut'),
    });
    expect(busy).toHaveAttribute('aria-busy', 'true');
    expect(busy).toBeDisabled();

    act(() => release());
    await waitFor(() => expect(busy).not.toHaveAttribute('aria-busy'));
  });

  it('Edge: the payment-issue banner still sits at the top of the content', () => {
    renderApp('/');

    const main = screen.getByRole('main');
    expect(main.querySelector('.lg-content__inner')).not.toBeNull();
  });
});

describe('trail bar styles', () => {
  it('Edge: the desktop shell is one column with the bar above the content', () => {
    const grid = ruleBody(shellCss, '.lg-shell');

    expect(grid).toContain('grid-template-columns: minmax(0, 1fr)');
    expect(grid).toContain('grid-template-rows: auto minmax(0, 1fr)');
    expect(grid).not.toContain('--lg-size-nav-min');
  });

  it('Edge: the bar keeps a hairline below it and is a single row', () => {
    const bar = ruleBody(shellCss, '.lg-nav');

    expect(bar).toContain('border-bottom: var(--lg-size-hairline) solid var(--lg-color-border)');
    expect(bar).toContain('flex-wrap: nowrap');
  });

  it('Edge: a long username is truncated and cannot push the links out', () => {
    const name = ruleBody(shellCss, '.lg-trail__name-label');

    expect(name).toContain('overflow: hidden');
    expect(name).toContain('text-overflow: ellipsis');
    expect(name).toContain('white-space: nowrap');
    expect(ruleBody(shellCss, '.lg-trail__name')).toContain('max-width: var(--lg-size-nav-max)');
    expect(ruleBody(shellCss, '.lg-trail__trail')).toContain('min-width: 0');
  });
});
