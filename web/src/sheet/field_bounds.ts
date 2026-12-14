import type { FieldSchema } from '../api/models/template';
import { messageWith } from '../l10n/strings';

export interface FieldBounds {
  readonly min?: number;
  readonly max?: number;
}

export type BoundsViolation =
  { readonly kind: 'min'; readonly min: number } | { readonly kind: 'max'; readonly max: number };

export function fieldBounds(schema: FieldSchema | undefined): FieldBounds | undefined {
  if (schema === undefined) {
    return undefined;
  }
  if (schema.min === undefined && schema.max === undefined) {
    return undefined;
  }
  return { min: schema.min, max: schema.max };
}

export function boundsViolation(
  value: unknown,
  bounds: FieldBounds | undefined,
): BoundsViolation | undefined {
  if (bounds === undefined || typeof value !== 'number' || !Number.isFinite(value)) {
    return undefined;
  }
  if (bounds.min !== undefined && value < bounds.min) {
    return { kind: 'min', min: bounds.min };
  }
  if (bounds.max !== undefined && value > bounds.max) {
    return { kind: 'max', max: bounds.max };
  }
  return undefined;
}

export function boundsCopy(label: string, bounds: FieldBounds, violation: BoundsViolation): string {
  if (bounds.min !== undefined && bounds.max !== undefined) {
    return messageWith('sheet.bounds.between', { label, min: bounds.min, max: bounds.max });
  }
  if (violation.kind === 'min') {
    return messageWith('sheet.bounds.min', { label, min: violation.min });
  }
  return messageWith('sheet.bounds.max', { label, max: violation.max });
}
