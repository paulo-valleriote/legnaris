import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

async function openSheet(page: Page, width: number): Promise<void> {
  await page.setViewportSize({ width, height: 900 });
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document' || route.request().url().endsWith('/preview')
      ? route.fallback()
      : route.fulfill({ json: { data: FIFTH_SHEET } }),
  );
  await page.route('**/sheets/*/preview', (route) =>
    route.fulfill({ json: { data: { spellcasting: { saveDC: 13 } } } }),
  );
  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await page.getByRole('button', { name: 'Edit sheet' }).click();
  await page.getByRole('button', { name: 'Damage 1' }).click();
  await expect(page.getByTestId('sheet-pending-card')).toBeVisible();
}

test.describe('LGN-661 tab counts and Go to recalculated', () => {
  test('Edge: no Preview result, no dot and no Go to recalculated button', async ({ page }) => {
    await openSheet(page, 1280);
    await expect(page.getByRole('tab', { name: /^Config/ })).not.toContainText('recalculated');
    await expect(page.getByRole('button', { name: 'Go to recalculated' })).toHaveCount(0);
  });

  for (const width of [1280, 390]) {
    test(`Happy path: a dot on Config leads to the recalculated row at ${width} px`, async ({
      page,
    }) => {
      await openSheet(page, width);
      await page.getByRole('button', { name: 'Preview changes' }).click();

      const config = page.getByRole('tab', { name: /Config 1 recalculated/ });
      await expect(config).toBeVisible();
      await expect(page.getByRole('tab', { name: /^Overview/ })).not.toContainText('recalculated');
      await expect(page.getByRole('tab', { name: /^Overview/ })).toHaveAttribute(
        'aria-selected',
        'true',
      );
      if (width < 640) {
        await expect(page.getByRole('tablist')).toHaveAttribute('data-more', 'end');
      }
      const pendingBefore = await page.getByTestId('sheet-pending-changes').textContent();

      await page.getByRole('button', { name: 'Go to recalculated' }).click();

      await expect(page.getByRole('tab', { name: /^Config/ })).toHaveAttribute(
        'aria-selected',
        'true',
      );
      const row = page.locator('[data-field-path~="spellcasting.saveDC"]');
      await expect(row).toBeVisible();
      await expect(row).toBeFocused();
      if (width < 640) {
        const bar = (await page.getByRole('tablist').boundingBox())!;
        const tab = (await page.getByRole('tab', { name: /^Config/ }).boundingBox())!;
        expect(tab.x).toBeGreaterThanOrEqual(bar.x - 1);
        expect(tab.x + tab.width).toBeLessThanOrEqual(bar.x + bar.width + 1);
      }
      await expect(page.getByTestId('sheet-pending-card')).toBeVisible();
      expect(await page.getByTestId('sheet-pending-changes').textContent()).toBe(pendingBefore);
    });
  }

  test('Edge: clicking a dotted tab only switches tabs and keeps focus on the tab bar', async ({
    page,
  }) => {
    await openSheet(page, 1280);
    await page.getByRole('button', { name: 'Preview changes' }).click();
    const config = page.getByRole('tab', { name: /Config 1 recalculated/ });
    await config.click();

    await expect(config).toHaveAttribute('aria-selected', 'true');
    await expect(config).toBeFocused();
    const focused = await page.evaluate(() => document.activeElement?.getAttribute('data-row-key'));
    expect(focused).not.toBe('spellcasting.saveDC');
  });
});

test('LGN-661 at 390 px the scroll cue goes at the end and does not block taps', async ({
  page,
}) => {
  await openSheet(page, 390);
  const tablist = page.getByRole('tablist');
  await expect(tablist).toHaveAttribute('data-more', 'end');
  const cue = () =>
    tablist.evaluate((el) => {
      const style = getComputedStyle(el, '::after');
      return { visibility: style.visibility, pointerEvents: style.pointerEvents };
    });
  await expect.poll(cue).toEqual({ visibility: 'visible', pointerEvents: 'none' });
  await page.getByRole('tab', { name: /^Config/ }).click();
  await expect(page.getByRole('tab', { name: /^Config/ })).toHaveAttribute('aria-selected', 'true');
  await expect(tablist).not.toHaveAttribute('data-more');
  await expect.poll(cue).toEqual({ visibility: 'hidden', pointerEvents: 'none' });
});
