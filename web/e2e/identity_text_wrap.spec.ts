import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const LONG_TEXT =
  'Guardiã das estradas do leste, herdeira de uma ordem esquecida. Supercalifragilisticexpialidocious sem espaços e com acentuação, até duzentos caracteres.';

const SHEET = {
  ...FIFTH_SHEET,
  data: {
    ...FIFTH_SHEET.data,
    identity: {
      ...FIFTH_SHEET.data.identity,
      subclass: LONG_TEXT,
      species: LONG_TEXT,
      background: LONG_TEXT,
      size: LONG_TEXT,
      creatureType: LONG_TEXT,
      languages: LONG_TEXT,
      tools: LONG_TEXT,
    },
  },
};

async function openSheet(page: Page): Promise<void> {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*/preview', (route) => route.fulfill({ json: { data: {} } }));
  await page.route('**/sheets/*', (route) => {
    if (route.request().resourceType() === 'document') {
      return route.fallback();
    }
    return route.fulfill({ json: { data: SHEET } });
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
  await page.route('**/identity-short', (route) => route.fulfill({ json: { data: [] } }));

  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await expect(page.getByRole('heading', { name: 'Brenna' })).toBeVisible();
  await page.getByTestId('compose-fields-identity').locator('summary').click();
}

for (const width of [1280, 390]) {
  test(`the identity text wraps at ${width}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await openSheet(page);

    const value = page.locator('[data-field-path="identity.languages"] .lg-field__readonly');
    await expect(value).toBeVisible();
    await expect(value).toContainText(LONG_TEXT);

    const clipped = await value.evaluate(
      (element) =>
        element.scrollWidth > element.clientWidth + 1 ||
        element.scrollHeight > element.clientHeight + 1,
    );
    expect(clipped).toBe(false);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      width,
    );

    await page.screenshot({ path: `/tmp/opencode/lgn650-${width}.png`, fullPage: false });
  });
}
