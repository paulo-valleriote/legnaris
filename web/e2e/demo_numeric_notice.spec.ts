import { expect, test, type Page } from '@playwright/test';

test.use({ serviceWorkers: 'block' });

test('a lettered attribute shows the notice and returns to its value (LGN-627)', async ({
  page,
}) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
  const dexterity = page
    .locator('li.lg-compose-ability')
    .filter({ has: page.locator('.lg-compose-ability__name', { hasText: /Dexterity/ }) })
    .first();
  const score = dexterity.locator('button.lg-inline-edit').first();
  await score.evaluate((el) => el.scrollIntoView({ block: 'center' }));
  await score.click();
  const input = dexterity.locator('input.lg-inline-edit').first();
  await input.fill('abc');
  await input.press('Enter');
  await expect(
    page.getByText('Dexterity must be a number. The last value was kept.'),
  ).toBeVisible();
  await expect(dexterity.locator('button.lg-inline-edit')).toHaveText(/10/);
});

test('a lettered current hit point shows the notice and keeps the last value (LGN-627)', async ({
  page,
}) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
  const current = page.locator('button.lg-inline-edit[data-edit-path="combat.hp.current"]').first();
  await current.evaluate((el) => el.scrollIntoView({ block: 'center' }));
  await current.click();
  const input = page.locator('input.lg-inline-edit').first();
  await input.fill('abc');
  await input.press('Enter');
  await expect(
    page.getByText('Current hit points must be a number. The last value was kept.'),
  ).toBeVisible();
  await expect(
    page.locator('button.lg-inline-edit[data-edit-path="combat.hp.current"]').first(),
  ).toHaveText(/24/);
});

test('at 390 px a lettered current hit point shows the notice and keeps the last value (LGN-627)', async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 900 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
  const current = page.locator('button.lg-inline-edit[data-edit-path="combat.hp.current"]').first();
  await current.evaluate((el) => el.scrollIntoView({ block: 'center' }));
  await current.click();
  const input = page
    .locator('[role="dialog"] input.lg-inline-edit, input.lg-inline-edit--sheet-input')
    .first();
  await input.fill('abc');
  await input.press('Enter');
  await expect(
    page.getByText('Current hit points must be a number. The last value was kept.'),
  ).toBeVisible();
  await expect(
    page.locator('button.lg-inline-edit[data-edit-path="combat.hp.current"]').first(),
  ).toHaveText(/24/);
});

for (const width of [320, 390, 1280]) {
  test(`at ${width} px the current hit points notice sits on its own line and overlaps no control (LGN-627)`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/demo');
    await page.locator('#sheet-edit-toggle').click();
    const block = page.locator('.lg-compose-hp').first();
    await block.evaluate((el) => el.scrollIntoView({ block: 'center' }));
    const current = page
      .locator('button.lg-inline-edit[data-edit-path="combat.hp.current"]')
      .first();
    await current.click();
    const input = page
      .locator(
        '[role="dialog"] input.lg-inline-edit, input.lg-inline-edit--sheet-input, input.lg-inline-edit',
      )
      .first();
    await input.fill('abc');
    await input.press('Enter');

    const notice = page
      .getByRole('alert')
      .filter({ hasText: 'Current hit points must be a number. The last value was kept.' });
    await expect(notice).toBeVisible();
    const noticeBox = await notice.boundingBox();
    const amountBox = await block.locator('.lg-compose-hp__amount').boundingBox();
    const quickBox = await block.locator('.lg-compose-hp__quick').boundingBox();
    const numbersBox = await block.locator('.lg-compose-hp__numbers').boundingBox();
    if (noticeBox === null || amountBox === null || quickBox === null || numbersBox === null) {
      throw new Error('a box is missing');
    }
    const overlaps = (a: typeof noticeBox, b: typeof noticeBox) =>
      a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height;
    expect(overlaps(noticeBox, amountBox)).toBe(false);
    expect(overlaps(noticeBox, quickBox)).toBe(false);
    expect(noticeBox.y).toBeGreaterThanOrEqual(numbersBox.y + numbersBox.height - 1);
  });
}

const HP_NOTICE = 'Current hit points must be a number. The last value was kept.';

async function openCurrentHitPoints(page: Page, width: number) {
  await page.setViewportSize({ width, height: 900 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
  const current = page.locator('button.lg-inline-edit[data-edit-path="combat.hp.current"]').first();
  await current.evaluate((el) => el.scrollIntoView({ block: 'center' }));
  await current.click();
  return page
    .locator(
      '[role="dialog"] input.lg-inline-edit, input.lg-inline-edit--sheet-input, input.lg-inline-edit',
    )
    .first();
}

test('at 1280 px a lettered hit point shows the notice once when Tab leaves the field (LGN-627)', async ({
  page,
}) => {
  const input = await openCurrentHitPoints(page, 1280);
  await input.fill('abc');
  await input.press('Tab');
  await expect(page.getByRole('alert').filter({ hasText: HP_NOTICE })).toHaveCount(1);
});

test('at 390 px a lettered hit point shows the notice once when Cancel discards it (LGN-627)', async ({
  page,
}) => {
  const input = await openCurrentHitPoints(page, 390);
  await input.fill('abc');
  await input.press('Tab');
  await page.getByRole('button', { name: 'Cancel' }).click();
  await expect(page.getByRole('alert').filter({ hasText: HP_NOTICE })).toHaveCount(1);
});

test('at 390 px a lettered hit point shows the notice once when a click outside discards it (LGN-627)', async ({
  page,
}) => {
  const input = await openCurrentHitPoints(page, 390);
  await input.fill('abc');
  await page.mouse.click(4, 4);
  await expect(page.getByRole('alert').filter({ hasText: HP_NOTICE })).toHaveCount(1);
});

for (const width of [320, 390]) {
  test(`at ${width} px Tab from a lettered hit point shows the notice once inside the dialog (LGN-627)`, async ({
    page,
  }) => {
    const input = await openCurrentHitPoints(page, width);
    await input.fill('abc');
    await input.press('Tab');
    const dialog = page.locator('[role="dialog"]');
    await expect(dialog.getByRole('alert').filter({ hasText: HP_NOTICE })).toHaveCount(1);
    await expect(page.getByRole('alert').filter({ hasText: HP_NOTICE })).toHaveCount(1);
    await page.getByRole('button', { name: 'Cancel' }).click();
    await expect(page.getByRole('alert').filter({ hasText: HP_NOTICE })).toHaveCount(1);
    await expect(page.locator('[role="dialog"]')).toHaveCount(0);
  });
}
