import { drift, isPlainObject, requireBoolean, requireString } from '../parse';
import type { CampaignRole } from './campaign';

export const CHAT_ROLES = ['gm', 'player'] as const;

export interface ChatAuthor {
  readonly userId: string;
  readonly username: string;
  readonly role: CampaignRole;
  readonly deleted: boolean;
}

export interface ChatMessage {
  readonly id: string;
  readonly campaignId: string;
  readonly author: ChatAuthor;
  readonly text: string;
  readonly createdAt: string;
  readonly deleted: boolean;
}

export interface ChatPage {
  readonly campaignId: string;
  readonly messages: readonly ChatMessage[];
  readonly hasMore: boolean;
}

export interface RealtimeTicket {
  readonly ticket: string;
  readonly expiresAt: string;
}

function requireObject(payload: unknown, what: string): Record<string, unknown> {
  if (!isPlainObject(payload)) {
    throw drift(`${what} is not an object`);
  }
  return payload;
}

function parseRole(source: Record<string, unknown>): CampaignRole {
  const value = requireString(source, 'role');
  const match = CHAT_ROLES.find((role) => role === value);
  if (match === undefined) {
    throw drift('chat author "role" is not a known value');
  }
  return match;
}

function parseAuthor(payload: unknown): ChatAuthor {
  const source = requireObject(payload, 'chat author');

  return {
    userId: requireString(source, 'user_id'),
    username: requireString(source, 'username'),
    role: parseRole(source),
    deleted: requireBoolean(source, 'deleted'),
  };
}

export function parseChatMessage(payload: unknown): ChatMessage {
  const source = requireObject(payload, 'chat message');

  return {
    id: requireString(source, 'id'),
    campaignId: requireString(source, 'campaign_id'),
    author: parseAuthor(source['author']),
    text: requireString(source, 'text'),
    createdAt: requireString(source, 'created_at'),
    deleted: requireBoolean(source, 'deleted'),
  };
}

export function parseChatMessages(payload: unknown): ChatMessage[] {
  if (!Array.isArray(payload)) {
    throw drift('chat messages are not an array');
  }
  return payload.map(parseChatMessage);
}

export function parseChatPage(payload: unknown): ChatPage {
  const source = requireObject(payload, 'chat page');

  return {
    campaignId: requireString(source, 'campaign_id'),
    messages: parseChatMessages(source['messages']),
    hasMore: requireBoolean(source, 'has_more'),
  };
}

export function parseRealtimeTicket(payload: unknown): RealtimeTicket {
  const source = requireObject(payload, 'realtime ticket');

  return {
    ticket: requireString(source, 'ticket'),
    expiresAt: requireString(source, 'expires_at'),
  };
}
