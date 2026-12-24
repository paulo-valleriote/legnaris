import { drift, isPlainObject, optionalString, requireString } from '../parse';
import { SHEET_KINDS } from './plan';
import type { SheetKind } from './plan';

export const GENERATION_STATUSES = [
  'queued',
  'running',
  'succeeded',
  'failed',
  'accepted',
] as const;

export type GenerationStatus = (typeof GENERATION_STATUSES)[number];

export interface Generation {
  readonly id: string;
  readonly status: GenerationStatus;
  readonly kind: SheetKind;
  readonly templateId: string;
  readonly values: Record<string, unknown> | undefined;
  readonly errorCode: string | undefined;
  readonly suggestedName: string | undefined;
  readonly concept: string | undefined;
  readonly createdAt: Date | undefined;
  readonly finishedAt: Date | undefined;
  readonly sheetId: string | undefined;
  readonly partyLevel: number | undefined;
  readonly threat: string | undefined;
}

export interface AcceptedGeneration {
  readonly sheetId: string;
}

function isGenerationStatus(value: string): value is GenerationStatus {
  return (GENERATION_STATUSES as readonly string[]).includes(value);
}

function decodeKind(source: Record<string, unknown>): SheetKind {
  const value = requireString(source, 'kind');
  const match = SHEET_KINDS.find((kind) => kind === value);
  if (match === undefined) {
    throw drift('generation "kind" is not a known value');
  }
  return match;
}

function decodeValues(source: Record<string, unknown>): Record<string, unknown> | undefined {
  const values = source['values'];
  if (values === undefined || values === null) {
    return undefined;
  }
  if (!isPlainObject(values)) {
    throw drift('generation values are not an object');
  }
  return values;
}

function decodeSuggestedName(source: Record<string, unknown>): string | undefined {
  const name = optionalString(source, 'suggested_name');
  if (name === undefined || name.trim() === '') {
    return undefined;
  }
  return name;
}

function decodeConcept(source: Record<string, unknown>): string | undefined {
  const concept = source['concept'];
  if (concept === undefined || concept === null) {
    return undefined;
  }
  if (typeof concept !== 'string') {
    throw drift('generation concept is not a string');
  }
  return concept;
}

function decodeCreatedAt(source: Record<string, unknown>): Date | undefined {
  const raw = optionalString(source, 'created_at');
  if (raw === undefined) {
    return undefined;
  }
  const time = Date.parse(raw);
  return Number.isNaN(time) ? undefined : new Date(time);
}

function decodeFinishedAt(source: Record<string, unknown>): Date | undefined {
  const raw = optionalString(source, 'finished_at');
  if (raw === undefined) {
    return undefined;
  }
  const time = Date.parse(raw);
  return Number.isNaN(time) ? undefined : new Date(time);
}

function decodePartyLevel(source: Record<string, unknown>): number | undefined {
  const level = source['party_level'];
  if (level === undefined || level === null) {
    return undefined;
  }
  if (typeof level !== 'number' || !Number.isInteger(level)) {
    throw drift('generation party_level is not an integer');
  }
  return level;
}

export function parseGeneration(data: unknown): Generation {
  if (!isPlainObject(data)) {
    throw drift('generation payload is not an object');
  }
  const status = requireString(data, 'status');
  if (!isGenerationStatus(status)) {
    throw drift(`generation status "${status}" is unknown`);
  }

  return {
    id: requireString(data, 'id'),
    status,
    kind: decodeKind(data),
    templateId: requireString(data, 'template_id'),
    values: decodeValues(data),
    errorCode: optionalString(data, 'error_code'),
    suggestedName: decodeSuggestedName(data),
    concept: decodeConcept(data),
    createdAt: decodeCreatedAt(data),
    finishedAt: decodeFinishedAt(data),
    sheetId: optionalString(data, 'sheet_id'),
    partyLevel: decodePartyLevel(data),
    threat: optionalString(data, 'threat'),
  };
}

export function parseAcceptedGeneration(data: unknown): AcceptedGeneration {
  if (!isPlainObject(data)) {
    throw drift('accept payload is not an object');
  }
  return { sheetId: requireString(data, 'sheet_id') };
}

export function parseCreatedGenerationId(data: unknown): string {
  if (!isPlainObject(data)) {
    throw drift('create generation payload is not an object');
  }
  return requireString(data, 'id');
}
