import { describe, expect, it } from 'vitest';
import { createApiClient } from '../api/client';
import { DomainFailure } from '../api/errors';
import { createFakeTransport, errorOutcome, successOutcome } from './fake_transport';
import { SHEET_ID, sheetPayload } from './sheet_fixtures';

const baseUrl = 'http://api.test';

function clientWith(fake: ReturnType<typeof createFakeTransport>) {
  return createApiClient({ baseUrl, transport: fake.transport });
}

const DOCUMENT = JSON.stringify({
  schema_version: 1,
  exported_at: '2026-11-29T18:00:00Z',
  sheet: { template_id: 'plain_v1', kind: 'character', name: 'Aragorn', data: {} },
});

describe('sheet import client (LGN-451 contract)', () => {
  it('Happy path: the exported document is posted as-is and the created sheet is decoded', async () => {
    const fake = createFakeTransport(successOutcome(sheetPayload(), 201));

    const created = await clientWith(fake).importSheet(DOCUMENT);

    expect(created.id).toBe(SHEET_ID);
    expect(fake.lastRequest).toMatchObject({
      method: 'POST',
      url: `${baseUrl}/v1/sheets/import`,
      body: DOCUMENT,
      headers: { 'content-type': 'application/json' },
    });
    expect(fake.attempts).toBe(1);
  });

  it('Error: an unsupported schema keeps its code, status and details', async () => {
    const fake = createFakeTransport({
      status: 422,
      body: JSON.stringify({
        error: {
          code: 'SHEET_IMPORT_SCHEMA_UNSUPPORTED',
          message: 'schema_version is not supported',
          details: { schema_version: 2, supported: [1] },
        },
      }),
    });

    const error = await clientWith(fake)
      .importSheet(DOCUMENT)
      .catch((cause: unknown) => cause);

    expect(error).toBeInstanceOf(DomainFailure);
    expect(error).toMatchObject({
      kind: 'sheetImportSchemaUnsupported',
      status: 422,
      code: 'SHEET_IMPORT_SCHEMA_UNSUPPORTED',
      details: { schema_version: 2, supported: [1] },
    });
  });

  it('Error: a plan limit keeps the kind and limit details the dialog needs', async () => {
    const fake = createFakeTransport({
      status: 409,
      body: JSON.stringify({
        error: {
          code: 'SHEET_LIMIT_REACHED',
          message: 'no slot',
          details: { kind: 'character', limit: 1 },
        },
      }),
    });

    await expect(clientWith(fake).importSheet(DOCUMENT)).rejects.toMatchObject({
      kind: 'sheetLimitReached',
      details: { kind: 'character', limit: 1 },
    });
  });

  it('Edge: a non-object details value is dropped instead of trusted', async () => {
    const fake = createFakeTransport({
      status: 400,
      body: JSON.stringify({
        error: { code: 'UNKNOWN_FIELD', message: 'field does not exist: x', details: ['x'] },
      }),
    });

    const error = await clientWith(fake)
      .importSheet(DOCUMENT)
      .catch((cause: unknown) => cause);

    expect(error).toMatchObject({ kind: 'renderMismatch', details: undefined });
  });

  it('Edge: an empty document still reaches the server, which decides', async () => {
    const fake = createFakeTransport(errorOutcome('INVALID_JSON', 'bad json', 400));

    await expect(clientWith(fake).importSheet('')).rejects.toMatchObject({
      kind: 'clientFault',
      code: 'INVALID_JSON',
    });
    expect(fake.lastRequest?.body).toBe('');
  });
});
