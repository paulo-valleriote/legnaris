import { expect, test } from '@playwright/test';
import type { Locator, Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const CAMPAIGN_SHEET = { ...FIFTH_SHEET, campaign_id: CAMPAIGN_ID };

interface Box {
  x: number;
  y: number;
  width: number;
  height: number;
}

async function openPendingSheet(page: Page, withChat: boolean): Promise<void> {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: withChat ? CAMPAIGN_SHEET : FIFTH_SHEET } }),
  );
  if (withChat) {
    await page.route('**/realtime/ticket', (route) =>
      route.fulfill({
        json: { data: { ticket: 'e2e-ticket', expires_at: '2099-01-01T00:00:00Z' } },
      }),
    );
    await page.route('**/campaigns/*/chat/messages*', (route) =>
      route.fulfill({ json: { data: { messages: [], has_more: false } } }),
    );
    await page.addInitScript((campaignId) => {
      localStorage.setItem(
        `lg.chat-read.${campaignId}`,
        JSON.stringify({ v: 1, lastReadId: '0', lastReadAt: null, unread: 3 }),
      );
    }, CAMPAIGN_ID);
  }

  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await page.getByRole('button', { name: 'Edit sheet' }).click();
  await page.getByRole('button', { name: 'Damage 1' }).click();
  await expect(page.getByTestId('sheet-pending-card')).toBeVisible();
}

async function overlappingActions(page: Page, entry: Locator): Promise<unknown[]> {
  const handle = await entry.elementHandle();
  return page.evaluate((launcher) => {
    if (launcher === null) {
      return [];
    }
    const rect = launcher.getBoundingClientRect();
    const badge = launcher.querySelector('.lg-chat__unread')?.getBoundingClientRect();
    const left = Math.min(rect.left, badge?.left ?? rect.left);
    const top = Math.min(rect.top, badge?.top ?? rect.top);
    const right = Math.max(rect.right, badge?.right ?? rect.right);
    const bottom = Math.max(rect.bottom, badge?.bottom ?? rect.bottom);
    return Array.from(
      document.querySelectorAll<HTMLElement>('.lg-sheet--editor button, .lg-sheet--editor a'),
    )
      .filter((element) => element !== launcher && !launcher.contains(element))
      .map((element) => ({ element, box: element.getBoundingClientRect() }))
      .filter(({ box }) => {
        const width = Math.min(right, box.right) - Math.max(left, box.left);
        const height = Math.min(bottom, box.bottom) - Math.max(top, box.top);
        return width > 0 && height > 0;
      })
      .map(({ element, box }) => ({
        label: element.getAttribute('aria-label') ?? element.textContent?.trim().slice(0, 40),
        x: box.x,
        y: box.y,
        width: box.width,
        height: box.height,
      }));
  }, handle);
}

test.describe('the phone chat entry above the pending card', () => {
  for (const width of [390, 360]) {
    test(`at ${width} px the header entry covers no action and the card keeps its height`, async ({
      page,
    }) => {
      await page.setViewportSize({ width, height: 844 });

      await openPendingSheet(page, false);
      const card = page.getByTestId('sheet-pending-card');
      const plainCollapsed = (await card.boundingBox()) as Box;
      await card.locator('.lg-pending-card__toggle').click();
      await expect(card.locator('.lg-pending-card__changes')).toBeVisible();
      const plainExpanded = (await card.boundingBox()) as Box;

      await openPendingSheet(page, true);
      const entry = page.getByTestId('sheet-chat-entry').locator('.lg-chat-launcher');
      await expect(entry).toBeVisible();
      await expect(entry.getByText('3', { exact: true })).toBeVisible();
      await expect(page.locator('.lg-chat-fab')).toHaveCount(0);

      const collapsed = (await card.boundingBox()) as Box;
      expect(collapsed.height).toBeCloseTo(plainCollapsed.height, 0);
      expect(await card.locator('[data-sheet-chat], .lg-chat-launcher').count()).toBe(0);
      expect(await overlappingActions(page, entry)).toEqual([]);

      await card.locator('.lg-pending-card__toggle').click();
      await expect(card.locator('.lg-pending-card__changes')).toBeVisible();
      const expanded = (await card.boundingBox()) as Box;
      expect(expanded.height).toBeCloseTo(plainExpanded.height, 0);
      expect(await overlappingActions(page, entry)).toEqual([]);

      await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight));
      await page.waitForTimeout(250);

      const end = await page.evaluate(() => {
        const cardElement = document.querySelector('[data-testid="sheet-pending-card"]');
        if (cardElement === null) {
          return null;
        }
        const cardTop = cardElement.getBoundingClientRect().top;
        const actions = Array.from(
          document.querySelectorAll<HTMLElement>('.lg-sheet--editor button, .lg-sheet--editor a'),
        ).filter(
          (element) => !cardElement.contains(element) && element.getBoundingClientRect().height > 0,
        );
        return {
          cardTop,
          lowest: Math.max(...actions.map((element) => element.getBoundingClientRect().bottom)),
        };
      });
      expect(end).not.toBeNull();
      expect(end!.lowest).toBeLessThanOrEqual(end!.cardTop + 0.5);
    });
  }
});
