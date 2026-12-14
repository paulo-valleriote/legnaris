import { describe, expect, it } from 'vitest';
import { createApiClient } from '../api/client';
import { parseSheet, valueAtPath } from '../api/models/sheet';
import { createMemorySheetStore } from '../library/sheet_store';
import { createSheetEditStore } from '../sheet/sheet_edit';
import { createFakeTransport, successOutcome } from './fake_transport';
import { fifthCharacterSheetPayload, fifthCharacterTemplate } from './fifth_fixtures';

function store() {
  const fake = createFakeTransport(successOutcome({}));
  return createSheetEditStore(
    {
      template: fifthCharacterTemplate(),
      sheet: parseSheet(fifthCharacterSheetPayload()),
    },
    {
      client: createApiClient({ baseUrl: 'http://api.test', transport: fake.transport }),
      store: createMemorySheetStore(),
    },
  );
}

describe('the real sheet adds a blank inventory row (LGN-634)', () => {
  it('Happy path: a new row shows line weight 0 and the total and other derived values stay put', () => {
    const s = store();
    const totalBefore = valueAtPath(s.getState().data, 'inventory.totalWeight');

    const id = s.addRecord?.('inventory.items') as string;

    expect(valueAtPath(s.getState().data, `inventory.items.${id}.lineWeight`)).toBe(0);
    expect(valueAtPath(s.getState().data, 'inventory.totalWeight')).toBe(totalBefore);
    expect(s.getPendingDelta()).not.toHaveProperty(`inventory.items.${id}.lineWeight`);
  });
});
