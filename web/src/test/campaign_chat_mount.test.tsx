import { describe, expect, it, vi } from 'vitest';
import { screen } from '@testing-library/react';
import type { CampaignChatHandle } from '../realtime/use_campaign_chat';
import {
  CAMPAIGN_ID,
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

vi.mock('../realtime/use_campaign_chat', () => ({
  useCampaignChat: () => chat,
}));

const DETAIL = `/campaigns/${CAMPAIGN_ID}`;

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
