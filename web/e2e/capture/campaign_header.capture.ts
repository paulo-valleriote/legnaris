import type { Page, Route } from '@playwright/test';
import { seedSession } from '../auth_seed';
import { expect, test } from './flow';

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const TEMPLATE_ID = 'fifth_character_v1';
const USERS = {
  mara: '0190c5a0-0000-7000-8000-00000000c004',
  tomas: '0190c5a0-0000-7000-8000-00000000c005',
  ines: '0190c5a0-0000-7000-8000-00000000c006',
  rui: '0190c5a0-0000-7000-8000-00000000c007',
};

const TEMPLATE = {
  id: TEMPLATE_ID,
  name: '5E Character',
  license: 'cc-by-4.0',
  default: true,
  kinds: ['character', 'npc', 'enemy'],
  fields: {},
};

function member(username: keyof typeof USERS, role: string, owner: boolean, character: string) {
  return {
    user_id: USERS[username],
    username,
    role,
    owner,
    joined_at: '2026-11-17T10:00:00Z',
    character_name: character,
  };
}

function campaign(viewer: 'owner' | 'gm' | 'player') {
  const viewers = { owner: USERS.mara, gm: USERS.ines, player: USERS.tomas };
  return {
    id: CAMPAIGN_ID,
    name: 'Ember Coast',
    template_id: TEMPLATE_ID,
    scope_name: '5E Character',
    template_ids: [TEMPLATE_ID],
    status: 'active',
    version: 3,
    gm_count: 2,
    player_count: 2,
    viewer_role: viewer === 'player' ? 'player' : 'gm',
    viewer_owner: viewer === 'owner',
    viewer_user_id: viewers[viewer],
    ...(viewer === 'player' ? {} : { invite_code: 'ember-coast-invite' }),
    members: [
      member('mara', 'gm', true, ''),
      member('tomas', 'player', false, 'Brenna'),
      member('ines', 'gm', false, ''),
      member('rui', 'player', false, ''),
    ],
    created_at: '2026-11-17T10:00:00Z',
    updated_at: '2026-11-17T10:00:00Z',
  };
}

async function api(page: Page, pattern: string, handler: (route: Route) => Promise<void>) {
  await page.route(pattern, (route) =>
    route.request().resourceType() === 'document' ? route.fallback() : handler(route),
  );
}

test('the campaign header for the owner, a game master and a player', async ({
  page,
  step,
  isMobile,
}) => {
  let viewer: 'owner' | 'gm' | 'player' = 'owner';
  await seedSession(page);
  const data = (json: unknown) => (route: Route) => route.fulfill({ json: { data: json } });
  await api(page, '**/templates/*', data(TEMPLATE));
  await api(page, '**/templates', data([TEMPLATE]));
  await api(page, '**/sheets/owned*', data([]));
  await api(page, '**/campaigns/*', (route) => route.fulfill({ json: { data: campaign(viewer) } }));
  await api(page, '**/campaigns/*/sheets', data([]));
  await api(page, '**/campaigns/*/npcs', data([]));
  await api(page, '**/realtime/ticket', data({ ticket: 't', expires_at: '2099-01-01T00:00:00Z' }));
  await api(page, '**/campaigns/*/chat/messages*', data({ messages: [], has_more: false }));

  const open = async (as: typeof viewer) => {
    viewer = as;
    await page.goto(`/campaigns/${CAMPAIGN_ID}`);
    await expect(page.getByText(as === 'player' ? 'rui' : 'tomas').first()).toBeVisible();
  };

  await open('owner');
  await step('Owner header');

  await page.getByRole('button', { name: 'Campaign settings' }).focus();
  await page.keyboard.press('Enter');
  await expect(page.getByRole('heading', { name: 'Campaign settings' })).toBeVisible();
  await step('Owner opens the settings by keyboard');

  await open('gm');
  await step('Game master header');
  await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
  await step('Game master scrolls to the end');

  await open('player');
  await step('Player header');
  if (isMobile) {
    await page.locator('.lg-chat-fab, .lg-chat-launcher').click();
    await step('Player opens the chat');
  }
});
