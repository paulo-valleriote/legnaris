import { expect, test, type Page } from '@playwright/test';

test.use({ serviceWorkers: 'block' });

const NOTICE = 'Current hit points were capped at the maximum, 24.';

async function typeCurrent(page: Page, value: string) {
  const current = page.locator('button.lg-inline-edit[data-edit-path="combat.hp.current"]').first();
  await current.evaluate((el) => el.scrollIntoView({ block: 'center' }));
  await current.click();
  const input = page.locator('input.lg-inline-edit').first();
  await input.fill(value);
  await input.press('Enter');
  return current;
}

for (const width of [320, 390, 1280]) {
  test(`at ${width} px a current hit point above the maximum shows the maximum and a notice (LGN-653)`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/demo');
    await page.locator('#sheet-edit-toggle').click();

    const current = await typeCurrent(page, '999');

    await expect(current).toHaveText(/24/);
    const notice = page.getByRole('status').filter({ hasText: NOTICE });
    await expect(notice).toHaveCount(1);
    await expect(page.getByRole('alert').filter({ hasText: NOTICE })).toHaveCount(0);

    const block = page.locator('.lg-compose-hp').first();
    const noticeBox = await notice.boundingBox();
    const currentBox = await current.boundingBox();
    const quickBox = await block.locator('.lg-compose-hp__quick').boundingBox();
    expect(noticeBox).not.toBeNull();
    expect(currentBox).not.toBeNull();
    if (noticeBox && currentBox) {
      expect(noticeBox.y).toBeGreaterThanOrEqual(currentBox.y + currentBox.height - 1);
    }
    if (noticeBox && quickBox) {
      expect(noticeBox.y + noticeBox.height).toBeLessThanOrEqual(quickBox.y + 1);
    }

    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(overflow).toBeLessThanOrEqual(0);
  });
}

test('a current hit point within the maximum shows no cap notice (LGN-653)', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 900 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();

  await typeCurrent(page, '10');

  await expect(
    page.getByRole('status').filter({ hasText: 'Current hit points were capped' }),
  ).toHaveCount(0);
});
