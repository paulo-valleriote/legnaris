import { useCallback, useEffect, useMemo, useRef, useSyncExternalStore } from 'react';
import type { CampaignChatHandle } from '../realtime/use_campaign_chat';
import type { ChatReadStore } from './chat_read_store';
import { createBrowserChatReadStore } from './chat_read_store';

export interface ChatUnread {
  readonly unread: number;
  readonly capped: boolean;
}

export function unreadCapped(
  unread: number,
  hasMore: boolean,
  lastReadId: string | null,
  oldestId: string | undefined,
  loaded: number,
): boolean {
  if (unread <= 0 || !hasMore || oldestId === undefined) {
    return false;
  }
  if (lastReadId === null) {
    return loaded > 0 && unread >= loaded;
  }
  return lastReadId < oldestId;
}

export function useChatUnread(
  campaignId: string,
  chat: CampaignChatHandle,
  open: boolean,
  backlog: boolean,
  providedStore?: ChatReadStore,
): ChatUnread {
  const browserStore = useMemo(() => createBrowserChatReadStore(), []);
  const store = providedStore ?? browserStore;
  const subscribe = useCallback(
    (listener: () => void) => store.subscribe(campaignId, listener),
    [campaignId, store],
  );
  const read = useCallback(() => store.read(campaignId), [campaignId, store]);
  const state = useSyncExternalStore(subscribe, read, read);
  const processedId = useRef<string | undefined>(state.lastReadId ?? undefined);
  const initialized = useRef(false);
  const loading = chat.loadingHistory;

  useEffect(() => {
    const latest = chat.messages[chat.messages.length - 1];
    if (latest === undefined) {
      return;
    }

    if (open) {
      initialized.current = true;
      processedId.current = latest.id;
      store.markRead(campaignId, latest);
      return;
    }

    if (!initialized.current) {
      if (loading) return;
      initialized.current = true;
      processedId.current = latest.id;
      if (state.lastReadId !== null) {
        const lastReadId = state.lastReadId;
        const unseen = chat.messages.filter(
          (source) =>
            source.id > lastReadId &&
            source.author.userId !== chat.member?.userId &&
            !source.deleted,
        ).length;
        const oldest = chat.messages[0];
        const beyondPage =
          chat.hasMore &&
          oldest !== undefined &&
          lastReadId < oldest.id &&
          chat.messages.length > 0;
        const count = beyondPage ? Math.max(unseen, chat.messages.length) : unseen;
        if (count > state.unread) {
          store.setUnread(campaignId, count);
        }
      } else if (backlog) {
        const unseen = chat.messages.filter(
          (source) => source.author.userId !== chat.member?.userId && !source.deleted,
        ).length;
        const count = chat.hasMore ? Math.max(unseen, chat.messages.length) : unseen;
        if (count > state.unread) {
          store.setUnread(campaignId, count);
        }
      }
      return;
    }

    const previous = processedId.current;
    if (previous === undefined) {
      processedId.current = latest.id;
      return;
    }
    if (previous === latest.id) {
      return;
    }

    const index = chat.messages.findIndex((source) => source.id === previous);
    const fresh = index === -1 ? [] : chat.messages.slice(index + 1);
    const count = fresh.filter(
      (source) => source.author.userId !== chat.member?.userId && !source.deleted,
    ).length;
    processedId.current = latest.id;
    if (count > 0) {
      store.setUnread(campaignId, state.unread + count);
    }
  }, [campaignId, chat.hasMore, chat.member, chat.messages, open, state, store, backlog, loading]);

  const oldest = chat.messages[0];
  const capped = unreadCapped(
    state.unread,
    chat.hasMore,
    state.lastReadId,
    oldest?.id,
    chat.messages.length,
  );

  return { unread: state.unread, capped };
}
