import { describe, expect, it } from 'vitest';
import { pendingCardFloor, reservedBottomSpace } from '../sheet/preset/pending_card';

describe('the space reserved under the Play pending card', () => {
  it('Happy path: the card height and its inset above the viewport edge add up', () => {
    expect(reservedBottomSpace(120, 80)).toBe(212);
  });

  it('Edge: a card resting on the edge reserves only its own height', () => {
    expect(reservedBottomSpace(96, 0)).toBe(108);
  });

  it('Edge: a missing, negative or unbounded measurement reserves nothing', () => {
    expect(reservedBottomSpace(Number.NaN, Number.NaN)).toBe(12);
    expect(reservedBottomSpace(-10, -5)).toBe(12);
    expect(reservedBottomSpace(Number.POSITIVE_INFINITY, 80)).toBe(92);
  });

  it('Happy path: the floor under the phone chat button is the card height plus its inset', () => {
    expect(pendingCardFloor(120, 80)).toBe(200);
  });

  it('Edge: the floor drops the extra slack and clamps a missing measurement', () => {
    expect(pendingCardFloor(96, 0)).toBe(96);
    expect(pendingCardFloor(Number.NaN, Number.NaN)).toBe(0);
    expect(pendingCardFloor(-10, -5)).toBe(0);
    expect(pendingCardFloor(Number.POSITIVE_INFINITY, 80)).toBe(80);
  });
});
