import { expect, test, type Page } from '@playwright/test';
import { revealInTabs } from './sheet_tabs';

test.use({ serviceWorkers: 'block' });

async function openField(page: Page, label: string) {
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
  const field = page.locator(`input[aria-label="${label}"]`).first();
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

test('the demo rejects a Hit Die size outside 6, 8, 10 and 12 and accepts the listed ones (LGN-626)', async ({
  page,
}) => {
  const size = await openField(page, 'Hit Die size');
  await size.fill('7');
  await size.press('Enter');
  await expect(page.getByText('Hit Die size must be one of 6, 8, 10 or 12.').first()).toBeVisible();

  await size.fill('8');
  await size.press('Enter');
  await expect(page.getByText('Hit Die size must be one of 6, 8, 10 or 12.')).toHaveCount(0);
});

test('the demo rejects a fraction in a whole-number field and accepts the whole value (LGN-626)', async ({
  page,
}) => {
  const strength = await openField(page, 'Heavy armor Strength requirement');
  await strength.fill('2.5');
  await strength.press('Enter');
  await expect(
    page.getByText('Heavy armor Strength requirement must be a whole number.').first(),
  ).toBeVisible();

  await strength.fill('3');
  await strength.press('Enter');
  await expect(
    page.getByText('Heavy armor Strength requirement must be a whole number.'),
  ).toHaveCount(0);
});
