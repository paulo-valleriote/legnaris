import type { Page, Route } from '@playwright/test';
import { seedSession } from '../auth_seed';
import { expect, test } from './flow';

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const TEMPLATE_ID = 'fifth_character_v1';
const VIEWER = '0190c5a0-0000-7000-8000-00000000c005';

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

const CAMPAIGN = {
  id: CAMPAIGN_ID,
  name: 'Ember Coast',
  template_id: TEMPLATE_ID,
  scope_name: '5E Character',
  template_ids: [TEMPLATE_ID],
  status: 'active',
  version: 3,
  gm_count: 1,
  player_count: 4,
  viewer_role: 'player',
  viewer_owner: false,
  viewer_user_id: VIEWER,
  members: [
    member('0190c5a0-0000-7000-8000-00000000c004', 'mara', 'gm', true, ''),
    member(VIEWER, 'tomas', 'player', false, 'Brenna'),
    member('0190c5a0-0000-7000-8000-00000000c006', 'iris', 'player', false, 'Corvin'),
    member('0190c5a0-0000-7000-8000-00000000c007', 'sena', 'player', false, ''),
    member('0190c5a0-0000-7000-8000-00000000c008', 'rui', 'player', false, 'Oren'),
  ],
  created_at: '2026-11-17T10:00:00Z',
  updated_at: '2026-11-17T10:00:00Z',
};

function sheet(id: string, name: string, campaignId?: string) {
  return {
    id,
    name,
    template_id: TEMPLATE_ID,
    kind: 'character',
    data: {},
    ...(campaignId === undefined ? {} : { campaign_id: campaignId }),
    created_at: '2026-11-17T10:00:00Z',
    updated_at: '2026-11-17T10:00:00Z',
  };
}

const LINKED = sheet('0190c5a0-0000-7000-8000-00000000c002', 'Brenna', CAMPAIGN_ID);
const SPARE = sheet('0190c5a0-0000-7000-8000-00000000c003', 'Rowan');

function npc(id: string, name: string) {
  return {
    id,
    sheet_id: id,
    name,
    kind: 'npc',
    owner_id: '0190c5a0-0000-7000-8000-00000000c004',
    owner_name: 'mara',
    revealed: true,
    linked_at: '2026-11-17T10:00:00Z',
    is_owner: false,
  };
}

async function api(page: Page, pattern: string, data: () => unknown) {
  await page.route(pattern, (route: Route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: data() } }),
  );
}

test('a player sees their character, the party and changes character', async ({ page, step }) => {
  let owned = [SPARE];
  await seedSession(page);
  await api(page, '**/templates/*', () => TEMPLATE);
  await api(page, '**/templates', () => [TEMPLATE]);
  await api(page, '**/sheets/owned*', () => owned);
  await api(page, '**/campaigns/*', () => CAMPAIGN);
  await api(page, '**/campaigns/*/npcs', () => [
    npc('0190c5a0-0000-7000-8000-00000000c009', 'Harbor warden'),
    npc('0190c5a0-0000-7000-8000-00000000c010', 'Old Ness'),
  ]);
  await api(page, '**/realtime/ticket', () => ({
    ticket: 't',
    expires_at: '2099-01-01T00:00:00Z',
  }));
  await api(page, '**/campaigns/*/chat/messages*', () => ({ messages: [], has_more: false }));

  const open = async () => {
    await page.goto(`/campaigns/${CAMPAIGN_ID}`);
    await expect(page.getByText('Harbor warden')).toBeVisible();
    await expect(page.getByLabel('Character sheet')).toBeVisible();
  };

  await open();
  await step('Player without a character');

  owned = [LINKED, SPARE];
  await page.goto(`/campaigns/${CAMPAIGN_ID}`);
  await expect(page.getByText('Brenna').first()).toBeVisible();
  await step('Player with a character');

  await page.getByRole('button', { name: 'Change character' }).click();
  await step('Change character');

  await page.keyboard.press('Escape');
  owned = [LINKED];
  await page.reload();
  await page.getByRole('button', { name: 'Change character' }).click();
  await step('No other sheet to link');

  await page.getByRole('button', { name: 'New character for 5E Character' }).click();
  await expect(page.getByLabel('Sheet name')).toBeVisible();
  await step('New character sheet');
});
