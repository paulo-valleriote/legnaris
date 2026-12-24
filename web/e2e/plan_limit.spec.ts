import { expect, test } from '@playwright/test';
import type { Page, Route } from '@playwright/test';
import { seedSession } from './auth_seed';

test.use({ serviceWorkers: 'block' });

const TEMPLATE_ID = 'fantasy_v1';

const TEMPLATE = {
  id: TEMPLATE_ID,
  name: 'Fantasy',
  default: true,
  kinds: ['character', 'npc', 'enemy'],
  fields: {},
};

const PLAN_FULL = {
  plan: 'free',
  sheets: {
    character: { used: 1, limit: 1 },
    npc: { used: 0, limit: 2 },
    enemy: { used: 0, limit: 2 },
  },
};

const DOCUMENT = JSON.stringify({
  schema_version: 1,
  exported_at: '2026-12-02T12:00:00Z',
  sheet: { template_id: TEMPLATE_ID, kind: 'character', name: 'Brenna', data: {} },
});

async function apiRoute(
  page: Page,
  pattern: string,
  handler: (route: Route) => Promise<void> | void,
): Promise<void> {
  await page.route(pattern, (route) =>
    route.request().resourceType() === 'document' ? route.fallback() : handler(route),
  );
}

async function seedLimit(page: Page): Promise<{ creates: string[]; imports: string[] }> {
  await seedSession(page);
  const creates: string[] = [];
  const imports: string[] = [];

  await apiRoute(page, '**/templates/*', (route) => route.fulfill({ json: { data: TEMPLATE } }));
  await apiRoute(page, '**/templates', (route) => route.fulfill({ json: { data: [TEMPLATE] } }));
  await apiRoute(page, '**/me/plan', (route) => route.fulfill({ json: { data: PLAN_FULL } }));
  await apiRoute(page, '**/sheets/import', (route) => {
    imports.push(route.request().postData() ?? '');
    return route.fulfill({
      status: 409,
      json: { error: { code: 'SHEET_LIMIT_REACHED', message: 'no slot' } },
    });
  });
  await apiRoute(page, '**/sheets', (route) => {
    creates.push(route.request().postData() ?? '');
    return route.fulfill({
      status: 409,
      json: { error: { code: 'SHEET_LIMIT_REACHED', message: 'no slot' } },
    });
  });

  return { creates, imports };
}

test.describe('the free plan limit', () => {
  test('the creation surface offers the plans page and creates nothing', async ({ page }) => {
    const { creates } = await seedLimit(page);

    await page.goto('/sheets');
    await page.getByRole('button', { name: 'New sheet' }).first().click();

    const notice = page
      .locator('.lg-notice')
      .getByText('You have reached the limit for this kind on your plan.');
    await expect(notice).toBeVisible();
    await expect(page.getByRole('button', { name: 'Create sheet' })).toHaveAttribute(
      'aria-disabled',
      'true',
    );

    await page.getByRole('link', { name: 'Compare plans' }).click();

    await expect(page).toHaveURL(/\/plans$/);
    expect(creates).toHaveLength(0);
  });

  test('one click on Cancel closes the freshly opened modal', async ({ page }) => {
    await seedLimit(page);

    await page.goto('/sheets');
    await page.getByRole('button', { name: 'New sheet' }).first().click();
    const dialog = page.getByRole('dialog', { name: 'New sheet' });
    await expect(dialog).toBeVisible();

    await dialog.getByRole('button', { name: 'Cancel' }).click();

    await expect(dialog).toHaveCount(0);
    await expect(page).toHaveURL(/\/sheets(?!.*new=1)/);
  });

  test('the import closes on the limit and the upgrade window leads to the plans', async ({
    page,
  }) => {
    const { imports } = await seedLimit(page);

    await page.goto('/');
    await page.getByRole('button', { name: 'Import JSON' }).click();
    await page.getByLabel('Sheet file (JSON)').setInputFiles({
      name: 'brenna.legnaris.json',
      mimeType: 'application/json',
      buffer: Buffer.from(DOCUMENT),
    });
    await page.getByRole('button', { name: 'Import sheet' }).click();

    const upgrade = page.getByRole('dialog', { name: 'Your sheet slots are full' });
    await expect(upgrade).toBeVisible();
    await expect(page.getByRole('dialog', { name: 'Import a sheet' })).toHaveCount(0);

    await page.getByRole('link', { name: 'See plans' }).click();

    await expect(page).toHaveURL(/\/plans$/);
    expect(imports).toHaveLength(1);
  });
});
