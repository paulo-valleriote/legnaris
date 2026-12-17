import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const WIDTHS = [320, 390, 1280];

const TABS: { name: RegExp; section: string }[] = [
  { name: /^Actions/, section: 'attacks' },
  { name: /^Magic/, section: 'spellcastingReadout' },
  { name: /^Gear/, section: 'coins' },
  { name: /^Bio/, section: 'identity' },
  { name: /^Config/, section: 'armorSetup' },
];

async function openSheet(page: Page, width: number, withPreview = false): Promise<void> {
  await page.setViewportSize({ width, height: 900 });
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document' || route.request().url().endsWith('/preview')
      ? route.fallback()
      : route.fulfill({ json: { data: FIFTH_SHEET } }),
  );
  await page.route('**/sheets/*/preview', (route) =>
    route.fulfill({ json: { data: { spellcasting: { saveDC: 13 } } } }),
  );
  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await expect(page.getByTestId('sheet-play')).toBeVisible();
  if (withPreview) {
    await page.getByRole('button', { name: 'Edit sheet' }).click();
    await page.getByRole('button', { name: 'Damage 1' }).click();
    await expect(page.getByTestId('sheet-pending-card')).toBeVisible();
  }
}

for (const width of WIDTHS) {
  test(`LGN-665 at ${width} px the sheet opens on Overview with its status board`, async ({
    page,
  }) => {
    await openSheet(page, width);

    await expect(page.getByRole('tab', { name: /^Overview/ })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    await expect(page.getByTestId('sheet-status-board')).toBeVisible();
    await expect(page.locator('[data-preset-section="attacks"]')).toHaveCount(0);
  });

  test(`LGN-665 at ${width} px each tab shows its own panels and hides the others`, async ({
    page,
  }) => {
    await openSheet(page, width);

    for (const tab of TABS) {
      await page.getByRole('tab', { name: tab.name }).click();
      await expect(page.getByRole('tab', { name: tab.name })).toHaveAttribute(
        'aria-selected',
        'true',
      );
      await expect(page.locator(`[data-preset-section="${tab.section}"]`).first()).toBeVisible();
      await expect(page.getByTestId('sheet-status-board')).toHaveCount(0);
    }
    await page.getByRole('tab', { name: /^Overview/ }).click();
    await expect(page.getByTestId('sheet-status-board')).toBeVisible();
  });

  test(`LGN-665 at ${width} px Preview puts a count on the tab that changes and Go to recalculated reveals it`, async ({
    page,
  }) => {
    await openSheet(page, width, true);
    await page.getByRole('button', { name: 'Preview changes' }).click();

    const config = page.getByRole('tab', { name: /Config 1 recalculated/ });
    await expect(config).toBeVisible();
    await expect(page.getByRole('tab', { name: /^Overview/ })).toHaveAttribute(
      'aria-selected',
      'true',
    );

    await page.getByRole('button', { name: 'Go to recalculated' }).click();
    await expect(page.getByRole('tab', { name: /^Config/ })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    const row = page.locator('[data-field-path~="spellcasting.saveDC"]');
    await expect(row).toBeVisible();
    await expect(row).toBeFocused();
    await expect(page.getByTestId('sheet-pending-card')).toBeVisible();
  });
}

test('LGN-665 at 390 px the Roll modes are in the More menu, not in the header', async ({
  page,
}) => {
  await openSheet(page, 390);

  await expect(page.getByTestId('compose-roll-mode')).toBeHidden();
  await page.getByRole('button', { name: 'More' }).first().click();
  const advantage = page.getByRole('menuitemradio', { name: 'Advantage', exact: true });
  await expect(advantage).toBeVisible();
  await advantage.click();
  await expect(page.getByRole('menu')).toHaveCount(0);
});

for (const width of [320, 390]) {
  test(`LGN-665 the demo tabs work at ${width} px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/demo');

    await expect(page.getByRole('tab', { name: /^Overview/ })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    await expect(page.getByTestId('sheet-status-board')).toBeVisible();
    for (const tab of TABS) {
      await page.getByRole('tab', { name: tab.name }).click();
      await expect(page.getByRole('tab', { name: tab.name })).toHaveAttribute(
        'aria-selected',
        'true',
      );
    }
    const scroll = await page.evaluate(() => document.documentElement.scrollWidth);
    expect(scroll).toBeLessThanOrEqual(width);
  });
}
