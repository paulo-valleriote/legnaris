export interface ChatReadState {
  readonly lastReadId: string | null;
  readonly lastReadAt: string | null;
  readonly unread: number;
}

export interface ChatReadSource {
  readonly id: string;
  readonly createdAt: string;
}

export interface ChatReadStorage {
  read(campaignId: string): ChatReadState;
  markRead(campaignId: string, source: ChatReadSource): ChatReadState;
  setUnread(campaignId: string, unread: number): ChatReadState;
}

export interface ChatReadStore extends ChatReadStorage {
  subscribe(campaignId: string, listener: () => void): () => void;
}

const VERSION = 1;
const PREFIX = 'lg.chat-read.';

function emptyState(): ChatReadState {
  return { lastReadId: null, lastReadAt: null, unread: 0 };
}

function parseState(raw: string | null): ChatReadState {
  if (raw === null) {
    return emptyState();
  }
  try {
    const value = JSON.parse(raw) as unknown;
    if (typeof value !== 'object' || value === null || Array.isArray(value)) {
      return emptyState();
    }
    const record = value as Record<string, unknown>;
    if (record['v'] !== VERSION) {
      return emptyState();
    }
    const lastReadId = typeof record['lastReadId'] === 'string' ? record['lastReadId'] : null;
    const lastReadAt = typeof record['lastReadAt'] === 'string' ? record['lastReadAt'] : null;
    const unread =
      typeof record['unread'] === 'number' &&
      Number.isSafeInteger(record['unread']) &&
      record['unread'] >= 0
        ? record['unread']
        : 0;
    return { lastReadId, lastReadAt, unread };
  } catch {
    return emptyState();
  }
}

function encode(state: ChatReadState): string {
  return JSON.stringify({ v: VERSION, ...state });
}

function sameState(left: ChatReadState, right: ChatReadState): boolean {
  return (
    left.lastReadId === right.lastReadId &&
    left.lastReadAt === right.lastReadAt &&
    left.unread === right.unread
  );
}

export function createChatReadStore(storage: Pick<Storage, 'getItem' | 'setItem'>): ChatReadStore {
  const cache = new Map<string, ChatReadState>();
  const listeners = new Map<string, Set<() => void>>();

  function load(campaignId: string): ChatReadState {
    const cached = cache.get(campaignId);
    if (cached !== undefined) {
      return cached;
    }
    let state = emptyState();
    try {
      state = parseState(storage.getItem(`${PREFIX}${campaignId}`));
    } catch {}
    cache.set(campaignId, state);
    return state;
  }

  function commit(campaignId: string, next: ChatReadState): ChatReadState {
    const current = load(campaignId);
    if (sameState(current, next)) {
      return current;
    }
    cache.set(campaignId, next);
    try {
      storage.setItem(`${PREFIX}${campaignId}`, encode(next));
    } catch {}
    for (const listener of listeners.get(campaignId) ?? []) {
      listener();
    }
    return next;
  }

  return {
    read: load,
    subscribe: (campaignId, listener) => {
      const entry = listeners.get(campaignId) ?? new Set<() => void>();
      entry.add(listener);
      listeners.set(campaignId, entry);
      return () => {
        entry.delete(listener);
        if (entry.size === 0) {
          listeners.delete(campaignId);
        }
      };
    },
    markRead: (campaignId, source) =>
      commit(campaignId, {
        lastReadId: source.id,
        lastReadAt: source.createdAt,
        unread: 0,
      }),
    setUnread: (campaignId, unread) =>
      commit(campaignId, {
        ...load(campaignId),
        unread: Number.isSafeInteger(unread) && unread > 0 ? unread : 0,
      }),
  };
}

function browserStorage(): Pick<Storage, 'getItem' | 'setItem'> {
  try {
    if (typeof window !== 'undefined') {
      return window.localStorage;
    }
  } catch {}
  return { getItem: () => null, setItem: () => undefined };
}

export function createBrowserChatReadStore(): ChatReadStore {
  return createChatReadStore(browserStorage());
}
