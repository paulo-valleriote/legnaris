import type { ChatMessage } from '../api/models/chat';
import { CHAT_ROLES, parseChatMessage, parseChatMessages } from '../api/models/chat';
import type { CampaignRole } from '../api/models/campaign';
import { drift, isPlainObject, requireString } from '../api/parse';

export interface ChatMember {
  readonly userId: string;
  readonly role: CampaignRole;
  readonly joinedAt: string;
}

export type ServerEvent =
  | { readonly type: 'ready'; readonly userId: string; readonly sessionExpiresAt: string }
  | {
      readonly type: 'subscribed';
      readonly campaignId: string;
      readonly member: ChatMember;
      readonly syncedAt: string | undefined;
    }
  | { readonly type: 'unsubscribed'; readonly campaignId: string; readonly reason: string }
  | {
      readonly type: 'message';
      readonly campaignId: string;
      readonly clientId: string;
      readonly message: ChatMessage;
    }
  | {
      readonly type: 'messages';
      readonly campaignId: string;
      readonly messages: readonly ChatMessage[];
      readonly hasMore: boolean;
      readonly deletedHasMore: boolean;
      readonly deletedCursor: string | undefined;
      readonly syncedAt: string | undefined;
      readonly afterCursor: string | undefined;
    }
  | { readonly type: 'deleted'; readonly campaignId: string; readonly message: ChatMessage }
  | {
      readonly type: 'error';
      readonly code: string;
      readonly message: string;
      readonly campaignId: string | undefined;
      readonly clientId: string | undefined;
      readonly retryAfterSeconds: number | undefined;
    }
  | { readonly type: 'pong' };

function parseMember(payload: unknown): ChatMember {
  if (!isPlainObject(payload)) {
    throw drift('chat member is not an object');
  }
  const role = requireString(payload, 'role');
  const match = CHAT_ROLES.find((candidate) => candidate === role);
  if (match === undefined) {
    throw drift('chat member "role" is not a known value');
  }
  return {
    userId: requireString(payload, 'user_id'),
    role: match,
    joinedAt: requireString(payload, 'joined_at'),
  };
}

function optionalText(source: Record<string, unknown>, key: string): string | undefined {
  const value = source[key];
  return typeof value === 'string' ? value : undefined;
}

function optionalNumber(source: Record<string, unknown>, key: string): number | undefined {
  const value = source[key];
  return typeof value === 'number' && Number.isFinite(value) ? value : undefined;
}

export function parseServerEvent(payload: unknown): ServerEvent | null {
  if (!isPlainObject(payload)) {
    return null;
  }

  const type = payload['type'];
  if (typeof type !== 'string') {
    return null;
  }

  switch (type) {
    case 'ready':
      return {
        type,
        userId: requireString(payload, 'user_id'),
        sessionExpiresAt: requireString(payload, 'session_expires_at'),
      };
    case 'subscribed':
      return {
        type,
        campaignId: requireString(payload, 'campaign_id'),
        member: parseMember(payload['member']),
        syncedAt: optionalText(payload, 'synced_at'),
      };
    case 'unsubscribed':
      return {
        type,
        campaignId: requireString(payload, 'campaign_id'),
        reason: optionalText(payload, 'reason') ?? '',
      };
    case 'message':
      return {
        type,
        campaignId: requireString(payload, 'campaign_id'),
        clientId: optionalText(payload, 'client_id') ?? '',
        message: parseChatMessage(payload['message']),
      };
    case 'messages':
      return {
        type,
        campaignId: requireString(payload, 'campaign_id'),
        messages: parseChatMessages(payload['messages']),
        hasMore: payload['has_more'] === true,
        deletedHasMore: payload['deleted_has_more'] === true,
        deletedCursor: optionalText(payload, 'deleted_cursor'),
        syncedAt: optionalText(payload, 'synced_at'),
        afterCursor: optionalText(payload, 'after_cursor') || undefined,
      };
    case 'deleted':
      return {
        type,
        campaignId: requireString(payload, 'campaign_id'),
        message: parseChatMessage(payload['message']),
      };
    case 'error':
      return {
        type,
        code: requireString(payload, 'code'),
        message: optionalText(payload, 'message') ?? '',
        campaignId: optionalText(payload, 'campaign_id'),
        clientId: optionalText(payload, 'client_id'),
        retryAfterSeconds: optionalNumber(payload, 'retry_after_seconds'),
      };
    case 'pong':
      return { type };
    default:
      return null;
  }
}

export function parseSocketData(data: unknown): ServerEvent | null {
  if (typeof data !== 'string') {
    return null;
  }
  try {
    return parseServerEvent(JSON.parse(data) as unknown);
  } catch {
    return null;
  }
}
