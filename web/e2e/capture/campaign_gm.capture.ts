import type { Page, Route } from '@playwright/test';
import { seedSession } from '../auth_seed';
import { expect, test } from './flow';

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const TEMPLATE_ID = 'fifth_character_v1';
const OWNER = '0190c5a0-0000-7000-8000-00000000c004';

const TEMPLATE = {
  id: TEMPLATE_ID,
  name: '5E Character',
  license: 'cc-by-4.0',
  default: true,
  kinds: ['character', 'npc', 'enemy'],
  fields: {},
};

function member(id: string, username: string, role: string, owner: boolean, character: string) {
  return {
    user_id: id,
    username,
    role,
    owner,
    joined_at: '2026-11-17T10:00:00Z',
    character_name: character,
  };
}

const PLAYER = (n: number) => `0190c5a0-0000-7000-8000-00000000c10${n}`;

const CAMPAIGN = {
  id: CAMPAIGN_ID,
  name: 'Ember Coast',
  template_id: TEMPLATE_ID,
  scope_name: '5E Character',
  template_ids: [TEMPLATE_ID],
  status: 'active',
  version: 3,
  gm_count: 2,
  player_count: 3,
  viewer_role: 'gm',
  viewer_owner: true,
  viewer_user_id: OWNER,
  invite_code: 'ember-coast-invite',
  members: [
    member(OWNER, 'mara', 'gm', true, ''),
    member(PLAYER(1), 'tomas', 'player', false, 'Brenna'),
    member(PLAYER(2), 'iris', 'player', false, 'Corvin'),
    member(PLAYER(3), 'sena', 'player', false, ''),
    member('0190c5a0-0000-7000-8000-00000000c005', 'nina', 'gm', false, ''),
  ],
  created_at: '2026-11-17T10:00:00Z',
  updated_at: '2026-11-17T10:00:00Z',
};

function sheet(n: number, name: string) {
  return {
    id: `0190c5a0-0000-7000-8000-00000000c20${n}`,
    name,
    template_id: TEMPLATE_ID,
    owner_id: PLAYER(n),
    updated_at: '2026-11-17T10:00:00Z',
  };
}

function npc(n: number, name: string, kind: string, revealed: boolean) {
  return {
    id: `0190c5a0-0000-7000-8000-00000000c30${n}`,
    sheet_id: `0190c5a0-0000-7000-8000-00000000c30${n}`,
    name,
    kind,
    owner_id: OWNER,
    owner_name: 'mara',
    revealed,
    linked_at: '2026-11-17T10:00:00Z',
    is_owner: true,
  };
}

async function api(page: Page, pattern: string, data: (route: Route) => unknown) {
  await page.route(pattern, (route: Route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: data(route) } }),
  );
}

test('the game master runs the party and reveals an NPC', async ({ page, step }) => {
  const links = [
    npc(1, 'Goblin', 'enemy', false),
    npc(2, 'Old Ness', 'npc', false),
    npc(3, 'Harbor warden', 'npc', true),
  ];
  await seedSession(page);
  await api(page, '**/templates/*', () => TEMPLATE);
  await api(page, '**/templates', () => [TEMPLATE]);
  await api(page, '**/sheets/owned*', () => []);
  await api(page, '**/campaigns/*', () => CAMPAIGN);
  await api(page, '**/campaigns/*/sheets', () => [sheet(1, 'Brenna'), sheet(2, 'Corvin')]);
  await api(page, '**/campaigns/*/npcs', () => links);
  await api(page, '**/campaigns/*/npcs/*/reveal', (route) => {
    links[0] = npc(1, 'Goblin', 'enemy', route.request().method() === 'PUT');
    return links[0];
  });
  await api(page, '**/campaigns/*/sheets/*', () => ({
    ...sheet(1, 'Brenna'),
    data: {},
    schema_version: 1,
    created_at: '2026-11-17T10:00:00Z',
  }));
  await api(page, '**/realtime/ticket', () => ({
    ticket: 't',
    expires_at: '2099-01-01T00:00:00Z',
  }));
  await api(page, '**/campaigns/*/chat/messages*', () => ({ messages: [], has_more: false }));

  await page.goto(`/campaigns/${CAMPAIGN_ID}`);
  await expect(page.getByText('Harbor warden', { exact: true })).toBeVisible();
  await step('Game master opens the campaign');

  await page.getByRole('button', { name: 'More actions for tomas' }).click();
  await step('Member menu');
  await page.keyboard.press('Escape');

  await page.getByRole('button', { name: 'Reveal to players: Goblin' }).click();
  await expect(page.getByRole('button', { name: 'Hide from players: Goblin' })).toBeVisible();
  await step('Goblin revealed');

  await page.getByRole('button', { name: 'Hide from players: Goblin' }).click();
  await expect(page.getByRole('button', { name: 'Reveal to players: Goblin' })).toBeVisible();
  await step('Goblin hidden again');

  await page.getByRole('button', { name: 'Invite players' }).click();
  await expect(page.getByRole('button', { name: 'Copy link' })).toBeVisible();
  await step('Invite players');
  await page.getByRole('button', { name: 'Invite players' }).click();

  await page.getByRole('button', { name: 'More actions for Old Ness' }).click();
  await step('NPC menu');
  await page.keyboard.press('Escape');

  await page.getByRole('button', { name: /New NPC\/enemy/ }).click();
  await expect(page.getByRole('dialog')).toBeVisible();
  await step('New NPC or enemy');
  await page.keyboard.press('Escape');

  await page.getByRole('link', { name: /sheet of Brenna/ }).click();
  await expect(page.getByRole('heading', { name: 'Brenna', level: 1 })).toBeVisible();
  await step('Character sheet');
});
