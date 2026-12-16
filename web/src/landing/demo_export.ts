import type { Sheet } from '../api/models/sheet';

const EXPORT_SCHEMA_VERSION = 1;
const MAX_SLUG_LENGTH = 60;
const DEFAULT_NAME = 'sheet';

export function demoExportFileName(name: string): string {
  const original = name.trim() === '' ? DEFAULT_NAME : name.trim();
  let slug = '';
  let lastHyphen = false;
  for (const char of original.toLowerCase()) {
    if (/[a-z0-9]/.test(char)) {
      slug += char;
      lastHyphen = false;
    } else if ((char === '-' || char === '_' || char === ' ') && slug.length > 0 && !lastHyphen) {
      slug += '-';
      lastHyphen = true;
    }
  }
  let trimmed = slug.replace(/^-+|-+$/g, '');
  if (trimmed.length > MAX_SLUG_LENGTH) {
    trimmed = trimmed.slice(0, MAX_SLUG_LENGTH).replace(/^-+|-+$/g, '');
  }
  return `${trimmed === '' ? DEFAULT_NAME : trimmed}.json`;
}

export function demoExportBody(
  sheet: Sheet,
  data: Record<string, unknown>,
  exportedAt: Date,
): string {
  const layout = sheet.layout;
  const layoutBlock =
    layout === undefined || (layout.sectionOrder.length === 0 && layout.pinned.length === 0)
      ? {}
      : {
          layout: {
            ...(layout.sectionOrder.length > 0 ? { section_order: layout.sectionOrder } : {}),
            ...(layout.pinned.length > 0 ? { pinned: layout.pinned } : {}),
          },
        };
  const document = {
    schema_version: EXPORT_SCHEMA_VERSION,
    exported_at: exportedAt.toISOString(),
    sheet: {
      template_id: sheet.templateId,
      kind: sheet.kind ?? 'character',
      name: sheet.name,
      data,
      ...layoutBlock,
      dice: sheet.dice ?? { section: {}, row: {} },
      created_at: sheet.createdAt,
      updated_at: sheet.updatedAt,
    },
  };
  return JSON.stringify(document);
}
