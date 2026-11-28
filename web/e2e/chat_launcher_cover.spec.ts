import { expect, test } from '@playwright/test';
import type { Locator, Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const SHEET = { ...FIFTH_SHEET, campaign_id: CAMPAIGN_ID };

interface Box {
  x: number;
  y: number;
  width: number;
  height: number;
}

function overlap(a: Box, b: Box): number {
  const width = Math.min(a.x + a.width, b.x + b.width) - Math.max(a.x, b.x);
  const height = Math.min(a.y + a.height, b.y + b.height) - Math.max(a.y, b.y);
  return width > 0 && height > 0 ? width * height : 0;
}

async function openPendingSheet(page: Page): Promise<void> {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: SHEET } }),
  );
  await page.route('**/realtime/ticket', (route) =>
    route.fulfill({ json: { data: { ticket: 'e2e-ticket', expires_at: '2099-01-01T00:00:00Z' } } }),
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

  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await page.getByRole('button', { name: 'Edit sheet' }).click();
  await page.getByRole('button', { name: 'Damage 1' }).click();
  await expect(page.getByTestId('sheet-pending-card')).toBeVisible();
}

async function expectEntryClear(card: Locator, launcher: Locator): Promise<void> {
  const cardBox = (await card.boundingBox()) as Box;
  const entryBox = await launcher.evaluate((button) => {
    const rect = button.getBoundingClientRect();
    const badge = button.querySelector('.lg-chat__unread')?.getBoundingClientRect();
    const left = Math.min(rect.left, badge?.left ?? rect.left);
    const top = Math.min(rect.top, badge?.top ?? rect.top);
    const right = Math.max(rect.right, badge?.right ?? rect.right);
    const bottom = Math.max(rect.bottom, badge?.bottom ?? rect.bottom);
    return { x: left, y: top, width: right - left, height: bottom - top };
  });
  expect(entryBox.x).toBeGreaterThanOrEqual(cardBox.x - 0.5);
  expect(entryBox.y).toBeGreaterThanOrEqual(cardBox.y - 0.5);
  expect(entryBox.x + entryBox.width).toBeLessThanOrEqual(cardBox.x + cardBox.width + 0.5);
  expect(entryBox.y + entryBox.height).toBeLessThanOrEqual(cardBox.y + cardBox.height + 0.5);

  for (const action of await card.locator('.lg-button, .lg-pending-card__toggle').all()) {
    const box = await action.boundingBox();
    if (box !== null) {
      expect(overlap(entryBox, box)).toBe(0);
    }
  }
}

test.describe('the phone chat entry beside the pending card', () => {
  for (const width of [390, 360]) {
    test(`at ${width} px the entry sits inside the card and covers no action`, async ({ page }) => {
      await page.setViewportSize({ width, height: 844 });
      await openPendingSheet(page);

      const card = page.getByTestId('sheet-pending-card');
      const launcher = card.locator('.lg-chat-launcher');
      await expect(launcher).toBeVisible();
      await expect(launcher.getByText('3', { exact: true })).toBeVisible();
      await expect(page.locator('.lg-chat-fab')).toHaveCount(0);

      await expectEntryClear(card, launcher);

      await card.locator('.lg-pending-card__toggle').click();
      await expect(card.locator('.lg-pending-card__changes')).toBeVisible();
      await expectEntryClear(card, launcher);

      const lowestAtEnd = async () =>
        page.evaluate(() => {
          const cardElement = document.querySelector('[data-testid="sheet-pending-card"]');
          if (cardElement === null) {
            return null;
          }
          const cardTop = cardElement.getBoundingClientRect().top;
          const actions = Array.from(
            document.querySelectorAll<HTMLElement>('.lg-sheet--editor button, .lg-sheet--editor a'),
          ).filter(
            (element) =>
              !cardElement.contains(element) && element.getBoundingClientRect().height > 0,
          );
          return {
            cardTop,
            lowest: Math.max(...actions.map((element) => element.getBoundingClientRect().bottom)),
          };
        });

      await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight));
      await page.waitForTimeout(250);

      const end = (await lowestAtEnd()) as { cardTop: number; lowest: number } | null;
      expect(end).not.toBeNull();
      expect(end!.lowest).toBeLessThanOrEqual(end!.cardTop + 0.5);
    });
  }
});
