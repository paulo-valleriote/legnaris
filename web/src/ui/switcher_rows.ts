export interface SwitcherRow {
  readonly id: string;
  readonly label: string;
  readonly detail?: string;
  readonly href: string;
  readonly current: boolean;
}

export interface SwitcherGroup {
  readonly id: string;
  readonly title: string;
  readonly rows: readonly SwitcherRow[];
}

export function foldForSearch(text: string): string {
  return text
    .normalize('NFD')
    .replace(/\p{M}+/gu, '')
    .toLowerCase();
}

function rowMatches(row: SwitcherRow, needle: string): boolean {
  if (foldForSearch(row.label).includes(needle)) {
    return true;
  }
  return row.detail !== undefined && foldForSearch(row.detail).includes(needle);
}

export function filterGroups(
  groups: readonly SwitcherGroup[],
  query: string,
): readonly SwitcherGroup[] {
  const needle = foldForSearch(query.trim());
  return groups
    .map((group) => ({
      ...group,
      rows: needle === '' ? group.rows : group.rows.filter((row) => rowMatches(row, needle)),
    }))
    .filter((group) => group.rows.length > 0);
}

export function flattenRows(groups: readonly SwitcherGroup[]): readonly SwitcherRow[] {
  return groups.flatMap((group) => group.rows);
}

export function nextIndex(current: number, length: number, key: string): number {
  switch (key) {
    case 'ArrowDown':
      return current < 0 ? 0 : (current + 1) % length;
    case 'ArrowUp':
      return current <= 0 ? length - 1 : current - 1;
    case 'Home':
      return 0;
    case 'End':
      return length - 1;
    default:
      return current;
  }
}
