import { expect, test, type Page } from '@playwright/test';
import { openSheetTab } from './sheet_tabs';

test.use({ serviceWorkers: 'block' });

async function openDemo(page: Page, width: number) {
  await page.setViewportSize({ width, height: 900 });
  await page.goto('/demo');
}

async function editHitPoints(page: Page, value: string) {
  await page.locator('#sheet-edit-toggle').click();
  const current = page.locator('button.lg-inline-edit[data-edit-path="combat.hp.current"]').first();
  await current.evaluate((el) => el.scrollIntoView({ block: 'center' }));
  await current.click();
  const input = page.locator('input.lg-inline-edit').first();
  await input.fill(value);
  await input.press('Enter');
  await expect(current).toHaveText(new RegExp(value));
  return current;
}

for (const width of [320, 390, 1280]) {
  test(`at ${width} px the demo shows Long rest and Short rest and applies a long rest (LGN-633)`, async ({
    page,
  }) => {
    await openDemo(page, width);
    await openSheetTab(page, 'Actions');
    const bar = page.getByTestId('sheet-reset-actions');
    await expect(bar).toBeVisible();
    await expect(bar.getByRole('button', { name: 'Long rest' })).toBeVisible();
    await expect(bar.getByRole('button', { name: 'Short rest' })).toBeVisible();

    await openSheetTab(page, 'Overview');
    const current = await editHitPoints(page, '5');
    await page.getByRole('button', { name: 'Discard' }).first().click();
    await expect(current).toHaveText(/24/);
    await openSheetTab(page, 'Actions');
    await bar.getByRole('button', { name: 'Long rest' }).click();
    await expect(page.getByTestId('sheet-reset-notice')).toContainText('Long rest applied');
    await expect(page.getByRole('button', { name: 'Discard' })).toHaveCount(0);
  });

  test(`at ${width} px Short rest applies on the demo at full hit points (LGN-633)`, async ({
    page,
  }) => {
    await openDemo(page, width);
    const bar = page.getByTestId('sheet-reset-actions');
    const current = page
      .locator('button.lg-inline-edit[data-edit-path="combat.hp.current"]')
      .first();
    await current.evaluate((el) => el.scrollIntoView({ block: 'center' }));
    await expect(current).toHaveText(/24/);
    await openSheetTab(page, 'Actions');
    await bar.getByRole('button', { name: 'Short rest' }).click();
    await expect(page.getByTestId('sheet-reset-notice')).toContainText('Short rest applied');
    await openSheetTab(page, 'Overview');
    await expect(current).toHaveText(/24/);
    await expect(page.getByRole('button', { name: 'Discard' })).toHaveCount(0);
  });

  test(`at ${width} px the demo rests save nothing (LGN-633)`, async ({ page }) => {
    await openDemo(page, width);
    await openSheetTab(page, 'Actions');
    const saves: string[] = [];
    page.on('request', (req) => {
      if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(req.method())) saves.push(req.url());
    });
    const bar = page.getByTestId('sheet-reset-actions');
    await bar.getByRole('button', { name: 'Long rest' }).click();
    await expect(page.getByTestId('sheet-reset-notice')).toContainText('Long rest applied');
    await bar.getByRole('button', { name: 'Short rest' }).click();
    await expect(page.getByTestId('sheet-reset-notice')).toContainText('Short rest applied');
    await page.waitForTimeout(500);
    expect(saves).toEqual([]);
  });
}
