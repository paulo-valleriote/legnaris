import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

async function openRealSheet(page: Page, width: number) {
  await page.setViewportSize({ width, height: 844 });
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: FIFTH_SHEET } }),
  );
  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await expect(page.getByTestId('sheet-play')).toBeVisible();
}

test.describe('the Roll mode on phones (LGN-667)', () => {
  test('at 390 px the header has no roll bar and the More menu lists the modes', async ({
    page,
  }) => {
    await openRealSheet(page, 390);

    await expect(page.getByTestId('compose-roll-mode')).toBeHidden();
    await page.getByRole('button', { name: 'More' }).first().click();
    const advantage = page.getByRole('menuitemradio', { name: 'Advantage', exact: true });
    await expect(advantage).toBeVisible();
    const box = await advantage.boundingBox();
    expect(box!.height).toBeGreaterThanOrEqual(44);

    await advantage.click();
    await expect(page.getByRole('menu')).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'More' }).first()).toBeFocused();
    await page.getByRole('button', { name: 'More' }).first().click();
    await expect(
      page.getByRole('menuitemradio', { name: 'Advantage', exact: true }),
    ).toHaveAttribute('aria-checked', 'true');
  });

  for (const width of [320, 390]) {
    test(`at ${width} px the More menu stays inside the viewport and its modes are readable`, async ({
      page,
    }) => {
      await openRealSheet(page, width);

      await page.getByRole('button', { name: 'More' }).first().click();
      const menu = await page.getByRole('menu').boundingBox();
      expect(menu!.x).toBeGreaterThanOrEqual(0);
      expect(menu!.x + menu!.width).toBeLessThanOrEqual(width);
      const advantage = page.getByRole('menuitemradio', { name: 'Advantage', exact: true });
      await expect(advantage).toBeVisible();
      const box = await advantage.boundingBox();
      expect(box!.x).toBeGreaterThanOrEqual(0);
      expect(box!.x + box!.width).toBeLessThanOrEqual(width);
      expect(box!.height).toBeGreaterThanOrEqual(44);
    });
  }

  for (const width of [320, 360, 390]) {
    test(`at ${width} px the demo More menu opens under its button and inside the viewport`, async ({
      page,
    }) => {
      await page.setViewportSize({ width, height: 844 });
      await page.goto('/demo');

      const button = page.getByRole('button', { name: 'More' }).first();
      await button.click();
      const trigger = await button.boundingBox();
      const menu = await page.getByRole('menu').boundingBox();
      expect(menu!.x).toBeGreaterThanOrEqual(0);
      expect(menu!.x + menu!.width).toBeLessThanOrEqual(width);
      expect(menu!.y - (trigger!.y + trigger!.height)).toBeGreaterThanOrEqual(0);
      expect(menu!.y - (trigger!.y + trigger!.height)).toBeLessThanOrEqual(8);
      expect(menu!.x).toBeLessThan(trigger!.x + trigger!.width);
      expect(menu!.x + menu!.width).toBeGreaterThan(trigger!.x);
    });
  }

  test('at 1280 px the header keeps the roll bar and the More menu has no modes', async ({
    page,
  }) => {
    await openRealSheet(page, 1280);

    await expect(page.getByTestId('compose-roll-mode')).toBeVisible();
    await page.getByRole('button', { name: 'More' }).first().click();
    await expect(page.getByRole('menuitem', { name: 'Export JSON' })).toBeVisible();
    await expect(page.getByRole('menuitemradio')).toHaveCount(0);
  });

  test('at 390 px the demo More menu keeps Export JSON and adds the roll modes', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto('/demo');

    await page.getByRole('button', { name: 'More' }).first().click();
    await expect(page.getByRole('menuitem', { name: 'Export JSON' })).toBeVisible();
    await expect(page.getByRole('menuitemradio', { name: 'Advantage', exact: true })).toBeVisible();
    await expect(page.getByRole('menuitem', { name: 'Delete sheet' })).toHaveCount(0);
  });
});
