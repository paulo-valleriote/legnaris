import { expect, test } from '@playwright/test';

test.use({ serviceWorkers: 'block' });

const cases = [
  { width: 320, height: 640 },
  { width: 390, height: 844 },
  { width: 412, height: 839 },
  { width: 1280, height: 800 },
];

for (const { width, height } of cases) {
  test(`at ${width} px the demo roll panel stays in view and clear of the sign-up CTA`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height });
    await page.goto('/demo');

    await page.getByRole('button', { name: /^Roll Wisdom modifier/ }).click();

    const panel = page.locator('.lg-dice-panel');
    await expect(panel).toBeVisible();
    const box = await panel.boundingBox();
    expect(box).not.toBeNull();
    if (box === null) return;
    expect(box.y).toBeGreaterThanOrEqual(0);
    expect(box.y + box.height).toBeLessThanOrEqual(height);

    const cta = page.getByTestId('landing-sticky-cta');
    const sticky = await cta.evaluate((node) => getComputedStyle(node).display !== 'none');
    if (!sticky) {
      return;
    }
    await expect(cta).toHaveClass(/lg-landing__sticky--shown/);
    await expect(cta).toHaveCSS('transform', 'none');

    await expect
      .poll(async () => {
        const panelNow = await panel.boundingBox();
        const ctaNow = await cta.boundingBox();
        if (panelNow === null || ctaNow === null) return false;
        return panelNow.y + panelNow.height <= ctaNow.y || panelNow.y >= ctaNow.y + ctaNow.height;
      })
      .toBe(true);
  });
}
