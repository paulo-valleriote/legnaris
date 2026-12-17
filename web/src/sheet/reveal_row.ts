import { rowFieldPaths, rowKey, sectionKeyOfRow } from '../engine/field_grouping';
import type { ArrangedSection } from '../engine/layout';
import type { FieldTabDeclaration } from './preset/compose/piece_paths';
import { primaryTabOf } from './preset/compose/piece_paths';
import { markForPaths } from './sheet_edit';
import type { PreviewMarks } from './sheet_edit';

export interface RevealView {
  reveal(sectionKey: string, rowKey?: string): void;
  showAll(): void;
}

export function rowTabIndex(
  view: readonly ArrangedSection[],
  declarations: readonly FieldTabDeclaration[] | undefined,
  primaries: Readonly<Record<string, string>> | undefined,
): ReadonlyMap<string, string> {
  const index = new Map<string, string>();
  if (declarations === undefined) {
    return index;
  }
  for (const entry of view) {
    for (const { row } of entry.rows) {
      for (const path of rowFieldPaths(row)) {
        const tab = primaryTabOf(declarations, primaries, path);
        if (tab !== undefined) {
          index.set(rowKey(row), tab);
          break;
        }
      }
    }
  }
  return index;
}

export const REVEALED_ATTRIBUTE = 'data-revealed';

export const MARK_ATTRIBUTE = 'data-mark';

function rowElements(root: ParentNode): HTMLElement[] {
  return Array.from(root.querySelectorAll<HTMLElement>('[data-row-key]'));
}

function prefersReducedMotion(): boolean {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

function openEnclosingDetails(element: HTMLElement): void {
  for (let node = element.parentElement; node !== null; node = node.parentElement) {
    if (node instanceof HTMLDetailsElement) {
      node.open = true;
    }
  }
}

function findRowElement(root: ParentNode, key: string): HTMLElement | undefined {
  const byKey = rowElements(root).find((candidate) => candidate.dataset.rowKey === key);
  if (byKey !== undefined) {
    return byKey;
  }
  return Array.from(root.querySelectorAll<HTMLElement>('[data-field-path]')).find((candidate) =>
    (candidate.dataset.fieldPath ?? '').split(' ').includes(key),
  );
}

export function firstRecalculatedRowKey(root: ParentNode = document): string | undefined {
  for (const row of rowElements(root)) {
    if (row.querySelector(`[${MARK_ATTRIBUTE}="recalculated"]`) !== null) {
      return row.dataset.rowKey;
    }
  }
  return undefined;
}

export function firstRecalculatedRowKeyByTab(
  view: readonly ArrangedSection[],
  marks: PreviewMarks | undefined,
  tabOfRow: ReadonlyMap<string, string>,
  tabIds: readonly string[],
): string | undefined {
  for (const tabId of tabIds) {
    for (const entry of view) {
      for (const { row } of entry.rows) {
        if (
          tabOfRow.get(rowKey(row)) === tabId &&
          markForPaths(marks, rowFieldPaths(row)) === 'recalculated'
        ) {
          return rowKey(row);
        }
      }
    }
  }
  return undefined;
}

export function revealFirstRecalculated(
  root: ParentNode = document,
  view?: RevealView,
  keyOf: () => string | undefined = () => firstRecalculatedRowKey(root),
): boolean {
  view?.showAll();
  const key = keyOf();
  return key !== undefined && revealRow(key, root, view);
}

export function revealRow(rowKey: string, root: ParentNode = document, view?: RevealView): boolean {
  view?.reveal(sectionKeyOfRow(rowKey), rowKey);
  const row = findRowElement(root, rowKey);
  if (row === undefined) {
    return false;
  }
  openEnclosingDetails(row);

  for (const previous of root.querySelectorAll<HTMLElement>(`[${REVEALED_ATTRIBUTE}]`)) {
    previous.removeAttribute(REVEALED_ATTRIBUTE);
  }

  const hadTabIndex = row.hasAttribute('tabindex');
  if (!hadTabIndex) {
    row.setAttribute('tabindex', '-1');
  }
  row.setAttribute(REVEALED_ATTRIBUTE, '');
  row.addEventListener(
    'blur',
    () => {
      row.removeAttribute(REVEALED_ATTRIBUTE);
      if (!hadTabIndex) {
        row.removeAttribute('tabindex');
      }
    },
    { once: true },
  );

  row.scrollIntoView({
    block: 'center',
    behavior: prefersReducedMotion() ? 'auto' : 'smooth',
  });
  row.focus({ preventScroll: true });
  return true;
}

const SECTION_CONTROL_SELECTOR = '.lg-section__toggle, .lg-arrange-handle';

export function revealSection(
  sectionKey: string,
  root: ParentNode = document,
  view?: RevealView,
): boolean {
  view?.reveal(sectionKey);
  const section = Array.from(root.querySelectorAll<HTMLElement>('[data-section-key]')).find(
    (candidate) => candidate.dataset.sectionKey === sectionKey,
  );
  if (section === undefined) {
    return false;
  }
  section.scrollIntoView({ block: 'start' });
  section.querySelector<HTMLElement>(SECTION_CONTROL_SELECTOR)?.focus({ preventScroll: true });
  return true;
}

const SCROLL_REGION_SELECTOR = '.lg-content';

export function revealTop(root: ParentNode = document): void {
  const behavior = prefersReducedMotion() ? 'auto' : 'smooth';
  const region = root.querySelector<HTMLElement>(SCROLL_REGION_SELECTOR);
  const regionScrolls =
    region !== null && /^(auto|scroll)$/.test(getComputedStyle(region).overflowY);
  if (region !== null && regionScrolls && typeof region.scrollTo === 'function') {
    region.scrollTo({ top: 0, behavior });
    return;
  }
  if (typeof window.scrollTo === 'function') {
    window.scrollTo({ top: 0, behavior });
  }
}
