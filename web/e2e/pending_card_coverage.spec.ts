import { expect, test } from '@playwright/test';
import type { Locator, Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

async function openPendingSheet(page: Page): Promise<void> {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: FIFTH_SHEET } }),
  );

  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await page.getByRole('button', { name: 'Edit sheet' }).click();
  await page.getByRole('button', { name: 'Damage 1' }).click();
  await expect(page.getByTestId('sheet-pending-card')).toBeVisible();
}

async function coveredActions(page: Page, { tabs }: { tabs: boolean }): Promise<unknown[]> {
  return page.evaluate((includeTabs) => {
    const card = document.querySelector('[data-testid="sheet-pending-card"]');
    if (card === null) {
      return [];
    }
    const cardRect = card.getBoundingClientRect();
    return Array.from(
      document.querySelectorAll<HTMLElement>('.lg-sheet--editor button, .lg-sheet--editor a'),
    )
      .filter((element) => !card.contains(element))
      .filter((element) => includeTabs || element.closest('.lg-tab-bar') === null)
      .map((element) => ({ element, box: element.getBoundingClientRect() }))
      .filter(({ box }) => {
        const width = Math.min(cardRect.right, box.right) - Math.max(cardRect.left, box.left);
        const height = Math.min(cardRect.bottom, box.bottom) - Math.max(cardRect.top, box.top);
        return width > 0 && height > 0;
      })
      .map(({ element, box }) => ({
        label: element.getAttribute('aria-label') ?? element.textContent?.trim().slice(0, 40),
        x: box.x,
        y: box.y,
        width: box.width,
        height: box.height,
      }));
  }, tabs);
}

async function expectCardActions(card: Locator): Promise<void> {
  const toggle = card.locator('.lg-pending-card__toggle');
  expect(await toggle.count()).toBe(1);
  expect((await toggle.boundingBox())!.height).toBeGreaterThanOrEqual(43.5);

  for (const name of ['Discard changes', 'Preview changes', 'Save changes']) {
    const action = card.getByRole('button', { name });
    await expect(action).toBeVisible();
    expect((await action.boundingBox())!.height).toBeGreaterThanOrEqual(43.5);
  }
}

async function expectEveryTabClickable(page: Page): Promise<void> {
  const tabs = page.getByRole('tab');
  const count = await tabs.count();
  expect(count).toBeGreaterThan(0);
  for (let index = 0; index < count; index += 1) {
    await tabs.nth(index).click();
    await expect(tabs.nth(index)).toHaveAttribute('aria-selected', 'true');
  }
}

test.describe('the pending card on narrow phones', () => {
  for (const width of [320, 360, 390]) {
    test(`at ${width} px the card covers no sheet action other than the tab bar at the top of the page`, async ({
      page,
    }) => {
      await page.setViewportSize({ width, height: 844 });
      await openPendingSheet(page);

      const card = page.getByTestId('sheet-pending-card');
      await expectCardActions(card);
      expect(await coveredActions(page, { tabs: false })).toEqual([]);

      await card.locator('.lg-pending-card__toggle').click();
      await expect(card.locator('.lg-pending-card__changes')).toBeVisible();
      await expectCardActions(card);
      expect(await coveredActions(page, { tabs: false })).toEqual([]);

      await page.evaluate(() => window.scrollTo(0, 0));
      expect(await coveredActions(page, { tabs: true })).toEqual([]);
      await expectEveryTabClickable(page);

      await page.getByRole('tab', { name: /^Overview/ }).click();
      await page.evaluate(() => window.scrollTo(0, 800));
      await page.waitForTimeout(250);

      const sticky = (await card.boundingBox())!;
      const tabBar = (await page.locator('.lg-tab-bar').boundingBox())!;
      expect(tabBar.y).toBeGreaterThanOrEqual(-0.5);
      expect(tabBar.y).toBeLessThanOrEqual(0.5);
      expect(sticky.y).toBeGreaterThanOrEqual(tabBar.y + tabBar.height - 0.5);
      expect(sticky.y).toBeLessThanOrEqual(tabBar.y + tabBar.height + 0.5);

      await page.evaluate(() => window.scrollTo(0, 0));
      await page.waitForTimeout(250);
      await expectEveryTabClickable(page);
    });
  }
});
