import { describe, expect, it } from 'vitest';
import {
  DEFAULT_VIEW,
  SCHEMA_VERSION,
  createViewStore,
  parseViewRecord,
  resolveActiveTab,
  serializeViewRecord,
  viewStorageKey,
} from '../sheet/view_store';
import { createMemoryViewStorage } from './view_storage';

const KEYS = ['identity', 'abilities'];
const TABS = ['overview', 'actions', 'magic'];
const SHEET = 'sheet-tab';
const KEY = viewStorageKey(SHEET);

function storeWith(seed: Record<string, string> = {}) {
  const storage = createMemoryViewStorage(seed);
  const store = createViewStore({ sheetId: SHEET, sectionKeys: KEYS, storage, tabIds: TABS });
  return { storage, store };
}

describe('the active tab record', () => {
  it('Happy path: the schema version is 2 and a fresh record starts on the default tab', () => {
    expect(SCHEMA_VERSION).toBe(2);
    expect(DEFAULT_VIEW.activeTab).toBeNull();
    expect(storeWith().store.getState().activeTab).toBeNull();
  });

  it('Happy path: selecting a tab is remembered per sheet and read back on the next open', () => {
    const { storage, store } = storeWith();

    store.selectTab('magic');
    const reopened = createViewStore({ sheetId: SHEET, sectionKeys: KEYS, storage, tabIds: TABS });

    expect(reopened.getState().activeTab).toBe('magic');
    expect(JSON.parse(storage.records.get(KEY) as string)).toMatchObject({
      v: 2,
      activeTab: 'magic',
    });
  });

  it('Edge: selecting an unknown tab changes and writes nothing', () => {
    const { storage, store } = storeWith();

    store.selectTab('bio');

    expect(store.getState().activeTab).toBeNull();
    expect(storage.records.has(KEY)).toBe(false);
  });

  it('Edge: selecting the tab already active returns the same state and writes nothing again', () => {
    const { storage, store } = storeWith();
    store.selectTab('actions');
    const before = store.getState();
    storage.records.delete(KEY);

    store.selectTab('actions');

    expect(store.getState()).toBe(before);
    expect(storage.records.has(KEY)).toBe(false);
  });

  it('Edge: selecting a tab does not change the collapsed Sections or the filter', () => {
    const { store } = storeWith();
    store.toggle('identity');
    store.setOnlyPinned(false);

    store.selectTab('overview');

    expect(store.getState().collapsed).toEqual(['identity']);
    expect(store.getState().onlyPinned).toBe(false);
  });

  it('Edge: with no tabs configured the store never selects one', () => {
    const store = createViewStore({ sheetId: SHEET, sectionKeys: KEYS, storage: undefined });

    store.selectTab('overview');

    expect(store.getState().activeTab).toBeNull();
  });

  it('Edge: a storage that throws on write keeps the selected tab in memory only', () => {
    const storage = createMemoryViewStorage({}, { throws: true });
    const store = createViewStore({ sheetId: SHEET, sectionKeys: KEYS, storage, tabIds: TABS });

    expect(() => store.selectTab('magic')).not.toThrow();
    expect(store.getState().activeTab).toBe('magic');
  });
});

describe('reading a remembered tab', () => {
  const known = new Set(KEYS);
  const tabs = new Set(TABS);

  it('Happy path: a known remembered tab is kept', () => {
    const raw = serializeViewRecord({ ...DEFAULT_VIEW, activeTab: 'magic' });

    expect(parseViewRecord(raw, known, tabs).activeTab).toBe('magic');
  });

  it('Edge: a remembered tab that no longer exists falls back to the default tab', () => {
    const raw = JSON.stringify({ v: 2, collapsed: [], activeTab: 'bio' });

    expect(parseViewRecord(raw, known, tabs).activeTab).toBeNull();
    expect(resolveActiveTab(parseViewRecord(raw, known, tabs), TABS, 'overview')).toBe('overview');
  });

  it('Edge: a tab id that is not a string falls back to the default tab', () => {
    const raw = JSON.stringify({ v: 2, activeTab: 7 });

    expect(parseViewRecord(raw, known, tabs).activeTab).toBeNull();
  });

  it('Edge: a remembered tab is ignored when no tabs are known', () => {
    const raw = JSON.stringify({ v: 2, activeTab: 'magic' });

    expect(parseViewRecord(raw, known).activeTab).toBeNull();
  });

  it('Happy path: a version 1 record migrates to the default tab and keeps its settings', () => {
    const raw = JSON.stringify({
      v: 1,
      collapsed: ['identity', 'gone'],
      onlyPinned: true,
      explainerSeen: true,
      settingsOpen: true,
    });

    expect(parseViewRecord(raw, known, tabs)).toEqual({
      collapsed: ['identity'],
      onlyPinned: true,
      explainerSeen: true,
      settingsOpen: true,
      activeTab: null,
    });
  });

  it('Edge: a version 1 record with an activeTab field does not select it', () => {
    const raw = JSON.stringify({ v: 1, activeTab: 'magic' });

    expect(parseViewRecord(raw, known, tabs).activeTab).toBeNull();
  });

  it('Error: a corrupted record falls back to the default view and raises nothing', () => {
    expect(() => parseViewRecord('{"v":2,"activeTab":', known, tabs)).not.toThrow();
    expect(parseViewRecord('{"v":2,"activeTab":', known, tabs)).toEqual(DEFAULT_VIEW);
  });

  it('Error: a record of another schema version falls back to the default view', () => {
    const raw = JSON.stringify({ v: 9, activeTab: 'magic', collapsed: ['identity'] });

    expect(parseViewRecord(raw, known, tabs)).toEqual(DEFAULT_VIEW);
  });

  it('Edge: a storage that holds a version 1 record opens the sheet on the default tab', () => {
    const storage = createMemoryViewStorage({
      [KEY]: JSON.stringify({ v: 1, collapsed: ['abilities'] }),
    });
    const store = createViewStore({ sheetId: SHEET, sectionKeys: KEYS, storage, tabIds: TABS });

    expect(store.getState().activeTab).toBeNull();
    expect(store.getState().collapsed).toEqual(['abilities']);
  });
});

describe('resolveActiveTab', () => {
  it('Happy path: returns the selected tab when it exists', () => {
    expect(resolveActiveTab({ ...DEFAULT_VIEW, activeTab: 'magic' }, TABS, 'overview')).toBe(
      'magic',
    );
  });

  it('Edge: returns the default tab when nothing is selected', () => {
    expect(resolveActiveTab(DEFAULT_VIEW, TABS, 'overview')).toBe('overview');
  });

  it('Edge: returns the default tab when the selected tab is not in the list', () => {
    expect(resolveActiveTab({ ...DEFAULT_VIEW, activeTab: 'bio' }, TABS, 'overview')).toBe(
      'overview',
    );
  });
});
