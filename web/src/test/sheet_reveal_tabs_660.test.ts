import { describe, expect, it } from 'vitest';
import { revealThroughTabs } from '../sheet/sheet_view';
import { createViewStore } from '../sheet/view_store';
import { tabOfSections } from '../sheet/reveal_row';
import type { PresetTab } from '../sheet/preset/types';

const TABS: readonly PresetTab[] = [
  {
    id: 'overview',
    label: 'sheet.tabs.overview',
    blocks: [{ columns: [['vitals'], ['conditions']] }],
  },
  {
    id: 'magic',
    label: 'sheet.tabs.magic',
    blocks: [{ sections: ['spellSlots', 'spells'] }],
  },
];

function storeFor(activeTab?: string) {
  const store = createViewStore({
    sheetId: 'sheet-660',
    sectionKeys: ['vitals', 'conditions', 'spellSlots', 'spells'],
    storage: undefined,
    tabIds: ['overview', 'magic'],
  });
  if (activeTab !== undefined) {
    store.selectTab(activeTab);
  }
  return store;
}

describe('tabOfSections', () => {
  it.each([
    ['section in the first tab', 'vitals', 'overview'],
    ['section in a column of a later tab', 'conditions', 'overview'],
    ['section in a block of a later tab', 'spells', 'magic'],
    ['section in no tab', 'ghost', undefined],
  ])('Happy path: maps %s', (_label, key, expected) => {
    expect(tabOfSections(TABS).get(key)).toBe(expected);
  });

  it('Edge: an empty tab list gives an empty index', () => {
    expect(tabOfSections([]).size).toBe(0);
  });
});

describe('revealThroughTabs', () => {
  it('Happy path: switches to the tab that holds the target section', () => {
    const store = storeFor('overview');
    revealThroughTabs(store, tabOfSections(TABS), 'spells');
    expect(store.getState().activeTab).toBe('magic');
  });

  it('Happy path: keeps the tab when the target is already in the active tab', () => {
    const store = storeFor('overview');
    revealThroughTabs(store, tabOfSections(TABS), 'vitals');
    expect(store.getState().activeTab).toBe('overview');
  });

  it('Edge: a section in no tab reveals without a tab change and without error', () => {
    const store = storeFor('overview');
    expect(() => revealThroughTabs(store, tabOfSections(TABS), 'ghost')).not.toThrow();
    expect(store.getState().activeTab).toBe('overview');
  });

  it('Edge: without a tab index the reveal only changes the section state', () => {
    const store = storeFor('overview');
    revealThroughTabs(store, undefined, 'spells');
    expect(store.getState().activeTab).toBe('overview');
  });

  it('Edge: a tab switch by reveal does not change the reveal state of other sections', () => {
    const store = storeFor('overview');
    revealThroughTabs(store, tabOfSections(TABS), 'spells');
    expect(store.getState().collapsed).toEqual([]);
  });
});
