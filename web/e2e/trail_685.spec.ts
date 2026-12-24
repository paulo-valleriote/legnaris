import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const LONG_NAME = 'Seraphina Nightbreeze of the Ashen Vale the Eternal Watcher of Gates';

async function routeSheet(page: Page, sheet: object, withChat: boolean) {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: sheet } }),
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
  }
}

async function openSheet(page: Page, width: number, sheet: object = FIFTH_SHEET, withChat = false) {
  await page.setViewportSize({ width, height: 900 });
  await routeSheet(page, sheet, withChat);
  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await expect(page.getByTestId('sheet-play')).toBeVisible();
}

async function box(page: Page, selector: string) {
  const locator = page.locator(selector).first();
  await expect(locator).toBeVisible();
  const value = await locator.boundingBox();
  if (value === null) {
    throw new Error(`no box for ${selector}`);
  }
  return value;
}

test.describe('trail: sticky tops clear the bar at every width', () => {
  for (const width of [1280, 390]) {
    test(`at ${width} px the tab bar and sticky bands sit at or below the bar after scrolling`, async ({
      page,
    }) => {
      await openSheet(page, width);
      await page.evaluate(() => window.scrollTo(0, 600));
      const nav = await box(page, 'nav.lg-nav');
      for (const selector of ['.lg-tab-bar', '.lg-sectionbar', '.lg-preset__band']) {
        const target = page.locator(selector).first();
        if ((await target.count()) === 0) {
          continue;
        }
        const sticky = await target.evaluate(
          (element) => getComputedStyle(element).position === 'sticky',
        );
        if (!sticky) {
          continue;
        }
        const box = await target.boundingBox();
        expect(box?.y ?? 0, selector).toBeGreaterThanOrEqual(nav.y + nav.height - 1);
      }
    });
  }
});

test.describe('trail: the docked chat starts under the bar', () => {
  test('at 1280 px the chat does not cover the bar and the name menu opens over it', async ({
    page,
  }) => {
    await openSheet(page, 1280, { ...FIFTH_SHEET, campaign_id: CAMPAIGN_ID }, true);
    const nav = await box(page, 'nav.lg-nav');
    const chat = await box(page, '.lg-chat');
    expect(chat.y).toBeGreaterThanOrEqual(nav.y + nav.height - 1);

    await page.locator('.lg-trail__name').click();
    const account = page.getByRole('link', { name: 'Account', exact: true });
    await expect(account).toBeVisible();
    const hit = await account.evaluate((element) => {
      const rect = element.getBoundingClientRect();
      const top = document.elementFromPoint(rect.x + rect.width / 2, rect.y + rect.height / 2);
      return top !== null && element.contains(top);
    });
    expect(hit).toBe(true);
  });
});

test.describe('trail: a long name stays on one line', () => {
  for (const width of [1280, 640]) {
    test(`at ${width} px a 100-character name does not overflow the page or the bar`, async ({
      page,
    }) => {
      const name = LONG_NAME.padEnd(100, '·').slice(0, 100);
      expect(name).toHaveLength(100);
      const data = { ...FIFTH_SHEET.data, identity: { ...FIFTH_SHEET.data.identity, name } };
      await openSheet(page, width, { ...FIFTH_SHEET, name, data });
      const title = page.locator('.lg-trail__title');
      await expect(title).toHaveText(name);
      const overflow = await page.evaluate(() => {
        const nav = document.querySelector<HTMLElement>('nav.lg-nav');
        return {
          page: document.documentElement.scrollWidth - document.documentElement.clientWidth,
          bar: nav === null ? 0 : nav.scrollWidth - nav.clientWidth,
        };
      });
      expect(overflow.page).toBeLessThanOrEqual(0);
      expect(overflow.bar).toBeLessThanOrEqual(0);
      const navBox = await box(page, 'nav.lg-nav');
      const titleBox = await title.boundingBox();
      expect(titleBox?.height ?? 0).toBeLessThan(navBox.height);
    });
  }
});
