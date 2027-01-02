import { describe, expect, it, vi } from 'vitest';
import { DomainFailure } from '../api/errors';
import type { ChatMessage, ChatPage } from '../api/models/chat';
import type { CampaignChatApi, ChatSocket } from '../realtime/campaign_chat';
import { CampaignChat, realtimeSocketUrl } from '../realtime/campaign_chat';

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';

function message(id: string, text = 'hello', overrides: Partial<ChatMessage> = {}): ChatMessage {
  return {
    id,
    campaignId: CAMPAIGN_ID,
    author: {
      userId: 'u2',
      username: 'tomas',
      role: 'player',
      deleted: false,
    },
    text,
    createdAt: `2026-11-28T10:00:0${id.slice(-1)}Z`,
    deleted: false,
    ...overrides,
  };
}

function wire(source: ChatMessage): Record<string, unknown> {
  return {
    id: source.id,
    campaign_id: source.campaignId,
    author: {
      user_id: source.author.userId,
      username: source.author.username,
      role: source.author.role,
      deleted: source.author.deleted,
    },
    text: source.text,
    created_at: source.createdAt,
    deleted: source.deleted,
  };
}

class TestSocket implements ChatSocket {
  readyState = 0;
  sent: string[] = [];
  onopen: (() => void) | null = null;
  onmessage: ((event: { readonly data: unknown }) => void) | null = null;
  onclose: ((event: { readonly code: number }) => void) | null = null;
  onerror: (() => void) | null = null;
  closed = false;

  send(data: string): void {
    this.sent.push(data);
  }

  close(): void {
    this.closed = true;
  }

  open(): void {
    this.readyState = 1;
    this.onopen?.();
  }

  emit(event: unknown): void {
    this.onmessage?.({ data: JSON.stringify(event) });
  }

  serverClose(code: number): void {
    this.readyState = 3;
    this.onclose?.({ code });
  }

  frames(): Record<string, unknown>[] {
    return this.sent.map((data) => JSON.parse(data) as Record<string, unknown>);
  }
}

interface Harness {
  readonly chat: CampaignChat;
  readonly sockets: TestSocket[];
  readonly socketCalls: { url: string; protocols: readonly string[] }[];
  readonly timers: { callback: () => void; delay: number }[];
  readonly tickets: number;
  readonly lists: { before: string | undefined }[];
  readonly refresh: ReturnType<typeof vi.fn>;
  runTimer(): void;
}

function harness(
  options: {
    readonly ticket?: () => Promise<{ ticket: string; expiresAt: string }>;
    readonly page?: (before?: string) => Promise<ChatPage>;
    readonly refresh?: () => Promise<string | null>;
  } = {},
): Harness {
  const sockets: TestSocket[] = [];
  const socketCalls: { url: string; protocols: readonly string[] }[] = [];
  const timers: { callback: () => void; delay: number }[] = [];
  const lists: { before: string | undefined }[] = [];
  let tickets = 0;
  const refresh = vi.fn(options.refresh ?? (() => Promise.resolve('token')));

  const api: CampaignChatApi = {
    createRealtimeTicket: async () => {
      tickets += 1;
      if (options.ticket !== undefined) {
        return options.ticket();
      }
      return { ticket: `ticket-${tickets}`, expiresAt: '2026-11-28T10:00:30Z' };
    },
    listChatMessages: async (_campaignId, before) => {
      lists.push({ before });
      if (options.page !== undefined) {
        return options.page(before);
      }
      return { campaignId: CAMPAIGN_ID, messages: [], hasMore: false };
    },
  };

  const chat = new CampaignChat({
    campaignId: CAMPAIGN_ID,
    baseUrl: 'https://api.test',
    api,
    refreshSession: refresh,
    socketFactory: (url, protocols) => {
      socketCalls.push({ url, protocols: [...protocols] });
      const socket = new TestSocket();
      sockets.push(socket);
      return socket;
    },
    newClientId: () => 'client-fixed',
    random: () => 0,
    setTimeout: (callback, delay) => {
      timers.push({ callback, delay });
      return timers.length as unknown as ReturnType<typeof setTimeout>;
    },
    clearTimeout: (handle) => {
      const index = Number(handle) - 1;
      if (index >= 0 && index < timers.length) {
        timers[index] = { callback: () => undefined, delay: -1 };
      }
    },
  });

  return {
    chat,
    sockets,
    socketCalls,
    timers,
    get tickets() {
      return tickets;
    },
    lists,
    refresh,
    runTimer: () => {
      const timer = timers.shift();
      if (timer === undefined) {
        throw new Error('no timer scheduled');
      }
      timer.callback();
    },
  };
}

async function flush(): Promise<void> {
  await new Promise((resolve) => setTimeout(resolve, 0));
}

async function connected(h: Harness): Promise<TestSocket> {
  h.chat.start();
  await flush();
  const socket = h.sockets[h.sockets.length - 1];
  if (socket === undefined) {
    throw new Error('socket was not created');
  }
  socket.open();
  socket.emit({ type: 'ready', user_id: 'u1', session_expires_at: '2026-11-28T11:00:00Z' });
  socket.emit({
    type: 'subscribed',
    campaign_id: CAMPAIGN_ID,
    member: { user_id: 'u1', role: 'gm', joined_at: '2026-11-28T09:00:00Z' },
  });
  await flush();
  return socket;
}

describe('realtimeSocketUrl', () => {
  it('Happy path: keeps the API host and switches the scheme', () => {
    expect(realtimeSocketUrl('https://api.example.test')).toBe(
      'wss://api.example.test/realtime/ws',
    );
    expect(realtimeSocketUrl('http://localhost:8080')).toBe('ws://localhost:8080/realtime/ws');
  });

  it('Edge: drops a base path and a query', () => {
    expect(realtimeSocketUrl('https://api.example.test/v1/v1?x=1')).toBe(
      'wss://api.example.test/realtime/ws',
    );
  });
});

describe('CampaignChat', () => {
  it('Happy path: asks for a ticket, offers both protocols and subscribes', async () => {
    const h = harness({
      page: async () => ({ campaignId: CAMPAIGN_ID, messages: [], hasMore: false }),
    });
    h.chat.start();
    await flush();

    expect(h.tickets).toBe(1);
    expect(h.socketCalls).toEqual([
      {
        url: 'wss://api.test/realtime/ws',
        protocols: ['legnaris.realtime', 'legnaris.ticket.ticket-1'],
      },
    ]);

    const socket = h.sockets[0];
    if (socket === undefined) throw new Error('socket was not created');
    socket.open();
    socket.emit({ type: 'ready', user_id: 'u1', session_expires_at: '2026-11-28T11:00:00Z' });
    socket.emit({
      type: 'subscribed',
      campaign_id: CAMPAIGN_ID,
      member: { user_id: 'u1', role: 'gm', joined_at: '2026-11-28T09:00:00Z' },
    });
    await flush();

    expect(socket.frames()).toContainEqual({ type: 'subscribe', campaign_id: CAMPAIGN_ID });
    expect(h.lists).toEqual([{ before: undefined }]);
    expect(h.chat.getSnapshot().member).toEqual({
      userId: 'u1',
      role: 'gm',
      joinedAt: '2026-11-28T09:00:00Z',
    });
  });

  it('Happy path: loads the last 50, sends with a client id and clears the echo', async () => {
    const older = message('1', 'older');
    const h = harness({
      page: async () => ({ campaignId: CAMPAIGN_ID, messages: [older], hasMore: true }),
    });
    const socket = await connected(h);

    expect(h.chat.getSnapshot().messages).toEqual([older]);
    expect(h.chat.getSnapshot().hasMore).toBe(true);

    expect(h.chat.send('hi there')).toBe('client-fixed');
    expect(socket.frames()).toContainEqual({
      type: 'send',
      campaign_id: CAMPAIGN_ID,
      client_id: 'client-fixed',
      text: 'hi there',
    });
    const pending = h.chat.getSnapshot().pending;
    expect(pending[0]).toMatchObject({ clientId: 'client-fixed', text: 'hi there' });

    const sent = message('2', 'hi there');
    socket.emit({
      type: 'message',
      campaign_id: CAMPAIGN_ID,
      client_id: 'client-fixed',
      message: wire(sent),
    });

    expect(h.chat.getSnapshot().pending).toEqual([]);
    expect(h.chat.getSnapshot().messages).toEqual([older, sent]);
  });

  it('Edge: a rate limit removes the pending bubble and keeps retry_after_seconds', async () => {
    const h = harness();
    const socket = await connected(h);

    h.chat.send('again');
    socket.emit({
      type: 'error',
      code: 'RATE_LIMITED',
      message: 'slow down',
      campaign_id: CAMPAIGN_ID,
      client_id: 'client-fixed',
      retry_after_seconds: 7,
    });

    expect(h.chat.getSnapshot().pending).toEqual([]);
    expect(h.chat.getSnapshot().error).toEqual({
      code: 'RATE_LIMITED',
      message: 'slow down',
      clientId: 'client-fixed',
      retryAfterSeconds: 7,
      receivedAt: expect.any(Number),
    });
  });

  it('Edge: empty and long text never reach the socket', async () => {
    const h = harness();
    const socket = await connected(h);

    expect(h.chat.send('   ')).toBeNull();
    expect(h.chat.send('x'.repeat(1001))).toBeNull();
    expect(socket.frames().filter((frame) => frame['type'] === 'send')).toHaveLength(0);
  });

  it('Happy path: paginates backwards with an exclusive before', async () => {
    const newest = message('3');
    const h = harness({
      page: async (before) =>
        before === undefined
          ? { campaignId: CAMPAIGN_ID, messages: [newest], hasMore: true }
          : {
              campaignId: CAMPAIGN_ID,
              messages: [message('2'), newest],
              hasMore: false,
            },
    });
    await connected(h);

    await h.chat.loadOlder();

    expect(h.lists).toEqual([{ before: undefined }, { before: newest.id }]);
    expect(h.chat.getSnapshot().hasMore).toBe(false);
    expect(h.chat.getSnapshot().messages.map((item) => item.id)).toEqual(['2', newest.id]);
  });

  it('Edge: reconnect backs off, resumes after the last id and chains has_more', async () => {
    const first = message('1');
    const h = harness({
      page: async () => ({ campaignId: CAMPAIGN_ID, messages: [first], hasMore: false }),
    });
    const socket = await connected(h);
    socket.serverClose(1001);

    expect(h.chat.getSnapshot().connection).toBe('reconnecting');
    expect(h.timers[0]).toMatchObject({ delay: 1000 });

    h.runTimer();
    await flush();
    const second = h.sockets[1];
    if (second === undefined) throw new Error('no second socket');
    second.open();
    second.emit({ type: 'ready', user_id: 'u1', session_expires_at: '2026-11-28T11:00:00Z' });
    const now = vi.spyOn(Date, 'now').mockReturnValue(Date.parse('2026-11-28T10:00:00Z'));
    second.emit({
      type: 'subscribed',
      campaign_id: CAMPAIGN_ID,
      member: { user_id: 'u1', role: 'gm', joined_at: '2026-11-28T09:00:00Z' },
      synced_at: '2026-11-28T10:05:00Z',
    });
    h.chat.send('skewed');
    now.mockRestore();
    expect(h.chat.getSnapshot().pending[0]?.createdAt).toBe('2026-11-28T10:05:00.000Z');

    expect(second.frames()).toContainEqual({
      type: 'resume',
      campaign_id: CAMPAIGN_ID,
      after: first.id,
      deleted_after: '2026-11-28T10:05:00Z',
    });

    const missing = message('2');
    second.emit({
      type: 'messages',
      campaign_id: CAMPAIGN_ID,
      messages: [wire(missing)],
      has_more: true,
    });
    expect(second.frames()).toContainEqual({
      type: 'resume',
      campaign_id: CAMPAIGN_ID,
      after: missing.id,
      deleted_after: '2026-11-28T10:05:00Z',
    });
  });

  it('Happy path: a resume carries the server synced_at and removes a known tombstone', async () => {
    const first = message('1');
    const h = harness({
      page: async () => ({ campaignId: CAMPAIGN_ID, messages: [first], hasMore: false }),
    });
    const socket = await connected(h);

    socket.emit({
      type: 'messages',
      campaign_id: CAMPAIGN_ID,
      messages: [
        wire({
          ...first,
          text: '',
          deleted: true,
          author: { ...first.author, deleted: true },
        }),
        wire(message('9')),
      ],
      has_more: false,
      deleted_has_more: false,
      synced_at: '2026-11-28T10:00:30Z',
    });
    await flush();

    const snapshot = h.chat.getSnapshot();
    expect(snapshot.messages.map((item) => item.id)).toEqual([first.id, '9']);
    expect(snapshot.messages[0]).toMatchObject({ text: '', deleted: true });

    socket.serverClose(1001);
    h.runTimer();
    await flush();
    const second = h.sockets[1];
    if (second === undefined) throw new Error('no second socket');
    second.open();
    second.emit({ type: 'ready', user_id: 'u1', session_expires_at: '2026-11-28T11:00:00Z' });
    second.emit({
      type: 'subscribed',
      campaign_id: CAMPAIGN_ID,
      member: { user_id: 'u1', role: 'gm', joined_at: '2026-11-28T09:00:00Z' },
      synced_at: '2026-11-28T10:05:00Z',
    });

    expect(second.frames()).toContainEqual({
      type: 'resume',
      campaign_id: CAMPAIGN_ID,
      after: '9',
      deleted_after: '2026-11-28T10:00:30Z',
    });
  });

  it('Edge: after_cursor advances the after even when the newest message is also a tombstone', async () => {
    const first = message('1');
    const h = harness({
      page: async () => ({ campaignId: CAMPAIGN_ID, messages: [first], hasMore: false }),
    });
    const socket = await connected(h);

    socket.emit({
      type: 'messages',
      campaign_id: CAMPAIGN_ID,
      messages: [wire(message('5', '', { deleted: true }))],
      has_more: true,
      deleted_has_more: true,
      deleted_cursor: '2026-11-28T10:00:20Z',
      after_cursor: '5',
      synced_at: '2026-11-28T10:00:30Z',
    });

    expect(socket.frames()).toContainEqual({
      type: 'resume',
      campaign_id: CAMPAIGN_ID,
      after: '5',
      deleted_after: '2026-11-28T10:00:20Z',
    });
  });

  it('Edge: an unknown tombstone is ignored and never becomes a message', async () => {
    const first = message('1');
    const h = harness({
      page: async () => ({ campaignId: CAMPAIGN_ID, messages: [first], hasMore: false }),
    });
    const socket = await connected(h);

    socket.emit({
      type: 'messages',
      campaign_id: CAMPAIGN_ID,
      messages: [wire(message('7', '', { deleted: true }))],
      has_more: false,
      deleted_has_more: false,
      synced_at: '2026-11-28T10:00:30Z',
    });
    await flush();

    expect(h.chat.getSnapshot().messages.map((item) => item.id)).toEqual([first.id]);
  });

  it('Edge: deleted_has_more chains the resume with the deleted cursor and keeps the after', async () => {
    const first = message('1');
    const h = harness({
      page: async () => ({ campaignId: CAMPAIGN_ID, messages: [first], hasMore: false }),
    });
    const socket = await connected(h);

    socket.emit({
      type: 'messages',
      campaign_id: CAMPAIGN_ID,
      messages: [wire({ ...first, text: '', deleted: true })],
      has_more: false,
      deleted_has_more: true,
      deleted_cursor: '2026-11-28T10:00:20Z',
      synced_at: '2026-11-28T10:00:30Z',
    });

    expect(socket.frames()).toContainEqual({
      type: 'resume',
      campaign_id: CAMPAIGN_ID,
      after: first.id,
      deleted_after: '2026-11-28T10:00:20Z',
    });
  });

  it('Edge: 4001 refreshes the session and reconnects without waiting', async () => {
    const h = harness();
    const socket = await connected(h);
    socket.serverClose(4001);
    await flush();

    expect(h.refresh).toHaveBeenCalledTimes(1);
    expect(h.tickets).toBe(2);
    expect(h.sockets).toHaveLength(2);
  });

  it('Edge: 4002 opens no retry loop', async () => {
    const h = harness();
    const socket = await connected(h);
    socket.serverClose(4002);

    expect(h.chat.getSnapshot().connection).toBe('connection-limit');
    expect(h.timers).toHaveLength(0);
  });

  it('Edge: a 429 ticket waits with its Retry-After and opens no retry loop', async () => {
    const h = harness({
      ticket: () =>
        Promise.reject(
          new DomainFailure({
            kind: 'rateLimited',
            status: 429,
            code: 'RATE_LIMITED',
            retryAfterMs: 5000,
          }),
        ),
    });
    h.chat.start();
    await flush();

    const snapshot = h.chat.getSnapshot();
    expect(snapshot.connection).toBe('rate-limited');
    expect(snapshot.error).toMatchObject({ code: 'RATE_LIMITED', retryAfterSeconds: 5 });
    expect(h.timers).toHaveLength(0);
  });

  it('Edge: membership_ended ends the surface', async () => {
    const h = harness();
    const socket = await connected(h);
    socket.emit({
      type: 'unsubscribed',
      campaign_id: CAMPAIGN_ID,
      reason: 'membership_ended',
    });

    expect(h.chat.getSnapshot().ended).toBe(true);
    expect(h.chat.send('still there?')).toBeNull();
  });

  it('Edge: the client stops after the reconnect attempt cap and retry restarts it', async () => {
    const h = harness({
      ticket: () => Promise.reject(new DomainFailure({ kind: 'offline' })),
    });
    h.chat.start();
    await flush();

    for (let index = 0; index < 10; index += 1) {
      h.runTimer();
      await flush();
    }

    expect(h.chat.getSnapshot().connection).toBe('offline');

    h.chat.retry();
    await flush();
    expect(h.chat.getSnapshot().connection).toBe('reconnecting');
  });

  it('Edge: delete sends the message id', async () => {
    const h = harness();
    const socket = await connected(h);

    expect(h.chat.deleteMessage('m1')).toBe(true);
    expect(socket.frames()).toContainEqual({
      type: 'delete',
      campaign_id: CAMPAIGN_ID,
      message_id: 'm1',
    });
  });
});
