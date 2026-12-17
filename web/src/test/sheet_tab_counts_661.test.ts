import { describe, expect, it } from 'vitest';
import { arrangementView, resolveArrangement } from '../engine/layout';
import { recalculatedRowCountByTab } from '../sheet/preview_summary';
import { firstRecalculatedRowKeyByTab } from '../sheet/reveal_row';
import type { PreviewMarks } from '../sheet/sheet_edit';
import { arrangeSections } from './layout_fixtures';

const sections = arrangeSections();
const view = arrangementView(sections, resolveArrangement(sections, undefined));
const tabOfRow = new Map([
  ['alpha.one', 'first'],
  ['alpha.two', 'first'],
  ['beta.stats', 'second'],
]);

function marks(modified: string[], recalculated: string[]): PreviewMarks {
  return { modified: new Set(modified), recalculated: new Set(recalculated) };
}

describe('recalculatedRowCountByTab', () => {
  it('Edge: no marks, no counts', () => {
    expect(recalculatedRowCountByTab(view, undefined, tabOfRow).size).toBe(0);
  });

  it('Happy path: counts recalculated rows per tab', () => {
    const counts = recalculatedRowCountByTab(
      view,
      marks([], ['alpha.two', 'beta.stats.str']),
      tabOfRow,
    );
    expect([...counts]).toEqual([
      ['first', 1],
      ['second', 1],
    ]);
  });

  it('Edge: a modified row is not counted as recalculated', () => {
    const counts = recalculatedRowCountByTab(view, marks(['alpha.one'], ['alpha.one']), tabOfRow);
    expect(counts.get('first')).toBeUndefined();
  });

  it('Edge: a row with no tab is not counted', () => {
    const counts = recalculatedRowCountByTab(view, marks([], ['alpha.three']), tabOfRow);
    expect(counts.size).toBe(0);
  });

  it('Error: a path naming no drawn row counts nowhere', () => {
    const counts = recalculatedRowCountByTab(view, marks([], ['ghost.path']), tabOfRow);
    expect(counts.size).toBe(0);
  });
});

describe('firstRecalculatedRowKeyByTab', () => {
  const recalculated = marks([], ['alpha.two', 'beta.stats.str']);

  it('Happy path: the first recalculated row follows tab order, not section order', () => {
    expect(firstRecalculatedRowKeyByTab(view, recalculated, tabOfRow, ['second', 'first'])).toBe(
      'beta.stats',
    );
    expect(firstRecalculatedRowKeyByTab(view, recalculated, tabOfRow, ['first', 'second'])).toBe(
      'alpha.two',
    );
  });

  it('Edge: no marks or no tabs gives no key', () => {
    expect(firstRecalculatedRowKeyByTab(view, undefined, tabOfRow, ['first'])).toBeUndefined();
    expect(firstRecalculatedRowKeyByTab(view, recalculated, tabOfRow, [])).toBeUndefined();
  });

  it('Edge: an unknown tab id is skipped without error', () => {
    expect(firstRecalculatedRowKeyByTab(view, recalculated, tabOfRow, ['ghost', 'second'])).toBe(
      'beta.stats',
    );
  });
});
