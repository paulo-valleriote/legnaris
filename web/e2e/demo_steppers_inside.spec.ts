import { expect, test, type Page } from '@playwright/test';
import { revealInTabs } from './sheet_tabs';

async function openLevel(page: Page, width: number) {
  await page.setViewportSize({ width, height: 900 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
  const field = page
    .locator('li[data-field-path="identity.level"] input[aria-label="Level"]')
    .first();
  await revealInTabs(page, field);
  await field.evaluate((el) => {
    let details = el.closest('details');
    while (details) {
      details.open = true;
      details = details.parentElement?.closest('details') ?? null;
    }
    el.scrollIntoView({ block: 'center' });
  });
  return field;
}

for (const width of [320, 390, 1280]) {
  test(`at ${width} px the steppers sit inside the field, keep its width, and show on hover (LGN-628)`, async ({
    page,
  }) => {
    const field = await openLevel(page, width);
    const wrapper = field.locator('xpath=..');
    await expect(wrapper).toHaveClass(/lg-field--steppable/);
    const increase = wrapper.getByRole('button', { name: /^Increase/ });
    const decrease = wrapper.getByRole('button', { name: /^Decrease/ });
    const restWidth = (await wrapper.boundingBox())?.width ?? 0;
    await field.hover();
    await expect(increase).toBeVisible();
    const frame = await wrapper.boundingBox();
    const inc = await increase.boundingBox();
    const dec = await decrease.boundingBox();
    const input = await field.boundingBox();
    if (frame === null || inc === null || dec === null || input === null) {
      throw new Error('a box is missing');
    }
    expect(Math.abs(frame.width - restWidth)).toBeLessThanOrEqual(0.5);
    for (const button of [inc, dec]) {
      expect(button.width).toBeGreaterThanOrEqual(44);
      expect(button.height).toBeGreaterThanOrEqual(44);
      expect(button.x).toBeGreaterThanOrEqual(frame.x - 0.5);
      expect(button.x + button.width).toBeLessThanOrEqual(frame.x + frame.width + 0.5);
    }
    expect(input.width).toBeGreaterThanOrEqual(40);
    expect(input.x + input.width).toBeLessThanOrEqual(Math.min(inc.x, dec.x) + 0.5);
    await page.mouse.move(0, 0);
    await expect(increase).toBeHidden();
  });
}

for (const width of [320, 390, 1280]) {
  test(`at ${width} px a large value is not clipped with the steppers shown (LGN-628)`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/demo');
    await page.locator('#sheet-edit-toggle').click();
    const speed = page.locator('input[aria-label="Speed base"]').first();
    await revealInTabs(page, speed);
    await speed.evaluate((el) => {
      let details = el.closest('details');
      while (details) {
        details.open = true;
        details = details.parentElement?.closest('details') ?? null;
      }
      el.scrollIntoView({ block: 'center' });
    });
    await speed.fill('355000');
    await speed.press('Tab');
    await speed.hover();
    const fits = await speed.evaluate((el) => el.scrollWidth <= el.clientWidth + 1);
    expect(fits).toBe(true);
    const box = await speed.boundingBox();
    const wrapper = await speed.locator('xpath=..').boundingBox();
    expect(box).not.toBeNull();
    expect(wrapper).not.toBeNull();
    if (box === null || wrapper === null) return;
    expect(box.x + box.width).toBeLessThanOrEqual(wrapper.x + wrapper.width + 0.5);
  });
}

test.describe('tap', () => {
  test.use({ hasTouch: true });
  for (const width of [320, 390]) {
    test(`at ${width} px a tap on the field shows the steppers (LGN-628)`, async ({ page }) => {
      const field = await openLevel(page, width);
      const wrapper = field.locator('xpath=..');
      const increase = wrapper.getByRole('button', { name: /^Increase/ });
      await expect(increase).toBeHidden();
      await field.tap();
      await expect(increase).toBeVisible();
    });
  }
});
