import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { openSheetTab } from './sheet_tabs';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

interface Recorded {
  readonly preview: string[];
  readonly patches: string[];
}

async function openSheet(page: Page): Promise<Recorded> {
  await seedSession(page);
  const recorded: Recorded = { preview: [], patches: [] };

  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
  await page.route('**/sheets/*/preview', (route) => {
    recorded.preview.push(route.request().postData() ?? '');
    return route.fulfill({ json: { data: {} } });
  });
  await page.route('**/sheets/*', (route) => {
    if (route.request().resourceType() === 'document') {
      return route.fallback();
    }
    if (route.request().method() === 'PATCH') {
      recorded.patches.push(route.request().postData() ?? '');
      return route.fulfill({ json: { data: {} } });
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
  return recorded;
}

test.describe('the sheet journey', () => {
  test('a person edits a value, previews the change and saves it', async ({ page }) => {
    const recorded = await openSheet(page);

    await page.getByRole('button', { name: 'Edit sheet' }).click();
    await page.getByRole('button', { name: /^Strength, 14$/ }).click();
    const strength = page.getByLabel('Strength', { exact: true });
    await strength.fill('16');
    await strength.press('Enter');

    await expect(page.getByText('Unsaved changes: Strength 14 → 16')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Done editing' })).toBeVisible();

    await page.getByRole('button', { name: 'Preview changes' }).click();

    await expect.poll(() => recorded.preview.length).toBe(1);
    expect(JSON.parse(recorded.preview[0])).toEqual({
      data: { abilities: { strength: { score: 16 } } },
    });

    await page.getByRole('button', { name: 'Save changes' }).click();

    await expect.poll(() => recorded.patches.length).toBe(1);
    expect(JSON.parse(recorded.patches[0])).toEqual({
      data: { abilities: { strength: { score: 16 } } },
    });
    await expect(page.getByText('Unsaved changes: Strength 14 → 16')).toHaveCount(0);
  });

  test('a person sees the armor base only for an armor that uses it', async ({ page }) => {
    await openSheet(page);
    await page.getByRole('button', { name: 'Edit sheet' }).click();
    await openSheetTab(page, 'Config');

    const armor = page.getByTestId('compose-fields-armorSetup');
    if (!(await armor.evaluate((node) => (node as HTMLDetailsElement).open))) {
      await armor.locator('summary').click();
    }

    const base = armor.locator('[data-field-path="armor.base"]');
    await expect(base).toHaveCount(0);

    await armor.getByRole('combobox', { name: 'Armor' }).selectOption('armor.choiceLight');
    await expect(base).toBeVisible();
    await expect(base.getByRole('textbox', { name: 'Armor class base' })).toHaveValue('10');

    await armor.getByRole('combobox', { name: 'Armor' }).selectOption('armor.choiceMonk');
    await expect(base).toHaveCount(0);
  });

  test('a person writes several pending choices in one box', async ({ page }) => {
    const recorded = await openSheet(page);
    await page.getByRole('button', { name: 'Edit sheet' }).click();
    await openSheetTab(page, 'Bio');

    const identity = page.getByTestId('compose-fields-identity');
    if (!(await identity.evaluate((node) => (node as HTMLDetailsElement).open))) {
      await identity.locator('summary').click();
    }

    const choices = identity.getByRole('textbox', { name: 'Choices to make' });
    await expect(choices).toHaveJSProperty('tagName', 'TEXTAREA');
    await choices.fill('Expertise: choose two skills.\nWeapon Mastery: choose two weapons.');

    await page.getByRole('button', { name: 'Preview changes' }).click();
    await expect.poll(() => recorded.preview.length).toBe(1);
    expect(JSON.parse(recorded.preview[0]).data.identity.pendingChoices).toBe(
      'Expertise: choose two skills.\nWeapon Mastery: choose two weapons.',
    );
  });

  test('a person rolls a skill from the play surface and reads the result', async ({ page }) => {
    await openSheet(page);

    await page.getByRole('button', { name: /^Roll Stealth/ }).click();

    const panel = page.locator('.lg-dice-panel');
    await expect(panel).toBeVisible();
    await expect(panel.getByRole('status')).toHaveText(/Stealth rolled \d+/);
  });

  test('leaving Edit mode keeps the pending change and sends nothing', async ({ page }) => {
    const recorded = await openSheet(page);

    await page.getByRole('button', { name: 'Edit sheet' }).click();
    await page.getByRole('button', { name: /^Strength, 14$/ }).click();
    const strength = page.getByLabel('Strength', { exact: true });
    await strength.fill('6');
    await strength.press('Enter');
    await expect(page.getByText('Unsaved changes: Strength 14 → 6')).toBeVisible();

    await page.getByRole('button', { name: 'Done editing' }).click();

    await expect(page.getByText('Unsaved changes: Strength 14 → 6')).toBeVisible();
    expect(recorded.patches).toHaveLength(0);
    expect(recorded.preview).toHaveLength(0);
  });
});
