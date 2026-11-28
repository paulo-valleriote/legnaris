import { describe, expect, it } from 'vitest';
import { parseChatMessage, parseChatPage, parseRealtimeTicket } from '../api/models/chat';
import { parseServerEvent, parseSocketData } from '../realtime/protocol';

const MESSAGE = {
  id: '0190c5a0-0000-7000-8000-00000000c010',
  campaign_id: '0190c5a0-0000-7000-8000-00000000c001',
  author: {
    user_id: '0190c5a0-0000-7000-8000-00000000c005',
    username: 'tomas',
    role: 'player',
    deleted: false,
  },
  text: 'Ready when you are.',
  created_at: '2026-11-28T10:00:00Z',
  deleted: false,
};

describe('chat models', () => {
  it('Happy path: decodes a message, a page and a ticket', () => {
    expect(parseChatMessage(MESSAGE)).toEqual({
      id: MESSAGE.id,
      campaignId: MESSAGE.campaign_id,
      author: {
        userId: MESSAGE.author.user_id,
        username: 'tomas',
        role: 'player',
        deleted: false,
      },
      text: MESSAGE.text,
      createdAt: MESSAGE.created_at,
      deleted: false,
    });

    expect(
      parseChatPage({
        campaign_id: MESSAGE.campaign_id,
        messages: [MESSAGE],
        has_more: true,
      }),
    ).toEqual({
      campaignId: MESSAGE.campaign_id,
      messages: [parseChatMessage(MESSAGE)],
      hasMore: true,
    });

    expect(parseRealtimeTicket({ ticket: 'opaque', expires_at: '2026-11-28T10:00:30Z' })).toEqual({
      ticket: 'opaque',
      expiresAt: '2026-11-28T10:00:30Z',
    });
  });

  it('Edge: a deleted message keeps the empty text and the frozen author', () => {
    const deleted = parseChatMessage({
      ...MESSAGE,
      text: '',
      deleted: true,
      author: { ...MESSAGE.author, deleted: true },
    });

    expect(deleted.text).toBe('');
    expect(deleted.deleted).toBe(true);
    expect(deleted.author.deleted).toBe(true);
  });

  it('Error: an unknown role is drift', () => {
    expect(() =>
      parseChatMessage({ ...MESSAGE, author: { ...MESSAGE.author, role: 'owner' } }),
    ).toThrow();
  });

  it('Error: a missing author is drift', () => {
    expect(() => parseChatMessage({ ...MESSAGE, author: undefined })).toThrow();
  });
});

describe('realtime protocol', () => {
  it('Happy path: decodes ready, subscribed and a message', () => {
    expect(
      parseServerEvent({
        type: 'ready',
        user_id: 'u1',
        session_expires_at: '2026-11-28T11:00:00Z',
      }),
    ).toEqual({ type: 'ready', userId: 'u1', sessionExpiresAt: '2026-11-28T11:00:00Z' });

    expect(
      parseServerEvent({
        type: 'subscribed',
        campaign_id: MESSAGE.campaign_id,
        member: { user_id: 'u1', role: 'gm', joined_at: '2026-11-28T09:00:00Z' },
      }),
    ).toEqual({
      type: 'subscribed',
      campaignId: MESSAGE.campaign_id,
      member: { userId: 'u1', role: 'gm', joinedAt: '2026-11-28T09:00:00Z' },
    });

    expect(
      parseServerEvent({
        type: 'message',
        campaign_id: MESSAGE.campaign_id,
        client_id: 'client-1',
        message: MESSAGE,
      }),
    ).toMatchObject({ type: 'message', clientId: 'client-1', message: { id: MESSAGE.id } });
  });

  it('Happy path: decodes a resume page and a rate-limit error', () => {
    expect(
      parseServerEvent({
        type: 'messages',
        campaign_id: MESSAGE.campaign_id,
        messages: [MESSAGE],
        has_more: true,
      }),
    ).toMatchObject({ type: 'messages', hasMore: true });

    expect(
      parseServerEvent({
        type: 'error',
        code: 'RATE_LIMITED',
        message: 'slow down',
        campaign_id: MESSAGE.campaign_id,
        client_id: 'client-1',
        retry_after_seconds: 7,
      }),
    ).toEqual({
      type: 'error',
      code: 'RATE_LIMITED',
      message: 'slow down',
      campaignId: MESSAGE.campaign_id,
      clientId: 'client-1',
      retryAfterSeconds: 7,
    });
  });

  it('Edge: unknown events and malformed socket data are ignored', () => {
    expect(parseServerEvent({ type: 'presence' })).toBeNull();
    expect(parseSocketData('not json')).toBeNull();
    expect(parseSocketData(new Uint8Array())).toBeNull();
  });

  it('Edge: a message event without client_id reads an empty echo id', () => {
    expect(
      parseServerEvent({
        type: 'message',
        campaign_id: MESSAGE.campaign_id,
        message: MESSAGE,
      }),
    ).toMatchObject({ type: 'message', clientId: '' });
  });
});
