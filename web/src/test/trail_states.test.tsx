import { afterEach, describe, expect, it, vi } from 'vitest';
import { render, screen, within } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { createApiClient } from '../api/client';
import type { HttpResponse, Transport } from '../api/transport';
import { problem, json } from './billing_transport';
import { renderApp } from './render';
import { message } from '../l10n/strings';
import { registerLeaveGuard } from '../shell/leave_guard';
import type { SessionNav } from '../shell/session_nav';
import { TrailBar } from '../shell/trail_bar';
import { AppProviders } from '../app/providers';
import { createMemorySheetStore } from '../library/sheet_store';
import { TrailNamesProvider, useTrailName } from '../shell/trail_names';
import userEvent from '@testing-library/user-event';

type Reply = (url: string) => Promise<HttpResponse> | HttpResponse;

function clientWith(reply: Reply) {
  const transport: Transport = (request) => {
    if (request.url.endsWith('/auth/me')) {
      return Promise.resolve(
        json({
          id: 'u-1',
          email: 'a@example.test',
          username: 'alice',
          email_verified: true,
          created_at: '2026-12-24T00:00:00Z',
        }),
      );
    }
    return Promise.resolve(reply(request.url));
  };
  return createApiClient({ baseUrl: 'http://api.test', transport });
}

const failing: Reply = () => problem('INTERNAL', 'x', 500);
const pending: Reply = () => new Promise<HttpResponse>(() => undefined);

const routes = [
  { name: 'a sheet', path: '/sheets/s1', parents: ['nav.sheets'] },
  { name: 'Generate', path: '/generate/fantasy_v1', parents: ['nav.sheets'] },
  { name: 'a campaign', path: '/campaigns/c1', parents: ['nav.campaigns'] },
  { name: 'a campaign sheet', path: '/campaigns/c1/sheets/s1', parents: ['nav.campaigns'] },
  { name: 'an NPC', path: '/campaigns/c1/npcs/n1', parents: ['nav.campaigns'] },
] as const;

function parentLinksOf(): string[] {
  const bar = screen.getByRole('navigation', { name: message('nav.primaryLabel') });
  return within(bar)
    .queryAllByRole('link')
    .map((link) => link.textContent ?? '');
}

function expectOneTitleInBar() {
  const headings = document.querySelectorAll('h1');
  expect(headings).toHaveLength(1);
  const bar = screen.getByRole('navigation', { name: message('nav.primaryLabel') });
  expect(bar.contains(headings[0] ?? null)).toBe(true);
  expect(headings[0]).toHaveAttribute('aria-current', 'page');
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe('trail states: every state keeps the parents usable with one h1', () => {
  it.each(routes)(
    'Edge: loading $name shows one h1 and its parent links',
    async ({ path, parents }) => {
      renderApp(path, { client: clientWith(pending) });

      expectOneTitleInBar();
      for (const key of parents) {
        expect(screen.getByRole('link', { name: message(key) })).toBeInTheDocument();
      }
    },
  );

  it.each(routes)(
    'Error: a network failure on $name keeps one h1 and its parent links',
    async ({ path, parents }) => {
      renderApp(path, { client: clientWith(failing) });

      await screen.findAllByText(/./, { selector: 'p, span' });
      expectOneTitleInBar();
      for (const key of parents) {
        expect(screen.getByRole('link', { name: message(key) })).toBeInTheDocument();
      }
    },
  );

  it('Error: a not-found sheet keeps one h1 and the Sheets parent', async () => {
    renderApp('/sheets/missing', {
      client: clientWith((url) =>
        url.includes('/sheets/') ? problem('NOT_FOUND', 'x', 404) : problem('NOT_FOUND', 'x', 404),
      ),
    });

    await screen.findAllByText(/./, { selector: 'p, span' });
    expectOneTitleInBar();
    expect(screen.getByRole('link', { name: message('nav.sheets') })).toHaveAttribute(
      'href',
      '/sheets',
    );
  });

  it('Edge: a deep link to a campaign sheet shows the full trail with no earlier navigation', async () => {
    renderApp('/campaigns/c1/sheets/s1', { client: clientWith(pending) });

    expect(screen.getByRole('link', { name: message('nav.campaigns') })).toHaveAttribute(
      'href',
      '/campaigns',
    );
    expect(document.querySelector('.lg-trail a[href="/campaigns/c1"]')).not.toBeNull();
    expectOneTitleInBar();
  });

  it('Happy path: the single-level screens show one h1 and no parent', () => {
    for (const path of ['/account', '/plans', '/join/CODE', '/nowhere']) {
      const view = renderApp(path, { client: clientWith(pending) });
      expectOneTitleInBar();
      expect(parentLinksOf()).toEqual([]);
      view.unmount();
    }
  });
});

describe('trail names: a long name and a rename', () => {
  const session: SessionNav = {
    authenticated: true,
    username: 'alice',
    signingOut: false,
    signOutFailed: false,
    signOutFailureId: 'failure',
    signOut: () => undefined,
  };

  function Publisher({
    kind,
    id,
    name,
  }: {
    readonly kind: 'sheet' | 'campaign';
    readonly id: string;
    readonly name: string;
  }) {
    useTrailName(kind, id, name);
    return null;
  }

  function Harness({
    path,
    kind,
    id,
    name,
  }: {
    readonly path: string;
    readonly kind: 'sheet' | 'campaign';
    readonly id: string;
    readonly name: string;
  }) {
    return (
      <AppProviders
        apiBaseUrl="http://api.test"
        client={clientWith(pending)}
        sheetStore={createMemorySheetStore()}
      >
        <MemoryRouter initialEntries={[path]}>
          <TrailNamesProvider>
            <TrailBar session={session} />
            <Publisher kind={kind} id={id} name={name} />
          </TrailNamesProvider>
        </MemoryRouter>
      </AppProviders>
    );
  }

  it('Edge: a 100-character sheet name is the whole h1 text and its full text stays in the title', () => {
    const name = 'n'.repeat(100);
    render(<Harness path="/sheets/s1" kind="sheet" id="s1" name={name} />);

    const heading = document.querySelector('h1');
    expect(heading).toHaveTextContent(name);
    expect(heading).toHaveAttribute('title', name);
  });

  it('Happy path: renaming a sheet updates the bar', () => {
    const view = render(<Harness path="/sheets/s1" kind="sheet" id="s1" name="Caelen" />);
    expect(document.querySelector('h1')).toHaveTextContent('Caelen');

    view.rerender(<Harness path="/sheets/s1" kind="sheet" id="s1" name="Caelen Thornwood" />);
    expect(document.querySelector('h1')).toHaveTextContent('Caelen Thornwood');
  });

  it('Happy path: renaming a campaign updates the bar', () => {
    const view = render(<Harness path="/campaigns/c1" kind="campaign" id="c1" name="The Keep" />);
    view.rerender(<Harness path="/campaigns/c1" kind="campaign" id="c1" name="The Sunken Keep" />);
    expect(document.querySelector('h1')).toHaveTextContent('The Sunken Keep');
  });

  it('Edge: a name for another id never replaces the current level', () => {
    render(<Harness path="/sheets/s1" kind="sheet" id="other" name="Stale" />);
    expect(document.querySelector('h1')).not.toHaveTextContent('Stale');
  });
});

describe('trail guard: a parent link asks before leaving unsaved work', () => {
  it('Happy path: a parent link on a generate screen asks first and cancel stays put', async () => {
    const user = userEvent.setup();
    renderApp('/generate/fantasy_v1', { client: clientWith(pending) });
    const requestLeave = vi.fn();
    const unregister = registerLeaveGuard({ intercepts: () => true, requestLeave });
    try {
      await user.click(screen.getByRole('link', { name: message('nav.sheets') }));
      expect(requestLeave).toHaveBeenCalledTimes(1);
      expect(document.querySelector('h1')).toHaveTextContent(message('generate.title.character'));
    } finally {
      unregister();
    }
  });
});
