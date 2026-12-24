import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const NPC_ID = '0190c5a0-0000-7000-8000-00000000c010';
const MEMBER_ID = '0190c5a0-0000-7000-8000-00000000c004';
const TIMESTAMP = '2026-12-01T00:00:00Z';
const CAMPAIGN_NAME = 'The Sunken Keep';

function sheetFor(id: string, name: string) {
  return { ...FIFTH_SHEET, id, name, campaign_id: CAMPAIGN_ID, updated_at: TIMESTAMP };
}

async function routeCampaign(page: Page, role: 'gm' | 'player') {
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
    const pathname = new URL(route.request().url()).pathname.replace('/v1', '');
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
      return ok({ ticket: 'e2e-ticket', expires_at: '2099-01-01T00:00:00Z' });
    }
    if (pathname === `/campaigns/${CAMPAIGN_ID}/chat/messages`) {
      return ok({ messages: [], has_more: false });
    }
    if (pathname === '/templates') return ok([FIFTH_TEMPLATE]);
    if (pathname === `/templates/${FIFTH_TEMPLATE.id}`) return ok(FIFTH_TEMPLATE);
    if (pathname === `/campaigns/${CAMPAIGN_ID}`) {
      return ok({
        id: CAMPAIGN_ID,
        name: CAMPAIGN_NAME,
        scope_name: '5E Character',
        template_id: FIFTH_TEMPLATE.id,
        version: 1,
        viewer_role: role,
        viewer_owner: role === 'gm',
        status: 'active',
        gm_count: 1,
        player_count: 1,
        template_ids: [FIFTH_TEMPLATE.id],
        members: [],
        created_at: TIMESTAMP,
        updated_at: TIMESTAMP,
      });
    }
    if (pathname === `/campaigns/${CAMPAIGN_ID}/sheets`) {
      return ok([
        {
          id: FIFTH_SHEET_ID,
          name: 'Brenna',
          template_id: FIFTH_TEMPLATE.id,
          owner_id: 'player-tomas',
          updated_at: TIMESTAMP,
        },
      ]);
    }
    if (pathname === `/campaigns/${CAMPAIGN_ID}/npcs`) {
      return ok([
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
    if (pathname === `/campaigns/${CAMPAIGN_ID}/sheets/${FIFTH_SHEET_ID}`) {
      return ok(sheetFor(FIFTH_SHEET_ID, 'Brenna'));
    }
    if (pathname === `/campaigns/${CAMPAIGN_ID}/npcs/${NPC_ID}`) {
      return ok(sheetFor(NPC_ID, 'Goblin'));
    }
    return route.fallback();
  });
}

const SHEET_URL = `/campaigns/${CAMPAIGN_ID}/sheets/${FIFTH_SHEET_ID}`;
const BACK_NAME = new RegExp(`^Back to ${CAMPAIGN_NAME}$`);

async function expectNoHorizontalScroll(page: Page) {
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
  expect(overflow).toBeLessThanOrEqual(0);
}

test.describe('phone trail: back, current level and full-width switcher (LGN-688)', () => {
  test('Happy path: at 390 px the bar has back, the level as h1 and the chevron, with no horizontal scroll', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await routeCampaign(page, 'gm');
    await page.goto(SHEET_URL);
    await expect(page.getByRole('heading', { name: 'Brenna', level: 1 })).toBeVisible();

    await expect(page.getByRole('link', { name: BACK_NAME })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Switch sheet' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Workspace menu' })).toHaveCount(0);
    await expect(page.locator('.lg-trail__name')).toHaveCount(0);
    await expectNoHorizontalScroll(page);

    for (const control of [
      page.getByRole('link', { name: BACK_NAME }),
      page.getByRole('button', { name: 'Switch sheet' }),
    ]) {
      const box = await control.boundingBox();
      expect(box?.height ?? 0).toBeGreaterThanOrEqual(44);
    }
  });

  test('Edge: at 320 px a long name fills the bar between back and chevron, then truncates', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 320, height: 568 });
    await routeCampaign(page, 'gm');
    const name = 'Seraphina Nightbreeze of the Ashen Vale';
    await page.route(`**/v1/campaigns/${CAMPAIGN_ID}/sheets/${FIFTH_SHEET_ID}`, (route) =>
      route.fulfill({ json: { data: sheetFor(FIFTH_SHEET_ID, name) } }),
    );
    await page.goto(SHEET_URL);
    const heading = page.getByRole('heading', { name, level: 1 });
    await expect(heading).toBeVisible();

    await expectNoHorizontalScroll(page);
    const title = await heading.boundingBox();
    expect(title?.width ?? 0).toBeGreaterThanOrEqual(176);
    expect(title?.height ?? 99).toBeLessThanOrEqual(44);
  });

  for (const path of ['/sheets', '/campaigns']) {
    test(`Edge: the root screen ${path} fits 320 px with a 50-character username`, async ({
      page,
    }) => {
      await page.setViewportSize({ width: 320, height: 568 });
      await routeCampaign(page, 'gm');
      await page.route('**/v1/auth/me', (route) =>
        route.fulfill({
          json: {
            data: {
              id: MEMBER_ID,
              email: 'mara@example.test',
              username: 'm'.repeat(50),
              email_verified: true,
              created_at: TIMESTAMP,
            },
          },
        }),
      );
      await page.goto(path);
      const nav = page.getByRole('navigation');
      await expect(nav.locator('.lg-trail__name')).toContainText('mmm');
      await expectNoHorizontalScroll(page);
      for (const label of ['Sheets', 'Campaigns']) {
        const link = nav.getByRole('link', { name: label });
        await expect(link).toBeInViewport({ ratio: 1 });
        expect(await link.evaluate((node) => node.scrollWidth - node.clientWidth)).toBe(0);
      }
      await expect(nav.locator('.lg-trail__name')).toBeInViewport({ ratio: 1 });
    });
  }

  test('Edge: an own sheet opens at the top in landscape, with its name at the leading edge', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 568, height: 320 });
    await routeCampaign(page, 'gm');
    await page.route(`**/v1/sheets/${FIFTH_SHEET_ID}`, (route) =>
      route.fulfill({ json: { data: { ...FIFTH_SHEET, campaign_id: undefined } } }),
    );
    await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
    await expect(page.getByTestId('sheet-play')).toBeVisible();
    await expect(page.locator('nav.lg-nav')).toBeInViewport({ ratio: 1 });
    expect(await page.evaluate(() => window.scrollY)).toBe(0);
    const align = await page
      .locator('.lg-trail__title .lg-inline-edit')
      .evaluate((node) => getComputedStyle(node).textAlign);
    expect(align).toBe('start');
  });

  test('Edge: the panel stays in a landscape viewport and scrolls inside', async ({ page }) => {
    await page.setViewportSize({ width: 568, height: 320 });
    await routeCampaign(page, 'gm');
    await page.goto(SHEET_URL);
    await page.getByRole('button', { name: 'Switch sheet' }).click();

    const panel = page.locator('.lg-switcher--phone');
    await expect(panel).toBeVisible();
    const box = await panel.boundingBox();
    expect((box?.y ?? 0) + (box?.height ?? 0)).toBeLessThanOrEqual(320);
    expect(box?.width).toBe(568);
    await page.keyboard.press('End');
    await expect(page.getByRole('option', { name: 'Account' })).toBeInViewport({ ratio: 0.95 });
  });

  test('Happy path: the GM NPC panel lists the destinations and the Account row', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await routeCampaign(page, 'gm');
    await page.goto(`/campaigns/${CAMPAIGN_ID}/npcs/${NPC_ID}`);
    await page.getByRole('button', { name: 'Switch sheet' }).click();

    await expect(page.getByRole('option', { name: `Back to ${CAMPAIGN_NAME}` })).toBeVisible();

    const search = page.getByRole('combobox', { name: 'Search sheets' });
    await search.click();
    await search.fill('bren');
    await expect(page.getByRole('option', { name: /Goblin/ })).toHaveCount(0);
    await expect(page.getByRole('option', { name: /Brenna/ })).toBeVisible();
    await expect(page.getByRole('option', { name: 'Sheets' })).toBeVisible();
    await expect(page.getByRole('option', { name: 'Account' })).toBeVisible();
  });

  test('Edge: a Player on a campaign sheet opens the destinations only', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await routeCampaign(page, 'player');
    await page.goto(SHEET_URL);
    await page.getByRole('button', { name: 'Switch sheet' }).click();

    await expect(page.locator('.lg-switcher--phone')).toBeVisible();
    await expect(page.getByRole('combobox')).toHaveCount(0);
    await expect(page.getByText('No match')).toHaveCount(0);
    await expect(page.getByRole('option', { name: 'Account' })).toBeVisible();
  });

  test('Edge: resizing across 640 px with the panel open leaves no orphan panel', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await routeCampaign(page, 'gm');
    await page.goto(SHEET_URL);
    await page.getByRole('button', { name: 'Switch sheet' }).click();
    await expect(page.locator('.lg-switcher--phone')).toBeVisible();

    await page.setViewportSize({ width: 1280, height: 800 });

    await expect(page.locator('.lg-switcher')).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'Switch sheet' })).toHaveCount(1);
  });

  test('Happy path: deep link back goes to the parent campaign', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await routeCampaign(page, 'gm');
    await page.goto(SHEET_URL);
    await page.getByRole('link', { name: BACK_NAME }).click();

    await expect(page).toHaveURL(new RegExp(`/campaigns/${CAMPAIGN_ID}$`));
  });
});
