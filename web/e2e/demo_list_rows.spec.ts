import { expect, test } from '@playwright/test';

test.use({ serviceWorkers: 'block' });

const widths = [
  { width: 320, height: 700 },
  { width: 412, height: 839 },
  { width: 1280, height: 800 },
];

for (const { width, height } of widths) {
  test(`at ${width} px the demo lists add, move and remove rows without horizontal overflow`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height });
    await page.goto('/demo');

    await page.locator('#sheet-edit-toggle').click();
    const attacks = page.getByTestId('compose-record-table').first();
    await attacks.scrollIntoViewIfNeeded();

    const before = await attacks.getByTestId('compose-record-row').count();
    await attacks.getByRole('button', { name: /^Add to / }).click();
    await expect(attacks.getByTestId('compose-record-row')).toHaveCount(before + 1);

    const rows = attacks.getByTestId('compose-record-row');
    const lastRow = rows.last();
    const lastName = await lastRow.getAttribute('data-record-key');
    await lastRow.getByRole('button', { name: /^Move .* up$/ }).click();
    await expect(page.getByText(/Record moved to position/)).toBeVisible();
    await expect(rows.nth(before - 1)).toHaveAttribute('data-record-key', lastName ?? '');

    await attacks
      .getByRole('button', { name: /^Remove / })
      .last()
      .click();
    await expect(attacks.getByTestId('compose-record-row')).toHaveCount(before);

    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(overflow).toBeLessThanOrEqual(0);
  });
}
