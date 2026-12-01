import { beforeEach, describe, expect, it, vi } from 'vitest';
import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createApiClient } from '../api/client';
import type { HttpRequest, HttpResponse, Transport } from '../api/transport';
import type * as ExportFile from '../sheet/export_file';
import { message } from '../l10n/strings';
import { downloadJson } from '../sheet/export_file';
import { apiPath, errorOutcome, successOutcome } from './fake_transport';
import { renderApp } from './render';
import { SHEET_ID, sheetPayload, templateDetailPayload } from './sheet_fixtures';

vi.mock('../sheet/export_file', async (importOriginal) => {
  const actual = await importOriginal<typeof ExportFile>();
  return { ...actual, downloadJson: vi.fn() };
});

const BASE_URL = 'http://api.test';
const SHEET_URL = `/sheets/${SHEET_ID}`;
const EXPORTED = JSON.stringify({
  schema_version: 1,
  exported_at: '2026-11-29T18:00:00Z',
  sheet: { template_id: 'plain_v1', kind: 'character', name: 'Aragorn', data: {} },
});

type ExportRoute = HttpResponse | (() => Promise<HttpResponse>);

interface ScriptedExport {
  readonly transport: Transport;
  readonly requests: HttpRequest[];
  setExport(response: ExportRoute): void;
}

function scriptedSheet(initial: ExportRoute): ScriptedExport {
  const requests: HttpRequest[] = [];
  let exported: ExportRoute = initial;

  const transport: Transport = (request) => {
    requests.push(request);
    const path = apiPath(request.url);

    if (path === `/sheets/${SHEET_ID}/export`) {
      return typeof exported === 'function' ? exported() : Promise.resolve(exported);
    }
    if (path === `/sheets/${SHEET_ID}`) {
      return Promise.resolve(successOutcome(sheetPayload()));
    }
    if (path.startsWith('/templates/')) {
      return Promise.resolve(successOutcome(templateDetailPayload()));
    }
    if (path.endsWith('/campaigns')) {
      return Promise.resolve(successOutcome([]));
    }

    return Promise.resolve(successOutcome([]));
  };

  return { transport, requests, setExport: (response) => (exported = response) };
}

function clientFor(script: ScriptedExport) {
  return createApiClient({ baseUrl: BASE_URL, transport: script.transport });
}

async function openSheet(script: ScriptedExport) {
  const user = userEvent.setup();
  renderApp(SHEET_URL, { client: clientFor(script) });
  await screen.findByTestId('sheet-name');
  return user;
}

beforeEach(() => {
  vi.mocked(downloadJson).mockClear();
});

async function chooseExport(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole('button', { name: message('sheet.more') }));
  await user.click(screen.getByRole('menuitem', { name: message('sheet.export') }));
}

describe('sheet export action (LGN-450)', () => {
  it('Happy path: the name from Content-Disposition names the downloaded JSON', async () => {
    const script = scriptedSheet({
      status: 200,
      body: EXPORTED,
      contentDisposition:
        'attachment; filename="aragorn.json"; filename*=UTF-8\'\'Aragorn%20the%20Ranger.json',
    });
    const user = await openSheet(script);

    await chooseExport(user);

    await vi.waitFor(() =>
      expect(downloadJson).toHaveBeenCalledWith('Aragorn the Ranger.json', EXPORTED),
    );
    expect(script.requests.at(-1)).toMatchObject({
      method: 'GET',
      url: `${BASE_URL}/v1/sheets/${SHEET_ID}/export`,
    });
  });

  it('Edge: while the file is being fetched the action is busy and a second press sends nothing', async () => {
    let release: (response: HttpResponse) => void = () => undefined;
    const pending = new Promise<HttpResponse>((resolve) => {
      release = resolve;
    });
    const script = scriptedSheet(() => pending);
    const user = await openSheet(script);

    await chooseExport(user);

    const busy = screen.getByRole('button', { name: message('sheet.more') });
    expect(busy).toBeDisabled();
    expect(busy).toHaveAttribute('aria-busy', 'true');
    expect(screen.queryByRole('menu')).toBeNull();
    await user.click(busy);
    expect(script.requests.filter((request) => request.url.endsWith('/export'))).toHaveLength(1);

    await act(async () => {
      release({ status: 200, body: EXPORTED });
    });
    await vi.waitFor(() => expect(downloadJson).toHaveBeenCalledTimes(1));
  });

  it('Error: a failed export shows the copy and a retry that downloads once it succeeds', async () => {
    const script = scriptedSheet(errorOutcome('NOT_FOUND', 'gone', 404));
    const user = await openSheet(script);

    await chooseExport(user);

    const failure = await screen.findByTestId('sheet-export-error');
    expect(failure).toHaveTextContent(message('api.error.notFound'));
    expect(downloadJson).not.toHaveBeenCalled();

    script.setExport({ status: 200, body: EXPORTED });
    await user.click(screen.getByRole('button', { name: message('common.retry') }));

    await vi.waitFor(() => expect(downloadJson).toHaveBeenCalledWith('Aragorn.json', EXPORTED));
    expect(screen.queryByTestId('sheet-export-error')).toBeNull();
  });

  it('Edge: an offline failure explains the export failed rather than blaming the sheet', async () => {
    const script = scriptedSheet(() => Promise.reject(new TypeError('network down')));
    const user = await openSheet(script);

    await chooseExport(user);

    const failure = await screen.findByTestId('sheet-export-error');
    expect(failure).toHaveTextContent(message('sheet.exportFailed'));
  });
});
