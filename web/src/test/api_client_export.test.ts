import { describe, expect, it } from 'vitest';
import { createApiClient } from '../api/client';
import { DefensiveParseFailure, DomainFailure } from '../api/errors';
import { createFakeTransport, errorOutcome, successOutcome } from './fake_transport';

const baseUrl = 'http://api.test';

function clientWith(fake: ReturnType<typeof createFakeTransport>) {
  return createApiClient({ baseUrl, transport: fake.transport });
}

const EXPORTED = JSON.stringify({
  schema_version: 1,
  exported_at: '2026-11-29T18:00:00Z',
  sheet: { template_id: 'dnd5e', kind: 'character', name: 'Aragorn', data: {} },
});

const ATTACHMENT =
  'attachment; filename="aragorn.json"; filename*=UTF-8\'\'Aragorn%20the%20Ranger.json';

describe('sheet export client (LGN-450 contract)', () => {
  it('Happy path: a raw 200 answer is returned untouched, not unwrapped from an envelope', async () => {
    const fake = createFakeTransport({ status: 200, body: EXPORTED });

    await expect(clientWith(fake).exportSheet('sheet-1')).resolves.toEqual({
      body: EXPORTED,
      fileName: undefined,
    });

    expect(fake.lastRequest).toMatchObject({
      method: 'GET',
      url: `${baseUrl}/v1/sheets/sheet-1/export`,
      credentials: 'omit',
    });
    expect(fake.attempts).toBe(1);
  });

  it('Happy path: the download name comes from the extended filename of Content-Disposition', async () => {
    const fake = createFakeTransport({
      status: 200,
      body: EXPORTED,
      contentDisposition: ATTACHMENT,
    });

    await expect(clientWith(fake).exportSheet('sheet-1')).resolves.toEqual({
      body: EXPORTED,
      fileName: 'Aragorn the Ranger.json',
    });
  });

  it('Edge: the id is escaped in the path', async () => {
    const fake = createFakeTransport({ status: 200, body: EXPORTED });

    await clientWith(fake).exportSheet('a/b');

    expect(fake.lastRequest?.url).toBe(`${baseUrl}/v1/sheets/a%2Fb/export`);
  });

  it('Error: a typed refusal keeps its code and is not repeated', async () => {
    const fake = createFakeTransport(errorOutcome('FORBIDDEN', 'not the owner', 403));

    const error = await clientWith(fake)
      .exportSheet('sheet-1')
      .catch((cause: unknown) => cause);

    expect(error).toBeInstanceOf(DomainFailure);
    expect(error).toMatchObject({ kind: 'forbidden', status: 403, code: 'FORBIDDEN' });
    expect(fake.attempts).toBe(1);
  });

  it('Edge: an error answer without the error envelope is an unreadable answer', async () => {
    const fake = createFakeTransport({ status: 502, body: '<html>bad gateway</html>' });

    await expect(clientWith(fake).exportSheet('sheet-1')).rejects.toBeInstanceOf(
      DefensiveParseFailure,
    );
  });

  it('Error: a transport failure is offline and the export is not silently repeated', async () => {
    const fake = createFakeTransport({ failure: new TypeError('network down') });

    await expect(clientWith(fake).exportSheet('sheet-1')).rejects.toMatchObject({
      kind: 'offline',
    });
    expect(fake.attempts).toBe(1);
  });

  it('Edge: a success answer that is empty is still the body the caller downloads', async () => {
    const fake = createFakeTransport({ status: 200, body: '' });

    await expect(clientWith(fake).exportSheet('sheet-1')).resolves.toEqual({
      body: '',
      fileName: undefined,
    });
  });
});

describe('raw responses in the request caller', () => {
  it('Edge: a raw call still surfaces the shared envelope failure of a 404', async () => {
    const fake = createFakeTransport(errorOutcome('NOT_FOUND', 'gone', 404));

    await expect(clientWith(fake).exportSheet('sheet-1')).rejects.toMatchObject({
      kind: 'notFound',
      status: 404,
    });
  });

  it('Edge: a success envelope is not decoded for a raw call', async () => {
    const fake = createFakeTransport(successOutcome({ data: 'inner' }));

    await expect(clientWith(fake).exportSheet('sheet-1')).resolves.toMatchObject({
      body: JSON.stringify({ data: { data: 'inner' } }),
    });
  });
});
