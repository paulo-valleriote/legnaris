import { beforeEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient } from '@tanstack/react-query';
import { message } from '../l10n/strings';
import type { CampaignChatHandle } from '../realtime/use_campaign_chat';
import {
  CAMPAIGN_ID,
  MEMBER_ID,
  OTHER_SHEET_ID,
  PLAYER_ID,
  SHEET_ID,
  baseRoutes,
  campaignView,
  clientFor,
  ok,
  scripted,
} from './campaign_helpers';
import { renderApp } from './render';
import { TEMPLATE_ID, sheetPayload, templateDetailPayload } from './sheet_fixtures';

const chat: CampaignChatHandle = {
  connection: 'ready',
  member: { userId: 'u1', role: 'gm', joinedAt: '2026-11-28T09:00:00Z' },
  messages: [],
  pending: [],
  hasMore: false,
  loadingOlder: false,
  loadingHistory: false,
  error: null,
  ended: false,
  send: () => 'client-1',
  deleteMessage: () => true,
  loadOlder: () => Promise.resolve(),
  loadHistory: () => Promise.resolve(),
  retry: () => undefined,
};

const chatMounts = vi.hoisted(() => ({ count: 0, campaigns: [] as string[] }));

vi.mock('../realtime/use_campaign_chat', async () => {
  const { useEffect } = await import('react');
  return {
    useCampaignChat: (campaignId: string) => {
      useEffect(() => {
        chatMounts.count += 1;
        chatMounts.campaigns.push(campaignId);
      }, [campaignId]);
      return chat;
    },
  };
});

const DETAIL = `/campaigns/${CAMPAIGN_ID}`;
const NPC_ID = '0190c5a0-0000-7000-8000-00000000c010';

describe('Campaign chat keeps its draft across sheet switches (LGN-687)', () => {
  beforeEach(() => {
    chatMounts.count = 0;
    chatMounts.campaigns.length = 0;
  });

  function switchRoutes() {
    const sheet = (id: string, name: string) => ({
      id,
      name,
      template_id: TEMPLATE_ID,
      owner_id: PLAYER_ID,
      updated_at: '2026-12-01T00:00:00Z',
    });
    return [
      ...baseRoutes(),
      { method: 'GET', path: DETAIL, respond: () => ok(campaignView()) },
      {
        method: 'GET',
        path: `${DETAIL}/sheets`,
        respond: () => ok([sheet(SHEET_ID, 'Aragorn'), sheet(OTHER_SHEET_ID, 'Brenna')]),
      },
      {
        method: 'GET',
        path: `${DETAIL}/npcs`,
        respond: () =>
          ok([
            {
              id: 'link-1',
              sheet_id: NPC_ID,
              name: 'Goblin',
              kind: 'npc',
              owner_id: MEMBER_ID,
              owner_name: 'mara',
              revealed: false,
              linked_at: '2026-12-01T00:00:00Z',
              is_owner: true,
            },
          ]),
      },
      {
        method: 'GET',
        path: `${DETAIL}/sheets/${SHEET_ID}`,
        respond: () => ok(sheetPayload({ name: 'Aragorn' })),
      },
      {
        method: 'GET',
        path: `${DETAIL}/sheets/${OTHER_SHEET_ID}`,
        respond: () => ok(sheetPayload({ id: OTHER_SHEET_ID, name: 'Brenna' })),
      },
      {
        method: 'GET',
        path: `${DETAIL}/npcs/${NPC_ID}`,
        respond: () => ok(sheetPayload({ id: NPC_ID, name: 'Goblin' })),
      },
      {
        method: 'GET',
        path: `/templates/${TEMPLATE_ID}`,
        respond: () => ok(templateDetailPayload()),
      },
    ];
  }

  it('Happy path: a draft survives Player sheet to NPC to Player sheet with one chat mount', async () => {
    const user = userEvent.setup();
    const script = scripted(switchRoutes());
    renderApp(`${DETAIL}/sheets/${SHEET_ID}`, { client: clientFor(script.transport) });

    await screen.findByRole('heading', { name: 'Aragorn', level: 1 });
    const composer = screen.getByRole('textbox', { name: message('chat.messageLabel') });
    await user.type(composer, 'Hold the gate');

    await user.click(screen.getByRole('button', { name: message('trail.switchSheet') }));
    const npcList = await screen.findByRole('listbox', {
      name: message('trail.listCampaignSheets'),
    });
    await user.click(within(npcList).getByRole('option', { name: /Goblin/ }));
    expect(await screen.findByRole('heading', { name: 'Goblin', level: 1 })).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: message('chat.messageLabel') })).toHaveValue(
      'Hold the gate',
    );

    await user.click(screen.getByRole('button', { name: message('trail.switchSheet') }));
    const playerList = await screen.findByRole('listbox', {
      name: message('trail.listCampaignSheets'),
    });
    await user.click(within(playerList).getByRole('option', { name: /Brenna/ }));
    expect(await screen.findByRole('heading', { name: 'Brenna', level: 1 })).toBeInTheDocument();
    await waitFor(() =>
      expect(screen.getByRole('textbox', { name: message('chat.messageLabel') })).toHaveValue(
        'Hold the gate',
      ),
    );
    expect(chatMounts.count).toBe(1);
    expect(chatMounts.campaigns).toEqual([CAMPAIGN_ID]);
  });

  it('Edge: the chat mounts once for the campaign while the GM sheet is still loading', async () => {
    const script = scripted(switchRoutes());
    renderApp(`${DETAIL}/npcs/${NPC_ID}`, { client: clientFor(script.transport) });

    expect(await screen.findByRole('heading', { name: 'Goblin', level: 1 })).toBeInTheDocument();
    expect(chatMounts.count).toBe(1);
  });

  it('Edge: a Player opening an NPC route by link gets no access and no chat', async () => {
    const script = scripted([
      ...baseRoutes(),
      { method: 'GET', path: DETAIL, respond: () => ok(campaignView({ viewer_role: 'player' })) },
    ]);
    renderApp(`${DETAIL}/npcs/${NPC_ID}`, { client: clientFor(script.transport) });

    expect(await screen.findByText(message('gm.npcNoAccess'))).toBeInTheDocument();
    expect(chatMounts.count).toBe(0);
  });

  it('Edge: a draft never follows the GM to another campaign', async () => {
    const user = userEvent.setup();
    const otherId = '0190c5a0-0000-7000-8000-00000000c0aa';
    const summary = (id: string, name: string) => ({
      id,
      name,
      template_id: TEMPLATE_ID,
      scope_name: '5E Character',
      version: 1,
      viewer_role: 'gm',
      viewer_owner: true,
      updated_at: '2026-12-01T00:00:00Z',
    });
    const other = `/campaigns/${otherId}`;
    const script = scripted([
      ...switchRoutes(),
      {
        method: 'GET',
        path: '/campaigns',
        respond: () => ok([summary(CAMPAIGN_ID, 'Ember Coast'), summary(otherId, 'Salt Road')]),
      },
      {
        method: 'GET',
        path: other,
        respond: () => ok(campaignView({ id: otherId, name: 'Salt Road' })),
      },
      { method: 'GET', path: `${other}/sheets`, respond: () => ok([]) },
      { method: 'GET', path: `${other}/npcs`, respond: () => ok([]) },
    ]);
    renderApp(DETAIL, {
      client: clientFor(script.transport),
      queryClient: new QueryClient({ defaultOptions: { queries: { retry: false } } }),
    });

    const switchTo = async (name: string) => {
      await user.click(
        await screen.findByRole('button', { name: message('trail.switchCampaign') }),
      );
      await user.click(await screen.findByRole('option', { name: new RegExp(name) }));
      await screen.findByRole('heading', { name, level: 1 });
    };
    const composer = () => screen.getByRole('textbox', { name: message('chat.messageLabel') });

    await screen.findByRole('heading', { name: 'Ember Coast', level: 1 });
    await switchTo('Salt Road');
    await switchTo('Ember Coast');
    await user.type(composer(), 'Only for Ember Coast');
    await switchTo('Salt Road');

    expect(composer()).toHaveValue('');
  });

  it('Edge: a Player opening their campaign sheet by link still carries the chat once', async () => {
    const script = scripted([
      { method: 'GET', path: DETAIL, respond: () => ok(campaignView({ viewer_role: 'player' })) },
      ...switchRoutes().filter((route) => route.path !== DETAIL),
    ]);
    renderApp(`${DETAIL}/sheets/${SHEET_ID}`, { client: clientFor(script.transport) });

    await screen.findByRole('heading', { name: 'Aragorn', level: 1 });
    expect(screen.getByRole('heading', { name: 'Campaign chat', level: 2 })).toBeInTheDocument();
    expect(chatMounts.count).toBe(1);
  });
});

describe('Campaign chat mounts', () => {
  it('Happy path: the campaign screen carries the chat', async () => {
    const script = scripted([
      ...baseRoutes(),
      { method: 'GET', path: DETAIL, respond: () => ok(campaignView()) },
      { method: 'GET', path: `${DETAIL}/sheets`, respond: () => ok([]) },
      { method: 'GET', path: `${DETAIL}/npcs`, respond: () => ok([]) },
    ]);
    renderApp(DETAIL, { client: clientFor(script.transport) });

    expect(
      await screen.findByRole('heading', { name: 'Campaign chat', level: 2 }),
    ).toBeInTheDocument();
  });

  it('Happy path: a player character sheet linked to a campaign carries the chat', async () => {
    const script = scripted([
      ...baseRoutes(),
      {
        method: 'GET',
        path: `/sheets/${SHEET_ID}`,
        respond: () => ok(sheetPayload({ campaign_id: CAMPAIGN_ID })),
      },
      {
        method: 'GET',
        path: `/templates/${TEMPLATE_ID}`,
        respond: () => ok(templateDetailPayload()),
      },
    ]);
    renderApp(`/sheets/${SHEET_ID}`, { client: clientFor(script.transport) });

    expect(await screen.findByTestId('sheet-name')).toHaveTextContent('Aragorn');
    expect(screen.getByRole('heading', { name: 'Campaign chat', level: 2 })).toBeInTheDocument();
  });

  it('Happy path: the GM sheet view carries the chat', async () => {
    const script = scripted([
      ...baseRoutes(),
      {
        method: 'GET',
        path: `${DETAIL}/sheets/${SHEET_ID}`,
        respond: () => ok(sheetPayload()),
      },
      {
        method: 'GET',
        path: `/templates/${TEMPLATE_ID}`,
        respond: () => ok(templateDetailPayload()),
      },
    ]);
    renderApp(`${DETAIL}/sheets/${SHEET_ID}`, { client: clientFor(script.transport) });

    expect(await screen.findByRole('heading', { name: 'Aragorn', level: 1 })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Campaign chat', level: 2 })).toBeInTheDocument();
  });

  it('Edge: a sheet outside a campaign has no chat', async () => {
    const script = scripted([
      ...baseRoutes(),
      { method: 'GET', path: `/sheets/${SHEET_ID}`, respond: () => ok(sheetPayload()) },
      {
        method: 'GET',
        path: `/templates/${TEMPLATE_ID}`,
        respond: () => ok(templateDetailPayload()),
      },
    ]);
    renderApp(`/sheets/${SHEET_ID}`, { client: clientFor(script.transport) });

    expect(await screen.findByTestId('sheet-name')).toHaveTextContent('Aragorn');
    expect(
      screen.queryByRole('heading', { name: 'Campaign chat', level: 2 }),
    ).not.toBeInTheDocument();
  });
});
