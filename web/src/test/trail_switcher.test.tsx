import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient } from '@tanstack/react-query';
import { MemoryRouter, useLocation } from 'react-router-dom';
import type { ApiClient } from '../api/client';
import { createApiClient } from '../api/client';
import type { HttpRequest, HttpResponse } from '../api/transport';
import { AppProviders } from '../app/providers';
import { CAMPAIGNS_QUERY_KEY } from '../campaign/campaign_queries';
import { ownedSheetsKey } from '../catalog/queries';
import { message } from '../l10n/strings';
import { createMemorySheetStore } from '../library/sheet_store';
import { registerLeaveGuard } from '../shell/leave_guard';
import type { SessionNav } from '../shell/session_nav';
import { TrailBar } from '../shell/trail_bar';
import { TrailNamesProvider } from '../shell/trail_names';
import { json, problem } from './billing_transport';
import { setViewportWidth } from './match_media';

const here = path.dirname(fileURLToPath(import.meta.url));
const shellCss = readFileSync(path.resolve(here, '../shell/shell.css'), 'utf8');
const switcherCss = readFileSync(path.resolve(here, '../ui/switcher.css'), 'utf8');

type Kind = 'character' | 'npc' | 'enemy';

interface SheetFixture {
  readonly id: string;
  readonly name: string;
  readonly summary?: string;
}

interface Backend {
  readonly owned: Partial<Record<Kind, readonly SheetFixture[] | 'fail'>>;
  readonly campaigns?:
    | readonly { readonly id: string; readonly name: string; readonly role: 'gm' | 'player' }[]
    | 'fail';
  readonly calls: string[];
}

function backendWith(owned: Backend['owned'] = {}, campaigns?: Backend['campaigns']): Backend {
  return { owned, campaigns, calls: [] };
}

function wireSheet(sheet: SheetFixture, kind: Kind) {
  return {
    id: sheet.id,
    template_id: 'trail_sections_v1',
    kind,
    name: sheet.name,
    data: {},
    ...(sheet.summary === undefined ? {} : { summary: sheet.summary }),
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
      const kind = (url.searchParams.get('kind') ?? 'character') as Kind;
      const value = backend.owned[kind] ?? [];
      if (value === 'fail') {
        return Promise.resolve(problem('INTERNAL', 'boom', 500));
      }
      return Promise.resolve(json(value.map((sheet) => wireSheet(sheet, kind))));
    }
    if (url.pathname.endsWith('/campaigns')) {
      const value = backend.campaigns ?? [];
      if (value === 'fail') {
        return Promise.resolve(problem('INTERNAL', 'boom', 500));
      }
      return Promise.resolve(
        json(
          value.map((campaign) => ({
            id: campaign.id,
            name: campaign.name,
            scope_name: 'Trail rules',
            template_id: 'trail_sections_v1',
            version: 1,
            viewer_role: campaign.role,
            viewer_owner: false,
            updated_at: '2026-12-01T00:00:00Z',
          })),
        ),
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

function LocationProbe() {
  const location = useLocation();
  return <div data-testid="pathname">{location.pathname}</div>;
}

function pathnameNow(): string {
  return screen.getByTestId('pathname').textContent ?? '';
}

interface Mounted {
  readonly queryClient: QueryClient;
  readonly backend: Backend;
}

function mountTrail(
  location: string,
  backend: Backend,
  queryClient = new QueryClient({ defaultOptions: { queries: { retry: false, gcTime: 0 } } }),
): Mounted {
  setViewportWidth(1280);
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
          <TrailBar session={session} />
          <LocationProbe />
        </TrailNamesProvider>
      </MemoryRouter>
    </AppProviders>,
  );
  return { queryClient, backend };
}

function trailBar(): HTMLElement {
  return screen.getByRole('navigation', { name: message('nav.primaryLabel') });
}

function sheetChevron(): HTMLElement | null {
  return screen.queryByRole('button', { name: message('trail.switchSheet') });
}

function campaignChevron(): HTMLElement | null {
  return screen.queryByRole('button', { name: message('trail.switchCampaign') });
}

function search(kind: 'sheets' | 'campaigns'): HTMLElement {
  return screen.getByRole('combobox', {
    name: message(kind === 'sheets' ? 'trail.searchSheets' : 'trail.searchCampaigns'),
  });
}

function listbox(kind: 'sheets' | 'campaigns'): HTMLElement {
  return screen.getByRole('listbox', {
    name: message(kind === 'sheets' ? 'trail.listSheets' : 'trail.listCampaigns'),
  });
}

const AELINDRA: SheetFixture = { id: 'c1', name: 'Aelindra', summary: 'Elf ranger, level 5' };
const BRUNHILD: SheetFixture = { id: 'c2', name: 'Brunhild' };
const EOWYN: SheetFixture = { id: 'c3', name: '\u00c9owyn Ashford', summary: 'Human fighter 3' };
const GOBLIN: SheetFixture = { id: 'n1', name: 'Goblin Scout', summary: 'CR 1/4' };

function seededEmpty(): QueryClient {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  queryClient.setQueryData(ownedSheetsKey('character'), []);
  queryClient.setQueryData(ownedSheetsKey('npc'), []);
  queryClient.setQueryData(ownedSheetsKey('enemy'), []);
  return queryClient;
}

function fullBackend(): Backend {
  return backendWith({ character: [AELINDRA, BRUNHILD, EOWYN], npc: [GOBLIN] });
}

async function openSheetSwitcher(user: ReturnType<typeof userEvent.setup>) {
  const chevron = sheetChevron();
  if (chevron === null) {
    throw new Error('the sheet chevron is not drawn');
  }
  await user.click(chevron);
  await waitFor(() => expect(search('sheets')).toHaveFocus());
  return chevron;
}

afterEach(() => {
  setViewportWidth(1280);
});

describe('trail switcher: own sheets from the sheet level', () => {
  it('Happy path: the chevron opens a list of own sheets grouped by kind, with the summary and the current row marked', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());

    await openSheetSwitcher(user);

    const list = listbox('sheets');
    await waitFor(() => expect(within(list).getAllByRole('option')).toHaveLength(4));
    const current = within(list).getByRole('option', { name: /Aelindra/ });
    expect(current).toHaveAttribute('aria-selected', 'true');
    expect(current).toHaveAttribute('aria-current', 'true');
    expect(within(list).getByRole('option', { name: /Goblin Scout/ })).toHaveAttribute(
      'aria-selected',
      'false',
    );
    expect(within(list).getByText(message('sheet.ownCharacters'))).toBeInTheDocument();
    expect(within(list).getByText(message('sheet.ownNpcs'))).toBeInTheDocument();
    expect(within(list).getByText('Elf ranger, level 5')).toBeVisible();
    expect(search('sheets')).toHaveAttribute('aria-activedescendant', current.id);
  });

  it('Happy path: typing filters by name and summary, ignoring case and accents', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    await openSheetSwitcher(user);
    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(4));

    await user.type(search('sheets'), 'EOWYN');
    expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(1);
    expect(within(listbox('sheets')).getByRole('option', { name: /\u00c9owyn/ })).toBeVisible();

    await user.clear(search('sheets'));
    await user.type(search('sheets'), 'fighter');
    expect(within(listbox('sheets')).getByRole('option', { name: /\u00c9owyn/ })).toBeVisible();
  });

  it('Happy path: arrows move the active row and Enter opens it', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    await openSheetSwitcher(user);
    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(4));

    await user.keyboard('{ArrowDown}');
    const brunhild = within(listbox('sheets')).getByRole('option', { name: /Brunhild/ });
    expect(search('sheets')).toHaveAttribute('aria-activedescendant', brunhild.id);

    await user.keyboard('{Enter}');
    await waitFor(() => expect(pathnameNow()).toBe('/sheets/c2'));
  });

  it('Edge: Enter during IME composition does not open the active row', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    await openSheetSwitcher(user);
    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(4));

    fireEvent.keyDown(search('sheets'), { key: 'Enter', isComposing: true });

    expect(pathnameNow()).toBe('/sheets/c1');
    expect(listbox('sheets')).toBeVisible();
  });

  it('Edge: Escape during IME composition keeps the panel open', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    await openSheetSwitcher(user);
    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(4));

    fireEvent.keyDown(search('sheets'), { key: 'Escape', isComposing: true });

    expect(listbox('sheets')).toBeVisible();
  });

  it('Edge: choosing the current row only closes the panel', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    await openSheetSwitcher(user);
    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(4));

    await user.click(within(listbox('sheets')).getByRole('option', { name: /Aelindra/ }));

    expect(pathnameNow()).toBe('/sheets/c1');
    expect(screen.queryByRole('combobox', { name: message('trail.searchSheets') })).toBeNull();
    expect(sheetChevron()).toHaveFocus();
  });

  it('Edge: Escape closes the panel and returns focus to the chevron', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    const chevron = await openSheetSwitcher(user);

    await user.keyboard('{Escape}');

    expect(screen.queryByRole('combobox', { name: message('trail.searchSheets') })).toBeNull();
    expect(chevron).toHaveFocus();
    expect(chevron).toHaveAttribute('aria-expanded', 'false');
  });

  it('Edge: no match shows one line of text', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    await openSheetSwitcher(user);
    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(4));

    await user.type(search('sheets'), 'zzz');

    expect(within(listbox('sheets')).queryAllByRole('option')).toHaveLength(0);
    expect(screen.getByText(message('trail.noMatch'))).toBeVisible();
  });

  it('Edge: an empty summary leaves no detail text, so no stray separator', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    await openSheetSwitcher(user);
    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(4));

    const row = within(listbox('sheets')).getByRole('option', { name: /Brunhild/ });
    expect(row.querySelector('.lg-switcher__detail')).toBeNull();
    expect(row.textContent).toBe('Brunhild');
  });

  it('Edge: a long name is truncated in place, keeps its full text in the title and the summary stays visible', async () => {
    const user = userEvent.setup();
    const long = 'Seraphina Nightbreeze of the Ashen Vale the Eternal Watcher of Gates';
    mountTrail(
      '/sheets/c1',
      backendWith({
        character: [{ id: 'c1', name: long, summary: 'Half-elf paladin 12' }],
      }),
    );
    await openSheetSwitcher(user);

    const row = await within(listbox('sheets')).findByRole('option', { name: /Seraphina/ });
    expect(row.querySelector('.lg-switcher__label')).toHaveAttribute('title', long);
    expect(row.querySelector('.lg-switcher__detail')).toHaveTextContent('Half-elf paladin 12');
  });

  it('Edge: a list of 50 or more rows stays in a scrollable listbox inside the viewport', async () => {
    const user = userEvent.setup();
    const many = Array.from({ length: 60 }, (_, index) => ({
      id: `m${index}`,
      name: `Hero ${index}`,
    }));
    mountTrail('/sheets/c1', backendWith({ character: [AELINDRA, ...many] }));
    await openSheetSwitcher(user);

    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(61));
    expect(ruleBody(switcherCss, '.lg-switcher__list')).toMatch(/overflow-y:\s*auto/);
    expect(ruleBody(switcherCss, '.lg-switcher')).toMatch(/max-height:\s*min\(30rem,/);
    expect(ruleBody(switcherCss, '.lg-switcher')).toMatch(/width:\s*min\(22rem,/);
  });

  it('Edge: the list is not fetched until the panel opens, and no chevron shows for a lone sheet once it is known', async () => {
    const backend = backendWith({ character: [AELINDRA] });
    mountTrail('/sheets/c1', backend);

    expect(sheetChevron()).not.toBeNull();
    expect(backend.calls.filter((call) => call.includes('/sheets/owned'))).toHaveLength(0);
  });

  it('Edge: closing the panel of a lone sheet hides the chevron and moves focus to the sheet title', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', backendWith({ character: [AELINDRA] }));
    await openSheetSwitcher(user);
    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(1));

    await user.keyboard('{Escape}');

    expect(sheetChevron()).toBeNull();
    expect(document.querySelector('h1')).toHaveFocus();
  });

  it('Edge: a lone sheet does not steal focus on first render when nothing is open', () => {
    mountTrail('/sheets/c1', backendWith({}), seededEmpty());

    expect(document.querySelector('h1')).not.toHaveFocus();
    expect(sheetChevron()).toBeNull();
  });

  it('Edge: with every kind already cached and no other sheet, the chevron is not shown', () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    queryClient.setQueryData(ownedSheetsKey('character'), []);
    queryClient.setQueryData(ownedSheetsKey('npc'), []);
    queryClient.setQueryData(ownedSheetsKey('enemy'), []);
    const backend = backendWith({});
    mountTrail('/sheets/c1', backend, queryClient);

    expect(sheetChevron()).toBeNull();
    expect(backend.calls.filter((call) => call.includes('/sheets/owned'))).toHaveLength(0);
  });

  it('Edge: a sheet list that becomes known empty while the panel is open keeps the panel and its focus', async () => {
    const user = userEvent.setup();
    const { queryClient } = mountTrail('/sheets/c1', fullBackend());
    await openSheetSwitcher(user);
    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(4));

    act(() => {
      queryClient.setQueryData(ownedSheetsKey('character'), [AELINDRA]);
      queryClient.setQueryData(ownedSheetsKey('npc'), []);
      queryClient.setQueryData(ownedSheetsKey('enemy'), []);
    });

    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(1));
    expect(sheetChevron()).toHaveAttribute('aria-expanded', 'true');
    expect(search('sheets')).toHaveFocus();
  });

  it('Error: one kind that fails shows the rest, a line with a retry, and retry fills the missing kind', async () => {
    const user = userEvent.setup();
    const backend = backendWith({ character: [AELINDRA], npc: 'fail' });
    mountTrail('/sheets/c1', backend);
    await openSheetSwitcher(user);

    await waitFor(() => expect(screen.getByText(message('trail.partialSheets'))).toBeVisible());
    expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(1);

    const failing = backend.owned as Record<string, unknown>;
    failing['npc'] = [GOBLIN];
    await user.click(
      within(screen.getByRole('alert')).getByRole('button', { name: message('common.retry') }),
    );

    await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(2));
    expect(screen.queryByText(message('trail.partialSheets'))).toBeNull();
  });

  it('Error: when every kind fails the panel shows the error and a retry', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', backendWith({ character: 'fail', npc: 'fail', enemy: 'fail' }));
    await openSheetSwitcher(user);

    await waitFor(() => expect(screen.getByText(message('trail.failedSheets'))).toBeVisible());
    expect(
      within(screen.getByRole('alert')).getByRole('button', { name: message('common.retry') }),
    ).toBeVisible();
  });

  it('Edge: opening the switcher closes the name menu, and the name trigger closes it again', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    const nameTrigger = trailBar().querySelector<HTMLElement>('.lg-trail__name');
    if (nameTrigger === null) {
      throw new Error('name trigger is not drawn');
    }

    await user.click(nameTrigger);
    expect(nameTrigger).toHaveAttribute('aria-expanded', 'true');
    await user.click(sheetChevron() as HTMLElement);
    expect(nameTrigger).toHaveAttribute('aria-expanded', 'false');

    await user.click(nameTrigger);
    expect(sheetChevron()).toHaveAttribute('aria-expanded', 'false');
    expect(nameTrigger).toHaveAttribute('aria-expanded', 'true');
  });

  it('Edge: a pointer click outside closes the switcher', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    await openSheetSwitcher(user);

    await user.click(document.body);

    expect(screen.queryByRole('combobox', { name: message('trail.searchSheets') })).toBeNull();
  });

  it('Edge: the switcher paints above the campaign chat', () => {
    const zIndex = /z-index:\s*(\d+)/.exec(ruleBody(switcherCss, '.lg-switcher'))?.[1];
    expect(Number(zIndex)).toBeGreaterThan(40);
  });

  it('Happy path: the chevron is a separate control with its own name, beside the sheet name', () => {
    mountTrail('/sheets/c1', fullBackend());

    const title = document.querySelector('h1');
    expect(title?.nextElementSibling?.querySelector('button')).toBe(sheetChevron());
    expect(sheetChevron()?.tagName).toBe('BUTTON');
    expect(shellCss).toMatch(/\.lg-trail__switch\s*\{/);
  });

  it('Edge: a sheet nested in a campaign gets no chevron, only its campaign parent does', () => {
    mountTrail(
      '/campaigns/c1/sheets/s1',
      backendWith({}, [{ id: 'c1', name: 'Keep', role: 'gm' }]),
    );

    expect(sheetChevron()).toBeNull();
    expect(campaignChevron()).not.toBeNull();
  });
});

describe('trail switcher: campaigns from the campaign levels', () => {
  const KEEP = { id: 'c1', name: 'The Keep', role: 'gm' as const };
  const HARROW = { id: 'c2', name: 'Old Harrow', role: 'player' as const };

  it('Happy path: the chevron lists the user campaigns with their role and opens another campaign', async () => {
    const user = userEvent.setup();
    mountTrail('/campaigns/c1', backendWith({}, [KEEP, HARROW]));

    await user.click(campaignChevron() as HTMLElement);
    await waitFor(() => expect(search('campaigns')).toHaveFocus());
    await waitFor(() =>
      expect(within(listbox('campaigns')).getAllByRole('option')).toHaveLength(2),
    );
    expect(
      within(listbox('campaigns')).getByRole('option', { name: /Old Harrow/ }),
    ).toHaveTextContent(message('campaigns.rolePlayer'));
    expect(within(listbox('campaigns')).getByRole('option', { name: /The Keep/ })).toHaveAttribute(
      'aria-current',
      'true',
    );

    await user.click(within(listbox('campaigns')).getByRole('option', { name: /Old Harrow/ }));

    await waitFor(() => expect(pathnameNow()).toBe('/campaigns/c2'));
  });

  it('Edge: the parent campaign of a sheet level gets the chevron and switches campaigns', async () => {
    const user = userEvent.setup();
    mountTrail('/campaigns/c1/sheets/s1', backendWith({}, [KEEP, HARROW]));

    await user.click(campaignChevron() as HTMLElement);
    await waitFor(() =>
      expect(within(listbox('campaigns')).getAllByRole('option')).toHaveLength(2),
    );
    await user.click(within(listbox('campaigns')).getByRole('option', { name: /Old Harrow/ }));

    await waitFor(() => expect(pathnameNow()).toBe('/campaigns/c2'));
  });

  it('Error: a failed campaign list shows the error with a retry', async () => {
    const user = userEvent.setup();
    mountTrail('/campaigns/c1', backendWith({}, 'fail'));

    await user.click(campaignChevron() as HTMLElement);

    await waitFor(() => expect(screen.getByText(message('trail.failedCampaigns'))).toBeVisible());
    expect(
      within(screen.getByRole('alert')).getByRole('button', { name: message('common.retry') }),
    ).toBeVisible();
  });

  it('Edge: a single campaign hides the chevron once the list is cached', () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    queryClient.setQueryData(CAMPAIGNS_QUERY_KEY, []);
    mountTrail('/campaigns/c1', backendWith({}), queryClient);

    expect(campaignChevron()).toBeNull();
  });
});

describe('trail switcher: selection goes through the leave guard', () => {
  it('Error: cancelling the guard keeps the current sheet and returns focus to the chevron', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    const requestLeave = vi.fn();
    const unregister = registerLeaveGuard({ intercepts: () => true, requestLeave });
    try {
      await openSheetSwitcher(user);
      await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(4));

      await user.click(within(listbox('sheets')).getByRole('option', { name: /Brunhild/ }));

      expect(requestLeave).toHaveBeenCalledTimes(1);
      expect(pathnameNow()).toBe('/sheets/c1');
      expect(sheetChevron()).toHaveFocus();
    } finally {
      unregister();
    }
  });

  it('Happy path: confirming the guard opens the chosen sheet', async () => {
    const user = userEvent.setup();
    mountTrail('/sheets/c1', fullBackend());
    let proceed: (() => void) | undefined;
    const unregister = registerLeaveGuard({
      intercepts: () => true,
      requestLeave: (next) => {
        proceed = next;
      },
    });
    try {
      await openSheetSwitcher(user);
      await waitFor(() => expect(within(listbox('sheets')).getAllByRole('option')).toHaveLength(4));

      await user.click(within(listbox('sheets')).getByRole('option', { name: /Brunhild/ }));
      await act(async () => {
        proceed?.();
      });

      await waitFor(() => expect(pathnameNow()).toBe('/sheets/c2'));
    } finally {
      unregister();
    }
  });
});

function ruleBody(css: string, selector: string): string {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\>]/g, '\\$&');
  return new RegExp(`(?:^|\\n)\\s*${escaped}\\s*\\{([^}]*)\\}`).exec(css)?.[1] ?? '';
}
