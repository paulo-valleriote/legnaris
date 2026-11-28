import { describe, expect, it } from 'vitest';
import { unreadBadgeLabel } from '../chat/chat_panel';
import { unreadCapped } from '../chat/use_chat_unread';

describe('the unread badge label', () => {
  it('Happy path: a plain count renders as a number', () => {
    expect(unreadBadgeLabel(3, false)).toBe('3');
  });

  it('Edge: a capped backlog renders the count with a plus', () => {
    expect(unreadBadgeLabel(50, true)).toBe('50+');
  });

  it('Edge: a count above ninety-nine renders ninety-nine plus', () => {
    expect(unreadBadgeLabel(120, false)).toBe('99+');
  });

  it('Edge: no unread renders nothing', () => {
    expect(unreadBadgeLabel(0, false)).toBeNull();
  });
});

describe('the unread cap', () => {
  it('Happy path: a read marker before the oldest loaded message caps the count', () => {
    expect(unreadCapped(50, true, '0000', '0001', 50)).toBe(true);
  });

  it('Edge: a new device whose unread fills the loaded page caps the count', () => {
    expect(unreadCapped(50, true, null, '0001', 50)).toBe(true);
  });

  it('Edge: a new device with fewer unread than the loaded page is not capped', () => {
    expect(unreadCapped(3, true, null, '0001', 50)).toBe(false);
  });

  it('Edge: no backlog or no unread is not capped', () => {
    expect(unreadCapped(50, false, '0002', '0001', 50)).toBe(false);
    expect(unreadCapped(0, true, '0002', '0001', 50)).toBe(false);
    expect(unreadCapped(50, true, '0002', undefined, 0)).toBe(false);
  });
});
