import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

async function openSheet(page: Page): Promise<void> {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: FIFTH_SHEET } }),
  );
  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
}

async function panelBox(page: Page): Promise<{ top: number; bottom: number } | null> {
  return page.evaluate(() => {
    const panel = document.querySelector('.lg-dice-panel');
    if (panel === null) return null;
    const rect = panel.getBoundingClientRect();
    return { top: rect.top, bottom: rect.bottom };
  });
}

test.describe('the dice result on a narrow phone', () => {
  for (const width of [320, 390, 412]) {
    for (const pending of [false, true]) {
      test(`at ${width} px shows the roll inside the viewport, pending=${pending}`, async ({
        page,
      }) => {
        await page.setViewportSize({ width, height: 839 });
        await openSheet(page);
        await page.getByRole('button', { name: 'Edit sheet' }).click();
        if (pending) {
          await page.getByRole('button', { name: 'Damage 1' }).click();
          await expect(page.getByTestId('sheet-pending-card')).toBeVisible();
        }
        await page.locator('.lg-sheet [data-rollable="true"]').first().click();
        const panel = page.locator('.lg-dice-panel');
        await expect(panel).toBeVisible();
        const box = await panelBox(page);
        expect(box).not.toBeNull();
        expect(box!.top).toBeGreaterThanOrEqual(0);
        expect(box!.bottom).toBeLessThanOrEqual(839);
        if (pending) {
          const bar = await page.getByTestId('sheet-pending-card').boundingBox();
          expect(box!.bottom <= bar!.y || box!.top >= bar!.y + bar!.height).toBe(true);
        }
      });
    }
  }

  for (const width of [320, 390, 412]) {
    test(`at ${width} px with the changes list open the panel stays above the bar`, async ({
      page,
    }) => {
      await page.setViewportSize({ width, height: 839 });
      await openSheet(page);
      await page.getByRole('button', { name: 'Edit sheet' }).click();
      await page.getByRole('button', { name: 'Damage 1' }).click();
      const card = page.getByTestId('sheet-pending-card');
      await expect(card).toBeVisible();
      await card.locator('.lg-pending-card__toggle').click();
      await page.locator('.lg-sheet [data-rollable="true"]').first().click();
      await expect(page.locator('.lg-dice-panel')).toBeVisible();
      const box = await panelBox(page);
      const bar = await card.boundingBox();
      expect(box!.top).toBeGreaterThanOrEqual(0);
      expect(box!.bottom <= bar!.y || box!.top >= bar!.y + bar!.height).toBe(true);
      await expect(card.getByRole('button', { name: 'Save changes' })).toBeVisible();
    });
  }

  test('on desktop the panel keeps its place above a pending card', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    await openSheet(page);
    await page.getByRole('button', { name: 'Edit sheet' }).click();
    await page.getByRole('button', { name: 'Damage 1' }).click();
    await expect(page.getByTestId('sheet-pending-card')).toBeVisible();
    await page.locator('.lg-sheet [data-rollable="true"]').first().click();
    await expect(page.locator('.lg-dice-panel')).toBeVisible();
    const box = await panelBox(page);
    const floor = await page.getByTestId('sheet-pending-card').boundingBox();
    expect(box!.top).toBeGreaterThanOrEqual(0);
    expect(box!.bottom).toBeLessThanOrEqual(floor!.y);
  });
});
