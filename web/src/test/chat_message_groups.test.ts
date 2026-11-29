import { describe, expect, it } from 'vitest';
import type { ChatMessage } from '../api/models/chat';
import { CHAT_GROUP_WINDOW_MS, startsMessageGroup } from '../chat/chat_panel';

function message(
  id: string,
  createdAt: string,
  author: Partial<ChatMessage['author']> = {},
): ChatMessage {
  return {
    id,
    campaignId: 'c1',
    author: { userId: 'u2', username: 'mara', role: 'player', deleted: false, ...author },
    text: `text ${id}`,
    createdAt,
    deleted: false,
  };
}

describe('the chat message grouping', () => {
  it('Happy path: the first message starts a group', () => {
    expect(startsMessageGroup(undefined, message('1', '2026-11-28T10:00:00Z'))).toBe(true);
  });

  it('Edge: the same author within five minutes shares the group', () => {
    expect(
      startsMessageGroup(
        message('1', '2026-11-28T10:00:00Z'),
        message('2', '2026-11-28T10:05:00Z'),
      ),
    ).toBe(false);
  });

  it('Edge: more than five minutes starts a new group', () => {
    expect(
      startsMessageGroup(
        message('1', '2026-11-28T10:00:00Z'),
        message('2', '2026-11-28T10:05:01Z'),
      ),
    ).toBe(true);
    expect(CHAT_GROUP_WINDOW_MS).toBe(300_000);
  });

  it('Edge: a different author starts a new group', () => {
    expect(
      startsMessageGroup(
        message('1', '2026-11-28T10:00:00Z'),
        message('2', '2026-11-28T10:01:00Z', { userId: 'u3', username: 'tomas' }),
      ),
    ).toBe(true);
  });

  it('Edge: a removed message and its neighbour keep their own headers', () => {
    const removed = { ...message('2', '2026-11-28T10:01:00Z'), deleted: true };
    expect(startsMessageGroup(message('1', '2026-11-28T10:00:00Z'), removed)).toBe(true);
    expect(startsMessageGroup(removed, message('3', '2026-11-28T10:02:00Z'))).toBe(true);
  });

  it('Edge: an out-of-order or unreadable time starts a new group', () => {
    expect(
      startsMessageGroup(
        message('1', '2026-11-28T10:00:00Z'),
        message('2', '2026-11-28T09:59:00Z'),
      ),
    ).toBe(true);
    expect(
      startsMessageGroup(message('1', 'not a date'), message('2', '2026-11-28T10:01:00Z')),
    ).toBe(true);
  });
});
