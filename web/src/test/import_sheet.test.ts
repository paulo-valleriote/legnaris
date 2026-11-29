import { describe, expect, it } from 'vitest';
import { DomainFailure } from '../api/errors';
import { importFailure, importSizeLabel, IMPORT_MAX_BYTES } from '../catalog/import_sheet';
import { message } from '../l10n/strings';

function failure(code: string, failureMessage = ''): DomainFailure {
  return new DomainFailure({ kind: 'unknown', status: 400, code, message: failureMessage });
}

describe('import failure copy (LGN-451)', () => {
  it('Happy path: each typed rejection has its own copy', () => {
    expect(importFailure(failure('INVALID_JSON')).copy).toBe(message('import.notJson'));
    expect(importFailure(failure('INVALID_REQUEST')).copy).toBe(message('import.invalidRequest'));
    expect(importFailure(failure('TEMPLATE_MISMATCH')).copy).toBe(
      message('import.templateMismatch'),
    );
    expect(importFailure(failure('SHEET_KIND_MISMATCH')).copy).toBe(message('import.kindMismatch'));
    expect(importFailure(failure('SHEET_NAME_INVALID')).copy).toBe(message('import.nameInvalid'));
    expect(importFailure(failure('SHEET_NAME_TOO_LONG')).copy).toBe(message('import.nameTooLong'));
    expect(importFailure(failure('SHEET_LIMIT_REACHED')).copy).toBe(message('import.limit'));
  });

  it('Happy path: an unsupported schema names the file version and the one this app reads', () => {
    const withDetails = new DomainFailure({
      kind: 'unknown',
      status: 422,
      code: 'SHEET_IMPORT_SCHEMA_UNSUPPORTED',
      details: { schema_version: 3, supported: [1] },
    });

    expect(importFailure(withDetails).copy).toContain('3');
    expect(importFailure(withDetails).copy).toContain('1');
  });

  it('Edge: an unsupported schema without details falls back to the generic copy', () => {
    expect(importFailure(failure('SHEET_IMPORT_SCHEMA_UNSUPPORTED')).copy).toBe(
      message('api.error.sheetImportSchemaUnsupported'),
    );
  });

  it('Edge: an unknown field names the path the server reported', () => {
    const result = importFailure(failure('UNKNOWN_FIELD', 'field does not exist: sheet.orcs'));

    expect(result.copy).toBe(`${message('import.unknownField')}:`);
    expect(result.field).toBe('sheet.orcs');
  });

  it('Edge: an unknown field without a readable path still says the file has that problem', () => {
    const result = importFailure(failure('UNKNOWN_FIELD', 'unknown field'));

    expect(result.copy).toBe(`${message('import.unknownField')}.`);
    expect(result.field).toBeUndefined();
  });

  it('Edge: an untyped failure keeps the shared copy', () => {
    expect(importFailure(new TypeError('boom')).copy).toBe(message('api.error.unknown'));
  });
});

describe('import file size (LGN-451)', () => {
  it('Happy path: bytes, kibibytes and mebibytes read in the right unit', () => {
    expect(importSizeLabel(0)).toBe('0 B');
    expect(importSizeLabel(1023)).toBe('1023 B');
    expect(importSizeLabel(1024)).toBe('1.0 KiB');
    expect(importSizeLabel(Math.round(1.5 * 1024))).toBe('1.5 KiB');
    expect(importSizeLabel(IMPORT_MAX_BYTES)).toBe('1.0 MiB');
  });

  it('Edge: the limit is a full mebibyte', () => {
    expect(IMPORT_MAX_BYTES).toBe(1024 * 1024);
  });
});
