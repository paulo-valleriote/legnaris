import { expect, test } from '@playwright/test';

const widths = [2040, 1920, 1280, 390, 320];

for (const width of widths) {
  test(`the demo header keeps the brand, the actions and the title apart at ${width}`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/demo');

    const brand = page.locator('.lg-landing__brand').first();
    const actions = page.locator('.lg-demo__actions');
    const title = page.locator('.lg-demo__title');
    await expect(title).toBeVisible();

    const brandBox = await brand.boundingBox();
    const actionsBox = await actions.boundingBox();
    const titleBox = await title.boundingBox();
    expect(brandBox).not.toBeNull();
    expect(actionsBox).not.toBeNull();
    expect(titleBox).not.toBeNull();
    if (brandBox === null || actionsBox === null || titleBox === null) {
      return;
    }

    expect(brandBox.y + brandBox.height).toBeLessThanOrEqual(titleBox.y);
    expect(actionsBox.y + actionsBox.height).toBeLessThanOrEqual(titleBox.y);
    expect(brandBox.x + brandBox.width).toBeLessThanOrEqual(actionsBox.x);
    expect(actionsBox.x + actionsBox.width).toBeLessThanOrEqual(width);
  });
}
