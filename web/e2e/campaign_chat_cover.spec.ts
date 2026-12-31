import { expect, test } from '@playwright/test';
import type { Page, Route } from '@playwright/test';
import { seedSession } from './auth_seed';

test.use({ serviceWorkers: 'block' });

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const VIEWER_ID = '0190c5a0-0000-7000-8000-00000000c004';

type Viewer = 'owner' | 'gm' | 'player';

function campaign(viewer: Viewer) {
  const players = ['tomas', 'iris', 'rui', 'noa', 'lia', 'bento', 'ada', 'caio'];
  return {
    id: CAMPAIGN_ID,
    name: 'The very long campaign of the Ember Coast and its islands',
    template_id: 'fifth_character_v1',
    scope_name: '5E Character',
    template_ids: ['fifth_character_v1'],
    status: 'active',
    version: 1,
    gm_count: 1,
    player_count: players.length,
    viewer_role: viewer === 'player' ? 'player' : 'gm',
    viewer_owner: viewer === 'owner',
    viewer_user_id: VIEWER_ID,
    members: players.map((username, index) => ({
      user_id: `0190c5a0-0000-7000-8000-00000000d00${index}`,
      username,
      role: 'player',
      owner: false,
      joined_at: '2026-11-17T10:00:00Z',
      character_name: '',
    })),
    created_at: '2026-11-17T10:00:00Z',
    updated_at: '2026-11-17T10:00:00Z',
  };
}

async function openCampaign(page: Page, viewer: Viewer): Promise<void> {
  await seedSession(page);
  const api = (pattern: string, data: unknown) =>
    page.route(pattern, (route: Route) =>
      route.request().resourceType() === 'document'
        ? route.fallback()
        : route.fulfill({ json: { data } }),
    );
  await api('**/templates', []);
  await api('**/sheets/owned*', []);
  await api('**/campaigns/*', campaign(viewer));
  await api('**/campaigns/*/sheets', []);
  const npcs = [false, true].map((revealed, index) => ({
    id: `0190c5a0-0000-7000-8000-00000000e00${index}`,
    sheet_id: `0190c5a0-0000-7000-8000-00000000e00${index}`,
    name: revealed ? 'Harbor warden of the northern islands' : 'Goblin',
    kind: 'npc',
    owner_id: VIEWER_ID,
    owner_name: 'mara',
    revealed,
    linked_at: '2026-11-17T10:00:00Z',
    is_owner: true,
  }));
  await api('**/campaigns/*/npcs', viewer === 'player' ? [] : npcs);
  await api('**/realtime/ticket', { ticket: 't', expires_at: '2099-01-01T00:00:00Z' });
  await api('**/campaigns/*/chat/messages*', { messages: [], has_more: false });
  await page.goto(`/campaigns/${CAMPAIGN_ID}`);
  await expect(page.getByText('caio', { exact: true })).toBeVisible();
}

async function coveredControls(page: Page): Promise<(string | null)[]> {
  return page.evaluate(() => {
    const launcher = document.querySelector('.lg-chat-launcher, .lg-chat-fab');
    if (launcher === null) {
      return ['no chat button'];
    }
    const rect = launcher.getBoundingClientRect();
    return Array.from(document.querySelectorAll<HTMLElement>('button, a, input, select'))
      .filter((element) => element !== launcher)
      .filter((element) => {
        const box = element.getBoundingClientRect();
        const width = Math.min(rect.right, box.right) - Math.max(rect.left, box.left);
        const height = Math.min(rect.bottom, box.bottom) - Math.max(rect.top, box.top);
        return width > 0 && height > 0;
      })
      .map((element) => element.getAttribute('aria-label') ?? element.textContent);
  });
}

test.describe('the phone chat button on the campaign screen', () => {
  for (const width of [390, 360, 320]) {
    for (const role of ['owner', 'gm', 'player'] as const) {
      test(`at ${width} px it covers no control of a ${role}, top to end`, async ({ page }) => {
        await page.setViewportSize({ width, height: 640 });
        await openCampaign(page, role);

        const entry = page.getByRole('navigation').getByRole('button', {
          name: 'Open campaign chat',
        });
        await expect(entry).toBeInViewport();
        await expect(page.locator('.lg-chat-fab')).toHaveCount(0);
        expect(await coveredControls(page)).toEqual([]);

        await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
        const last =
          role === 'player'
            ? page.getByText('caio', { exact: true })
            : page.getByRole('heading', { name: 'Players can see' });
        await expect(last).toBeInViewport();
        expect(await coveredControls(page)).toEqual([]);

        const overflow = await page.evaluate(
          () => document.documentElement.scrollWidth - window.innerWidth,
        );
        expect(overflow).toBeLessThanOrEqual(0);
      });
    }
  }

  for (const width of [375, 320]) {
    for (const hasTouch of [true, false]) {
      test.describe(`${hasTouch ? 'by touch' : 'by mouse'} at ${width} px`, () => {
        test.use({ hasTouch, isMobile: hasTouch });

        test('the member and NPC menus stay on screen', async ({ page }) => {
          await page.setViewportSize({ width, height: 640 });
          await openCampaign(page, 'owner');

          for (const name of ['tomas', 'Goblin']) {
            const trigger = page.getByRole('button', { name: `More actions for ${name}` });
            const reveal = page.getByRole('button', { name: 'Reveal to players: Goblin' });
            await trigger.scrollIntoViewIfNeeded();
            const before = await reveal.boundingBox();
            await trigger.click();
            expect(await reveal.boundingBox()).toEqual(before);
            const box = await page.getByRole('menu').boundingBox();
            for (const item of await page.getByRole('menuitem').all()) {
              await item.click({ trial: true });
            }
            expect(box?.x).toBeGreaterThanOrEqual(0);
            expect((box?.x ?? 0) + (box?.width ?? 0)).toBeLessThanOrEqual(width);
            await page.keyboard.press('Escape');
          }
        });
      });
    }
  }

  test('at 320 px the owner opens the settings with the gear by keyboard alone', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 320, height: 640 });
    await openCampaign(page, 'owner');
    const gear = page.getByRole('button', { name: 'Campaign settings' });

    await gear.focus();
    await page.keyboard.press('Enter');

    await expect(gear).toHaveAttribute('aria-expanded', 'true');
    await expect(page.getByRole('heading', { name: 'Campaign settings' })).toBeVisible();
    expect(await coveredControls(page)).toEqual([]);
  });
});
