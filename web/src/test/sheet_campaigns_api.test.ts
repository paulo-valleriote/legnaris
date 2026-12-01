import { describe, expect, it } from 'vitest';
import { createApiClient } from '../api/client';
import { DomainFailure } from '../api/errors';
import { createFakeTransport, errorOutcome, successOutcome } from './fake_transport';

const SHEET_ID = '01a14236-21c9-7546-945e-40c46d1fcd1d';

function clientFor(...outcomes: Parameters<typeof createFakeTransport>) {
  const fake = createFakeTransport(...outcomes);
  const client = createApiClient({ baseUrl: 'http://api.test', transport: fake.transport });
  return { client, fake };
}

describe('api client: sheet campaigns (LGN-529)', () => {
  it('Happy path: reads the campaigns of a sheet in name order', async () => {
    const { client, fake } = clientFor(
      successOutcome([
        { id: 'c1', name: 'Ember Coast', role: 'gm' },
        { id: 'c2', name: 'Salt Road', role: 'player' },
      ]),
    );

    await expect(client.listSheetCampaigns(SHEET_ID)).resolves.toEqual([
      { id: 'c1', name: 'Ember Coast', role: 'gm' },
      { id: 'c2', name: 'Salt Road', role: 'player' },
    ]);

    expect(fake.lastRequest?.method).toBe('GET');
    expect(fake.lastRequest?.url).toBe(`http://api.test/v1/sheets/${SHEET_ID}/campaigns`);
  });

  it('Edge: no campaign returns an empty list', async () => {
    const { client } = clientFor(successOutcome([]));

    await expect(client.listSheetCampaigns(SHEET_ID)).resolves.toEqual([]);
  });

  it('Edge: a 404 for a hidden sheet maps to the not-found failure', async () => {
    const { client } = clientFor(errorOutcome('NOT_FOUND', 'sheet not found', 404));

    await expect(client.listSheetCampaigns(SHEET_ID)).rejects.toMatchObject({
      kind: 'notFound',
    });
    await expect(client.listSheetCampaigns(SHEET_ID)).rejects.toBeInstanceOf(DomainFailure);
  });

  it('Edge: a malformed payload is refused instead of half-read', async () => {
    const { client } = clientFor(successOutcome([{ id: 'c1', name: 'Ember Coast' }]));

    await expect(client.listSheetCampaigns(SHEET_ID)).rejects.toThrow();
  });
});
