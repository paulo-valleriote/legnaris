import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createApiClient } from '../api/client';
import type { HttpResponse, Transport } from '../api/transport';
import { message, messageWith } from '../l10n/strings';
import { apiPath, errorOutcome, successOutcome } from './fake_transport';
import { renderApp } from './render';
import { SHEET_ID, sheetPayload, templateDetailPayload } from './sheet_fixtures';

const BASE_URL = 'http://api.test';

const DOCUMENT = JSON.stringify({
  schema_version: 1,
  exported_at: '2026-11-29T18:00:00Z',
  sheet: { template_id: 'plain_v1', kind: 'character', name: 'Aragorn', data: {} },
});

interface ImportsScript {
  readonly client: ReturnType<typeof createApiClient>;
  readonly imports: string[];
  ownedReads(): number;
  answer(response: HttpResponse | (() => Promise<HttpResponse>)): void;
}

function scriptedImports(initial: HttpResponse | (() => Promise<HttpResponse>)): ImportsScript {
  const imports: string[] = [];
  let ownedReads = 0;
  let answer: HttpResponse | (() => Promise<HttpResponse>) = initial;

  const transport: Transport = (request) => {
    const path = apiPath(request.url);
    if (path.startsWith('/sheets/owned')) {
      ownedReads += 1;
    }

    if (request.method === 'POST' && path === '/sheets/import') {
      imports.push(request.body ?? '');
      return typeof answer === 'function' ? answer() : Promise.resolve(answer);
    }
    if (path === '/templates') {
      return Promise.resolve(successOutcome([]));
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

  return {
    client: createApiClient({ baseUrl: BASE_URL, transport }),
    imports,
    ownedReads: () => ownedReads,
    answer: (response) => {
      answer = response;
    },
  };
}

async function openImport(script: ImportsScript) {
  const user = userEvent.setup();
  renderApp('/', { client: script.client });
  await user.click(await screen.findByRole('button', { name: message('catalog.import') }));
  const dialog = screen.getByRole('dialog', { name: message('import.title') });
  return { user, dialog, input: within(dialog).getByLabelText(message('import.fileLabel')) };
}

function jsonFile(body: string, name = 'aragorn.json'): File {
  return new File([body], name, { type: 'application/json' });
}

beforeEach(() => {
  vi.restoreAllMocks();
});

describe('catalog import action (LGN-451)', () => {
  it('Happy path: the import confirms the saved sheet and opens it on request', async () => {
    const script = scriptedImports(successOutcome(sheetPayload(), 201));
    const { user, input } = await openImport(script);

    await user.upload(input, jsonFile(DOCUMENT));
    expect(await screen.findByTestId('import-selected')).toHaveTextContent('aragorn.json');
    await user.click(screen.getByRole('button', { name: message('import.submit') }));

    const done = await screen.findByRole('dialog', { name: message('import.importedTitle') });
    expect(done).toHaveTextContent(messageWith('import.importedBody', { name: 'Aragorn' }));
    expect(
      within(done).getByRole('button', { name: message('import.goToSheets') }),
    ).toBeInTheDocument();
    expect(script.imports).toEqual([DOCUMENT]);

    const open = within(done).getByRole('button', { name: message('import.openSheet') });
    expect(open).toHaveFocus();
    await user.tab();
    expect(done.contains(document.activeElement)).toBe(true);

    await user.click(open);

    await vi.waitFor(() =>
      expect(screen.getByTestId('location-pathname')).toHaveTextContent(`/sheets/${SHEET_ID}`),
    );
    expect(screen.queryByRole('dialog', { name: message('import.importedTitle') })).toBeNull();
  });

  it('Edge: a successful import reads the owned lists again', async () => {
    const script = scriptedImports(successOutcome(sheetPayload(), 201));
    const { user, input } = await openImport(script);
    const before = script.ownedReads();

    await user.upload(input, jsonFile(DOCUMENT));
    await user.click(await screen.findByRole('button', { name: message('import.submit') }));

    await vi.waitFor(() => expect(script.ownedReads()).toBeGreaterThan(before));
  });

  it('Happy path: the import confirmation can go to the sheet list instead', async () => {
    const script = scriptedImports(successOutcome(sheetPayload(), 201));
    const { user, input } = await openImport(script);

    await user.upload(input, jsonFile(DOCUMENT));
    await user.click(await screen.findByRole('button', { name: message('import.submit') }));
    const done = await screen.findByRole('dialog', { name: message('import.importedTitle') });

    await user.click(within(done).getByRole('button', { name: message('import.goToSheets') }));

    await vi.waitFor(() =>
      expect(screen.getByTestId('location-pathname')).toHaveTextContent('/sheets'),
    );
  });

  it('Edge: a non-JSON file is refused before any request', async () => {
    const script = scriptedImports(successOutcome(sheetPayload(), 201));
    const { input } = await openImport(script);

    const notJson = new File(['hello'], 'notes.txt', { type: 'text/plain' });
    fireEvent.change(input, { target: { files: [notJson] } });

    expect(await screen.findByTestId('import-error')).toHaveTextContent(
      message('import.notJsonFile'),
    );
    expect(script.imports).toHaveLength(0);
  });

  it('Edge: a file over 1 MiB is refused before any request', async () => {
    const script = scriptedImports(successOutcome(sheetPayload(), 201));
    const { user, input } = await openImport(script);

    await user.upload(input, jsonFile('x'.repeat(1024 * 1024 + 1)));

    expect(await screen.findByTestId('import-error')).toHaveTextContent(message('import.tooBig'));
    expect(script.imports).toHaveLength(0);
  });

  it('Edge: a file that is not valid JSON is refused before any request', async () => {
    const script = scriptedImports(successOutcome(sheetPayload(), 201));
    const { user, input } = await openImport(script);

    await user.upload(input, jsonFile('{"schema_version": '));

    expect(await screen.findByTestId('import-error')).toHaveTextContent(message('import.notJson'));
    expect(script.imports).toHaveLength(0);
  });

  it('Error: a rejected field names the path the server reported', async () => {
    const script = scriptedImports(
      errorOutcome('UNKNOWN_FIELD', 'field does not exist: sheet.orcs', 400),
    );
    const { user, input } = await openImport(script);

    await user.upload(input, jsonFile(DOCUMENT));
    await user.click(await screen.findByRole('button', { name: message('import.submit') }));

    expect(await screen.findByTestId('import-field')).toHaveTextContent('sheet.orcs');
    expect(screen.getByRole('dialog', { name: message('import.title') })).toBeInTheDocument();
  });

  it('Error: an unsupported schema explains which version the app reads', async () => {
    const script = scriptedImports({
      status: 422,
      body: JSON.stringify({
        error: {
          code: 'SHEET_IMPORT_SCHEMA_UNSUPPORTED',
          message: 'schema_version is not supported',
          details: { schema_version: 2, supported: [1] },
        },
      }),
    });
    const { user, input } = await openImport(script);

    await user.upload(input, jsonFile(DOCUMENT));
    await user.click(await screen.findByRole('button', { name: message('import.submit') }));

    const failure = await screen.findByTestId('import-error');
    expect(failure).toHaveTextContent('2');
    expect(failure).toHaveTextContent('1');
  });

  it('Edge: a plan limit closes the import and offers the upgrade with its plans link', async () => {
    const script = scriptedImports(errorOutcome('SHEET_LIMIT_REACHED', 'no slot', 409));
    const { user, input } = await openImport(script);

    await user.upload(input, jsonFile(DOCUMENT));
    await user.click(await screen.findByRole('button', { name: message('import.submit') }));

    const upgrade = await screen.findByRole('dialog', {
      name: message('generate.upgrade.sheetLimitTitle'),
    });
    expect(upgrade).toHaveTextContent(message('generate.upgrade.sheetLimitBody'));
    expect(screen.queryByRole('dialog', { name: message('import.title') })).toBeNull();
    expect(
      screen.getByRole('link', { name: message('generate.upgrade.seePlans') }),
    ).toHaveAttribute('href', '/plans');
  });

  it('Edge: while the file is being sent the submit is busy and a second press sends nothing', async () => {
    let release: (response: HttpResponse) => void = () => undefined;
    const pending = new Promise<HttpResponse>((resolve) => {
      release = resolve;
    });
    const script = scriptedImports(() => pending);
    const { user, input } = await openImport(script);

    await user.upload(input, jsonFile(DOCUMENT));
    await user.click(await screen.findByRole('button', { name: message('import.submit') }));

    const busy = await screen.findByRole('button', { name: message('import.submitting') });
    expect(busy).toBeDisabled();
    expect(screen.getByRole('button', { name: message('common.cancel') })).toBeDisabled();
    await user.click(busy);
    expect(script.imports).toHaveLength(1);

    await user.keyboard('{Escape}');
    expect(screen.getByRole('dialog', { name: message('import.title') })).toBeInTheDocument();

    release(successOutcome(sheetPayload(), 201));
    expect(
      await screen.findByRole('dialog', { name: message('import.importedTitle') }),
    ).toBeInTheDocument();
    expect(screen.getByTestId('location-pathname')).toHaveTextContent('/');
  });
});
