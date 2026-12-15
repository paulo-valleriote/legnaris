import { describe, expect, it } from 'vitest';
import type { FieldSchema } from '../api/models/template';
import { boundsCopy, boundsViolation, fieldBounds } from '../sheet/field_bounds';

function schema(overrides: Partial<FieldSchema>): FieldSchema {
  return {
    type: 'number',
    label: 'Level',
    isEditable: true,
    defaultValue: 1,
    ...overrides,
  };
}

describe('the field bounds', () => {
  it('Happy path: a declared range yields its bounds', () => {
    expect(fieldBounds(schema({ min: 1, max: 20 }))).toEqual({ min: 1, max: 20 });
    expect(fieldBounds(schema({ min: 0 }))).toEqual({ min: 0, max: undefined });
    expect(fieldBounds(schema({}))).toBeUndefined();
  });

  it('Edge: values below the minimum and above the maximum are violations', () => {
    expect(boundsViolation(0, { min: 1, max: 20 })).toEqual({ kind: 'min', min: 1 });
    expect(boundsViolation(21, { min: 1, max: 20 })).toEqual({ kind: 'max', max: 20 });
    expect(boundsViolation(20, { min: 1, max: 20 })).toBeUndefined();
    expect(boundsViolation(-10, { min: -10, max: 10 })).toBeUndefined();
    expect(boundsViolation(undefined, { min: 1, max: 20 })).toBeUndefined();
    expect(boundsViolation(5, undefined)).toBeUndefined();
  });

  it('Happy path: the copy names the field and its limits', () => {
    expect(boundsCopy('Level', { min: 1, max: 20 }, { kind: 'min', min: 1 })).toBe(
      'Level must be between 1 and 20.',
    );
    expect(boundsCopy('Gold', { min: 0 }, { kind: 'min', min: 0 })).toBe(
      'Gold must be at least 0.',
    );
    expect(boundsCopy('Level', { max: 20 }, { kind: 'max', max: 20 })).toBe(
      'Level must be at most 20.',
    );
  });

  it('Edge: a non-integer is a violation when the field is a whole number', () => {
    const whole = { integer: true, min: 1, max: 20 };
    expect(boundsViolation(1.5, whole)).toEqual({ kind: 'integer' });
    expect(boundsViolation(20, whole)).toBeUndefined();
    expect(boundsCopy('Level', whole, { kind: 'integer' })).toBe('Level must be a whole number.');
  });

  it('Edge: a value outside the allowed list is a violation, and the copy lists the sizes', () => {
    const size = { integer: true, allowed: [6, 8, 10, 12], min: 6, max: 12 };
    expect(boundsViolation(7, size)).toEqual({ kind: 'allowed', allowed: [6, 8, 10, 12] });
    expect(boundsViolation(10, size)).toBeUndefined();
    expect(boundsCopy('Hit Die size', size, { kind: 'allowed', allowed: [6, 8, 10, 12] })).toBe(
      'Hit Die size must be one of 6, 8, 10 or 12.',
    );
  });

  it('Edge: an empty allowed list and a bare schema declare no bounds', () => {
    expect(fieldBounds(schema({ allowed: [] }))).toBeUndefined();
    expect(fieldBounds(schema({ integer: false }))).toBeUndefined();
  });
});
