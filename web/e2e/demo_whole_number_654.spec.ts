import { expect, test, type Page } from '@playwright/test';
import { revealInTabs } from './sheet_tabs';

test.use({ serviceWorkers: 'block' });

const NUMERIC_LABELS = [
  'Level',
  'Experience points',
  'Armor class misc',
  'Speed base',
  'Initiative misc',
  'Hit point base',
  'Strength save misc',
  'Acrobatics misc',
];

async function openDemo(page: Page, width: number) {
  await page.setViewportSize({ width, height: 900 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
}

for (const width of [320, 390, 1280]) {
  for (const label of NUMERIC_LABELS) {
    test(`at ${width} px "${label}" refuses 1.5 with the whole-number line and blocks Preview (LGN-654)`, async ({
      page,
    }) => {
      await openDemo(page, width);
      const input = page.locator(`input[aria-label="${label}"]`).first();
      await revealInTabs(page, input);
      await input.evaluate((el) => {
        let details = el.closest('details');
        while (details) {
          details.open = true;
          details = details.parentElement?.closest('details') ?? null;
        }
        el.scrollIntoView({ block: 'center' });
      });
      await input.fill('1.5');
      await input.press('Enter');
      await expect(page.getByText(`${label} must be a whole number.`).first()).toBeVisible();
      await expect(page.getByRole('button', { name: 'Preview' })).toBeDisabled();
    });
  }
}

for (const width of [320, 390, 1280]) {
  test(`at ${width} px the strength score refuses 1.5 with the whole-number line (LGN-654)`, async ({
    page,
  }) => {
    await openDemo(page, width);
    const score = page
      .locator('button.lg-inline-edit[data-edit-path="abilities.strength.score"]')
      .first();
    await score.evaluate((el) => el.scrollIntoView({ block: 'center' }));
    await score.click();
    const input = page.locator('input.lg-inline-edit').first();
    await input.fill('1.5');
    await input.press('Enter');
    await expect(page.getByText('Strength must be a whole number.').first()).toBeVisible();
    await expect(page.getByRole('button', { name: 'Preview' })).toBeDisabled();
  });
}
