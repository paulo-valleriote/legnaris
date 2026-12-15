import { describe, expect, it } from 'vitest';
import { valueOverflowsControl } from '../engine/numeric_fit';

const CONTROL = { paddingWidth: 24, chromeWidth: 160 };

describe('a numeric field with steppers stacks only when its value does not fit', () => {
  it('Happy path: a short value fits on the label row when the control is wide enough', () => {
    expect(valueOverflowsControl({ ...CONTROL, valueWidth: 12, controlWidth: 220 })).toBe(false);
  });

  it('Edge: a value that exactly fills the control still fits', () => {
    expect(valueOverflowsControl({ ...CONTROL, valueWidth: 36, controlWidth: 220 })).toBe(false);
  });

  it('Edge: one pixel more than the control overflows and stacks', () => {
    expect(valueOverflowsControl({ ...CONTROL, valueWidth: 37, controlWidth: 220 })).toBe(true);
  });

  it('Error: a control too narrow for the buttons alone stacks any value', () => {
    expect(valueOverflowsControl({ ...CONTROL, valueWidth: 0, controlWidth: 150 })).toBe(true);
  });

  it('Edge: an empty value in a zero-width control still stacks, because the buttons need room', () => {
    expect(valueOverflowsControl({ ...CONTROL, valueWidth: 0, controlWidth: 0 })).toBe(true);
  });
});
