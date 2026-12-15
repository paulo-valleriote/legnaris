import { expect, test } from '@playwright/test';

test.use({ hasTouch: true });

for (const width of [390, 1280]) {
  test(`at ${width} px the numeric steppers show on hover and on tap (LGN-628)`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/demo');
    await page.locator('#sheet-edit-toggle').click();
    const found = await page.evaluate(() => {
      const inputs = Array.from(
        document.querySelectorAll<HTMLInputElement>(
          '.lg-field--numeric-wrapper:has(.lg-field__step) input.lg-field--numeric',
        ),
      );
      const usable = inputs.find((input) => {
        input.scrollIntoView({ block: 'center' });
        const r = input.getBoundingClientRect();
        const top = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2);
        return top !== null && (input === top || input.contains(top));
      });
      if (usable === undefined) return false;
      usable.setAttribute('data-stepper-probe', 'yes');
      return true;
    });
    expect(found).toBe(true);
    const field = page.locator('input[data-stepper-probe="yes"]');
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
