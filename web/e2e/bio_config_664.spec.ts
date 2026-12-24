import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

type SheetFixture = typeof FIFTH_SHEET;

const SETUP_KEYS = ['armorSetup', 'movementSetup', 'hitPointsSetup', 'savesSetup'];

const LONG_SETUP_KEYS = ['skillsSetup', 'spellcastingSetup'];

const LONG_TEXT =
  'Long description of a feature with many words to test line wrapping without cutting in the character feature text field';

function withLongFeature(): SheetFixture {
  const copy = JSON.parse(JSON.stringify(FIFTH_SHEET)) as SheetFixture;
  const list = (copy.data as Record<string, unknown>).features as {
    list: Record<string, Record<string, unknown>>;
  };
  for (const record of Object.values(list.list)) {
    record.text = LONG_TEXT;
  }
  return copy;
}

async function openSheet(page: Page, width: number, height: number, sheet: SheetFixture) {
  await page.setViewportSize({ width, height });
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: sheet } }),
  );
  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await expect(page.getByTestId('sheet-play')).toBeVisible();
}

async function noHorizontalOverflow(page: Page, width: number) {
  const scroll = await page.evaluate(() => document.documentElement.scrollWidth);
  expect(scroll).toBeLessThanOrEqual(width);
}

test('LGN-664 at 1280 px Bio has the progress strip above identity on the left and features on the right', async ({
  page,
}) => {
  await openSheet(page, 1280, 844, FIFTH_SHEET);
  await page.getByRole('tab', { name: 'Bio' }).click();

  await expect(page.getByTestId('compose-fields-identity')).toHaveAttribute('open', '');
  const identity = await page.locator('[data-preset-section="identity"]').first().boundingBox();
  const xp = await page.locator('[data-preset-section="xp"]').first().boundingBox();
  const features = await page.locator('[data-preset-section="features"]').first().boundingBox();
  const progress = await page.locator('[data-preset-section="progress"]').first().boundingBox();
  expect(xp!.x + xp!.width).toBeLessThanOrEqual(progress!.x);
  expect(progress!.y).toBeLessThan(xp!.y + xp!.height);
  expect(identity!.y).toBeGreaterThanOrEqual(xp!.y + xp!.height);
  expect(identity!.y).toBeGreaterThanOrEqual(progress!.y + progress!.height);
  expect(identity!.x + identity!.width).toBeLessThanOrEqual(features!.x);
  expect(Math.abs(identity!.y - features!.y)).toBeLessThan(2);
});

test('LGN-664 at 1280 px Config has setup groups side by side, with only the long ones closed', async ({
  page,
}) => {
  await openSheet(page, 1280, 844, FIFTH_SHEET);
  await page.getByRole('tab', { name: 'Config' }).click();

  for (const key of SETUP_KEYS) {
    await expect(page.getByTestId(`compose-fields-${key}`)).toHaveAttribute('open', '');
  }
  for (const key of LONG_SETUP_KEYS) {
    await expect(page.getByTestId(`compose-fields-${key}`)).not.toHaveAttribute('open', '');
  }
  const armor = await page.locator('[data-preset-section="armorSetup"]').first().boundingBox();
  const movement = await page
    .locator('[data-preset-section="movementSetup"]')
    .first()
    .boundingBox();
  expect(armor!.x).toBeLessThan(movement!.x);
  expect(Math.abs(armor!.y - movement!.y)).toBeLessThan(2);
  await expect(page.locator('[data-preset-section="diceFormulas"]').first()).toBeVisible();
  await noHorizontalOverflow(page, 1280);
});

test('LGN-664 at 390 px Config is one column with groups closed', async ({ page }) => {
  await openSheet(page, 390, 844, FIFTH_SHEET);
  await page.getByRole('tab', { name: 'Config' }).click();

  for (const key of [...SETUP_KEYS, ...LONG_SETUP_KEYS]) {
    await expect(page.getByTestId(`compose-fields-${key}`)).not.toHaveAttribute('open', '');
  }
  const armor = await page.locator('[data-preset-section="armorSetup"]').first().boundingBox();
  const movement = await page
    .locator('[data-preset-section="movementSetup"]')
    .first()
    .boundingBox();
  expect(Math.abs(armor!.x - movement!.x)).toBeLessThan(2);
  expect(movement!.y).toBeGreaterThan(armor!.y);
  await noHorizontalOverflow(page, 390);
});

test('LGN-664 at 1280 px long feature text wraps inside its half column', async ({ page }) => {
  await openSheet(page, 1280, 844, withLongFeature());
  await page.getByRole('tab', { name: 'Bio' }).click();

  const text = page.locator('[data-preset-section="features"] textarea.lg-field').first();
  await expect(text).toBeVisible();
  const box = await text.boundingBox();
  expect(box!.width).toBeGreaterThanOrEqual(200);
  await noHorizontalOverflow(page, 1280);
});

test('LGN-664 at 320 px long feature text does not overflow Bio', async ({ page }) => {
  await openSheet(page, 320, 568, withLongFeature());
  await page.getByRole('tab', { name: 'Bio' }).click();

  await expect(page.locator('[data-preset-section="features"]').first()).toBeVisible();
  await noHorizontalOverflow(page, 320);
});

for (const width of [320, 390]) {
  test(`LGN-664 the demo Bio and Config fit at ${width} px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 844 });
    await page.goto('/demo');
    await page.getByRole('tab', { name: 'Bio' }).click();
    await expect(page.locator('[data-preset-section="identity"]').first()).toBeVisible();
    await noHorizontalOverflow(page, width);

    await page.getByRole('tab', { name: 'Config' }).click();
    await expect(page.locator('[data-preset-section="armorSetup"]').first()).toBeVisible();
    await noHorizontalOverflow(page, width);
  });
}
