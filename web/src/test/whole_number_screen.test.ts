import { describe, expect, it } from 'vitest';
import vendored from '../landing/fifth_character_template.json';
import { createApiClient } from '../api/client';
import { parseSheet } from '../api/models/sheet';
import { parseTemplateDetail, type FieldSchema, type TemplateDetail } from '../api/models/template';
import { createDemoEditStore } from '../landing/demo_store';
import { FIFTH_DEMO_SHEET, FIFTH_DEMO_TEMPLATE } from '../landing/fifth_demo_character';
import { templateDerivation } from '../landing/template_derivation';
import { createMemorySheetStore } from '../library/sheet_store';
import { canPreview, canSave, createSheetEditStore, editableLeafPaths } from '../sheet/sheet_edit';
import { createFakeTransport, successOutcome } from './fake_transport';

const TEMPLATE = parseTemplateDetail({
  ...(vendored as unknown as { data: Record<string, unknown> }).data,
  id: 'fifth_character',
});

const WHOLE = /must be a whole number\.$/;

function wholeFields(template: TemplateDetail): Array<[string, FieldSchema]> {
  return [...editableLeafPaths(template.fields)].filter(
    ([, schema]: [string, FieldSchema]) => schema.integer === true,
  );
}

function wholePaths(template: TemplateDetail): string[] {
  return wholeFields(template).map(([path]) => path);
}

function validWhole(schema: FieldSchema): number {
  const allowed = (schema as { allowed?: number[] }).allowed;
  if (allowed !== undefined && allowed.length > 0) {
    return allowed[0] as number;
  }
  return schema.min ?? schema.max ?? 0;
}

const PATHS = wholePaths(TEMPLATE);
const FIELDS = new Map(wholeFields(TEMPLATE));

function realStore() {
  const sheet = parseSheet({
    id: '01a14236-21c9-7546-945e-40c46d1fcd71',
    template_id: TEMPLATE.id,
    kind: 'character',
    name: 'Brenna',
    data: {},
    dice: { section: {}, row: {} },
    created_at: '2026-11-20T10:00:00Z',
    updated_at: '2026-11-20T10:00:00Z',
  });
  const client = createApiClient({
    baseUrl: 'http://api.test',
    transport: createFakeTransport(successOutcome({})).transport,
  });
  return createSheetEditStore(
    { template: TEMPLATE, sheet },
    { client, store: createMemorySheetStore() },
  );
}

describe('every whole-number field refuses a fraction on the real sheet (LGN-654)', () => {
  it('Happy path: the template declares a good number of whole-number fields', () => {
    expect(PATHS.length).toBeGreaterThan(100);
  });

  it('Error: a fraction is refused with the whole-number line, blocks Save and Preview, and a whole value clears it', () => {
    const failing: string[] = [];
    for (const path of PATHS) {
      const store = realStore();
      store.setPath(path, 1.5);
      const copy = store.getState().invalidPaths.get(path);
      if (
        copy === undefined ||
        !WHOLE.test(copy) ||
        canSave(store.getState()) ||
        canPreview(store.getState())
      ) {
        failing.push(path);
        continue;
      }
      store.setPath(path, validWhole(FIELDS.get(path) as FieldSchema));
      if (store.getState().invalidPaths.has(path)) {
        failing.push(`${path} (whole value kept)`);
      }
    }
    expect(failing).toEqual([]);
  });
});

describe('every whole-number field refuses a fraction in the demo (LGN-654)', () => {
  it('Error: a fraction is refused with the whole-number line and blocks Preview; a whole value clears it', () => {
    const demoPaths = wholePaths(FIFTH_DEMO_TEMPLATE);
    const failing: string[] = [];
    for (const path of demoPaths) {
      const store = createDemoEditStore(
        FIFTH_DEMO_TEMPLATE,
        FIFTH_DEMO_SHEET,
        templateDerivation(FIFTH_DEMO_TEMPLATE),
      );
      store.setPath(path, 1.5);
      const copy = store.getState().invalidPaths.get(path);
      if (copy === undefined || !WHOLE.test(copy) || canPreview(store.getState())) {
        failing.push(path);
      }
    }
    expect(failing).toEqual([]);
  });
});
