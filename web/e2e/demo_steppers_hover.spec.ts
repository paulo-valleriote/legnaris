import { expect, test } from '@playwright/test';

test.use({ hasTouch: true, serviceWorkers: 'block' });

for (const width of [390, 1280]) {
  test(`at ${width} px the numeric steppers show on hover and on tap (LGN-628)`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/demo');
    await page.locator('#sheet-edit-toggle').click();
    const field = page.locator('input[aria-label="Level"]').first();
    await field.evaluate((el) => {
      let details = el.closest('details');
      while (details) {
        details.open = true;
        details = details.parentElement?.closest('details') ?? null;
      }
      el.scrollIntoView({ block: 'center' });
    });
    const wrapper = field.locator('xpath=..');
    const increase = wrapper.getByRole('button', { name: /^Increase/ });
    await expect(increase).toBeHidden();
    await field.hover();
    await expect(increase).toBeVisible();
    const box = await increase.boundingBox();
    expect(box).not.toBeNull();
    if (box === null) return;
    expect(box.width).toBeGreaterThanOrEqual(44);
    expect(box.height).toBeGreaterThanOrEqual(44);
    await page.mouse.move(0, 0);
    await expect(increase).toBeHidden();
    await field.tap();
    await expect(increase).toBeVisible();
  });
}
