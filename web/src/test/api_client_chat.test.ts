import { describe, expect, it } from 'vitest';
import { clientFor, ok, scripted } from './campaign_helpers';

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';

const TICKET = { ticket: 'opaque', expires_at: '2026-11-28T10:00:30Z' };

const MESSAGE = {
  id: '0190c5a0-0000-7000-8000-00000000c010',
  campaign_id: CAMPAIGN_ID,
  author: { user_id: 'u1', username: 'mara', role: 'gm', deleted: false },
  text: 'The door opens.',
  created_at: '2026-11-28T10:00:00Z',
  deleted: false,
};

describe('ApiClient chat', () => {
  it('Happy path: posts for a ticket and reads a page before an id', async () => {
    const script = scripted([
      { method: 'POST', path: '/realtime/ticket', respond: () => ok(TICKET) },
      {
        method: 'GET',
        path: `/campaigns/${CAMPAIGN_ID}/chat/messages`,
        respond: () => ok({ campaign_id: CAMPAIGN_ID, messages: [MESSAGE], has_more: true }),
      },
    ]);
    const client = clientFor(script.transport);

    await expect(client.createRealtimeTicket()).resolves.toEqual({
      ticket: 'opaque',
      expiresAt: '2026-11-28T10:00:30Z',
    });

    await expect(client.listChatMessages(CAMPAIGN_ID)).resolves.toEqual({
      campaignId: CAMPAIGN_ID,
      messages: [
        {
          id: MESSAGE.id,
          campaignId: CAMPAIGN_ID,
          author: { userId: 'u1', username: 'mara', role: 'gm', deleted: false },
          text: MESSAGE.text,
          createdAt: MESSAGE.created_at,
          deleted: false,
        },
      ],
      hasMore: true,
    });

    expect(script.calls('GET', `/campaigns/${CAMPAIGN_ID}/chat/messages`)[0]?.request.url).toBe(
      `http://api.test/v1/campaigns/${CAMPAIGN_ID}/chat/messages`,
    );
  });

  it('Edge: before is encoded into the history query', async () => {
    const script = scripted([
      {
        method: 'GET',
        path: `/campaigns/${CAMPAIGN_ID}/chat/messages`,
        respond: () => ok({ campaign_id: CAMPAIGN_ID, messages: [], has_more: false }),
      },
    ]);
    const client = clientFor(script.transport);

    await client.listChatMessages(CAMPAIGN_ID, 'a/b c');

    expect(script.calls('GET', `/campaigns/${CAMPAIGN_ID}/chat/messages`)[0]?.request.url).toBe(
      `http://api.test/v1/campaigns/${CAMPAIGN_ID}/chat/messages?before=a%2Fb%20c`,
    );
  });
});
