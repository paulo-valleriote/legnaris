import { expect, test } from '@playwright/test';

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
