import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const OTHER_ID = '01a14236-21c9-7546-945e-40c46d1fcd91';
const NPC_ID = '0190c5a0-0000-7000-8000-00000000c010';
const MEMBER_ID = '0190c5a0-0000-7000-8000-00000000c004';
const TIMESTAMP = '2026-12-01T00:00:00Z';
const DRAFT = 'Hold the gate until dawn';

function sheetFor(id: string, name: string) {
  return { ...FIFTH_SHEET, id, name, campaign_id: CAMPAIGN_ID, updated_at: TIMESTAMP };
}

function campaignFor(role: 'gm' | 'player') {
  return {
    id: CAMPAIGN_ID,
    name: 'The Sunken Keep',
    scope_name: '5E Character',
    template_id: FIFTH_TEMPLATE.id,
    version: 1,
    viewer_role: role,
    viewer_owner: role === 'gm',
    status: 'active',
    gm_count: 1,
    player_count: 1,
    template_ids: [FIFTH_TEMPLATE.id],
    members: [
      {
        user_id: MEMBER_ID,
        username: 'mara',
        role: 'gm',
        owner: true,
        joined_at: TIMESTAMP,
        character_name: '',
      },
      {
        user_id: 'player-tomas',
        username: 'tomas',
        role: 'player',
        owner: false,
        joined_at: TIMESTAMP,
        character_name: 'Brenna',
      },
    ],
    created_at: TIMESTAMP,
    updated_at: TIMESTAMP,
  };
}

async function routeCampaign(
  page: Page,
  role: 'gm' | 'player',
  lists: 'both' | 'players' = 'both',
) {
  const tickets = { count: 0 };
  await seedSession(page);
  await page.routeWebSocket(/\/realtime\/ws/, (ws) => {
    ws.send(
      JSON.stringify({
        type: 'ready',
        user_id: MEMBER_ID,
        session_expires_at: '2099-01-01T00:00:00Z',
      }),
    );
    ws.onMessage((raw) => {
      const message = JSON.parse(String(raw)) as { type: string };
      if (message.type === 'subscribe') {
        ws.send(
          JSON.stringify({
            type: 'subscribed',
            campaign_id: CAMPAIGN_ID,
            member: { user_id: MEMBER_ID, role, joined_at: TIMESTAMP },
            synced_at: TIMESTAMP,
          }),
        );
      }
    });
  });
  await page.route('**/v1/**', (route) => {
    const url = new URL(route.request().url());
    const pathname = url.pathname.replace('/v1', '');
    const ok = (data: unknown) => route.fulfill({ json: { data } });
    if (pathname === '/auth/me') {
      return ok({
        id: MEMBER_ID,
        email: 'mara@example.test',
        username: 'mara',
        email_verified: true,
        created_at: TIMESTAMP,
      });
    }
    if (pathname === '/realtime/ticket') {
      tickets.count += 1;
      return ok({ ticket: 'e2e-ticket', expires_at: '2099-01-01T00:00:00Z' });
    }
    if (pathname === `/campaigns/${CAMPAIGN_ID}/chat/messages`) {
      return ok({ messages: [], has_more: false });
    }
    if (pathname === '/templates') return ok([FIFTH_TEMPLATE]);
    if (pathname === `/templates/${FIFTH_TEMPLATE.id}`) return ok(FIFTH_TEMPLATE);
    if (pathname === `/campaigns/${CAMPAIGN_ID}`) return ok(campaignFor(role));
    if (pathname === `/campaigns/${CAMPAIGN_ID}/sheets`) {
      return ok([
        {
          id: FIFTH_SHEET_ID,
          name: 'Brenna',
          template_id: FIFTH_TEMPLATE.id,
          owner_id: 'player-tomas',
          updated_at: TIMESTAMP,
        },
        {
          id: OTHER_ID,
          name: 'Old Harrow',
          template_id: FIFTH_TEMPLATE.id,
          owner_id: 'player-tomas',
          updated_at: TIMESTAMP,
        },
      ]);
    }
    if (pathname === `/campaigns/${CAMPAIGN_ID}/npcs`) {
      return lists === 'players'
        ? ok([])
        : ok([
            {
              id: 'link-goblin',
              sheet_id: NPC_ID,
              name: 'Goblin',
              kind: 'npc',
              owner_id: MEMBER_ID,
              owner_name: 'mara',
              revealed: false,
              linked_at: TIMESTAMP,
              is_owner: true,
            },
          ]);
    }
    if (pathname === `/campaigns/${CAMPAIGN_ID}/sheets/${FIFTH_SHEET_ID}`)
      return ok(sheetFor(FIFTH_SHEET_ID, 'Brenna'));
    if (pathname === `/campaigns/${CAMPAIGN_ID}/sheets/${OTHER_ID}`)
      return ok(sheetFor(OTHER_ID, 'Old Harrow'));
    if (pathname === `/campaigns/${CAMPAIGN_ID}/npcs/${NPC_ID}`)
      return ok(sheetFor(NPC_ID, 'Goblin'));
    return route.fallback();
  });
  return tickets;
}

function chevron(page: Page) {
  return page.getByRole('button', { name: 'Switch sheet' });
}

test.describe('trail switcher: GM moves between campaign sheets (LGN-687)', () => {
  test('Happy path: a draft survives Player sheet, NPC, Player sheet with one realtime ticket', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    const tickets = await routeCampaign(page, 'gm');
    await page.goto(`/campaigns/${CAMPAIGN_ID}/sheets/${FIFTH_SHEET_ID}`);
    await expect(page.getByRole('heading', { name: 'Brenna', level: 1 })).toBeVisible();

    const composer = page.getByRole('textbox', { name: 'Message' });
    await expect(composer).toBeEnabled();
    await composer.fill(DRAFT);

    await chevron(page).click();
    await page.getByRole('option', { name: /Goblin/ }).click();
    await expect(page.getByRole('heading', { name: 'Goblin', level: 1 })).toBeVisible();
    await expect(page.getByRole('textbox', { name: 'Message' })).toHaveValue(DRAFT);

    await chevron(page).click();
    await page.getByRole('option', { name: /Old Harrow/ }).click();
    await expect(page.getByRole('heading', { name: 'Old Harrow', level: 1 })).toBeVisible();
    await expect(page.getByRole('textbox', { name: 'Message' })).toHaveValue(DRAFT);
    await expect(page.getByRole('heading', { name: 'Brenna', level: 1 })).toHaveCount(0);

    expect(tickets.count).toBe(1);
  });

  test('Edge: a Player on a campaign sheet has no chevron and the lists are never requested', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    const requests: string[] = [];
    const tickets = await routeCampaign(page, 'player');
    page.on('request', (request) => {
      if (request.url().includes(`/campaigns/${CAMPAIGN_ID}/`))
        requests.push(new URL(request.url()).pathname);
    });
    await page.goto(`/campaigns/${CAMPAIGN_ID}/sheets/${FIFTH_SHEET_ID}`);
    await expect(page.getByRole('heading', { name: 'Brenna', level: 1 })).toBeVisible();

    await expect(chevron(page)).toHaveCount(0);
    expect(requests.some((path) => path.endsWith('/sheets') || path.endsWith('/npcs'))).toBe(false);
    expect(tickets.count).toBe(1);
  });
});
