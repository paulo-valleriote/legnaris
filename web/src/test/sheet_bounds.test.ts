import { describe, expect, it } from 'vitest';
import { createApiClient } from '../api/client';
import { parseSheet } from '../api/models/sheet';
import { parseTemplateDetail } from '../api/models/template';
import { createMemorySheetStore } from '../library/sheet_store';
import { canPreview, canSave, createSheetEditStore } from '../sheet/sheet_edit';
import { createFakeTransport, successOutcome } from './fake_transport';
import { templateDetailPayload } from './sheet_fixtures';

const TEMPLATE = parseTemplateDetail(
  templateDetailPayload({
    fields: {
      identity: {
        label: 'Identity',
        children: {
          level: {
            schema: {
              type: 'number',
              label: 'Level',
              is_editable: true,
              default: 1,
              min: 1,
              max: 20,
            },
          },
          gold: {
            schema: { type: 'number', label: 'Gold', is_editable: true, default: 0, min: 0 },
          },
          misc: {
            schema: {
              type: 'number',
              label: 'Misc',
              is_editable: true,
              default: 0,
              min: -10,
              max: 10,
            },
          },
        },
      },
    },
  }),
);

function sheetWith(data: Record<string, unknown>) {
  return parseSheet({
    id: '01a14236-21c9-7546-945e-40c46d1fcd71',
    template_id: TEMPLATE.id,
    kind: 'character',
    name: 'Brenna',
    data,
    dice: { section: {}, row: {} },
    created_at: '2026-11-20T10:00:00Z',
    updated_at: '2026-11-20T10:00:00Z',
  });
}

function storeWith(data: Record<string, unknown>) {
  const client = createApiClient({
    baseUrl: 'http://api.test',
    transport: createFakeTransport(successOutcome({ data: {} })).transport,
  });
  return createSheetEditStore(
    { template: TEMPLATE, sheet: sheetWith(data) },
    { client, store: createMemorySheetStore() },
  );
}

const VALID = { identity: { level: 5, gold: 10, misc: 0 } };

describe('the sheet bounds guard', () => {
  it('Happy path: an out-of-range write stays visible but blocks save and preview', () => {
    const store = storeWith(VALID);

    store.setPath('identity.level', 21);

    expect(store.getState().data.identity).toMatchObject({ level: 21 });
    expect(store.getState().editedPaths.has('identity.level')).toBe(true);
    expect(store.getState().invalidPaths.get('identity.level')).toBe(
      'Level must be between 1 and 20.',
    );
    expect(canSave(store.getState())).toBe(false);
    expect(canPreview(store.getState())).toBe(false);
  });

  it('Happy path: the minimum and maximum themselves are accepted', () => {
    const store = storeWith(VALID);

    store.setPath('identity.level', 1);
    expect(canSave(store.getState())).toBe(true);

    store.setPath('identity.level', 20);
    expect(canSave(store.getState())).toBe(true);
    expect(store.getState().invalidPaths.size).toBe(0);
  });

  it('Edge: a minimum-only field rejects less and accepts a negative range', () => {
    const store = storeWith(VALID);

    store.setPath('identity.gold', -1);
    expect(store.getState().invalidPaths.get('identity.gold')).toBe('Gold must be at least 0.');

    store.setPath('identity.misc', -11);
    expect(store.getState().invalidPaths.get('identity.misc')).toBe(
      'Misc must be between -10 and 10.',
    );

    store.setPath('identity.misc', -10);
    expect(store.getState().invalidPaths.has('identity.misc')).toBe(false);
  });

  it('Edge: fixing the value clears the error and the save', () => {
    const store = storeWith(VALID);

    store.setPath('identity.level', 99);
    expect(canSave(store.getState())).toBe(false);

    store.setPath('identity.level', 20);

    expect(store.getState().invalidPaths.size).toBe(0);
    expect(canSave(store.getState())).toBe(true);
  });

  it('Edge: a sheet that arrived invalid stays savable until that field is edited', () => {
    const store = storeWith({ identity: { level: 25, gold: 10, misc: 0 } });

    store.setPath('identity.gold', 20);

    expect(store.getState().data.identity).toMatchObject({ level: 25, gold: 20 });
    expect(store.getState().invalidPaths.size).toBe(0);
    expect(canSave(store.getState())).toBe(true);
  });
});
