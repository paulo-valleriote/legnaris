import { describe, expect, it } from 'vitest';
import vendored from '../landing/fifth_character_template.json';
import { createApiClient } from '../api/client';
import { parseSheet } from '../api/models/sheet';
import { parseTemplateDetail } from '../api/models/template';
import { createMemorySheetStore } from '../library/sheet_store';
import { canSave, createSheetEditStore } from '../sheet/sheet_edit';
import { createFakeTransport, successOutcome } from './fake_transport';

const TEMPLATE = parseTemplateDetail({
  ...(vendored as unknown as { data: Record<string, unknown> }).data,
  id: 'fifth_character',
});

// The server answers a save or preview with the saved tree; `serverCurrent` is what it kept for current hit points.
function storeAnsweredWith(serverCurrent: number) {
  const sheet = parseSheet({
    id: '01a14236-21c9-7546-945e-40c46d1fcd71',
    template_id: TEMPLATE.id,
    kind: 'character',
    name: 'Brenna',
    data: { combat: { hp: { current: 20, max: 24 } } },
    dice: { section: {}, row: {} },
    created_at: '2026-11-20T10:00:00Z',
    updated_at: '2026-11-20T10:00:00Z',
  });
  const client = createApiClient({
    baseUrl: 'http://api.test',
    transport: createFakeTransport(
      successOutcome({ combat: { hp: { current: serverCurrent, max: 24 } } }),
    ).transport,
  });
  return createSheetEditStore(
    { template: TEMPLATE, sheet },
    { client, store: createMemorySheetStore() },
  );
}

function currentOf(store: ReturnType<typeof storeAnsweredWith>): unknown {
  return (store.getState().data.combat as { hp: { current: unknown } }).hp.current;
}

describe('the real sheet reports a current hit point value the server lowered (LGN-653)', () => {
  it('Happy path: a save that comes back at the maximum shows the cap notice and does not block', async () => {
    const store = storeAnsweredWith(24);

    store.setPath('combat.hp.current', 999);
    expect(canSave(store.getState())).toBe(true);
    await store.save();

    expect(currentOf(store)).toBe(24);
    expect(store.getState().capped?.get('combat.hp.current')).toBe(24);
    expect(store.getState().saveError).toBeUndefined();
  });

  it('Happy path: a preview that comes back at the maximum shows the cap notice and keeps the edit', async () => {
    const store = storeAnsweredWith(24);

    store.setPath('combat.hp.current', 999);
    await store.preview();

    expect(currentOf(store)).toBe(24);
    expect(store.getState().capped?.get('combat.hp.current')).toBe(24);
    expect(store.getState().previewError).toBeUndefined();
  });

  it('Edge: a server that keeps the sent value shows no notice', async () => {
    const store = storeAnsweredWith(999);

    store.setPath('combat.hp.current', 999);
    await store.save();

    expect(store.getState().capped?.size ?? 0).toBe(0);
  });

  it('Edge: a new write clears the notice from the last save', async () => {
    const store = storeAnsweredWith(24);

    store.setPath('combat.hp.current', 999);
    await store.save();
    store.setPath('combat.hp.current', 10);

    expect(store.getState().capped?.size ?? 0).toBe(0);
  });
});
