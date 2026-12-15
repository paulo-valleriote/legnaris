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

function storeWith() {
  const sheet = parseSheet({
    id: '01a14236-21c9-7546-945e-40c46d1fcd71',
    template_id: TEMPLATE.id,
    kind: 'character',
    name: 'Brenna',
    data: {
      hitDice: { primary: { size: 8 } },
      combat: { armorStrengthRequirement: 13 },
    },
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

describe('the real sheet enforces the declared limits (LGN-626)', () => {
  it('Edge: a Hit Die size outside 6, 8, 10 and 12 blocks save and preview; a listed size clears it', () => {
    const store = storeWith();

    store.setPath('hitDice.primary.size', 7);
    expect(store.getState().invalidPaths.get('hitDice.primary.size')).toBe(
      'Hit Die size must be one of 6, 8, 10 or 12.',
    );
    expect(canSave(store.getState())).toBe(false);
    expect(canPreview(store.getState())).toBe(false);

    store.setPath('hitDice.primary.size', 10);
    expect(store.getState().invalidPaths.size).toBe(0);
    expect(canSave(store.getState())).toBe(true);
  });

  it('Edge: a fraction in a whole-number field blocks save; the whole value clears it', () => {
    const store = storeWith();

    store.setPath('combat.armorStrengthRequirement', 2.5);
    expect(store.getState().invalidPaths.get('combat.armorStrengthRequirement')).toBe(
      'Heavy armor Strength requirement must be a whole number.',
    );
    expect(canSave(store.getState())).toBe(false);

    store.setPath('combat.armorStrengthRequirement', 3);
    expect(store.getState().invalidPaths.size).toBe(0);
  });
});
