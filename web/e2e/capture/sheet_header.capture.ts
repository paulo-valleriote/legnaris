import { seedSession } from '../auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from '../fifth_play';
import { expect, test } from './flow';

test('a player reads the 5E header and edits identity and ability scores', async ({
  page,
  step,
  isMobile,
}) => {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: FIFTH_SHEET } }),
  );

  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await expect(page.getByTestId('sheet-play')).toBeVisible();
  await page.getByRole('button', { name: 'Close', exact: true }).click();
  await step('Read the sheet');

  await page.getByRole('button', { name: 'Edit sheet' }).click();
  await step('Edit sheet');

  if (isMobile) {
    await page
      .locator('.lg-compose-identity__summary, .lg-compose-header__subtitle button')
      .click();
    await step('Edit the identity');
    await page.keyboard.press('Escape');

    await page.locator('[data-edit-path="abilities.strength.score"]').click();
    await step('Edit the ability scores');
  }
});
