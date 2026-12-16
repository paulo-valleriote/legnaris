import { expect, test, type Page } from '@playwright/test';

test.use({ serviceWorkers: 'block' });

async function openDemo(page: Page, width: number) {
  await page.setViewportSize({ width, height: 900 });
  await page.goto('/demo');
}

for (const width of [320, 390, 1280]) {
  test(`at ${width} px the demo shows Long rest and Short rest and applies a long rest (LGN-633)`, async ({
    page,
  }) => {
    await openDemo(page, width);
    const bar = page.getByTestId('sheet-reset-actions');
    await expect(bar).toBeVisible();
    await expect(bar.getByRole('button', { name: 'Long rest' })).toBeVisible();
    await expect(bar.getByRole('button', { name: 'Short rest' })).toBeVisible();

    await page.locator('#sheet-edit-toggle').click();
    const current = page
      .locator('button.lg-inline-edit[data-edit-path="combat.hp.current"]')
      .first();
    await current.evaluate((el) => el.scrollIntoView({ block: 'center' }));
    await current.click();
    const input = page.locator('input.lg-inline-edit').first();
    await input.fill('5');
    await input.press('Enter');
    await expect(current).toHaveText(/5/);

    await page.getByRole('button', { name: 'Discard' }).first().click();
    await expect(current).toHaveText(/24/);
    await bar.getByRole('button', { name: 'Long rest' }).click();
    await expect(page.getByTestId('sheet-reset-notice')).toContainText('Long rest applied');
    await expect(page.getByRole('button', { name: 'Discard' })).toHaveCount(0);
  });
}
