import type { ApiClient } from '../api/client';
import { DomainFailure } from '../api/errors';
import type { ChatMessage } from '../api/models/chat';
import type { CampaignRole } from '../api/models/campaign';
import { parseSocketData } from './protocol';

export const CHAT_MAX_TEXT_LENGTH = 1000;

const MAX_RECONNECT_ATTEMPTS = 10;
const BASE_RECONNECT_DELAY_MS = 1000;
const MAX_RECONNECT_DELAY_MS = 30000;

export type ChatConnection =
  | 'connecting'
  | 'ready'
  | 'reconnecting'
  | 'offline'
  | 'connection-limit'
  | 'rate-limited'
  | 'session-expired';

export interface ChatMember {
  readonly userId: string;
  readonly role: CampaignRole;
  readonly joinedAt: string;
}

export interface PendingChatMessage {
  readonly clientId: string;
  readonly text: string;
  readonly createdAt: string;
}

export interface ChatError {
  readonly code: string;
  readonly message: string;
  readonly clientId: string | undefined;
  readonly retryAfterSeconds: number | undefined;
  readonly receivedAt: number;
}

export interface CampaignChatSnapshot {
  readonly connection: ChatConnection;
  readonly member: ChatMember | null;
  readonly messages: readonly ChatMessage[];
  readonly pending: readonly PendingChatMessage[];
  readonly hasMore: boolean;
  readonly loadingOlder: boolean;
  readonly loadingHistory: boolean;
  readonly error: ChatError | null;
  readonly ended: boolean;
}

export interface ChatSocket {
  readonly readyState: number;
  send(data: string): void;
  close(): void;
  onopen: (() => void) | null;
  onmessage: ((event: { readonly data: unknown }) => void) | null;
  onclose: ((event: { readonly code: number }) => void) | null;
  onerror: (() => void) | null;
}

export type ChatSocketFactory = (url: string, protocols: readonly string[]) => ChatSocket;

export interface CampaignChatApi {
  createRealtimeTicket(): ReturnType<ApiClient['createRealtimeTicket']>;
  listChatMessages(campaignId: string, before?: string): ReturnType<ApiClient['listChatMessages']>;
}

export interface CampaignChatOptions {
  readonly campaignId: string;
  readonly baseUrl: string;
  readonly api: CampaignChatApi;
  readonly refreshSession: () => Promise<string | null>;
  readonly socketFactory?: ChatSocketFactory;
  readonly newClientId?: () => string;
  readonly random?: () => number;
  readonly setTimeout?: (callback: () => void, delay: number) => ReturnType<typeof setTimeout>;
  readonly clearTimeout?: (handle: ReturnType<typeof setTimeout>) => void;
}

function browserSocket(url: string, protocols: readonly string[]): ChatSocket {
  const socket = new WebSocket(url, [...protocols]);
  return {
    get readyState() {
      return socket.readyState;
    },
    send: (data) => socket.send(data),
    close: () => socket.close(),
    set onopen(handler: (() => void) | null) {
      socket.onopen = handler === null ? null : () => handler();
    },
    set onmessage(handler: ((event: { readonly data: unknown }) => void) | null) {
      socket.onmessage = handler === null ? null : (event) => handler({ data: event.data });
    },
    set onclose(handler: ((event: { readonly code: number }) => void) | null) {
      socket.onclose = handler === null ? null : (event) => handler({ code: event.code });
    },
    set onerror(handler: (() => void) | null) {
      socket.onerror = handler === null ? null : () => handler();
    },
  };
}

export function realtimeSocketUrl(baseUrl: string): string {
  const url = new URL(baseUrl);
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
  url.pathname = '/realtime/ws';
  url.search = '';
  url.hash = '';
  return url.toString();
}

function compareMessages(left: ChatMessage, right: ChatMessage): number {
  if (left.createdAt === right.createdAt) {
    return left.id < right.id ? -1 : left.id > right.id ? 1 : 0;
  }
  return left.createdAt < right.createdAt ? -1 : 1;
}

function mergeMessages(
  existing: readonly ChatMessage[],
  incoming: readonly ChatMessage[],
): ChatMessage[] {
  if (incoming.length === 0) {
    return [...existing];
  }
  const byId = new Map(existing.map((message) => [message.id, message]));
  for (const message of incoming) {
    byId.set(message.id, message);
  }
  return [...byId.values()].sort(compareMessages);
}

function applyTombstones(
  existing: readonly ChatMessage[],
  incoming: readonly ChatMessage[],
): ChatMessage[] {
  if (incoming.length === 0) {
    return [...existing];
  }
  const byId = new Map(existing.map((message) => [message.id, message]));
  let changed = false;
  for (const message of incoming) {
    if (byId.has(message.id)) {
      byId.set(message.id, message);
      changed = true;
    }
  }
  return changed ? [...byId.values()].sort(compareMessages) : [...existing];
}

function textLength(text: string): number {
  return [...text].length;
}

function newUUID(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  return `chat-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

export class CampaignChat {
  private readonly campaignId: string;
  private readonly baseUrl: string;
  private readonly api: CampaignChatApi;
  private readonly refreshSession: () => Promise<string | null>;
  private readonly socketFactory: ChatSocketFactory;
  private readonly newClientId: () => string;
  private readonly random: () => number;
  private readonly schedule: (callback: () => void, delay: number) => ReturnType<typeof setTimeout>;
  private readonly cancelSchedule: (handle: ReturnType<typeof setTimeout>) => void;

  private readonly listeners = new Set<() => void>();
  private snapshot: CampaignChatSnapshot = {
    connection: 'connecting',
    member: null,
    messages: [],
    pending: [],
    hasMore: false,
    loadingOlder: false,
    loadingHistory: false,
    error: null,
    ended: false,
  };

  private started = false;
  private stopped = false;
  private socket: ChatSocket | null = null;
  private reconnectAttempts = 0;
  private reconnectTimer: ReturnType<typeof setTimeout> | undefined;
  private historyLoaded = false;
  private historyRequested = false;
  private subscribed = false;
  private lastMessageId: string | undefined;
  private deletedAfter: string | undefined;
  private serverTimeOffsetMs = 0;

  constructor(options: CampaignChatOptions) {
    this.campaignId = options.campaignId;
    this.baseUrl = options.baseUrl;
    this.api = options.api;
    this.refreshSession = options.refreshSession;
    this.socketFactory = options.socketFactory ?? browserSocket;
    this.newClientId = options.newClientId ?? newUUID;
    this.random = options.random ?? Math.random;
    this.schedule = options.setTimeout ?? setTimeout;
    this.cancelSchedule = options.clearTimeout ?? clearTimeout;
  }

  getSnapshot = (): CampaignChatSnapshot => this.snapshot;

  subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };

  start(): void {
    if (this.started || this.stopped) {
      return;
    }
    this.started = true;
    void this.open();
  }

  stop(): void {
    this.stopped = true;
    this.cancelReconnect();
    const socket = this.socket;
    this.socket = null;
    this.subscribed = false;
    if (socket !== null) {
      socket.onopen = null;
      socket.onmessage = null;
      socket.onclose = null;
      socket.onerror = null;
      try {
        socket.close();
      } catch {}
    }
  }

  retry(): void {
    if (this.stopped) {
      return;
    }
    this.cancelReconnect();
    this.reconnectAttempts = 0;
    this.closeSocket();
    this.update({ connection: 'reconnecting', error: null });
    void this.open();
  }

  send(text: string): string | null {
    if (this.snapshot.ended) {
      return null;
    }
    if (text.trim().length === 0) {
      this.update({
        error: {
          code: 'MESSAGE_EMPTY',
          message: '',
          clientId: undefined,
          retryAfterSeconds: undefined,
          receivedAt: Date.now(),
        },
      });
      return null;
    }
    if (textLength(text) > CHAT_MAX_TEXT_LENGTH) {
      this.update({
        error: {
          code: 'MESSAGE_TOO_LONG',
          message: '',
          clientId: undefined,
          retryAfterSeconds: undefined,
          receivedAt: Date.now(),
        },
      });
      return null;
    }
    if (!this.canSend()) {
      this.update({
        error: {
          code: 'NOT_CONNECTED',
          message: '',
          clientId: undefined,
          retryAfterSeconds: undefined,
          receivedAt: Date.now(),
        },
      });
      return null;
    }

    const clientId = this.newClientId();
    const createdAt = new Date(Date.now() + this.serverTimeOffsetMs).toISOString();
    const pending = [...this.snapshot.pending, { clientId, text, createdAt }];
    this.update({ pending, error: null });
    this.sendEnvelope({ type: 'send', campaign_id: this.campaignId, client_id: clientId, text });
    return clientId;
  }

  deleteMessage(messageId: string): boolean {
    if (!this.canSend() || this.snapshot.ended) {
      return false;
    }
    this.sendEnvelope({
      type: 'delete',
      campaign_id: this.campaignId,
      message_id: messageId,
    });
    return true;
  }

  async loadOlder(): Promise<void> {
    if (
      this.snapshot.loadingOlder ||
      !this.snapshot.hasMore ||
      this.snapshot.messages.length === 0
    ) {
      return;
    }

    const before = this.snapshot.messages[0]?.id;
    if (before === undefined) {
      return;
    }

    this.update({ loadingOlder: true });
    try {
      const page = await this.api.listChatMessages(this.campaignId, before);
      if (this.stopped) {
        return;
      }
      this.update({
        messages: mergeMessages(this.snapshot.messages, page.messages),
        hasMore: page.hasMore,
        loadingOlder: false,
      });
    } catch {
      if (this.stopped) {
        return;
      }
      this.update({
        loadingOlder: false,
        error: {
          code: 'HISTORY_FAILED',
          message: '',
          clientId: undefined,
          retryAfterSeconds: undefined,
          receivedAt: Date.now(),
        },
      });
    }
  }

  async loadHistory(): Promise<void> {
    if (this.historyRequested || this.stopped) {
      return;
    }
    this.historyRequested = true;
    this.update({ loadingHistory: true, error: null });
    try {
      const page = await this.api.listChatMessages(this.campaignId);
      if (this.stopped) {
        return;
      }
      this.historyLoaded = true;
      const newest = page.messages[page.messages.length - 1];
      if (newest !== undefined) {
        this.lastMessageId = newest.id;
      }
      this.update({
        messages: mergeMessages(this.snapshot.messages, page.messages),
        hasMore: page.hasMore,
        loadingHistory: false,
      });
    } catch {
      if (this.stopped) {
        return;
      }
      this.historyRequested = false;
      this.update({
        loadingHistory: false,
        error: {
          code: 'HISTORY_FAILED',
          message: '',
          clientId: undefined,
          retryAfterSeconds: undefined,
          receivedAt: Date.now(),
        },
      });
    }
  }

  private canSend(): boolean {
    return this.subscribed && this.socket !== null && this.snapshot.connection === 'ready';
  }

  private async open(): Promise<void> {
    if (this.stopped) {
      return;
    }

    this.update({
      connection: this.reconnectAttempts === 0 ? 'connecting' : 'reconnecting',
      error: null,
    });

    let ticket: string;
    try {
      const issued = await this.api.createRealtimeTicket();
      ticket = issued.ticket;
    } catch (error) {
      this.handleTicketFailure(error);
      return;
    }

    if (this.stopped) {
      return;
    }

    let socket: ChatSocket;
    try {
      socket = this.socketFactory(realtimeSocketUrl(this.baseUrl), [
        'legnaris.realtime',
        `legnaris.ticket.${ticket}`,
      ]);
    } catch {
      this.scheduleReconnect();
      return;
    }

    this.socket = socket;
    this.subscribed = false;
    socket.onopen = () => {};
    socket.onmessage = (event) => {
      this.receive(event.data);
    };
    socket.onerror = () => {};
    socket.onclose = (event) => {
      this.handleClose(event.code);
    };
  }

  private updateServerOffset(syncedAt: string | undefined): void {
    const server = syncedAt === undefined ? NaN : Date.parse(syncedAt);
    if (Number.isFinite(server)) this.serverTimeOffsetMs = server - Date.now();
  }

  private receive(data: unknown): void {
    if (this.stopped) {
      return;
    }
    const event = parseSocketData(data);
    if (event === null) {
      return;
    }

    switch (event.type) {
      case 'ready':
        this.reconnectAttempts = 0;
        this.update({ connection: 'ready' });
        this.sendEnvelope({ type: 'subscribe', campaign_id: this.campaignId });
        return;
      case 'subscribed':
        if (event.campaignId !== this.campaignId) {
          return;
        }
        this.subscribed = true;
        if (this.deletedAfter === undefined && event.syncedAt !== undefined) {
          this.deletedAfter = event.syncedAt;
        }
        this.updateServerOffset(event.syncedAt);
        this.update({ member: event.member });
        if (!this.historyLoaded) {
          void this.loadHistory();
        }
        this.sendResume();
        return;
      case 'unsubscribed':
        if (event.campaignId === this.campaignId && event.reason === 'membership_ended') {
          this.subscribed = false;
          this.update({ ended: true, member: null });
          this.closeSocket();
        }
        return;
      case 'message':
        this.acceptMessage(event.clientId, event.message);
        return;
      case 'messages':
        this.acceptMessages(event);
        return;
      case 'deleted':
        this.update({ messages: applyTombstones(this.snapshot.messages, [event.message]) });
        return;
      case 'error':
        this.acceptError(event);
        return;
      case 'pong':
        return;
    }
  }

  private acceptMessage(clientId: string, message: ChatMessage): void {
    const pending =
      clientId === ''
        ? this.snapshot.pending
        : this.snapshot.pending.filter((item) => item.clientId !== clientId);
    this.lastMessageId = message.id;
    this.update({ pending, messages: mergeMessages(this.snapshot.messages, [message]) });
  }

  private acceptMessages(event: {
    readonly messages: readonly ChatMessage[];
    readonly hasMore: boolean;
    readonly deletedHasMore: boolean;
    readonly deletedCursor: string | undefined;
    readonly syncedAt: string | undefined;
    readonly afterCursor: string | undefined;
  }): void {
    const tombstones = event.messages.filter((message) => message.deleted === true);
    const fresh = event.messages.filter((message) => message.deleted !== true);
    const last = fresh[fresh.length - 1];
    if (event.afterCursor !== undefined) {
      this.lastMessageId = event.afterCursor;
    } else if (last !== undefined) {
      this.lastMessageId = last.id;
    }
    this.update({
      messages: applyTombstones(mergeMessages(this.snapshot.messages, fresh), tombstones),
      hasMore: this.snapshot.hasMore || event.hasMore,
    });

    if (event.deletedHasMore && event.deletedCursor !== undefined) {
      this.deletedAfter = event.deletedCursor;
    } else if (event.syncedAt !== undefined) {
      this.deletedAfter = event.syncedAt;
    }
    if (event.hasMore || event.deletedHasMore) {
      this.sendResume();
    }
  }

  private sendResume(): void {
    if (this.lastMessageId === undefined) {
      return;
    }
    this.sendEnvelope({
      type: 'resume',
      campaign_id: this.campaignId,
      after: this.lastMessageId,
      ...(this.deletedAfter === undefined ? {} : { deleted_after: this.deletedAfter }),
    });
  }

  private acceptError(event: {
    readonly code: string;
    readonly message: string;
    readonly campaignId: string | undefined;
    readonly clientId: string | undefined;
    readonly retryAfterSeconds: number | undefined;
  }): void {
    if (event.campaignId !== undefined && event.campaignId !== this.campaignId) {
      return;
    }
    const pending =
      event.clientId === undefined
        ? this.snapshot.pending
        : this.snapshot.pending.filter((item) => item.clientId !== event.clientId);
    this.update({
      pending,
      error: {
        code: event.code,
        message: event.message,
        clientId: event.clientId,
        retryAfterSeconds: event.retryAfterSeconds,
        receivedAt: Date.now(),
      },
    });
  }

  private handleTicketFailure(error: unknown): void {
    if (this.stopped) {
      return;
    }
    if (error instanceof DomainFailure) {
      if (error.kind === 'rateLimited') {
        const seconds =
          error.retryAfterMs === undefined
            ? undefined
            : Math.max(1, Math.ceil(error.retryAfterMs / 1000));
        this.update({
          connection: 'rate-limited',
          error: {
            code: 'RATE_LIMITED',
            message: '',
            clientId: undefined,
            retryAfterSeconds: seconds,
            receivedAt: Date.now(),
          },
        });
        return;
      }
      if (error.kind === 'connectionLimit') {
        this.update({ connection: 'connection-limit', error: null });
        return;
      }
      if (error.kind === 'unauthorized' || error.kind === 'forbidden') {
        this.update({ connection: 'session-expired', error: null });
        return;
      }
    }
    this.scheduleReconnect();
  }

  private handleClose(code: number): void {
    this.socket = null;
    this.subscribed = false;
    if (this.stopped) {
      return;
    }

    if (code === 4002) {
      this.update({ connection: 'connection-limit' });
      return;
    }
    if (code === 4001) {
      void this.refreshAndReconnect();
      return;
    }
    this.scheduleReconnect();
  }

  private async refreshAndReconnect(): Promise<void> {
    this.update({ connection: 'reconnecting' });
    try {
      const token = await this.refreshSession();
      if (this.stopped) {
        return;
      }
      if (token === null) {
        this.update({ connection: 'session-expired' });
        return;
      }
      this.reconnectAttempts = 0;
      void this.open();
    } catch {
      this.scheduleReconnect();
    }
  }

  private scheduleReconnect(): void {
    if (this.stopped || this.snapshot.ended) {
      return;
    }
    if (
      this.snapshot.connection === 'connection-limit' ||
      this.snapshot.connection === 'rate-limited' ||
      this.snapshot.connection === 'session-expired'
    ) {
      return;
    }

    this.reconnectAttempts += 1;
    if (this.reconnectAttempts > MAX_RECONNECT_ATTEMPTS) {
      this.update({ connection: 'offline' });
      return;
    }

    const delay = Math.min(
      MAX_RECONNECT_DELAY_MS,
      BASE_RECONNECT_DELAY_MS * 2 ** (this.reconnectAttempts - 1),
    );
    const jitter = Math.floor(this.random() * 250);
    this.update({ connection: 'reconnecting' });
    this.cancelReconnect();
    this.reconnectTimer = this.schedule(() => {
      this.reconnectTimer = undefined;
      void this.open();
    }, delay + jitter);
  }

  private cancelReconnect(): void {
    if (this.reconnectTimer !== undefined) {
      this.cancelSchedule(this.reconnectTimer);
      this.reconnectTimer = undefined;
    }
  }

  private closeSocket(): void {
    const socket = this.socket;
    this.socket = null;
    this.subscribed = false;
    if (socket !== null) {
      socket.onopen = null;
      socket.onmessage = null;
      socket.onclose = null;
      socket.onerror = null;
      try {
        socket.close();
      } catch {}
    }
  }

  private sendEnvelope(payload: Record<string, unknown>): void {
    const socket = this.socket;
    if (socket === null) {
      return;
    }
    try {
      socket.send(JSON.stringify(payload));
    } catch {
      this.scheduleReconnect();
    }
  }

  private update(changes: Partial<CampaignChatSnapshot>): void {
    this.snapshot = Object.freeze({ ...this.snapshot, ...changes });
    for (const listener of this.listeners) {
      listener();
    }
  }
}
