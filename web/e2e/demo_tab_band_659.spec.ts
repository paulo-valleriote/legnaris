import { expect, test } from '@playwright/test';

test.use({ serviceWorkers: 'block' });

test('the demo keeps its tab bar at the top of the screen on a phone when scrolled', async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
  await page.evaluate(() => window.scrollTo(0, 800));
  await page.waitForTimeout(250);

  const tabBar = (await page.locator('.lg-tab-bar').boundingBox())!;
  expect(tabBar.y).toBeGreaterThanOrEqual(-0.5);
  expect(tabBar.y).toBeLessThanOrEqual(0.5);
});
