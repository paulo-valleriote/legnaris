import { describe, expect, it } from 'vitest';
import { createChatCollapsedStore } from '../chat/chat_collapsed_store';

function memoryStorage() {
  const values = new Map<string, string>();
  return {
    values,
    getItem: (key: string) => values.get(key) ?? null,
    setItem: (key: string, value: string) => {
      values.set(key, value);
    },
  };
}

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const KEY = `lg.chat-collapsed.${CAMPAIGN_ID}`;

describe('chat collapsed store', () => {
  it('Happy path: an unknown Campaign starts open and writes both states', () => {
    const store = createChatCollapsedStore(memoryStorage());
    expect(store.read(CAMPAIGN_ID)).toBe(false);

    store.setCollapsed(CAMPAIGN_ID, true);
    expect(store.read(CAMPAIGN_ID)).toBe(true);

    store.setCollapsed(CAMPAIGN_ID, false);
    expect(store.read(CAMPAIGN_ID)).toBe(false);
  });

  it('Edge: corrupt, old or mistyped records read as open', () => {
    const storage = memoryStorage();
    const store = createChatCollapsedStore(storage);
    for (const raw of [
      'not json',
      '[]',
      JSON.stringify({ v: 9, collapsed: true }),
      JSON.stringify({ v: 1, collapsed: 'yes' }),
    ]) {
      storage.values.set(KEY, raw);
      expect(store.read(CAMPAIGN_ID)).toBe(false);
    }
  });

  it('Edge: a storage failure never throws', () => {
    const broken = {
      getItem: () => {
        throw new Error('denied');
      },
      setItem: () => {
        throw new Error('denied');
      },
    };
    const store = createChatCollapsedStore(broken);
    expect(store.read(CAMPAIGN_ID)).toBe(false);
    expect(() => store.setCollapsed(CAMPAIGN_ID, true)).not.toThrow();
    expect(store.read(CAMPAIGN_ID)).toBe(false);
  });
});
