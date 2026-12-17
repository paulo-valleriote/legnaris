import { describe, expect, it } from 'vitest';
import { arrangementView, resolveArrangement } from '../engine/layout';
import { markedRowCounts } from '../sheet/preview_summary';
import { arrangeSections } from './layout_fixtures';

const sections = arrangeSections();

describe('markedRowCounts', () => {
  const view = arrangementView(sections, resolveArrangement(sections, undefined));

  it('Edge: no marks, no counts', () => {
    expect(markedRowCounts(view, undefined).size).toBe(0);
  });

  it('Edge: only Sections with a marked Row appear, once per Row', () => {
    const counts = markedRowCounts(view, {
      modified: new Set(['alpha.one']),
      recalculated: new Set(['alpha.one', 'alpha.two', 'beta.stats.str']),
    } as never);

    expect([...counts]).toEqual([
      ['alpha', 2],
      ['beta', 1],
    ]);
  });

  it('Edge: a path naming no drawn Row counts nowhere', () => {
    const counts = markedRowCounts(view, {
      modified: new Set(['ghost.path']),
      recalculated: new Set(),
    } as never);

    expect(counts.size).toBe(0);
  });
});
