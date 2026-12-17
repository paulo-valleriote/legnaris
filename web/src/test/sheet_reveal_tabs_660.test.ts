import { describe, expect, it } from 'vitest';
import { arrangementView, resolveArrangement } from '../engine/layout';
import { revealRow, rowTabIndex } from '../sheet/reveal_row';
import { revealThroughTabs } from '../sheet/sheet_view';
import { createViewStore } from '../sheet/view_store';
import { arrangeSections } from './layout_fixtures';

const sections = arrangeSections();
const view = arrangementView(sections, resolveArrangement(sections, undefined));

describe('rowTabIndex', () => {
  it('Edge: no declarations, no index', () => {
    expect(rowTabIndex(view, undefined, undefined).size).toBe(0);
    expect(rowTabIndex(view, [], undefined).size).toBe(0);
  });

  it('Happy path: each row takes the tab of its declared field', () => {
    const index = rowTabIndex(
      view,
      [
        { match: 'alpha.one', prefix: false, tab: 'first' },
        { match: 'beta.stats.str', prefix: false, tab: 'second' },
      ],
      undefined,
    );
    expect(index.get('alpha.one')).toBe('first');
    expect(index.get('beta.stats')).toBe('second');
    expect(index.get('alpha.three')).toBeUndefined();
  });

  it('Happy path: a mirrored field goes to its declared primary tab', () => {
    const index = rowTabIndex(
      view,
      [
        { match: 'alpha.two', prefix: false, tab: 'first' },
        { match: 'alpha.two', prefix: false, tab: 'second' },
      ],
      { 'alpha.two': 'second' },
    );
    expect(index.get('alpha.two')).toBe('second');
  });
});

describe('revealThroughTabs', () => {
  const tabOfRow = new Map([
    ['alpha.one', 'first'],
    ['beta.stats', 'second'],
  ]);

  function storeIn(active: string) {
    const store = createViewStore({
      sheetId: 'sheet-661',
      sectionKeys: ['alpha', 'beta'],
      storage: undefined,
      tabIds: ['first', 'second'],
    });
    store.selectTab(active);
    return store;
  }

  it('Happy path: a row in another tab switches to that tab', () => {
    const store = storeIn('first');
    revealThroughTabs(store, tabOfRow, 'beta', 'beta.stats');
    expect(store.getState().activeTab).toBe('second');
  });

  it('Edge: an unknown row keeps the active tab without error', () => {
    const store = storeIn('first');
    expect(() => revealThroughTabs(store, tabOfRow, 'ghost', 'ghost.row')).not.toThrow();
    expect(store.getState().activeTab).toBe('first');
  });

  it('Edge: a reveal with no row key keeps the active tab', () => {
    const store = storeIn('first');
    revealThroughTabs(store, tabOfRow, 'beta');
    expect(store.getState().activeTab).toBe('first');
  });

  it('Edge: without an index the tab does not change', () => {
    const store = storeIn('first');
    revealThroughTabs(store, undefined, 'beta', 'beta.stats');
    expect(store.getState().activeTab).toBe('first');
  });
});

describe('revealRow on the preset DOM', () => {
  it('Happy path: a preset row marked with its field path is found and focused', () => {
    Element.prototype.scrollIntoView = () => undefined;
    document.body.innerHTML =
      '<ul><li data-field-path="spellcasting.saveDC">Save DC</li><li data-field-path="spellcasting.attack">Attack</li></ul>';
    expect(revealRow('spellcasting.saveDC', document)).toBe(true);
    expect(document.activeElement?.textContent).toBe('Save DC');
    document.body.innerHTML = '';
    Reflect.deleteProperty(Element.prototype, 'scrollIntoView');
  });

  it('Happy path: a row inside a closed group opens the group', () => {
    Element.prototype.scrollIntoView = () => undefined;
    document.body.innerHTML =
      '<details><summary>Setup</summary><ul><li data-field-path="spellcasting.saveDC">Save DC</li></ul></details>';
    expect(revealRow('spellcasting.saveDC', document)).toBe(true);
    expect(document.querySelector('details')?.open).toBe(true);
    document.body.innerHTML = '';
    Reflect.deleteProperty(Element.prototype, 'scrollIntoView');
  });

  it('Edge: a row that no element carries returns false', () => {
    document.body.innerHTML = '<ul><li data-field-path="spellcasting.attack">Attack</li></ul>';
    expect(revealRow('spellcasting.saveDC', document)).toBe(false);
    document.body.innerHTML = '';
  });
});
