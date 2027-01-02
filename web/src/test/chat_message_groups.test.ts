import { readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import type { ChatMessage } from '../api/models/chat';
import { CHAT_GROUP_WINDOW_MS, chatDayLabel, startsMessageGroup } from '../chat/chat_panel';

const here = path.dirname(fileURLToPath(import.meta.url));
const chatCss = readFileSync(path.resolve(here, '../chat/chat.css'), 'utf8');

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

  it('Edge: two ex-member messages from the same author keep their own headers', () => {
    const exMember = { deleted: true };
    expect(
      startsMessageGroup(
        message('1', '2026-11-28T10:00:00Z', exMember),
        message('2', '2026-11-28T10:01:00Z', exMember),
      ),
    ).toBe(true);
  });

  it('Edge: a removed message and its neighbour keep their own headers', () => {
    const removed = { ...message('2', '2026-11-28T10:01:00Z'), deleted: true };
    expect(startsMessageGroup(message('1', '2026-11-28T10:00:00Z'), removed)).toBe(true);
    expect(startsMessageGroup(removed, message('3', '2026-11-28T10:02:00Z'))).toBe(true);
  });

  it('Edge: a grouped row contains its floating delete target', () => {
    expect(chatCss).toMatch(
      /\.lg-chat__message--grouped\s*\{[^}]*min-block-size:\s*calc\(var\(--lg-size-control\) \+ var\(--lg-size-hairline\)\)/,
    );
    expect(chatCss).toMatch(
      /\.lg-chat__delete--floating\s*\{[^}]*inset-block-start:\s*50%[^}]*translate:\s*0 -50%/,
    );
  });

  it('Edge: an out-of-order time, day change or unreadable time starts a new group', () => {
    const beforeMidnight = new Date(2026, 10, 28, 23, 59).toISOString();
    const afterMidnight = new Date(2026, 10, 29, 0, 1).toISOString();
    expect(
      startsMessageGroup(
        message('1', '2026-11-28T10:00:00Z'),
        message('2', '2026-11-28T09:59:00Z'),
      ),
    ).toBe(true);
    expect(
      startsMessageGroup(message('1', 'not a date'), message('2', '2026-11-28T10:01:00Z')),
    ).toBe(true);
    expect(startsMessageGroup(message('1', beforeMidnight), message('2', afterMidnight))).toBe(
      true,
    );
  });

  it('Happy path: a day label reads Today, Yesterday, the date or nothing', () => {
    const now = new Date(2026, 10, 28, 12, 0);
    expect(chatDayLabel(new Date(2026, 10, 28, 9, 0).toISOString(), now)).toBe('Today');
    expect(chatDayLabel(new Date(2026, 10, 27, 23, 59).toISOString(), now)).toBe('Yesterday');
    expect(chatDayLabel(new Date(2026, 10, 20, 9, 0).toISOString(), now)).toBe('Nov 20, 2026');
    expect(chatDayLabel('not a date')).toBeNull();
  });

  it('Edge: dividers sit only between groups and before the first pending row', () => {
    expect(chatCss).toMatch(
      /\.lg-chat__message\s*\+\s*\.lg-chat__message:not\(\.lg-chat__message--grouped\)[\s\S]*\.lg-chat__message--pending:not\(\.lg-chat__message--grouped\)/,
    );
    expect(chatCss).not.toMatch(/\.lg-chat__message\s*\{[^}]*border-block-end/);
    expect(chatCss).toMatch(/\.lg-chat-sheet\s*>\s*\.lg-dialog__body\s*\{[^}]*overflow:\s*hidden/);
  });
});
