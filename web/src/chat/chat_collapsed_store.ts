export interface ChatCollapsedStore {
  read(campaignId: string): boolean;
  setCollapsed(campaignId: string, collapsed: boolean): void;
}

const VERSION = 1;
const PREFIX = 'lg.chat-collapsed.';

function parse(raw: string | null): boolean {
  if (raw === null) {
    return false;
  }
  try {
    const record = JSON.parse(raw) as { v?: unknown; collapsed?: unknown } | null;
    return record !== null && record.v === VERSION && record.collapsed === true;
  } catch {
    return false;
  }
}

export function createChatCollapsedStore(
  storage: Pick<Storage, 'getItem' | 'setItem'>,
): ChatCollapsedStore {
  return {
    read: (campaignId) => {
      try {
        return parse(storage.getItem(`${PREFIX}${campaignId}`));
      } catch {
        return false;
      }
    },
    setCollapsed: (campaignId, collapsed) => {
      try {
        storage.setItem(`${PREFIX}${campaignId}`, JSON.stringify({ v: VERSION, collapsed }));
      } catch {}
    },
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

export function createBrowserChatCollapsedStore(): ChatCollapsedStore {
  return createChatCollapsedStore(browserStorage());
}
