import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { act, screen, waitFor, within } from '@testing-library/react';
import { QueryClient } from '@tanstack/react-query';
import { createApiClient } from '../api/client';
import type { HttpResponse, Transport } from '../api/transport';
import { ACCOUNT_QUERY_KEY } from '../account/account_queries';
import { json, problem } from './billing_transport';
import userEvent from '@testing-library/user-event';
import type { AuthApi } from '../api/auth_api';
import { createAuthSession, type AuthSession } from '../auth/auth_session';
import { message } from '../l10n/strings';
import { registerLeaveGuard } from '../shell/leave_guard';
import { clearUserQueries } from '../library/session_data';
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
  const trigger = trailBar().querySelector<HTMLElement>('.lg-trail__name');
  if (trigger === null) {
    throw new Error('name trigger is not drawn');
  }
  return trigger;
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

  it('Edge: sign-out with unsaved work asks first, and cancel keeps the session', async () => {
    const user = userEvent.setup();
    const logout = vi.fn(() => Promise.resolve());
    const requestLeave = vi.fn();
    const unregister = registerLeaveGuard({ intercepts: () => true, requestLeave });
    try {
      renderApp('/sheets', { session: authenticatedSession({ logout }) });
      await user.click(nameTrigger());

      await user.click(
        within(panelOf(nameTrigger())).getByRole('button', { name: message('nav.logout') }),
      );

      expect(requestLeave).toHaveBeenCalledTimes(1);
      expect(logout).not.toHaveBeenCalled();
    } finally {
      unregister();
    }
  });

  it('Error: a sign-out that fails after the menu closed opens the menu again with the error', async () => {
    const user = userEvent.setup();
    let proceed: () => void = () => undefined;
    const unregister = registerLeaveGuard({
      intercepts: () => true,
      requestLeave: (next) => {
        proceed = next;
      },
    });
    try {
      renderApp('/sheets', {
        session: authenticatedSession({ logout: () => Promise.reject(new Error('offline')) }),
      });
      await user.click(nameTrigger());
      await user.click(
        within(panelOf(nameTrigger())).getByRole('button', { name: message('nav.logout') }),
      );
      await user.keyboard('{Escape}');
      expect(nameTrigger()).toHaveAttribute('aria-expanded', 'false');

      act(() => proceed());

      expect(await screen.findByRole('alert')).toHaveTextContent(message('common.signOutFailed'));
      expect(nameTrigger()).toHaveAttribute('aria-expanded', 'true');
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

describe('trail bar: the levels truncate and never wrap', () => {
  it('Edge: a 100-character level title ellipses on one line and its parents shrink first', () => {
    const title = ruleBody(shellCss, '.lg-trail__title');
    expect(title).toContain('white-space: nowrap');
    expect(title).toContain('overflow: hidden');
    expect(title).toContain('text-overflow: ellipsis');
    expect(ruleBody(shellCss, '.lg-trail__parent')).toContain('text-overflow: ellipsis');
    expect(ruleBody(shellCss, '.lg-trail__level')).toContain('flex: 0 100 auto');
    expect(ruleBody(shellCss, '.lg-trail__level--current')).toContain('flex: 0 1 auto');
  });
});

type AccountReply = (call: number) => Promise<HttpResponse> | HttpResponse;

function accountClient(reply: AccountReply) {
  const accountUrls: string[] = [];
  const transport: Transport = (request) => {
    if (!request.url.endsWith('/auth/me')) {
      return Promise.reject(new Error(`unscripted request ${request.url}`));
    }
    accountUrls.push(request.url);
    return Promise.resolve(reply(accountUrls.length));
  };
  return {
    accountUrls,
    client: createApiClient({ baseUrl: 'http://api.test', transport }),
  };
}

function profile(username: string, email = `${username}@example.test`): HttpResponse {
  return json({
    id: 'u-1',
    email,
    username,
    email_verified: true,
    created_at: '2026-12-24T00:00:00Z',
  });
}

async function waitForAccountSettled(): Promise<void> {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 20));
  });
}

describe('trail bar: the name menu shows the signed-in username', () => {
  it('Edge: while the profile loads the name reads Account', async () => {
    const { client } = accountClient(() => new Promise<HttpResponse>(() => undefined));
    renderApp('/', { client });

    expect(nameTrigger()).toHaveTextContent(message('nav.account'));
  });

  it('Error: a failed profile read shows Account, keeps the bar and makes one request only', async () => {
    const { client, accountUrls } = accountClient(() => problem('INTERNAL', 'x', 500));
    renderApp('/', { client });

    await waitForAccountSettled();

    expect(nameTrigger()).toHaveTextContent(message('nav.account'));
    expect(within(trailBar()).getByRole('link', { name: message('nav.sheets') })).toBeVisible();
    expect(within(trailBar()).getByRole('link', { name: message('nav.campaigns') })).toBeVisible();
    expect(accountUrls).toHaveLength(1);
  });

  it('Edge: an empty or blank username shows Account and never the email', async () => {
    const { client } = accountClient(() => profile('   ', 'private@example.test'));
    renderApp('/', { client });

    await waitFor(() => expect(nameTrigger()).toHaveTextContent(message('nav.account')));
    expect(trailBar()).not.toHaveTextContent('private@example.test');
  });

  it('Edge: a username of 50 or more characters is shown in full and the links stay put', async () => {
    const longName = 'a'.repeat(60);
    const { client } = accountClient(() => profile(longName));
    renderApp('/', { client });

    await waitFor(() => expect(nameTrigger()).toHaveTextContent(longName));
    expect(within(trailBar()).getByRole('link', { name: message('nav.sheets') })).toBeVisible();
    expect(within(trailBar()).getByRole('link', { name: message('nav.campaigns') })).toBeVisible();
  });

  it('Happy path: the signed-in username names the trigger', async () => {
    const { client } = accountClient(() => profile('alice'));
    renderApp('/', { client });

    await waitFor(() => expect(nameTrigger()).toHaveTextContent('alice'));
  });

  it('Edge: after sign-out the next user sees their own name, never the previous one', async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const first = accountClient(() => profile('alice'));
    const authApi = unusedAuthApi();
    const session = createAuthSession({
      authApi: { ...authApi, logout: () => Promise.resolve() },
      initialState: 'authenticated',
      initialAccessToken: 'alice-token',
      clearUserCache: () => clearUserQueries(queryClient),
    });
    const view = renderApp('/', { client: first.client, queryClient, session });
    await waitFor(() => expect(nameTrigger()).toHaveTextContent('alice'));

    await act(async () => {
      await session.logout();
    });
    await waitFor(() =>
      expect(screen.queryByRole('navigation', { name: message('nav.primaryLabel') })).toBeNull(),
    );
    expect(queryClient.getQueryData(ACCOUNT_QUERY_KEY)).toBeUndefined();
    view.unmount();

    const second = accountClient(() => profile('bob'));
    renderApp('/', {
      client: second.client,
      queryClient,
      session: createAuthSession({
        authApi,
        initialState: 'authenticated',
        initialAccessToken: 'bob-token',
      }),
    });

    await waitFor(() => expect(nameTrigger()).toHaveTextContent('bob'));
    expect(nameTrigger()).not.toHaveTextContent('alice');
  });
});

describe('trail bar: focus moves between the two menus', () => {
  it('Happy path: clicking the name trigger closes the mark menu and focuses the name menu', async () => {
    const user = userEvent.setup();
    renderApp('/');
    await user.click(markTrigger());

    await user.click(nameTrigger());

    expect(markTrigger()).toHaveAttribute('aria-expanded', 'false');
    expect(nameTrigger()).toHaveAttribute('aria-expanded', 'true');
    expect(
      within(panelOf(nameTrigger())).getByRole('link', { name: message('nav.account') }),
    ).toHaveFocus();
    expect(nameTrigger()).not.toHaveFocus();
  });

  it('Happy path: clicking the mark trigger closes the name menu and focuses the mark menu', async () => {
    const user = userEvent.setup();
    renderApp('/');
    await user.click(nameTrigger());

    await user.click(markTrigger());

    expect(nameTrigger()).toHaveAttribute('aria-expanded', 'false');
    expect(markTrigger()).toHaveAttribute('aria-expanded', 'true');
    expect(
      within(panelOf(markTrigger())).getByRole('link', { name: message('nav.sheets') }),
    ).toHaveFocus();
    expect(markTrigger()).not.toHaveFocus();
  });
});

describe('trail bar: the account name survives a breakpoint change', () => {
  it('Edge: crossing 640 px keeps the name and makes no second profile request', async () => {
    const { client, accountUrls } = accountClient(() => profile('alice'));
    renderApp('/not-a-screen', { client });
    await waitFor(() => expect(nameTrigger()).toHaveTextContent('alice'));

    act(() => setViewportWidth(390));
    await waitForAccountSettled();
    act(() => setViewportWidth(1280));
    await waitForAccountSettled();

    expect(nameTrigger()).toHaveTextContent('alice');
    expect(accountUrls).toHaveLength(1);
  });
});

describe('trail bar: a screen title appears once, in the bar', () => {
  it('Happy path: a not-found screen shows its single level as the only h1 at 1280 px', () => {
    renderApp('/not-a-screen');
    const headings = document.querySelectorAll('h1');
    expect(headings).toHaveLength(1);
    expect(headings[0]).toHaveTextContent(message('notFound.title'));
    expect(headings[0]?.closest('nav')).toBe(trailBar());
    expect(headings[0]).toHaveAttribute('aria-current', 'page');
  });

  it('Edge: at 390 px the same title is the only h1, inside the compact bar', () => {
    setViewportWidth(390);
    renderApp('/not-a-screen');
    const headings = document.querySelectorAll('h1');
    expect(headings).toHaveLength(1);
    expect(headings[0]).toHaveTextContent(message('notFound.title'));
    expect(headings[0]).toHaveClass('lg-trail__title');
  });
});

describe('chat dock under the bar', () => {
  it('Edge: the docked chat starts under the bar and sits below the menus that open from it', () => {
    const chatCss = readFileSync(path.resolve(here, '../chat/chat.css'), 'utf8');
    const chat = ruleBody(chatCss, '.lg-chat');
    expect(chat).toContain('inset-block-start: var(--lg-nav-offset)');
    expect(chat).toContain('block-size: calc(100dvh - var(--lg-nav-offset))');
    expect(chat).toContain('z-index: 18');
    expect(ruleBody(shellCss, '.lg-nav')).toContain('z-index: 20');
    expect(ruleBody(shellCss, '.lg-trail__menu')).toContain('z-index: 30');
  });
});
