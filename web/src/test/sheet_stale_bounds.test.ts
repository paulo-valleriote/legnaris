import { describe, expect, it } from 'vitest';
import vendored from '../landing/fifth_character_template.json';
import { createApiClient } from '../api/client';
import { parseSheet } from '../api/models/sheet';
import { parseTemplateDetail } from '../api/models/template';
import { createMemorySheetStore } from '../library/sheet_store';
import { canPreview, canSave, createSheetEditStore } from '../sheet/sheet_edit';
import { createFakeTransport, successOutcome } from './fake_transport';

const TEMPLATE = parseTemplateDetail({
  ...(vendored as unknown as { data: Record<string, unknown> }).data,
  id: 'fifth_character',
});

function storeWith(hpBase: number) {
  const sheet = parseSheet({
    id: '01a14236-21c9-7546-945e-40c46d1fcd71',
    template_id: TEMPLATE.id,
    kind: 'character',
    name: 'Brenna',
    data: { combat: { hp: { base: hpBase, perLevel: 8, misc: 0, current: 10, temp: 0 } } },
    dice: { section: {}, row: {} },
    created_at: '2026-11-20T10:00:00Z',
    updated_at: '2026-11-20T10:00:00Z',
  });
  const client = createApiClient({
    baseUrl: 'http://api.test',
    transport: createFakeTransport(successOutcome({ data: {} })).transport,
  });
  return createSheetEditStore(
    { template: TEMPLATE, sheet },
    { client, store: createMemorySheetStore() },
  );
}

describe('a stored value outside the new bounds (LGN-655)', () => {
  it('Happy path: editing another field leaves the stale value unchecked and Preview and Save open', () => {
    const store = storeWith(40);

    store.setPath('combat.hp.current', 12);

    expect(store.getState().data.combat).toMatchObject({ hp: { base: 40, current: 12 } });
    expect(store.getState().invalidPaths.size).toBe(0);
    expect(canPreview(store.getState())).toBe(true);
    expect(canSave(store.getState())).toBe(true);
  });

  it('Edge: the stale value itself blocks only once the user edits it out of range', () => {
    const store = storeWith(40);

    store.setPath('combat.hp.base', 41);
    expect(store.getState().invalidPaths.get('combat.hp.base')).toBe(
      'Hit point base must be between 1 and 20.',
    );
    expect(canSave(store.getState())).toBe(false);

    store.setPath('combat.hp.base', 20);
    expect(store.getState().invalidPaths.size).toBe(0);
    expect(canSave(store.getState())).toBe(true);
  });
});
