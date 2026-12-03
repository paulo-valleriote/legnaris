import { expect, test } from '@playwright/test';
import type { Page, Route } from '@playwright/test';
import { seedSession } from './auth_seed';

test.use({ serviceWorkers: 'block' });

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const TEMPLATE_ID = 'fifth_character_v1';
const CODE = 'ember-coast-invite';
const NPC_ID = '0190c5a0-0000-7000-8000-00000000c009';
const NPC_SHEET_ID = '0190c5a0-0000-7000-8000-00000000c002';

const TEMPLATE = {
  id: TEMPLATE_ID,
  name: '5E Character',
  license: 'cc-by-4.0',
  default: true,
  kinds: ['character', 'npc', 'enemy'],
  fields: {},
};

const PLAN = {
  plan: 'free',
  sheets: {
    character: { used: 0, limit: 3 },
    npc: { used: 0, limit: 3 },
    enemy: { used: 0, limit: 3 },
  },
  campaigns: { used: 0, limit: 1 },
};

function campaign(overrides: Record<string, unknown> = {}) {
  return {
    id: CAMPAIGN_ID,
    name: 'Ember Coast',
    template_id: TEMPLATE_ID,
    scope_name: '5E Character',
    template_ids: [TEMPLATE_ID],
    status: 'active',
    version: 3,
    gm_count: 1,
    player_count: 1,
    viewer_role: 'gm',
    viewer_owner: true,
    invite_code: CODE,
    members: [
      {
        user_id: '0190c5a0-0000-7000-8000-00000000c004',
        username: 'mara',
        role: 'gm',
        owner: true,
        joined_at: '2026-11-17T10:00:00Z',
        character_name: '',
      },
      {
        user_id: '0190c5a0-0000-7000-8000-00000000c005',
        username: 'tomas',
        role: 'player',
        owner: false,
        joined_at: '2026-11-17T10:05:00Z',
        character_name: 'Brenna',
      },
    ],
    created_at: '2026-11-17T10:00:00Z',
    updated_at: '2026-11-17T10:00:00Z',
    ...overrides,
  };
}

function npcLink(overrides: Record<string, unknown> = {}) {
  return {
    id: NPC_ID,
    sheet_id: NPC_SHEET_ID,
    name: 'Goblin',
    kind: 'npc',
    owner_id: '0190c5a0-0000-7000-8000-00000000c004',
    owner_name: 'mara',
    revealed: false,
    linked_at: '2026-11-17T10:00:00Z',
    is_owner: true,
    ...overrides,
  };
}

async function apiRoute(
  page: Page,
  pattern: string,
  handler: (route: Route) => Promise<void> | void,
): Promise<void> {
  await page.route(pattern, (route) =>
    route.request().resourceType() === 'document' ? route.fallback() : handler(route),
  );
}

async function seedShell(page: Page): Promise<void> {
  await seedSession(page);
  await apiRoute(page, '**/templates/*', (route) => route.fulfill({ json: { data: TEMPLATE } }));
  await apiRoute(page, '**/templates', (route) => route.fulfill({ json: { data: [TEMPLATE] } }));
  await apiRoute(page, '**/me/plan', (route) => route.fulfill({ json: { data: PLAN } }));
}

test.describe('the campaign journey', () => {
  test('a game master creates a campaign and reads its invite code and roster', async ({
    page,
  }) => {
    await seedShell(page);
    let created: string | undefined;

    await apiRoute(page, '**/campaigns/*', (route) =>
      route.fulfill({ json: { data: campaign() } }),
    );
    await apiRoute(page, '**/campaigns', (route) => {
      if (route.request().method() === 'POST') {
        created = route.request().postData() ?? '';
        return route.fulfill({ status: 201, json: { data: campaign() } });
      }
      return route.fulfill({ json: { data: [] } });
    });

    await page.goto('/campaigns');
    await page.getByRole('button', { name: 'New campaign' }).click();
    await page.getByLabel('Campaign name').fill('Ember Coast');
    await page.getByRole('button', { name: 'Create campaign' }).click();

    await expect(page.getByRole('heading', { name: 'Ember Coast' })).toBeVisible();
    expect(created).toContain('"name":"Ember Coast"');

    await page.getByRole('button', { name: 'Invite players' }).click();
    await expect(page.getByText(CODE)).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(page.getByRole('heading', { name: /Members/ })).toBeVisible();
    await expect(page.getByText('mara')).toBeVisible();
    await expect(page.getByText('tomas', { exact: false })).toBeVisible();
  });

  test('a player opens the invite link and joins the campaign', async ({ page }) => {
    await seedShell(page);
    let joined: string | undefined;

    await apiRoute(page, '**/campaigns/invite/*', (route) =>
      route.fulfill({
        json: {
          data: {
            name: 'Ember Coast',
            gm_username: 'mara',
            scope_name: '5E Character',
            template_ids: [TEMPLATE_ID],
            template_id: TEMPLATE_ID,
            password_required: false,
            player_count: 2,
            already_member: false,
          },
        },
      }),
    );
    await apiRoute(page, '**/sheets/owned*', (route) => route.fulfill({ json: { data: [] } }));
    await apiRoute(page, '**/campaigns/*', (route) =>
      route.fulfill({ json: { data: campaign({ viewer_role: 'player', viewer_owner: false }) } }),
    );
    await apiRoute(page, '**/campaigns/join', (route) => {
      joined = route.request().postData() ?? '';
      return route.fulfill({
        json: { data: campaign({ viewer_role: 'player', viewer_owner: false }) },
      });
    });
    await apiRoute(page, '**/campaigns', (route) => route.fulfill({ json: { data: [] } }));

    const inviteLoaded = page.waitForResponse(
      (response) =>
        new URL(response.url()).pathname.startsWith('/v1/campaigns/invite/') &&
        response.request().method() === 'GET',
      { timeout: 15_000 },
    );
    await page.goto(`/join/${CODE}`);
    await inviteLoaded;
    await expect(page.getByRole('region', { name: 'Join a campaign' })).toBeVisible({
      timeout: 15_000,
    });
    await expect(page.getByText('You’re invited to join this campaign.')).toBeVisible();

    const joinSent = page.waitForResponse(
      (response) =>
        new URL(response.url()).pathname === '/v1/campaigns/join' &&
        response.request().method() === 'POST',
      { timeout: 15_000 },
    );
    await page.getByRole('button', { name: 'Join without a sheet' }).click();
    await joinSent;

    await expect(page.getByRole('heading', { name: 'Ember Coast' })).toBeVisible({
      timeout: 15_000,
    });
    expect(joined).toContain(CODE);
    await expect(page.getByText('You joined Ember Coast.')).toBeVisible();
  });

  test('a game master reveals an NPC to the players', async ({ page }) => {
    await seedShell(page);
    const links = [npcLink()];

    await apiRoute(page, '**/campaigns/*/npcs/*/reveal', (route) => {
      links[0] = npcLink({ revealed: true });
      return route.fulfill({ json: { data: links[0] } });
    });
    await apiRoute(page, '**/campaigns/*/npcs/*', (route) =>
      route.fulfill({ status: 204, body: '' }),
    );
    await apiRoute(page, '**/campaigns/*/npcs', (route) =>
      route.fulfill({ json: { data: links } }),
    );
    await apiRoute(page, '**/campaigns/*', (route) =>
      route.fulfill({ json: { data: campaign() } }),
    );

    await page.goto(`/campaigns/${CAMPAIGN_ID}`);
    await expect(page.getByRole('heading', { name: 'Ember Coast' })).toBeVisible();

    await page.getByRole('button', { name: 'Reveal to players: Goblin' }).click();

    await expect(page.getByRole('button', { name: 'Hide from players: Goblin' })).toBeVisible();
  });
});
