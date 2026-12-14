import type { FieldSchema } from '../api/models/template';
import { messageWith } from '../l10n/strings';

export interface FieldBounds {
  readonly min?: number;
  readonly max?: number;
  readonly integer?: boolean;
  readonly allowed?: readonly number[];
}

export type BoundsViolation =
  | { readonly kind: 'integer' }
  | { readonly kind: 'min'; readonly min: number }
  | { readonly kind: 'max'; readonly max: number }
  | { readonly kind: 'allowed'; readonly allowed: readonly number[] };

export function fieldBounds(schema: FieldSchema | undefined): FieldBounds | undefined {
  if (schema === undefined) {
    return undefined;
  }
  const hasAllowed = schema.allowed !== undefined && schema.allowed.length > 0;
  if (
    schema.min === undefined &&
    schema.max === undefined &&
    schema.integer !== true &&
    !hasAllowed
  ) {
    return undefined;
  }
  return {
    min: schema.min,
    max: schema.max,
    integer: schema.integer,
    allowed: hasAllowed ? schema.allowed : undefined,
  };
}

export function boundsViolation(
  value: unknown,
  bounds: FieldBounds | undefined,
): BoundsViolation | undefined {
  if (bounds === undefined || typeof value !== 'number' || !Number.isFinite(value)) {
    return undefined;
  }
  if (bounds.integer === true && !Number.isInteger(value)) {
    return { kind: 'integer' };
  }
  if (bounds.min !== undefined && value < bounds.min) {
    return { kind: 'min', min: bounds.min };
  }
  if (bounds.max !== undefined && value > bounds.max) {
    return { kind: 'max', max: bounds.max };
  }
  if (bounds.allowed !== undefined && !bounds.allowed.includes(value)) {
    return { kind: 'allowed', allowed: bounds.allowed };
  }
  return undefined;
}

function listCopy(values: readonly number[]): string {
  const parts = values.map(String);
  if (parts.length <= 1) {
    return parts.join('');
  }
  return `${parts.slice(0, -1).join(', ')} or ${parts[parts.length - 1]}`;
}

export function boundsCopy(label: string, bounds: FieldBounds, violation: BoundsViolation): string {
  if (violation.kind === 'integer') {
    return messageWith('sheet.bounds.integer', { label });
  }
  if (violation.kind === 'allowed') {
    return messageWith('sheet.bounds.allowed', { label, allowed: listCopy(violation.allowed) });
  }
  if (violation.kind === 'min' && bounds.max !== undefined) {
    return messageWith('sheet.bounds.between', {
      label,
      min: bounds.min ?? violation.min,
      max: bounds.max,
    });
  }
  if (violation.kind === 'max' && bounds.min !== undefined) {
    return messageWith('sheet.bounds.between', { label, min: bounds.min, max: violation.max });
  }
  if (violation.kind === 'min') {
    return messageWith('sheet.bounds.min', { label, min: violation.min });
  }
  return messageWith('sheet.bounds.max', { label, max: violation.max });
}
