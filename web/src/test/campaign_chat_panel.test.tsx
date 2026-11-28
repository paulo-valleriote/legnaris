import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { ChatMessage } from '../api/models/chat';
import { CampaignChat } from '../chat/chat_panel';
import type { CampaignChatHandle } from '../realtime/use_campaign_chat';
import { setViewportWidth } from './match_media';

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
    send: vi.fn(() => true),
    deleteMessage: vi.fn(() => true),
    loadOlder: vi.fn(() => Promise.resolve()),
    loadHistory: vi.fn(() => Promise.resolve()),
    retry: vi.fn(),
    ...overrides,
  };
}

function renderChat(overrides: Partial<CampaignChatHandle> = {}) {
  chatState = handle(overrides);
  return render(<CampaignChat campaignId={CAMPAIGN_ID} />);
}

beforeEach(() => {
  setViewportWidth(1280);
});

afterEach(() => {
  document.body.classList.remove('lg-chat-open', 'lg-chat-collapsed');
});

describe('CampaignChat', () => {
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

  it('Happy path: sends on Enter and clears the field', async () => {
    const user = userEvent.setup();
    const send = vi.fn(() => true);
    renderChat({ send });
    const field = screen.getByRole('textbox', { name: 'Message' });

    await user.type(field, 'Ready when you are.');
    await user.keyboard('{Enter}');

    expect(send).toHaveBeenCalledWith('Ready when you are.');
    expect(field).toHaveValue('');
  });

  it('Edge: Shift+Enter keeps the newline and does not send', async () => {
    const user = userEvent.setup();
    const send = vi.fn(() => true);
    renderChat({ send });
    const field = screen.getByRole('textbox', { name: 'Message' });

    await user.type(field, 'First');
    await user.keyboard('{Shift>}{Enter}{/Shift}');

    expect(send).not.toHaveBeenCalled();
    expect(field).toHaveValue('First\n');
  });

  it('Edge: a refused send keeps the typed text', async () => {
    const user = userEvent.setup();
    renderChat({ send: vi.fn(() => false) });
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

    expect(screen.getByRole('alert')).toHaveTextContent('Wait 7s before sending again.');
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled();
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

  it('Happy path: the desktop panel collapses and reopens', async () => {
    const user = userEvent.setup();
    renderChat();

    await user.click(screen.getByRole('button', { name: 'Collapse campaign chat' }));

    expect(screen.queryByRole('heading', { name: 'Campaign chat' })).not.toBeInTheDocument();
    expect(document.body).toHaveClass('lg-chat-collapsed');

    await user.click(screen.getByRole('button', { name: 'Open campaign chat' }));

    expect(screen.getByRole('heading', { name: 'Campaign chat' })).toBeInTheDocument();
    expect(document.body).not.toHaveClass('lg-chat-collapsed');
  });

  it('Happy path: the phone uses a bottom sheet', async () => {
    setViewportWidth(390);
    const user = userEvent.setup();
    renderChat({ messages: [chatMessage('1', 'Phone message')] });

    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Open campaign chat' }));

    const dialog = screen.getByRole('dialog', { name: 'Campaign chat' });
    expect(within(dialog).getByText('Phone message')).toBeInTheDocument();

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog', { name: 'Campaign chat' })).not.toBeInTheDocument();
  });
});
