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

const GENERIC_ID = '01a14236-21c9-7546-945e-40c46d1fcd2e';

const GENERIC_TEMPLATE = {
  id: 'trail_sections_v1',
  name: 'Trail sections',
  default: true,
  kinds: ['character'],
  fields: Object.fromEntries(
    ['First', 'Second'].map((label) => [
      label.toLowerCase(),
      {
        label,
        children: Object.fromEntries(
          Array.from({ length: 40 }, (_, index) => [
            `${label.toLowerCase()}_${index}`,
            {
              schema: {
                type: 'number',
                label: `${label} ${index}`,
                is_editable: true,
                default: 0,
              },
            },
          ]),
        ),
      },
    ]),
  ),
};

const GENERIC_SHEET = {
  id: GENERIC_ID,
  template_id: GENERIC_TEMPLATE.id,
  name: 'Long sections',
  data: {},
  created_at: '2026-10-01T21:38:54.635Z',
  updated_at: '2026-10-02T09:00:00.000Z',
};

async function expectPinnedUnderBar(page: Page, selector: string) {
  await expect
    .poll(() =>
      page
        .locator(selector)
        .first()
        .evaluate((node) => getComputedStyle(node).position),
    )
    .toBe('sticky');
  await page.evaluate(() => window.scrollTo({ top: 700, behavior: 'instant' }));
  await expect.poll(() => page.evaluate(() => window.scrollY)).toBeGreaterThan(300);
  const { barBottom, top } = await page.evaluate((target) => {
    const nav = document.querySelector('nav.lg-nav')?.getBoundingClientRect();
    const sticky = document.querySelector(target)?.getBoundingClientRect();
    return { barBottom: Math.max(0, nav?.bottom ?? 0), top: sticky?.top ?? -1 };
  }, selector);
  expect(Math.abs(top - barBottom)).toBeLessThanOrEqual(1);
}

test.describe('trail: sticky tops clear the bar', () => {
  for (const width of [1280, 390]) {
    test(`at ${width} px the section tabs of a long sheet stick right under the bar`, async ({
      page,
    }) => {
      await page.setViewportSize({ width, height: 900 });
      await seedSession(page);
      await page.route('**/templates/*', (route) =>
        route.fulfill({ json: { data: GENERIC_TEMPLATE } }),
      );
      await page.route('**/sheets/*', (route) =>
        route.request().resourceType() === 'document'
          ? route.fallback()
          : route.fulfill({ json: { data: GENERIC_SHEET } }),
      );
      await page.goto(`/sheets/${GENERIC_ID}`);
      await expect(page.locator('.lg-sectionbar')).toBeVisible();
      await expectPinnedUnderBar(page, '.lg-sectionbar');
    });
  }

  test('at 390 px the 5E tab band sticks to the top once the compact bar scrolls away', async ({
    page,
  }) => {
    await openSheet(page, 390);
    await expectPinnedUnderBar(page, '.lg-preset__band');
  });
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
      const parent = page.locator('.lg-trail__parent');
      await expect(parent).toHaveText('Sheets');
      expect(
        await parent.evaluate((element) => element.scrollWidth - element.clientWidth),
      ).toBeLessThanOrEqual(0);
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
