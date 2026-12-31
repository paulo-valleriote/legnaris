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

const MARA = member(OWNER, 'mara', 'gm', true, '');
const TOMAS = member('0190c5a0-0000-7000-8000-00000000c101', 'tomas', 'player', false, 'Brenna');

function campaign(members: unknown[]) {
  return {
    id: CAMPAIGN_ID,
    name: 'Ember Coast',
    template_id: TEMPLATE_ID,
    scope_name: '5E Character',
    template_ids: [TEMPLATE_ID],
    status: 'active',
    version: 3,
    gm_count: 1,
    player_count: members.length - 1,
    viewer_role: 'gm',
    viewer_owner: true,
    viewer_user_id: OWNER,
    invite_code: 'ember-coast-invite',
    members,
    created_at: '2026-11-17T10:00:00Z',
    updated_at: '2026-11-17T10:00:00Z',
  };
}

const GOBLIN = {
  id: '0190c5a0-0000-7000-8000-00000000c301',
  sheet_id: '0190c5a0-0000-7000-8000-00000000c301',
  name: 'Goblin',
  kind: 'enemy',
  owner_id: OWNER,
  owner_name: 'mara',
  revealed: false,
  linked_at: '2026-11-17T10:00:00Z',
  is_owner: true,
};

async function api(page: Page, pattern: string, data: () => unknown) {
  await page.route(pattern, (route: Route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: data() } }),
  );
}

test('the owner starts an empty campaign', async ({ page, step }) => {
  let members: unknown[] = [MARA];
  let links: unknown[] = [];
  await seedSession(page);
  await api(page, '**/templates/*', () => TEMPLATE);
  await api(page, '**/templates', () => [TEMPLATE]);
  await api(page, '**/sheets/owned*', () => []);
  await api(page, '**/campaigns/*', () => campaign(members));
  await api(page, '**/campaigns/*/sheets', () => []);
  await api(page, '**/campaigns/*/npcs', () => links);
  await api(page, '**/realtime/ticket', () => ({
    ticket: 't',
    expires_at: '2099-01-01T00:00:00Z',
  }));
  await api(page, '**/campaigns/*/chat/messages*', () => ({ messages: [], has_more: false }));

  const newNpc = page.getByRole('button', { name: /New NPC\/enemy/ });
  const open = async () => {
    await page.goto(`/campaigns/${CAMPAIGN_ID}`);
    await expect(newNpc).toBeVisible();
  };

  await open();
  await step('Empty campaign');

  await newNpc.click();
  await expect(page.getByRole('dialog')).toBeVisible();
  await step('First NPC or enemy');
  await page.keyboard.press('Escape');

  await page.getByRole('button', { name: 'Campaign settings' }).click();
  await step('Campaign settings');

  members = [MARA, TOMAS];
  await open();
  await step('Players and no NPCs');

  members = [MARA];
  links = [GOBLIN];
  await open();
  await expect(page.getByText('Goblin', { exact: true })).toBeVisible();
  await step('NPCs and no players');
});
