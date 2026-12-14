import { describe, expect, it } from 'vitest';
import { fitFloorOffset, floorOffset } from '../sheet/dice_panel';

describe('fitFloorOffset keeps the dice panel inside the viewport', () => {
  it('Happy path: leaves the offset alone when the panel fits above the floor', () => {
    expect(fitFloorOffset(90, 839, 321)).toBe(90);
  });

  it('Happy path: a short floor keeps the zero offset', () => {
    expect(fitFloorOffset(0, 839, 321)).toBe(0);
  });

  it('Edge: a floor high on the screen is clamped so the panel top keeps a 16 px edge', () => {
    const offset = fitFloorOffset(800, 839, 321);
    expect(offset).toBe(839 - 321 - 32);
    expect(839 - offset - 16 - 321).toBe(16);
  });

  it('Edge: a panel taller than the viewport yields a zero offset, never a negative one', () => {
    expect(fitFloorOffset(500, 320, 400)).toBe(0);
  });

  it('Edge: a zero-height panel (not yet laid out) clamps to the viewport minus two edges', () => {
    expect(fitFloorOffset(900, 839, 0)).toBe(839 - 32);
  });

  it('Error: a non-finite floor top is treated as no floor', () => {
    expect(floorOffset(839, Number.NaN)).toBe(0);
    expect(fitFloorOffset(floorOffset(839, Number.NaN), 839, 321)).toBe(0);
  });
});
