import { describe, expect, it } from 'vitest';
import { floorOffset, placePanelBeside } from '../sheet/dice_panel';

describe('placePanelBeside keeps the dice panel clear of the pending bar', () => {
  it('Happy path: with no bar the panel sits at the top edge with the viewport room', () => {
    expect(placePanelBeside(839, undefined)).toEqual({
      side: 'above',
      room: 839 - 32,
      offset: 0,
      top: 16,
    });
  });

  it('Happy path: a bar low on the screen keeps the panel above it, bottom 16 px clear', () => {
    const placement = placePanelBeside(839, { top: 700, bottom: 754 });
    expect(placement.side).toBe('above');
    expect(placement.room).toBe(700 - 32);
    expect(placement.offset).toBe(floorOffset(839, 700));
  });

  it('Edge: a bar stuck at the top leaves the panel below it, with the room under the bar', () => {
    const placement = placePanelBeside(839, { top: 0, bottom: 54 });
    expect(placement.side).toBe('below');
    expect(placement.top).toBe(54 + 16);
    expect(placement.room).toBe(839 - 54 - 32);
  });

  it('Edge: a tall bar from mid-screen picks the side with more room, never overlapping', () => {
    const above = placePanelBeside(839, { top: 212, bottom: 839 });
    expect(above.side).toBe('above');
    expect(above.room).toBe(212 - 32);
    const below = placePanelBeside(839, { top: 100, bottom: 500 });
    expect(below.side).toBe('below');
    expect(below.top).toBe(516);
  });

  it('Edge: a bar that leaves no room on either side yields a non-negative room', () => {
    const placement = placePanelBeside(839, { top: 10, bottom: 830 });
    expect(placement.room).toBe(0);
  });

  it('Error: a non-finite bar edge is treated as no bar', () => {
    expect(placePanelBeside(839, { top: Number.NaN, bottom: 54 }).side).toBe('above');
  });
});
