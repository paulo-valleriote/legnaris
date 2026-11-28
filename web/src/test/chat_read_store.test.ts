import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createChatReadStore } from '../chat/chat_read_store';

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
const KEY = `lg.chat-read.${CAMPAIGN_ID}`;

describe('chat read store', () => {
  let storage: ReturnType<typeof memoryStorage>;

  beforeEach(() => {
    storage = memoryStorage();
  });

  it('Happy path: an unknown Campaign starts with nothing read', () => {
    const store = createChatReadStore(storage);
    expect(store.read(CAMPAIGN_ID)).toEqual({
      lastReadId: null,
      lastReadAt: null,
      unread: 0,
    });
  });

  it('Happy path: marking read stores the id and clears the count', () => {
    const store = createChatReadStore(storage);
    store.setUnread(CAMPAIGN_ID, 4);
    store.markRead(CAMPAIGN_ID, { id: 'm2', createdAt: '2026-11-28T10:02:00Z' });

    expect(store.read(CAMPAIGN_ID)).toEqual({
      lastReadId: 'm2',
      lastReadAt: '2026-11-28T10:02:00Z',
      unread: 0,
    });
    expect(JSON.parse(storage.values.get(KEY) ?? '{}')).toMatchObject({
      v: 1,
      lastReadId: 'm2',
      unread: 0,
    });
  });

  it('Edge: the unread count clamps negatives and fractions to zero', () => {
    const store = createChatReadStore(storage);
    store.setUnread(CAMPAIGN_ID, 3);
    expect(store.setUnread(CAMPAIGN_ID, -2).unread).toBe(0);
    expect(store.setUnread(CAMPAIGN_ID, 1.5).unread).toBe(0);
  });

  it('Edge: a corrupt or old record reads as empty', () => {
    storage.values.set(KEY, 'not json');
    expect(createChatReadStore(storage).read(CAMPAIGN_ID).unread).toBe(0);

    storage.values.set(KEY, JSON.stringify({ v: 9, unread: 7 }));
    expect(createChatReadStore(storage).read(CAMPAIGN_ID).unread).toBe(0);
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
    const store = createChatReadStore(broken);
    expect(store.read(CAMPAIGN_ID).unread).toBe(0);
    expect(store.setUnread(CAMPAIGN_ID, 2).unread).toBe(2);
  });

  it('Happy path: subscribers hear a change and a no-op write notifies nobody', () => {
    const store = createChatReadStore(storage);
    const listener = vi.fn();
    store.subscribe(CAMPAIGN_ID, listener);

    store.setUnread(CAMPAIGN_ID, 1);
    expect(listener).toHaveBeenCalledTimes(1);

    store.setUnread(CAMPAIGN_ID, 1);
    expect(listener).toHaveBeenCalledTimes(1);
  });
});
