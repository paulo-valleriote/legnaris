import { expect, test } from '@playwright/test';

test.use({ serviceWorkers: 'block' });

const SECTION = {
  id: 'cc-by-4.0',
  title: 'CC BY 4.0',
  notice:
    'This work includes material taken from the System Reference Document 5.2.1 by Wizards of the Coast LLC, available at https://www.dndbeyond.com/srd. The SRD 5.2.1 is licensed under the Creative Commons Attribution 4.0 International License, available at https://creativecommons.org/licenses/by/4.0/legalcode.',
  changes: 'Adapted for Legnaris.',
  reserved_material: 'No Reserved Material is declared.',
};

test('the /srd page does not scroll sideways on a phone', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.route('**/licenses', (route) => route.fulfill({ json: { data: [SECTION] } }));
  await page.goto('/srd');

  await expect(page.getByText(/creativecommons\.org\/licenses/)).toBeVisible();
  const scrollWidth = await page.evaluate(() => document.documentElement.scrollWidth);
  expect(scrollWidth).toBeLessThanOrEqual(390);
});
