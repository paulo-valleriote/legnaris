import { openSheetTab } from '../sheet_tabs';
import { expect, test } from './flow';

test('a visitor looks around the demo sheet', async ({ page, step }) => {
  await page.goto('/demo');
  await expect(page.getByRole('tab', { name: /^Overview/ })).toBeVisible();
  await step('Open the demo');

  await openSheetTab(page, 'Magic');
  await step('See the spells');

  await openSheetTab(page, 'Gear');
  await step('See the gear');
});
