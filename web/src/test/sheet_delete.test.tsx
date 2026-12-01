import { describe, expect, it, vi } from 'vitest';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createApiClient } from '../api/client';
import type { HttpRequest, Transport } from '../api/transport';
import { message } from '../l10n/strings';
import { apiPath, errorOutcome, successOutcome } from './fake_transport';
import { renderApp } from './render';
import { SHEET_ID, sheetPayload, templateDetailPayload } from './sheet_fixtures';

const BASE_URL = 'http://api.test';
const SHEET_URL = `/sheets/${SHEET_ID}`;

function scriptedDel(
  deleteResponse: Awaited<ReturnType<typeof successOutcome>> | ReturnType<typeof errorOutcome>,
) {
  const requests: HttpRequest[] = [];
  const transport: Transport = (request) => {
    requests.push(request);
    const path = apiPath(request.url);

    if (request.method === 'DELETE' && path === `/sheets/${SHEET_ID}`) {
      return Promise.resolve(deleteResponse);
    }
    if (path === `/sheets/${SHEET_ID}`) {
      return Promise.resolve(successOutcome(sheetPayload()));
    }
    if (path.startsWith('/templates/')) {
      return Promise.resolve(successOutcome(templateDetailPayload()));
    }
    if (path === '/sheets/owned') {
      return Promise.resolve(successOutcome([]));
    }

    return Promise.resolve(successOutcome([]));
  };
  return {
    transport,
    requests,
    client: createApiClient({ baseUrl: BASE_URL, transport }),
  };
}

async function openDelete(script: ReturnType<typeof scriptedDel>) {
  const user = userEvent.setup();
  renderApp(SHEET_URL, { client: script.client });
  await screen.findByTestId('sheet-name');
  await user.click(screen.getByRole('button', { name: message('sheet.more') }));
  await user.click(screen.getByRole('menuitem', { name: message('sheet.ownDelete') }));
  return user;
}

describe('deleting a sheet from its own menu (LGN-547)', () => {
  it('Happy path: the menu confirms with the name and returns to the list', async () => {
    const script = scriptedDel({ status: 204, body: '' });
    const user = await openDelete(script);

    const dialog = screen.getByRole('dialog', { name: message('sheet.ownDeleteTitle') });
    expect(dialog).toHaveTextContent('Aragorn');
    await user.click(
      within(dialog).getByRole('button', { name: message('sheet.ownDeleteConfirm') }),
    );

    await vi.waitFor(() =>
      expect(screen.getByTestId('location-pathname')).toHaveTextContent('/your-sheet'),
    );
    expect(script.requests.filter((request) => request.method === 'DELETE')).toHaveLength(1);
  });

  it('Error: a refused delete keeps the dialog open with the copy', async () => {
    const script = scriptedDel(errorOutcome('INTERNAL_ERROR', 'boom', 500));
    const user = await openDelete(script);

    const dialog = screen.getByRole('dialog', { name: message('sheet.ownDeleteTitle') });
    await user.click(
      within(dialog).getByRole('button', { name: message('sheet.ownDeleteConfirm') }),
    );

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      message('api.error.serverError'),
    );
    expect(screen.getByTestId('location-pathname')).toHaveTextContent(SHEET_URL);
  });
});
