import { describe, expect, it } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createApiClient } from '../api/client';
import type { HttpRequest, HttpResponse, Transport } from '../api/transport';
import { message, messageWith } from '../l10n/strings';
import { errorOutcome, successOutcome } from './fake_transport';
import { renderApp } from './render';

const BASE_URL = 'http://api.test';

interface SheetFixture {
  readonly id: string;
  readonly name: string;
  readonly kind: 'character' | 'npc' | 'enemy';
  readonly createdAt: string;
  readonly updatedAt: string;
}

const SHEETS: readonly SheetFixture[] = [
  {
    id: 'c-brenna',
    name: 'Brenna',
    kind: 'character',
    createdAt: '2026-10-01T10:00:00Z',
    updatedAt: '2026-10-05T10:00:00Z',
  },
  {
    id: 'c-aragorn',
    name: 'Aragorn',
    kind: 'character',
    createdAt: '2026-10-04T10:00:00Z',
    updatedAt: '2026-10-04T10:00:00Z',
  },
  {
    id: 'n-1',
    name: 'Goblin',
    kind: 'npc',
    createdAt: '2026-10-03T10:00:00Z',
    updatedAt: '2026-10-03T10:00:00Z',
  },
];

function wire(sheet: SheetFixture) {
  return {
    id: sheet.id,
    template_id: 'fantasy_v1',
    kind: sheet.kind,
    name: sheet.name,
    data: {},
    created_at: sheet.createdAt,
    updated_at: sheet.updatedAt,
  };
}

function kindOf(request: HttpRequest): string | null {
  const url = new URL(request.url);
  const path = url.pathname.replace(/^\/v1(?=\/)/, '');
  return path === '/sheets/owned' ? url.searchParams.get('kind') : null;
}

function scripted(
  sheets: readonly SheetFixture[] = SHEETS,
  deleteResponse: HttpResponse = { status: 204, body: '' },
) {
  const requests: HttpRequest[] = [];
  const transport: Transport = (request) => {
    requests.push(request);
    const kind = kindOf(request);
    if (kind !== null) {
      return Promise.resolve(
        successOutcome(sheets.filter((sheet) => sheet.kind === kind).map(wire)),
      );
    }
    if (request.method === 'DELETE') {
      return Promise.resolve(deleteResponse);
    }
    return Promise.resolve(errorOutcome('NOT_FOUND', 'missing', 404));
  };
  return {
    transport,
    requests,
    client: createApiClient({ baseUrl: BASE_URL, transport }),
    of: (kind: string) => requests.filter((request) => kindOf(request) === kind),
  };
}

describe('the Sheets destination (LGN-547)', () => {
  it('Happy path: groups by kind with the newest first and opens a row', async () => {
    const script = scripted();
    const user = userEvent.setup();
    renderApp('/sheets', { client: script.client });

    expect(
      await screen.findByRole('heading', { level: 1, name: message('sheet.ownListTitle') }),
    ).toBeInTheDocument();
    await screen.findByText('Brenna');
    const characters = screen.getByRole('region', {
      name: message('sheet.ownCharacters'),
    });
    const names = within(characters)
      .getAllByRole('button')
      .map((button) => button.getAttribute('aria-label') ?? '');
    expect(names.filter((name) => name === 'Aragorn' || name === 'Brenna')).toEqual([
      'Brenna',
      'Aragorn',
    ]);
    expect(screen.getByRole('region', { name: message('sheet.ownNpcs') })).toHaveTextContent(
      'Goblin',
    );
    expect(screen.queryByRole('region', { name: message('sheet.ownEnemies') })).toBeNull();

    await user.click(screen.getByRole('button', { name: 'Brenna' }));
    await waitFor(() =>
      expect(screen.getByTestId('location-pathname')).toHaveTextContent('/sheets/c-brenna'),
    );
  });

  it('Edge: a single sheet still shows the list, not the sheet', async () => {
    const script = scripted([SHEETS[0]!]);
    renderApp('/sheets', { client: script.client });

    expect(await screen.findByText('Brenna')).toBeInTheDocument();
    expect(screen.getByTestId('location-pathname')).toHaveTextContent('/sheets');
    expect(screen.queryByTestId('sheet-screen')).toBeNull();
  });

  it('Edge: no sheets shows the empty state', async () => {
    const script = scripted([]);
    renderApp('/sheets', { client: script.client });

    expect(await screen.findByTestId('sheets-empty')).toHaveTextContent(
      message('sheet.ownListEmpty'),
    );
    expect(
      within(screen.getByTestId('sheets-empty')).getByRole('button', {
        name: message('sheets.newSheet'),
      }),
    ).toBeInTheDocument();
  });

  it('Error: a failed list shows the copy and a retry that reads again', async () => {
    const user = userEvent.setup();
    let online = false;
    const transport: Transport = (request) => {
      if (online) {
        const kind = kindOf(request);
        return Promise.resolve(
          successOutcome(SHEETS.filter((sheet) => sheet.kind === kind).map(wire)),
        );
      }
      return Promise.resolve(errorOutcome('INTERNAL_ERROR', 'boom', 500));
    };
    renderApp('/sheets', { client: createApiClient({ baseUrl: BASE_URL, transport }) });

    expect(await screen.findByText(message('api.error.serverError'))).toBeInTheDocument();
    online = true;
    await user.click(screen.getByRole('button', { name: message('common.retry') }));

    expect(await screen.findByRole('button', { name: 'Brenna' })).toBeInTheDocument();
  });

  it('Edge: deleting a row confirms, sends one delete and refreshes the lists', async () => {
    const script = scripted();
    const user = userEvent.setup();
    renderApp('/sheets', { client: script.client });

    await user.click(
      await screen.findByRole('button', {
        name: messageWith('sheet.ownDeleteLabel', { name: 'Brenna' }),
      }),
    );
    const dialog = screen.getByRole('dialog', { name: message('sheet.ownDeleteTitle') });
    expect(dialog).toHaveTextContent('Brenna');
    expect(within(dialog).getByRole('button', { name: message('sheet.ownCancel') })).toHaveFocus();
    const before = script.of('character').length;

    await user.click(
      within(dialog).getByRole('button', { name: message('sheet.ownDeleteConfirm') }),
    );

    await waitFor(() =>
      expect(
        script.requests.filter(
          (request) => request.method === 'DELETE' && request.url.endsWith('/sheets/c-brenna'),
        ),
      ).toHaveLength(1),
    );
    await waitFor(() => expect(script.of('character').length).toBeGreaterThan(before));
  });

  it('Error: a failed delete stays in the dialog with the copy and keeps the sheet', async () => {
    const script = scripted(SHEETS, errorOutcome('INTERNAL_ERROR', 'boom', 500));
    const user = userEvent.setup();
    renderApp('/sheets', { client: script.client });

    await user.click(
      await screen.findByRole('button', {
        name: messageWith('sheet.ownDeleteLabel', { name: 'Brenna' }),
      }),
    );
    const dialog = screen.getByRole('dialog', { name: message('sheet.ownDeleteTitle') });
    await user.click(
      within(dialog).getByRole('button', { name: message('sheet.ownDeleteConfirm') }),
    );

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      message('api.error.serverError'),
    );
    expect(
      screen.getByRole('button', {
        name: message('sheet.ownDeleteLabel').replace('{name}', 'Brenna'),
      }),
    ).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Brenna' })).toBeInTheDocument();
  });
});

describe('the Sheets header, New sheet modal and footer', () => {
  it('Happy path: the header New sheet action opens the modal and adds new=1', async () => {
    const script = scripted();
    const user = userEvent.setup();
    renderApp('/sheets', { client: script.client });

    await user.click(await screen.findByRole('button', { name: message('sheets.newSheet') }));

    expect(await screen.findByRole('dialog', { name: message('sheet.dialogTitle') })).toBeVisible();
    expect(screen.getByTestId('location-query')).toHaveTextContent('?new=1');
  });

  it('Happy path: closing the modal removes new=1 and keeps other parameters', async () => {
    const script = scripted();
    const user = userEvent.setup();
    renderApp('/sheets?new=1&view=compact', { client: script.client });

    const dialog = await screen.findByRole('dialog', { name: message('sheet.dialogTitle') });
    await user.click(within(dialog).getByRole('button', { name: message('common.cancel') }));

    await waitFor(() =>
      expect(screen.queryByRole('dialog', { name: message('sheet.dialogTitle') })).toBeNull(),
    );
    expect(screen.getByTestId('location-query')).toHaveTextContent('?view=compact');
    expect(screen.getByTestId('location-query')).not.toHaveTextContent('new=');
  });

  it('Edge: new=1 on load opens the modal over the list', async () => {
    const script = scripted();
    renderApp('/sheets?new=1', { client: script.client });

    expect(await screen.findByRole('dialog', { name: message('sheet.dialogTitle') })).toBeVisible();
    expect(await screen.findByText('Brenna')).toBeInTheDocument();
  });

  it('Edge: new=0 or another value does not open the modal', async () => {
    const script = scripted();
    renderApp('/sheets?new=0', { client: script.client });

    expect(await screen.findByText('Brenna')).toBeInTheDocument();
    expect(screen.queryByRole('dialog', { name: message('sheet.dialogTitle') })).toBeNull();
  });

  it('Edge: the empty list action opens the same modal', async () => {
    const script = scripted([]);
    const user = userEvent.setup();
    renderApp('/sheets', { client: script.client });

    await user.click(
      within(await screen.findByTestId('sheets-empty')).getByRole('button', {
        name: message('sheets.newSheet'),
      }),
    );

    expect(await screen.findByRole('dialog', { name: message('sheet.dialogTitle') })).toBeVisible();
  });

  it('Happy path: Import JSON opens the import dialog from the Sheets header', async () => {
    const script = scripted();
    const user = userEvent.setup();
    renderApp('/sheets', { client: script.client });

    await user.click(await screen.findByRole('button', { name: message('catalog.import') }));

    expect(await screen.findByRole('dialog', { name: message('import.title') })).toBeVisible();
  });

  it('Happy path: the footer links the SRD page', async () => {
    const script = scripted();
    renderApp('/sheets', { client: script.client });

    const footer = await screen.findByRole('contentinfo', { name: message('landing.footerLabel') });
    expect(
      within(footer).getByRole('link', { name: message('landing.footer.srd') }),
    ).toHaveAttribute('href', '/srd');
  });
});
