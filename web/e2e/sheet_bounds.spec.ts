import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

async function openSheet(page: Page): Promise<void> {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*/preview', (route) => route.fulfill({ json: { data: {} } }));
  await page.route('**/sheets/*', (route) => {
    if (route.request().resourceType() === 'document') {
      return route.fallback();
    }
    return route.fulfill({ json: { data: FIFTH_SHEET } });
  });
  await page.route('**/me/plan', (route) =>
    route.fulfill({
      json: {
        data: {
          plan: 'free',
          sheets: {
            character: { used: 1, limit: 3 },
            npc: { used: 0, limit: 3 },
            enemy: { used: 0, limit: 3 },
          },
        },
      },
    }),
  );
  await page.route('**/sheets/*/campaigns', (route) => route.fulfill({ json: { data: [] } }));

  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await expect(page.getByRole('heading', { name: 'Brenna' })).toBeVisible();
  await page.getByRole('button', { name: 'Edit sheet' }).click();
}

test('an out-of-range value shows the error and blocks save and preview', async ({ page }) => {
  await openSheet(page);

  await page.getByRole('button', { name: /^Strength, 14$/ }).click();
  const strength = page.getByLabel('Strength', { exact: true });
  await strength.fill('999');
  await strength.press('Enter');

  await expect(page.getByText('Strength must be between 1 and 30.').first()).toBeVisible();
  await expect(page.getByTestId('sheet-pending-bounds-error')).toHaveText(
    'Strength must be between 1 and 30.',
  );
  await expect(page.getByRole('button', { name: 'Save changes' })).toBeDisabled();
  await expect(page.getByRole('button', { name: 'Preview changes' })).toBeDisabled();

  await page.getByRole('button', { name: /^Strength, 999$/ }).click();
  const fixed = page.getByLabel('Strength', { exact: true });
  await fixed.fill('30');
  await fixed.press('Enter');

  await expect(page.getByText('Strength must be between 1 and 30.')).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Save changes' })).toBeEnabled();
});
