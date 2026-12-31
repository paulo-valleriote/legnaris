import { afterEach, describe, expect, it, vi } from 'vitest';
import { act, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient } from '@tanstack/react-query';
import { MemoryRouter, useLocation } from 'react-router-dom';
import type { ApiClient } from '../api/client';
import { createApiClient } from '../api/client';
import type { HttpRequest, HttpResponse } from '../api/transport';
import { AppProviders } from '../app/providers';
import { ownedSheetsKey } from '../catalog/queries';
import { message, messageWith } from '../l10n/strings';
import { createMemorySheetStore } from '../library/sheet_store';
import { registerLeaveGuard } from '../shell/leave_guard';
import { useCompactNav } from '../shell/compact_nav';
import type { SessionNav } from '../shell/session_nav';
import { TrailBar } from '../shell/trail_bar';
import { TrailNamesProvider, trailLabels } from '../shell/trail_names';
import { json, problem } from './billing_transport';
import { setViewportWidth } from './match_media';

interface Backend {
  readonly siblings: 'fail' | 'none' | 'two';
  readonly campaignRole: 'gm' | 'player' | 'fail';
  readonly calls: string[];
}

const TWO_SHEETS = [
  { id: 'c2', name: 'Brunhild' },
  { id: 'c3', name: 'Eowyn' },
];

function wire(sheet: { id: string; name: string }, kind: string) {
  return {
    id: sheet.id,
    template_id: 'trail_sections_v1',
    kind,
    name: sheet.name,
    data: {},
    created_at: '2026-12-01T00:00:00Z',
    updated_at: '2026-12-01T00:00:00Z',
  };
}

function apiClient(backend: Backend): ApiClient {
  const transport = (request: HttpRequest): Promise<HttpResponse> => {
    const url = new URL(request.url);
    backend.calls.push(`${url.pathname}${url.search}`);
    if (url.pathname.endsWith('/auth/me')) {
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
    if (url.pathname.endsWith('/sheets/owned')) {
      if (backend.siblings === 'fail') {
        return Promise.resolve(problem('INTERNAL', 'boom', 500));
      }
      const kind = url.searchParams.get('kind') ?? 'character';
      const rows = backend.siblings === 'two' && kind === 'character' ? TWO_SHEETS : [];
      return Promise.resolve(json(rows.map((sheet) => wire(sheet, kind))));
    }
    if (url.pathname.endsWith('/campaigns/k1')) {
      if (backend.campaignRole === 'fail') {
        return Promise.resolve(problem('INTERNAL', 'boom', 500));
      }
      return Promise.resolve(
        json({
          id: 'k1',
          name: 'Ember Road',
          scope_name: 'Trail rules',
          template_id: 'trail_sections_v1',
          version: 1,
          viewer_role: backend.campaignRole,
          viewer_owner: false,
          updated_at: '2026-12-01T00:00:00Z',
        }),
      );
    }
    return Promise.resolve(problem('NOT_FOUND', 'not scripted', 404));
  };
  return createApiClient({ baseUrl: 'http://api.test', transport });
}

const session: SessionNav = {
  authenticated: true,
  username: 'alice',
  signingOut: false,
  signOutFailed: false,
  signOutFailureId: 'failure',
  signOut: () => undefined,
};

function ResponsiveBar() {
  const compact = useCompactNav();
  return <TrailBar session={session} compact={compact} />;
}

function LocationProbe() {
  const location = useLocation();
  return <div data-testid="pathname">{location.pathname}</div>;
}

function pathnameNow(): string {
  return screen.getByTestId('pathname').textContent ?? '';
}

function mountPhone(location: string, backend: Backend, width = 390) {
  setViewportWidth(width);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } });
  queryClient.setQueryData(ownedSheetsKey('npc'), []);
  queryClient.setQueryData(ownedSheetsKey('enemy'), []);
  render(
    <AppProviders
      apiBaseUrl="http://api.test"
      client={apiClient(backend)}
      queryClient={queryClient}
      sheetStore={createMemorySheetStore()}
      adsConfig={null}
    >
      <MemoryRouter initialEntries={[location]}>
        <TrailNamesProvider>
          <ResponsiveBar />
          <LocationProbe />
        </TrailNamesProvider>
      </MemoryRouter>
    </AppProviders>,
  );
  return { backend };
}

function backend(overrides: Partial<Backend> = {}): Backend {
  return { siblings: 'none', campaignRole: 'gm', calls: [], ...overrides };
}

function chevronFor(kind: 'sheet' | 'campaign'): HTMLElement | null {
  return screen.queryByRole('button', {
    name: message(kind === 'sheet' ? 'trail.switchSheet' : 'trail.switchCampaign'),
  });
}

function panel(): HTMLElement | null {
  return document.querySelector<HTMLElement>('.lg-switcher--phone');
}

async function openChevron(user: ReturnType<typeof userEvent.setup>, kind: 'sheet' | 'campaign') {
  const chevron = chevronFor(kind);
  if (chevron === null) {
    throw new Error('no chevron');
  }
  await user.click(chevron);
  return panel();
}

afterEach(() => {
  setViewportWidth(1280);
});

const BACK_TO_SHEETS = messageWith('trail.backTo', { name: message('nav.sheets') });

describe('phone trail: back, current level and chevron', () => {
  it('Happy path: an own sheet shows a back arrow to Sheets, the sheet name as h1 and a chevron', () => {
    mountPhone('/sheets/c1', backend());

    expect(screen.getByRole('link', { name: BACK_TO_SHEETS })).toHaveAttribute('href', '/sheets');
    expect(screen.getByRole('heading', { level: 1 })).toHaveAttribute('aria-current', 'page');
    expect(chevronFor('sheet')).not.toBeNull();
  });

  it('Edge: the chevron shows for a sheet with no siblings, because it holds the destinations', async () => {
    const user = userEvent.setup();
    const state = backend({ siblings: 'none' });
    mountPhone('/sheets/c1', state);

    const opened = await openChevron(user, 'sheet');

    expect(opened).not.toBeNull();
    const destinations = within(opened as HTMLElement).getByRole('group', {
      name: message('trail.goTo'),
    });
    expect(
      within(destinations)
        .getAllByRole('option')
        .map((o) => o.textContent),
    ).toEqual([
      expect.stringContaining(BACK_TO_SHEETS),
      expect.stringContaining(message('nav.campaigns')),
      expect.stringContaining(message('nav.account')),
      expect.stringContaining(message('nav.feedback')),
    ]);
  });

  it('Edge: a Sheets destination is shown once, as the back row, for an own sheet', async () => {
    const user = userEvent.setup();
    mountPhone('/sheets/c1', backend({ siblings: 'two' }));

    const opened = (await openChevron(user, 'sheet')) as HTMLElement;

    expect(within(opened).getAllByRole('option', { name: /Sheets/ })).toHaveLength(1);
  });

  it('Edge: a Player on a campaign sheet opens with the destinations only and sends no sheet list request', async () => {
    const user = userEvent.setup();
    const state = backend({ campaignRole: 'player' });
    mountPhone('/campaigns/k1/sheets/c1', state);

    const opened = await openChevron(user, 'sheet');

    expect(opened).not.toBeNull();
    expect(within(opened as HTMLElement).queryByRole('combobox')).toBeNull();
    await waitFor(() =>
      expect(state.calls.some((call) => call.endsWith('/campaigns/k1'))).toBe(true),
    );
    expect(state.calls.some((call) => call.includes('/sheets'))).toBe(false);
    expect(within(opened as HTMLElement).queryByText(message('trail.noMatch'))).toBeNull();
  });

  it('Edge: a search with no match names it and Enter goes nowhere', async () => {
    const user = userEvent.setup();
    mountPhone('/sheets/c1', backend({ siblings: 'two' }));
    const opened = (await openChevron(user, 'sheet')) as HTMLElement;
    await waitFor(() => expect(within(opened).getAllByRole('option').length).toBeGreaterThan(3));

    await user.type(within(opened).getByRole('combobox'), 'zzz{Enter}');

    expect(within(opened).getByText(message('trail.noMatch'))).toBeVisible();
    expect(within(opened).getByRole('option', { name: /Back to/ })).toBeVisible();
    expect(panel()).not.toBeNull();
  });

  it('Error: a failed campaign role still opens the destinations, with no list request', async () => {
    const user = userEvent.setup();
    const state = backend({ campaignRole: 'fail' });
    mountPhone('/campaigns/k1/sheets/c1', state);

    const opened = await openChevron(user, 'sheet');

    expect(
      within(opened as HTMLElement).getByRole('option', { name: /Campaigns/ }),
    ).toBeInTheDocument();
    expect(state.calls.some((call) => call.includes('/sheets'))).toBe(false);
  });

  it('Edge: a task screen such as Generate has a back arrow and the title, but no chevron', () => {
    mountPhone('/generate/fighter', backend());

    expect(screen.getByRole('link', { name: BACK_TO_SHEETS })).toBeInTheDocument();
    expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
    expect(chevronFor('sheet')).toBeNull();
  });

  it('Edge: a single-level screen keeps the mark and the name menu with the title between them', () => {
    mountPhone('/account', backend());

    expect(screen.queryByRole('link', { name: /^Back to/ })).toBeNull();
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(trailLabels().account);
    expect(screen.getByRole('button', { name: message('nav.markMenu') })).toBeInTheDocument();
  });

  it('Happy path: choosing Back to Sheets from the panel goes to the parent', async () => {
    const user = userEvent.setup();
    mountPhone('/sheets/c1', backend({ siblings: 'two' }));

    const opened = (await openChevron(user, 'sheet')) as HTMLElement;
    await user.click(within(opened).getByRole('option', { name: BACK_TO_SHEETS }));

    expect(pathnameNow()).toBe('/sheets');
  });

  it('Edge: choosing a destination goes through the leave guard, and cancelling keeps the sheet', async () => {
    const user = userEvent.setup();
    const requestLeave = vi.fn();
    const unregister = registerLeaveGuard({ intercepts: () => true, requestLeave });
    try {
      mountPhone('/sheets/c1', backend());
      const opened = (await openChevron(user, 'sheet')) as HTMLElement;

      await user.click(within(opened).getByRole('option', { name: message('nav.account') }));

      expect(requestLeave).toHaveBeenCalledTimes(1);
      expect(pathnameNow()).toBe('/sheets/c1');
    } finally {
      unregister();
    }
  });

  it('Edge: Escape closes the panel and returns focus to the chevron', async () => {
    const user = userEvent.setup();
    mountPhone('/sheets/c1', backend());
    await openChevron(user, 'sheet');

    await user.keyboard('{Escape}');

    expect(panel()).toBeNull();
    expect(chevronFor('sheet')).toHaveFocus();
  });

  it('Edge: the panel does not take focus into the search field on a phone', async () => {
    const user = userEvent.setup();
    mountPhone('/sheets/c1', backend({ siblings: 'two' }));

    const opened = (await openChevron(user, 'sheet')) as HTMLElement;

    expect(within(opened).getByRole('listbox')).toHaveFocus();
  });

  it('Edge: resizing across 640 px with the panel open removes the panel and leaves no orphan', async () => {
    const user = userEvent.setup();
    mountPhone('/sheets/c1', backend({ siblings: 'two' }));
    await openChevron(user, 'sheet');

    act(() => setViewportWidth(1280));

    expect(panel()).toBeNull();
    expect(document.querySelectorAll('.lg-switcher')).toHaveLength(0);
  });

  it('Edge: a campaign level shows the chevron on a phone even with no other campaign', async () => {
    mountPhone('/campaigns/k1', backend());

    expect(chevronFor('campaign')).not.toBeNull();
  });
});
