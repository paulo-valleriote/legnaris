import { describe, expect, it, vi } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import {
  createThemeStore,
  DARK_SCHEME_QUERY,
  DEFAULT_THEME,
  THEME_STORAGE_KEY,
  type ThemeStorage,
} from '../theme/theme';
import { useTheme } from '../theme/use_theme';

function memoryStorage(entries: Record<string, string> = {}): ThemeStorage & {
  readonly writes: string[];
} {
  const map = new Map(Object.entries(entries));
  const writes: string[] = [];
  return {
    writes,
    getItem: (key) => map.get(key) ?? null,
    setItem: (key, value) => {
      writes.push(`${key}=${value}`);
      map.set(key, value);
    },
  };
}

function mediaQuery(matches: boolean) {
  const listeners = new Set<() => void>();
  const media = {
    matches,
    addEventListener: (_type: string, listener: () => void) => listeners.add(listener),
    removeEventListener: (_type: string, listener: () => void) => listeners.delete(listener),
  } as unknown as MediaQueryList;
  return {
    media,
    set: (next: boolean) => {
      (media as { matches: boolean }).matches = next;
      for (const listener of listeners) {
        listener();
      }
    },
  };
}

function root(): HTMLElement {
  return document.createElement('div');
}

describe('the theme store (LGN-482 coverage)', () => {
  it('Happy path: with no stored choice it follows the system and paints the root', () => {
    const match = mediaQuery(true);
    const element = root();

    const store = createThemeStore({
      storage: memoryStorage(),
      matchMedia: () => match.media,
      root: element,
    });

    expect(store.getSnapshot()).toBe('dark');
    expect(element.dataset.theme).toBe('dark');
  });

  it('Happy path: a stored choice wins over the system and survives a system change', () => {
    const match = mediaQuery(true);
    const storage = memoryStorage({ [THEME_STORAGE_KEY]: 'light' });
    const store = createThemeStore({ storage, matchMedia: () => match.media, root: root() });

    expect(store.getSnapshot()).toBe('light');

    match.set(true);

    expect(store.getSnapshot()).toBe('light');
  });

  it('Happy path: until a choice is made, a system change repaints and notifies once', () => {
    const match = mediaQuery(false);
    const element = root();
    const store = createThemeStore({
      storage: memoryStorage(),
      matchMedia: () => match.media,
      root: element,
    });
    const listener = vi.fn();
    store.subscribe(listener);

    match.set(true);

    expect(store.getSnapshot()).toBe('dark');
    expect(element.dataset.theme).toBe('dark');
    expect(listener).toHaveBeenCalledTimes(1);
  });

  it('Happy path: set and toggle write the choice and notify; unsubscribing stops it', () => {
    const storage = memoryStorage();
    const store = createThemeStore({
      storage,
      matchMedia: () => mediaQuery(false).media,
      root: root(),
    });
    const listener = vi.fn();
    const unsubscribe = store.subscribe(listener);

    store.set('dark');
    expect(store.getSnapshot()).toBe('dark');
    expect(storage.writes).toEqual([`${THEME_STORAGE_KEY}=dark`]);

    store.toggle();
    expect(store.getSnapshot()).toBe('light');
    expect(storage.writes).toEqual([`${THEME_STORAGE_KEY}=dark`, `${THEME_STORAGE_KEY}=light`]);
    expect(listener).toHaveBeenCalledTimes(2);

    unsubscribe();
    store.set('dark');
    expect(listener).toHaveBeenCalledTimes(2);
  });

  it('Edge: an unknown stored value is ignored and the system decides', () => {
    const match = mediaQuery(true);
    const storage = memoryStorage({ [THEME_STORAGE_KEY]: 'sepia' });
    const element = root();
    const store = createThemeStore({ storage, matchMedia: () => match.media, root: element });

    expect(store.getSnapshot()).toBe('dark');
    expect(element.dataset.theme).toBe('dark');
    expect(storage.writes).toEqual([]);
  });

  it('Edge: a storage that throws on read and write keeps the page working', () => {
    const broken: ThemeStorage = {
      getItem: () => {
        throw new Error('blocked');
      },
      setItem: () => {
        throw new Error('blocked');
      },
    };
    const element = root();
    const store = createThemeStore({
      storage: broken,
      matchMedia: () => mediaQuery(false).media,
      root: element,
    });

    expect(store.getSnapshot()).toBe(DEFAULT_THEME);
    expect(() => store.set('dark')).not.toThrow();
    expect(store.getSnapshot()).toBe('dark');
    expect(element.dataset.theme).toBe('dark');
  });

  it('Edge: no matchMedia support keeps the default theme', () => {
    const store = createThemeStore({
      storage: memoryStorage(),
      matchMedia: () => {
        throw new Error('unsupported');
      },
      root: root(),
    });

    expect(store.getSnapshot()).toBe('light');
  });

  it('Happy path: useTheme reads the store and exposes set and toggle', () => {
    const store = createThemeStore({
      storage: memoryStorage(),
      matchMedia: () => mediaQuery(false).media,
      root: root(),
    });
    const { result } = renderHook(() => useTheme(store));

    expect(result.current.theme).toBe('light');

    act(() => {
      result.current.set('dark');
    });
    expect(result.current.theme).toBe('dark');

    act(() => {
      result.current.toggle();
    });
    expect(result.current.theme).toBe('light');
  });

  it('Happy path: without an injected store the hook reads the document store', () => {
    const { result } = renderHook(() => useTheme());

    expect(['light', 'dark']).toContain(result.current.theme);
  });

  it('Happy path: the dark query is the one the head script uses', () => {
    expect(DARK_SCHEME_QUERY).toBe('(prefers-color-scheme: dark)');
  });
});
