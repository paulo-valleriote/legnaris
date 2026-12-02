import { failureCopy, failureMessage } from '../api/error_mapper';
import { DomainFailure } from '../api/errors';
import { message, messageWith } from '../l10n/strings';

export const IMPORT_MAX_BYTES = 1024 * 1024;

const UNKNOWN_FIELD_PREFIX = 'field does not exist: ';

export interface ImportFailure {
  readonly copy: string;
  readonly field?: string;
  readonly limit?: boolean;
}

function numberList(value: unknown): readonly number[] {
  return Array.isArray(value)
    ? value.filter((entry): entry is number => typeof entry === 'number')
    : [];
}

function schemaCopy(details: Readonly<Record<string, unknown>> | undefined): string {
  const supported = numberList(details?.['supported']);
  const version = details?.['schema_version'];

  if (typeof version === 'number' && supported.length > 0) {
    return messageWith('import.schemaUnsupported', {
      version,
      supported: supported.join(', '),
    });
  }

  return failureMessage('sheetImportSchemaUnsupported');
}

export function importFailure(cause: unknown): ImportFailure {
  if (!(cause instanceof DomainFailure)) {
    return { copy: failureCopy(cause) };
  }

  switch (cause.code) {
    case 'INVALID_JSON':
      return { copy: message('import.notJson') };
    case 'SHEET_IMPORT_SCHEMA_UNSUPPORTED':
      return { copy: schemaCopy(cause.details) };
    case 'UNKNOWN_FIELD': {
      const field = cause.message.startsWith(UNKNOWN_FIELD_PREFIX)
        ? cause.message.slice(UNKNOWN_FIELD_PREFIX.length).trim()
        : '';
      return field === ''
        ? { copy: `${message('import.unknownField')}.` }
        : { copy: `${message('import.unknownField')}:`, field };
    }
    case 'INVALID_REQUEST':
      return { copy: message('import.invalidRequest') };
    case 'TEMPLATE_MISMATCH':
      return { copy: message('import.templateMismatch') };
    case 'SHEET_KIND_MISMATCH':
      return { copy: message('import.kindMismatch') };
    case 'SHEET_NAME_INVALID':
      return { copy: message('import.nameInvalid') };
    case 'SHEET_NAME_TOO_LONG':
      return { copy: message('import.nameTooLong') };
    case 'SHEET_LIMIT_REACHED':
      return { copy: message('import.limit'), limit: true };
    default:
      return { copy: failureCopy(cause) };
  }
}

export function importSizeLabel(bytes: number): string {
  if (bytes < 1024) {
    return `${bytes} B`;
  }

  const kib = bytes / 1024;

  if (kib < 1024) {
    return `${kib.toFixed(1)} KiB`;
  }

  return `${(kib / 1024).toFixed(1)} MiB`;
}
