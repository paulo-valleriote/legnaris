import { describe, expect, it } from 'vitest';
import type { SwitcherGroup } from '../ui/switcher_rows';
import { filterGroups, flattenRows, foldForSearch, nextIndex } from '../ui/switcher_rows';

const groups: SwitcherGroup[] = [
  {
    id: 'character',
    title: 'Characters',
    rows: [
      { id: 'a', label: 'Aelindra', detail: 'Elf ranger', href: '/sheets/a', current: true },
      { id: 'b', label: '\u00c9owyn', href: '/sheets/b', current: false },
    ],
  },
  {
    id: 'npc',
    title: 'NPCs',
    rows: [{ id: 'c', label: 'Goblin', detail: 'CR 1/4', href: '/sheets/c', current: false }],
  },
];

describe('switcher rows: search', () => {
  it('Happy path: an empty or blank query keeps every group and row in order', () => {
    expect(filterGroups(groups, '')).toEqual(groups);
    expect(filterGroups(groups, '   ')).toEqual(groups);
  });

  it('Happy path: the query matches the label and the detail, ignoring case and accents', () => {
    expect(flattenRows(filterGroups(groups, 'EOWYN')).map((row) => row.id)).toEqual(['b']);
    expect(flattenRows(filterGroups(groups, 'eowyn')).map((row) => row.id)).toEqual(['b']);
    expect(flattenRows(filterGroups(groups, 'cr 1/4')).map((row) => row.id)).toEqual(['c']);
    expect(flattenRows(filterGroups(groups, '  elf  ')).map((row) => row.id)).toEqual(['a']);
  });

  it('Edge: a group with no matching row is dropped, so no empty heading shows', () => {
    const matched = filterGroups(groups, 'goblin');
    expect(matched.map((group) => group.id)).toEqual(['npc']);
  });

  it('Edge: a query that matches nothing returns no groups', () => {
    expect(filterGroups(groups, 'zzz')).toEqual([]);
  });

  it('Edge: an accented query folds to the same key as the plain name', () => {
    expect(foldForSearch('\u00c9owyn')).toBe('eowyn');
    expect(foldForSearch('\u00d1and\u00fa')).toBe('nandu');
  });

  it('Edge: a group with no rows at all is dropped, and an empty list stays empty', () => {
    expect(filterGroups([{ id: 'x', title: 'X', rows: [] }], '')).toEqual([]);
    expect(flattenRows([])).toEqual([]);
  });
});

describe('switcher rows: keyboard index', () => {
  it('Happy path: ArrowDown and ArrowUp step through the rows and wrap at the ends', () => {
    expect(nextIndex(0, 3, 'ArrowDown')).toBe(1);
    expect(nextIndex(2, 3, 'ArrowDown')).toBe(0);
    expect(nextIndex(0, 3, 'ArrowUp')).toBe(2);
    expect(nextIndex(2, 3, 'ArrowUp')).toBe(1);
  });

  it('Edge: with no active row yet, ArrowDown starts at the first row', () => {
    expect(nextIndex(-1, 3, 'ArrowDown')).toBe(0);
  });

  it('Edge: Home and End jump to the first and last row', () => {
    expect(nextIndex(1, 5, 'Home')).toBe(0);
    expect(nextIndex(1, 5, 'End')).toBe(4);
  });

  it('Edge: an empty list and an unknown key keep the index', () => {
    expect(nextIndex(-1, 0, 'ArrowDown')).toBe(0);
    expect(nextIndex(2, 3, 'a')).toBe(2);
  });
});
