import { describe, expect, it } from 'vitest';
import type { Sheet } from '../api/models/sheet';
import { FIFTH_DEMO_SHEET } from '../landing/fifth_demo_character';
import { demoExportBody, demoExportFileName } from '../landing/demo_export';

const WHEN = new Date('2026-12-16T12:00:00.000Z');

describe('the demo export matches the real sheet export (LGN-637)', () => {
  it('Happy path: the file name is the server slug of the sheet name', () => {
    expect(demoExportFileName('Ysolde Ashgrave')).toBe('ysolde-ashgrave.json');
  });

  it('Edge: empty, reserved-character and long names fall back or follow the server rule', () => {
    expect(demoExportFileName('   ')).toBe('sheet.json');
    expect(demoExportFileName('Ana/Bob:  x')).toBe('anabob-x.json');
    expect(demoExportFileName('a'.repeat(80))).toBe(`${'a'.repeat(60)}.json`);
  });

  it('Happy path: the body is the server envelope with schema version 1 and the saved data', () => {
    const body = JSON.parse(demoExportBody(FIFTH_DEMO_SHEET, FIFTH_DEMO_SHEET.data, WHEN));
    expect(body.schema_version).toBe(1);
    expect(body.exported_at).toBe('2026-12-16T12:00:00.000Z');
    expect(body.sheet.template_id).toBe(FIFTH_DEMO_SHEET.templateId);
    expect(body.sheet.kind).toBe('character');
    expect(body.sheet.name).toBe('Ysolde Ashgrave');
    expect(body.sheet.data.identity.name).toBe('Ysolde Ashgrave');
    expect(body.sheet.dice).toEqual({ section: {}, row: {} });
    expect(body.sheet.created_at).toBe(FIFTH_DEMO_SHEET.createdAt);
    expect(body.sheet.updated_at).toBe(FIFTH_DEMO_SHEET.updatedAt);
  });

  it('Edge: the layout block is omitted when empty and written with snake_case keys when set', () => {
    const empty = JSON.parse(demoExportBody(FIFTH_DEMO_SHEET, FIFTH_DEMO_SHEET.data, WHEN));
    expect(empty.sheet).not.toHaveProperty('layout');

    const withLayout: Sheet = {
      ...FIFTH_DEMO_SHEET,
      layout: { sectionOrder: ['combat'], pinned: [] },
    };
    const body = JSON.parse(demoExportBody(withLayout, FIFTH_DEMO_SHEET.data, WHEN));
    expect(body.sheet.layout).toEqual({ section_order: ['combat'] });
  });
});
