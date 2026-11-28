import { useEffect, useMemo, useSyncExternalStore } from 'react';
import { useApiBaseUrl, useApiClient, useAuthSession } from '../app/providers';
import { CampaignChat } from './campaign_chat';
import type { CampaignChatSnapshot } from './campaign_chat';

export interface CampaignChatHandle extends CampaignChatSnapshot {
  readonly send: (text: string) => string | null;
  readonly deleteMessage: (messageId: string) => boolean;
  readonly loadOlder: () => Promise<void>;
  readonly loadHistory: () => Promise<void>;
  readonly retry: () => void;
}

export function useCampaignChat(campaignId: string): CampaignChatHandle {
  const client = useApiClient();
  const baseUrl = useApiBaseUrl();
  const session = useAuthSession();
  const chat = useMemo(
    () =>
      new CampaignChat({
        campaignId,
        baseUrl,
        api: client,
        refreshSession: () => session.refresh(),
      }),
    [campaignId, client, baseUrl, session],
  );

  useEffect(() => {
    chat.start();
    return () => chat.stop();
  }, [chat]);

  const snapshot = useSyncExternalStore(chat.subscribe, chat.getSnapshot, chat.getSnapshot);

  return {
    ...snapshot,
    send: chat.send.bind(chat),
    deleteMessage: chat.deleteMessage.bind(chat),
    loadOlder: chat.loadOlder.bind(chat),
    loadHistory: chat.loadHistory.bind(chat),
    retry: chat.retry.bind(chat),
  };
}
