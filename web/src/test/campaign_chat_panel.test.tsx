import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { ChatMessage } from '../api/models/chat';
import { CampaignChat, chatDayLabel } from '../chat/chat_panel';
import type { CampaignChatHandle } from '../realtime/use_campaign_chat';
import type { ChatReadStore } from '../chat/chat_read_store';
import { createChatReadStore } from '../chat/chat_read_store';
import {
  createBrowserChatCollapsedStore,
  createChatCollapsedStore,
} from '../chat/chat_collapsed_store';
import { CHAT_MAX_TEXT_LENGTH } from '../realtime/campaign_chat';
import { message } from '../l10n/strings';
import { setPointerCoarse, setViewportWidth } from './match_media';

let chatState: CampaignChatHandle;

vi.mock('../realtime/use_campaign_chat', () => ({
  useCampaignChat: () => chatState,
}));

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';

function chatMessage(id: string, text: string, overrides: Partial<ChatMessage> = {}): ChatMessage {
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
    createdAt: '2026-11-28T10:00:00Z',
    deleted: false,
    ...overrides,
  };
}

function handle(overrides: Partial<CampaignChatHandle> = {}): CampaignChatHandle {
  return {
    connection: 'ready',
    member: { userId: 'u1', role: 'player', joinedAt: '2026-11-28T09:00:00Z' },
    messages: [],
    pending: [],
    hasMore: false,
    loadingOlder: false,
    loadingHistory: false,
    error: null,
    ended: false,
    send: vi.fn(() => 'client-1'),
    deleteMessage: vi.fn(() => true),
    loadOlder: vi.fn(() => Promise.resolve()),
    loadHistory: vi.fn(() => Promise.resolve()),
    retry: vi.fn(),
    ...overrides,
  };
}

function memoryStorage() {
  const values = new Map<string, string>();
  return {
    getItem: (key: string) => values.get(key) ?? null,
    setItem: (key: string, value: string) => {
      values.set(key, value);
    },
  };
}

function seedUnread(store: ChatReadStore, unread: number, lastReadId: string) {
  store.markRead(CAMPAIGN_ID, {
    id: lastReadId,
    createdAt: '2026-11-28T10:00:00Z',
  });
  store.setUnread(CAMPAIGN_ID, unread);
}

function renderChat(
  overrides: Partial<CampaignChatHandle> = {},
  readStore: ChatReadStore = createChatReadStore(memoryStorage()),
  collapsedStore = createChatCollapsedStore(memoryStorage()),
) {
  chatState = handle(overrides);
  return {
    ...render(
      <CampaignChat
        campaignId={CAMPAIGN_ID}
        readStore={readStore}
        collapsedStore={collapsedStore}
      />,
    ),
    readStore,
    collapsedStore,
  };
}

function rerenderChat(view: ReturnType<typeof renderChat>, overrides: Partial<CampaignChatHandle>) {
  chatState = { ...chatState, ...overrides };
  view.rerender(
    <CampaignChat
      campaignId={CAMPAIGN_ID}
      readStore={view.readStore}
      collapsedStore={view.collapsedStore}
    />,
  );
}

beforeEach(() => {
  setViewportWidth(1280);
});

afterEach(() => {
  document.body.classList.remove('lg-chat-open', 'lg-chat-collapsed');
  Object.defineProperty(document, 'visibilityState', {
    configurable: true,
    get: () => 'visible',
  });
  vi.useRealTimers();
});

describe('CampaignChat', () => {
  it('Edge: a tombstone from a resume renders removed and keeps no text', () => {
    renderChat({
      messages: [
        chatMessage('9', '', {
          deleted: true,
          author: { userId: 'u2', username: 'tomas', role: 'player', deleted: true },
        }),
      ],
    });

    expect(screen.getByText('Message removed')).toBeInTheDocument();
    expect(screen.queryByText('The door opens.')).toBeNull();
  });

  it('Error: a ticket 429 reads as a wait with its Retry-After, not a connection limit', () => {
    renderChat({
      connection: 'rate-limited',
      error: {
        code: 'RATE_LIMITED',
        message: '',
        clientId: undefined,
        retryAfterSeconds: 60,
        receivedAt: Date.now(),
      },
    });

    expect(screen.getByText(message('chat.ticketRateLimitedNotice'))).toBeInTheDocument();
    expect(screen.getAllByText(/^\d+s$/).length).toBeGreaterThan(0);
    expect(screen.getByRole('button', { name: message('chat.retry') })).toBeDisabled();
    expect(screen.queryByText(message('chat.connectionLimit'))).toBeNull();
  });

  it('Edge: a ticket 429 without a Retry-After lets the person retry at once', () => {
    renderChat({
      connection: 'rate-limited',
      error: {
        code: 'RATE_LIMITED',
        message: '',
        clientId: undefined,
        retryAfterSeconds: undefined,
        receivedAt: Date.now(),
      },
    });

    expect(screen.getByText(message('chat.ticketRateLimitedNotice'))).toBeInTheDocument();
    expect(screen.getByRole('button', { name: message('chat.retry') })).toBeEnabled();
  });

  it('Error: a failed history hides the empty state', () => {
    renderChat({
      error: {
        code: 'HISTORY_FAILED',
        message: '',
        clientId: undefined,
        retryAfterSeconds: undefined,
        receivedAt: Date.now(),
      },
    });

    expect(screen.queryByText(message('chat.empty'))).toBeNull();
    expect(screen.getByText(message('chat.historyFailed'))).toBeInTheDocument();
  });

  it('Edge: a message over the limit marks the counter and blocks Send', () => {
    renderChat();
    const composer = screen.getByRole('textbox', { name: message('chat.messageLabel') });
    fireEvent.change(composer, { target: { value: 'x'.repeat(CHAT_MAX_TEXT_LENGTH + 1) } });

    expect(screen.getByText(`${CHAT_MAX_TEXT_LENGTH + 1}/${CHAT_MAX_TEXT_LENGTH}`)).toHaveClass(
      'lg-chat__count--over',
    );
    expect(screen.getByRole('button', { name: message('chat.send') })).toBeDisabled();
  });

  it('Edge: a skewed receipt never counts past the returned Retry-After', () => {
    renderChat({
      connection: 'rate-limited',
      error: {
        code: 'RATE_LIMITED',
        message: '',
        clientId: undefined,
        retryAfterSeconds: 5,
        receivedAt: Date.now() + 1000,
      },
    });

    expect(screen.getByText('5s')).toBeInTheDocument();
    expect(screen.queryByText('6s')).toBeNull();
  });

  it('Error: the composer does not repeat the ticket rate limit', () => {
    renderChat({
      connection: 'rate-limited',
      error: {
        code: 'RATE_LIMITED',
        message: '',
        clientId: undefined,
        retryAfterSeconds: 5,
        receivedAt: Date.now(),
      },
    });

    expect(screen.queryByText(message('chat.rateLimitedNotice'))).toBeNull();
  });

  it('Happy path: draws the conversation and the message metadata', () => {
    renderChat({
      messages: [
        chatMessage('1', 'The door opens.', {
          author: { userId: 'u2', username: 'mara', role: 'gm', deleted: false },
        }),
        chatMessage('2', 'Acknowledged.'),
        chatMessage('3', '', { deleted: true }),
        chatMessage('4', 'Old words', {
          author: { userId: 'u3', username: 'gone', role: 'player', deleted: true },
        }),
      ],
    });

    expect(screen.getByRole('heading', { name: 'Campaign chat' })).toBeInTheDocument();
    expect(screen.getByText('The door opens.')).toBeInTheDocument();
    expect(screen.getByText('GM')).toBeInTheDocument();
    expect(screen.getByText('Message removed')).toBeInTheDocument();
    expect(screen.getByText('Ex-member')).toBeInTheDocument();
    expect(document.body).toHaveClass('lg-chat-open');
  });

  it('Happy path: consecutive messages from one author share a header', () => {
    renderChat({
      messages: [
        chatMessage('1', 'First', { createdAt: '2026-11-28T10:00:00Z' }),
        chatMessage('2', 'Second', { createdAt: '2026-11-28T10:02:00Z' }),
        chatMessage('3', 'Third', { createdAt: '2026-11-28T10:04:00Z' }),
      ],
    });

    expect(document.querySelectorAll('.lg-chat__meta')).toHaveLength(1);
    expect(document.querySelectorAll('.lg-chat__message--grouped')).toHaveLength(2);
    expect(screen.getAllByText('tomas')).toHaveLength(3);
    expect(document.querySelectorAll('time')).toHaveLength(3);
  });

  it('Edge: a five-minute gap or another author starts a new header', () => {
    renderChat({
      messages: [
        chatMessage('1', 'First', { createdAt: '2026-11-28T10:00:00Z' }),
        chatMessage('2', 'Later', { createdAt: '2026-11-28T10:06:00Z' }),
        chatMessage('3', 'Other', {
          createdAt: '2026-11-28T10:06:30Z',
          author: { userId: 'u3', username: 'tomas', role: 'player', deleted: false },
        }),
      ],
    });

    expect(document.querySelectorAll('.lg-chat__meta')).toHaveLength(3);
    expect(document.querySelectorAll('.lg-chat__message--grouped')).toHaveLength(0);
  });

  it('Edge: a removed message and an ex-member stay clear in their own groups', () => {
    renderChat({
      messages: [
        chatMessage('1', 'First', { createdAt: '2026-11-28T10:00:00Z' }),
        chatMessage('2', '', { createdAt: '2026-11-28T10:01:00Z', deleted: true }),
        chatMessage('3', 'Back', { createdAt: '2026-11-28T10:02:00Z' }),
        chatMessage('4', 'Gone', {
          createdAt: '2026-11-28T10:03:00Z',
          author: { userId: 'u3', username: 'gone', role: 'player', deleted: true },
        }),
      ],
    });

    expect(document.querySelectorAll('.lg-chat__meta')).toHaveLength(4);
    expect(screen.getByText('Message removed')).toBeInTheDocument();
    expect(screen.getByText('Ex-member')).toBeInTheDocument();
  });

  it('Edge: two ex-member messages from the same author keep their own headers', () => {
    const exMember = { userId: 'u2', username: 'gone', role: 'player' as const, deleted: true };
    renderChat({
      messages: [
        chatMessage('1', 'Gone', { author: exMember }),
        chatMessage('2', 'Still gone', { author: exMember }),
      ],
    });

    expect(document.querySelectorAll('.lg-chat__meta')).toHaveLength(2);
    expect(screen.getAllByText('Ex-member')).toHaveLength(2);
  });

  it('Edge: grouped messages keep their own delete control for a GM', () => {
    renderChat({
      member: { userId: 'u1', role: 'gm', joinedAt: '2026-11-28T09:00:00Z' },
      messages: [
        chatMessage('1', 'First', { createdAt: '2026-11-28T10:00:00Z' }),
        chatMessage('2', 'Second', { createdAt: '2026-11-28T10:01:00Z' }),
      ],
    });

    expect(document.querySelectorAll('.lg-chat__delete')).toHaveLength(2);
    expect(document.querySelectorAll('.lg-chat__delete--floating')).toHaveLength(1);
  });

  it('Happy path: sends on Enter and clears the field', async () => {
    const user = userEvent.setup();
    const send = vi.fn(() => 'client-1');
    renderChat({ send });
    const field = screen.getByRole('textbox', { name: 'Message' });

    await user.type(field, 'Ready when you are.');
    await user.keyboard('{Enter}');

    expect(send).toHaveBeenCalledWith('Ready when you are.');
    expect(field).toHaveValue('');
  });

  it('Edge: Shift+Enter keeps the newline and does not send', async () => {
    const user = userEvent.setup();
    const send = vi.fn(() => 'client-1');
    renderChat({ send });
    const field = screen.getByRole('textbox', { name: 'Message' });

    await user.type(field, 'First');
    await user.keyboard('{Shift>}{Enter}{/Shift}');

    expect(send).not.toHaveBeenCalled();
    expect(field).toHaveValue('First\n');
  });

  it('Edge: a refused send keeps the typed text', async () => {
    const user = userEvent.setup();
    renderChat({ send: vi.fn(() => null) });
    const field = screen.getByRole('textbox', { name: 'Message' });

    await user.type(field, 'Keep me');
    await user.click(screen.getByRole('button', { name: 'Send' }));

    expect(field).toHaveValue('Keep me');
  });

  it('Edge: RATE_LIMITED shows the wait and disables Send', async () => {
    renderChat({
      error: {
        code: 'RATE_LIMITED',
        message: 'slow down',
        clientId: 'c1',
        retryAfterSeconds: 7,
        receivedAt: Date.now(),
      },
    });

    expect(screen.getByRole('alert')).toHaveTextContent(
      'Too many messages. Wait a moment before sending again.',
    );
    expect(screen.getByText('7s')).toHaveAttribute('aria-hidden', 'true');
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled();
  });

  it('Edge: an asynchronous send error restores the typed text and clearing it sticks', async () => {
    const user = userEvent.setup();
    const send = vi.fn(() => 'client-1');
    const view = renderChat({ send });
    const field = screen.getByRole('textbox', { name: 'Message' });

    await user.type(field, 'Keep me');
    await user.keyboard('{Enter}');
    expect(field).toHaveValue('');

    rerenderChat(view, {
      send,
      error: {
        code: 'RATE_LIMITED',
        message: 'slow down',
        clientId: 'client-1',
        retryAfterSeconds: 7,
        receivedAt: Date.now(),
      },
    });

    expect(field).toHaveValue('Keep me');
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled();

    await user.clear(field);

    expect(field).toHaveValue('');
  });

  it('Edge: 1024 px uses the phone sheet, not the desktop column', () => {
    setViewportWidth(1024);
    renderChat();
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Open campaign chat' })).toBeInTheDocument();
    expect(document.querySelector('.lg-chat-fab')).not.toBeNull();
  });

  it('Edge: the phone chat entry moves into the sheet header slot with its unread badge', async () => {
    setViewportWidth(390);
    const slot = document.createElement('span');
    slot.setAttribute('data-sheet-chat', '');
    document.body.append(slot);
    const readStore = createChatReadStore(memoryStorage());
    seedUnread(readStore, 3, '0');

    renderChat({}, readStore);

    await waitFor(() => {
      expect(
        within(slot).getByRole('button', {
          name: 'Open campaign chat, 3 unread messages',
        }),
      ).toBeInTheDocument();
    });
    expect(within(slot).getByText('3')).toBeInTheDocument();
    expect(document.querySelector('.lg-chat-fab')).toBeNull();

    act(() => {
      slot.remove();
    });
  });

  it('Happy path: load earlier messages appears and calls the history page', async () => {
    const user = userEvent.setup();
    const loadOlder = vi.fn(() => Promise.resolve());
    renderChat({ hasMore: true, messages: [chatMessage('1', 'Newest')], loadOlder });

    await user.click(screen.getByRole('button', { name: 'Load earlier messages' }));

    expect(loadOlder).toHaveBeenCalledTimes(1);
  });

  it('Edge: the empty conversation explains itself', () => {
    renderChat();
    expect(screen.getByText('No messages yet. Say hello.')).toBeInTheDocument();
  });

  it('Happy path: a GM can delete another author and confirms first', async () => {
    const user = userEvent.setup();
    const deleteMessage = vi.fn(() => true);
    renderChat({
      member: { userId: 'u1', role: 'gm', joinedAt: '2026-11-28T09:00:00Z' },
      messages: [chatMessage('m1', 'Something')],
      deleteMessage,
    });

    await user.click(screen.getByRole('button', { name: 'Delete message from tomas' }));
    expect(screen.getByRole('dialog', { name: 'Delete this message?' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Delete message' }));

    expect(deleteMessage).toHaveBeenCalledWith('m1');
  });

  it('Edge: a player cannot delete another author', () => {
    renderChat({ messages: [chatMessage('m1', 'Something')] });
    expect(
      screen.queryByRole('button', { name: 'Delete message from tomas' }),
    ).not.toBeInTheDocument();
  });

  it('Happy path: the desktop panel collapses and reopens with focus kept', async () => {
    const user = userEvent.setup();
    renderChat();

    await user.click(screen.getByRole('button', { name: 'Collapse campaign chat' }));

    expect(screen.queryByRole('heading', { name: 'Campaign chat' })).not.toBeInTheDocument();
    expect(document.body).toHaveClass('lg-chat-collapsed');
    expect(screen.getByRole('button', { name: 'Open campaign chat' })).toHaveFocus();

    await user.click(screen.getByRole('button', { name: 'Open campaign chat' }));

    expect(screen.getByRole('heading', { name: 'Campaign chat' })).toHaveFocus();
    expect(document.body).not.toHaveClass('lg-chat-collapsed');
  });

  it('Happy path: a new message is announced in a polite live region', () => {
    const view = renderChat({ messages: [chatMessage('m1', 'First')] });
    rerenderChat(view, {
      messages: [chatMessage('m1', 'First'), chatMessage('m2', 'Second')],
    });

    expect(screen.getByText('New message from tomas: Second')).toHaveAttribute(
      'aria-live',
      'polite',
    );
  });

  it('Edge: the composer names the 1000-character limit', () => {
    renderChat();
    expect(screen.getByRole('textbox', { name: 'Message' })).toHaveAccessibleDescription(
      'Up to 1000 characters.',
    );
  });

  it('Happy path: the phone shows the stored unread count and clears it on open', async () => {
    setViewportWidth(390);
    const readStore = createChatReadStore(memoryStorage());
    seedUnread(readStore, 3, 'm0');
    const user = userEvent.setup();
    renderChat({ messages: [chatMessage('m1', 'Phone message')] }, readStore);

    const button = screen.getByRole('button', {
      name: 'Open campaign chat, 3 unread messages',
    });
    expect(within(button).getByText('3')).toBeInTheDocument();

    await user.click(button);

    expect(await screen.findByRole('button', { name: 'Open campaign chat' })).toBeInTheDocument();
    expect(screen.queryByText('3')).not.toBeInTheDocument();
  });

  it('Happy path: a message arriving while the phone sheet is closed raises the badge', async () => {
    setViewportWidth(390);
    const readStore = createChatReadStore(memoryStorage());
    seedUnread(readStore, 0, 'm1');
    const user = userEvent.setup();
    const view = renderChat({ messages: [chatMessage('m1', 'First')] }, readStore);
    await user.click(screen.getByRole('button', { name: 'Open campaign chat' }));
    await user.keyboard('{Escape}');

    rerenderChat(view, {
      messages: [chatMessage('m1', 'First'), chatMessage('m2', 'Second')],
    });

    expect(
      await screen.findByRole('button', {
        name: 'Open campaign chat, 1 unread message',
      }),
    ).toBeInTheDocument();
  });

  it('Edge: a hidden tab does not mark the chat read', async () => {
    Object.defineProperty(document, 'visibilityState', {
      configurable: true,
      get: () => 'hidden',
    });
    const user = userEvent.setup();
    const readStore = createChatReadStore(memoryStorage());
    seedUnread(readStore, 2, 'm0');
    renderChat({ messages: [chatMessage('m1', 'While away')] }, readStore);

    await user.click(screen.getByRole('button', { name: 'Collapse campaign chat' }));

    expect(
      screen.getByRole('button', { name: 'Open campaign chat, 2 unread messages' }),
    ).toBeInTheDocument();
  });

  it('Happy path: the collapsed desktop rail carries the unread count', async () => {
    const user = userEvent.setup();
    const view = renderChat({ messages: [chatMessage('m1', 'Read')] });
    await user.click(screen.getByRole('button', { name: 'Collapse campaign chat' }));

    rerenderChat(view, {
      messages: [chatMessage('m1', 'Read'), chatMessage('m2', 'New')],
    });

    expect(
      await screen.findByRole('button', { name: 'Open campaign chat, 1 unread message' }),
    ).toBeInTheDocument();
  });

  it('Happy path: the phone uses a bottom sheet', async () => {
    setViewportWidth(390);
    const user = userEvent.setup();
    renderChat({ messages: [chatMessage('1', 'Phone message')] });

    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Open campaign chat' }));

    const dialog = screen.getByRole('dialog', { name: 'Campaign chat' });
    expect(within(dialog).getByText('Phone message')).toBeInTheDocument();
    expect(dialog).toHaveFocus();

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog', { name: 'Campaign chat' })).not.toBeInTheDocument();
  });
});

describe('CampaignChat draft (LGN-775)', () => {
  const LAYOUTS = [
    { layout: 'phone', width: 390 },
    { layout: 'desktop', width: 1280 },
  ];
  const field = () => screen.getByRole('textbox', { name: 'Message' });
  const resize = (width: number) => act(() => setViewportWidth(width));

  async function open(user: ReturnType<typeof userEvent.setup>) {
    await user.click(screen.getByRole('button', { name: 'Open campaign chat' }));
  }

  async function close(user: ReturnType<typeof userEvent.setup>) {
    const phone = screen.queryByRole('dialog') !== null;
    await user.click(
      screen.getByRole('button', { name: phone ? 'Close' : 'Collapse campaign chat' }),
    );
    expect(screen.queryByRole('textbox')).toBeNull();
  }

  async function start(width: number) {
    setViewportWidth(width);
    const user = userEvent.setup();
    const view = renderChat();
    if (width === 390) await open(user);
    return { user, view };
  }

  it.each(LAYOUTS)('Edge: on $layout, erased and sent text do not come back', async ({ width }) => {
    const { user } = await start(width);
    await user.type(field(), 'Never mind');
    await user.clear(field());
    await close(user);
    await open(user);
    expect(field()).toHaveValue('');

    await user.type(field(), 'Gone{Enter}');
    await close(user);
    await open(user);
    expect(field()).toHaveValue('');
  });

  it.each(LAYOUTS)(
    'Error: on $layout, a message refused while closed is there on reopening',
    async ({ width }) => {
      const { user, view } = await start(width);
      await user.type(field(), 'Keep me{Enter}');
      await close(user);
      const error = {
        code: 'RATE_LIMITED',
        message: '',
        clientId: 'client-1',
        retryAfterSeconds: 7,
        receivedAt: Date.now(),
      };
      rerenderChat(view, { error });
      rerenderChat(view, { error: null });
      await open(user);
      expect(field()).toHaveValue('Keep me');

      await user.clear(field());
      await close(user);
      await open(user);
      expect(field()).toHaveValue('');
    },
  );

  it.each([
    { typed: 'Second', kept: 'Second' },
    { typed: 'x{Backspace}', kept: 'First' },
  ])('Edge: typing $typed before a refusal leaves $kept', async ({ typed, kept }) => {
    const { user, view } = await start(1280);
    await user.type(field(), 'First{Enter}');
    await user.type(field(), typed);
    rerenderChat(view, {
      error: {
        code: 'FORBIDDEN',
        message: '',
        clientId: 'client-1',
        retryAfterSeconds: undefined,
        receivedAt: Date.now(),
      },
    });
    expect(field()).toHaveValue(kept);
  });

  it('Edge: the draft is kept when the layout changes between phone and desktop', async () => {
    const { user } = await start(1280);
    await user.type(field(), 'Half a thought');
    resize(390);
    await open(user);
    expect(field()).toHaveValue('Half a thought');
    resize(1280);
    expect(field()).toHaveValue('Half a thought');
  });

  it.each(LAYOUTS)(
    'Happy path: on $layout, the draft is kept after reopening',
    async ({ width }) => {
      const { user } = await start(width);
      await user.type(field(), 'Half a thought');
      await close(user);
      await open(user);
      expect(field()).toHaveValue('Half a thought');
    },
  );
});

describe('CampaignChat (LGN-761 part 1)', () => {
  it.each([390, 1280])('Happy path: touch at %i px adds a line on Enter', async (width) => {
    setViewportWidth(width);
    setPointerCoarse(true);
    const user = userEvent.setup();
    const send = vi.fn(() => 'client-1');
    renderChat({ send });
    if (width === 390) {
      await user.click(screen.getByRole('button', { name: 'Open campaign chat' }));
    }
    const composer = screen.getByRole('textbox', { name: 'Message' });
    await user.type(composer, 'First line{Enter}Second line');
    expect(send).not.toHaveBeenCalled();
    expect(composer).toHaveValue('First line\nSecond line');
    await user.click(screen.getByRole('button', { name: 'Send' }));
    expect(send).toHaveBeenCalledWith('First line\nSecond line');
    expect(composer).toHaveValue('');
  });

  it('Happy path: a mouse in a narrow window keeps the phone layout and sends on Enter', async () => {
    setViewportWidth(390);
    setPointerCoarse(false);
    const user = userEvent.setup();
    const send = vi.fn(() => 'client-1');
    renderChat({ send });
    await user.click(screen.getByRole('button', { name: 'Open campaign chat' }));
    const composer = screen.getByRole('textbox', { name: 'Message' });
    await user.type(composer, 'Send me{Enter}');
    expect(send).toHaveBeenCalledWith('Send me');
    expect(composer).toHaveValue('');
    expect(screen.getByRole('dialog', { name: 'Campaign chat' })).toBeInTheDocument();
  });

  it('Happy path: a restored collapsed chat waits for history and counts its backlog', () => {
    const readStore = createChatReadStore(memoryStorage());
    const collapsedStore = createChatCollapsedStore(memoryStorage());
    const first = renderChat({}, readStore, collapsedStore);
    fireEvent.click(screen.getByRole('button', { name: 'Collapse campaign chat' }));
    expect(readStore.read(CAMPAIGN_ID).lastReadId).toBeNull();
    first.unmount();
    const later = chatMessage('m2', 'Later');
    const view = renderChat({ messages: [later], loadingHistory: true }, readStore, collapsedStore);
    rerenderChat(view, { messages: [chatMessage('m1', 'Old'), later], loadingHistory: false });
    expect(
      screen.getByRole('button', { name: 'Open campaign chat, 2 unread messages' }),
    ).toBeInTheDocument();
  });

  it('Edge: a collapsed backlog with own messages caps a partial page', () => {
    const readStore = createChatReadStore(memoryStorage());
    const collapsedStore = createChatCollapsedStore(memoryStorage());
    collapsedStore.setCollapsed(CAMPAIGN_ID, true);
    const own = chatMessage('m0', 'Mine', {
      author: { userId: 'u1', username: 'me', role: 'player', deleted: false },
    });
    renderChat(
      { messages: [own, chatMessage('m1', 'Theirs')], hasMore: true },
      readStore,
      collapsedStore,
    );
    expect(
      screen.getByRole('button', { name: 'Open campaign chat, 2+ unread messages' }),
    ).toBeInTheDocument();
  });

  it('Edge: a phone closed sheet counts a live message without a read marker', () => {
    setViewportWidth(390);
    const readStore = createChatReadStore(memoryStorage());
    const view = renderChat({ messages: [chatMessage('m1', 'First')] }, readStore);
    expect(screen.getByRole('button', { name: 'Open campaign chat' })).toBeInTheDocument();
    rerenderChat(view, { messages: [chatMessage('m1', 'First'), chatMessage('m2', 'Next')] });
    expect(screen.getByRole('button', { name: /1 unread message/ })).toBeInTheDocument();
  });

  it('Happy path: a first visit opens the panel and marks its history read', () => {
    const { readStore } = renderChat({ messages: [chatMessage('m1', 'First')] });
    expect(screen.getByRole('heading', { name: 'Campaign chat' })).toBeInTheDocument();
    expect(readStore.read(CAMPAIGN_ID)).toMatchObject({ lastReadId: 'm1', unread: 0 });
  });

  it('Happy path: a restored collapsed desktop chat does not take focus and reopens persistently', () => {
    const store = createBrowserChatCollapsedStore();
    chatState = handle();
    const first = render(
      <CampaignChat campaignId={CAMPAIGN_ID} readStore={createChatReadStore(memoryStorage())} />,
    );
    fireEvent.click(screen.getByRole('button', { name: 'Collapse campaign chat' }));
    expect(store.read(CAMPAIGN_ID)).toBe(true);
    expect(store.read('other-campaign')).toBe(false);
    first.unmount();
    const away = document.createElement('button');
    document.body.append(away);
    away.focus();
    chatState = handle();
    render(
      <CampaignChat campaignId={CAMPAIGN_ID} readStore={createChatReadStore(memoryStorage())} />,
    );
    expect(screen.queryByRole('heading', { name: 'Campaign chat' })).not.toBeInTheDocument();
    expect(away).toHaveFocus();
    expect(document.body).toHaveClass('lg-chat-collapsed');
    fireEvent.click(screen.getByRole('button', { name: 'Open campaign chat' }));
    expect(screen.getByRole('heading', { name: 'Campaign chat' })).toHaveFocus();
    expect(store.read(CAMPAIGN_ID)).toBe(false);
    away.remove();
  });
});

describe('CampaignChat (LGN-761 part 2)', () => {
  const at = (day: number, hour: number, minute = 0) =>
    new Date(2026, 10, day, hour, minute).toISOString();
  function setScroll(list: HTMLElement, scrollTop: number) {
    Object.defineProperties(list, {
      scrollHeight: { configurable: true, value: 1000 },
      clientHeight: { configurable: true, value: 300 },
      scrollTop: { configurable: true, writable: true, value: scrollTop },
    });
  }

  async function startChat(width: number, overrides: Partial<CampaignChatHandle> = {}) {
    setViewportWidth(width);
    const user = userEvent.setup();
    const first = chatMessage('m1', 'First', { createdAt: at(28, 10) });
    const view = renderChat({ messages: [first], ...overrides });
    if (width === 390) await user.click(screen.getByRole('button', { name: 'Open campaign chat' }));
    const list = screen.getByRole('list', { name: message('chat.messagesLabel') });
    return { user, view, first, list };
  }

  it('Edge: day separators mark a day change, share a same-day label and skip invalid dates', () => {
    renderChat({
      messages: [
        chatMessage('1', 'Morning', { createdAt: at(28, 10) }),
        chatMessage('2', 'Same day', { createdAt: at(28, 10, 2) }),
        chatMessage('3', 'Next day', { createdAt: at(29, 0, 1) }),
        chatMessage('4', 'Unreadable', { createdAt: 'not a date' }),
        chatMessage('5', 'Back', { createdAt: at(29, 0, 2) }),
      ],
    });
    expect(Array.from(document.querySelectorAll('.lg-chat__day'), (e) => e.textContent)).toEqual([
      chatDayLabel(at(28, 10)),
      chatDayLabel(at(29, 0, 1)),
    ]);
  });

  it.each([1280, 390])(
    'Happy path: at %i px the control appears only while scrolled up and jumps to the latest',
    async (width) => {
      const { user, view, first, list } = await startChat(width);
      setScroll(list, 700);
      fireEvent.scroll(list);
      const next = chatMessage('m2', 'Next', { createdAt: at(28, 10, 1) });
      rerenderChat(view, { messages: [first, next] });
      expect(screen.queryByRole('button', { name: /new message/ })).toBeNull();

      setScroll(list, 200);
      fireEvent.scroll(list);
      const later = chatMessage('m3', 'Later', { createdAt: at(28, 10, 2) });
      rerenderChat(view, { messages: [first, next, later] });
      const pill = screen.getByRole('button', { name: '1 new message' });
      pill.focus();
      await user.keyboard('{Enter}');
      expect(list.scrollTop).toBe(1000);
      expect(list).toHaveFocus();
      expect(screen.queryByRole('button', { name: '1 new message' })).toBeNull();

      setScroll(list, 200);
      fireEvent.scroll(list);
      const newest = chatMessage('m4', 'Newest', { createdAt: at(28, 10, 3) });
      rerenderChat(view, { messages: [first, next, later, newest] });
      expect(screen.getByRole('button', { name: '1 new message' })).toBeInTheDocument();
      await user.type(screen.getByRole('textbox', { name: 'Message' }), 'Mine{Enter}');
      expect(screen.queryByRole('button', { name: '1 new message' })).toBeNull();
    },
  );

  it("Edge: only other members' new messages count, earlier pages do not, and removals lower the count", async () => {
    const { user, view, first, list } = await startChat(1280, { hasMore: true });
    setScroll(list, 200);
    fireEvent.scroll(list);
    await user.click(screen.getByRole('button', { name: message('chat.loadEarlier') }));
    const older = chatMessage('m0', 'Older', { createdAt: at(28, 9, 50) });
    rerenderChat(view, { messages: [older, first], hasMore: false });
    expect(screen.queryByRole('button', { name: /new message/ })).toBeNull();

    const me = { userId: 'u1', username: 'me', role: 'player' as const, deleted: false };
    const ines = { userId: 'u3', username: 'ines', role: 'player' as const, deleted: false };
    const own = chatMessage('m2', 'Mine', { createdAt: at(28, 10, 1), author: me });
    const theirs = chatMessage('m3', 'Theirs', { createdAt: at(28, 10, 2) });
    const gone = chatMessage('m4', '', { createdAt: at(28, 10, 3), deleted: true });
    const again = chatMessage('m5', 'Again', { createdAt: at(28, 10, 4), author: ines });
    const messages = [older, first, own, theirs, gone, again];
    rerenderChat(view, { messages, hasMore: false });
    expect(screen.getByRole('button', { name: '2 new messages' })).toBeInTheDocument();

    const tombstone = messages.map((source) =>
      source.id === 'm5' ? { ...source, deleted: true } : source,
    );
    rerenderChat(view, { messages: tombstone, hasMore: false });
    expect(screen.getByRole('button', { name: '1 new message' })).toBeInTheDocument();
    setScroll(list, 700);
    fireEvent.scroll(list);
    expect(screen.queryByRole('button', { name: /new messages?/ })).toBeNull();
  });

  it('Edge: reconnect messages inserted before a received message count', async () => {
    const { view, first, list } = await startChat(1280);
    setScroll(list, 200);
    fireEvent.scroll(list);
    const m2 = chatMessage('m2', 'Two', { createdAt: at(28, 10, 1) });
    const m3 = chatMessage('m3', 'Three', { createdAt: at(28, 10, 2) });
    const m4 = chatMessage('m4', 'Four', { createdAt: at(28, 10, 4) });
    rerenderChat(view, { messages: [first, m4] });
    rerenderChat(view, { messages: [first, m2, m3, m4] });
    expect(screen.getByRole('button', { name: '3 new messages' })).toBeInTheDocument();
  });

  it('Edge: an acknowledged message scrolls to the bottom even when the total stays the same', async () => {
    const { view, list } = await startChat(1280);
    const author = { userId: 'u1', username: 'me', role: 'player' as const, deleted: false };
    const own = chatMessage('m9', 'Mine', { createdAt: at(28, 10), author });
    rerenderChat(view, {
      messages: [own],
      pending: [{ clientId: 'c1', text: 'Next', createdAt: at(28, 10, 2) }],
    });
    expect(document.querySelector('.lg-chat__message--pending')).toHaveClass(
      'lg-chat__message--grouped',
    );
    const ahead = chatMessage('m10', 'Ahead', { createdAt: at(28, 10, 1), author });
    rerenderChat(view, {
      messages: [ahead],
      pending: [{ clientId: 'c2', text: 'Later', createdAt: at(28, 10, 2) }],
    });
    expect(document.querySelector('.lg-chat__message--pending')).toHaveClass(
      'lg-chat__message--grouped',
    );
    setScroll(list, 700);
    fireEvent.scroll(list);
    const next = chatMessage('m11', 'Next', { createdAt: at(28, 10, 1) });
    rerenderChat(view, { messages: [own, next], pending: [] });
    expect(list.scrollTop).toBe(1000);
  });

  it('Edge: a day label turns from Today to Yesterday at midnight', () => {
    vi.useFakeTimers({ now: new Date(2026, 10, 28, 23, 59) });
    renderChat({ messages: [chatMessage('1', 'One', { createdAt: at(28, 10) })] });
    expect(document.querySelector('.lg-chat__day')?.textContent).toBe('Today');
    act(() => vi.advanceTimersByTime(61_000));
    expect(document.querySelector('.lg-chat__day')?.textContent).toBe('Yesterday');
  });

  it('Edge: a day label turns to Yesterday after waking on a new day', () => {
    vi.useFakeTimers({ now: new Date(2026, 10, 28, 23, 59) });
    renderChat({ messages: [chatMessage('1', 'One', { createdAt: at(28, 10) })] });
    expect(document.querySelector('.lg-chat__day')?.textContent).toBe('Today');
    vi.setSystemTime(new Date(2026, 10, 29, 8, 0));
    act(() => {
      document.dispatchEvent(new Event('visibilitychange'));
    });
    expect(document.querySelector('.lg-chat__day')?.textContent).toBe('Yesterday');
  });
  const own = { userId: 'u1', username: 'me', role: 'player' as const, deleted: false };
  const mine = (createdAt: string, deleted = false) =>
    chatMessage('m1', deleted ? '' : 'Mine', { createdAt, author: own, deleted });
  const theirs = chatMessage('m1', 'Theirs', { createdAt: at(28, 10) });
  const row = (createdAt: string, id = 'c1') => ({ clientId: id, text: 'Mine', createdAt });
  const grouped = (i = 0) =>
    document.querySelectorAll('.lg-chat__message--pending')[i]?.className.includes('--grouped');
  it.each<[string, CampaignChatHandle['messages'], CampaignChatHandle['pending'], boolean]>([
    ['a gap', [mine(at(28, 10))], [row(at(28, 10, 6))], false],
    ['a day change', [mine(at(27, 23, 59))], [row(at(28, 0, 1))], false],
    ['another author', [theirs], [row(at(28, 10))], false],
    ['a removal', [mine(at(28, 10), true)], [row(at(28, 10))], false],
    ['an empty chat', [], [row(at(28, 10))], false],
    ['a skewed estimate', [mine(at(28, 10))], [row(at(28, 9, 59))], true],
    ['two pending', [mine(at(28, 10))], [row(at(28, 10)), row(at(28, 10, 1))], true],
    ['a stale pending', [mine(at(28, 10))], [row(at(28, 10)), row(at(28, 10, 20))], false],
  ])('Edge: pending grouping after %s', (name, messages, pending, expected) => {
    vi.useFakeTimers({ now: new Date(2026, 10, 28, 10, 20) });
    renderChat({ messages, pending });
    expect(grouped(pending.length - 1)).toBe(expected);
    if (name === 'a day change') expect(screen.getByText('Today')).toBeInTheDocument();
  });
});
