import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const EXPORTED = JSON.stringify(
  {
    version: 1,
    template_id: 'fifth_character_v1',
    kind: 'character',
    name: 'Brenna',
    data: FIFTH_SHEET.data,
  },
  null,
  2,
);

async function seedSheetRoutes(page: Page): Promise<void> {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) =>
    route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }),
  );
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
}

test.describe('moving a sheet in and out of the app', () => {
  test('a person exports a sheet as a JSON file', async ({ page }) => {
    await seedSheetRoutes(page);
    await page.route('**/sheets/*/export', (route) =>
      route.fulfill({
        status: 200,
        headers: {
          'content-type': 'application/json',
          'content-disposition': 'attachment; filename="brenna.legnaris.json"',
        },
        body: EXPORTED,
      }),
    );
    await page.route('**/sheets/*', (route) =>
      route.request().resourceType() === 'document'
        ? route.fallback()
        : route.fulfill({ json: { data: FIFTH_SHEET } }),
    );

    await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
    await expect(page.getByRole('heading', { name: 'Brenna' })).toBeVisible();

    await page.getByRole('button', { name: 'More actions' }).click();
    const download = page.waitForEvent('download');
    await page.getByRole('menuitem', { name: 'Export JSON' }).click();

    const file = await download;
    expect(file.suggestedFilename()).toBe('brenna.legnaris.json');
    const stream = await file.createReadStream();
    const chunks: Buffer[] = [];
    for await (const chunk of stream) {
      chunks.push(chunk as Buffer);
    }
    expect(JSON.parse(Buffer.concat(chunks).toString('utf8'))).toMatchObject({
      template_id: 'fifth_character_v1',
      name: 'Brenna',
    });
  });

  test('a person imports a sheet file and opens the imported sheet', async ({ page }) => {
    await seedSheetRoutes(page);
    await page.route('**/sheets/import', (route) =>
      route.fulfill({
        status: 201,
        json: {
          data: { ...FIFTH_SHEET, id: '01a14236-21c9-7546-945e-40c46d1fcd92' },
        },
      }),
    );
    await page.route('**/sheets/*', (route) =>
      route.request().resourceType() === 'document'
        ? route.fallback()
        : route.fulfill({ json: { data: FIFTH_SHEET } }),
    );

    let importedBody: string | undefined;
    page.on('request', (request) => {
      if (request.url().endsWith('/v1/sheets/import')) {
        importedBody = request.postData() ?? undefined;
      }
    });

    await page.goto('/');
    await page.getByRole('button', { name: 'Import JSON' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();

    await page.getByLabel('Sheet file (JSON)').setInputFiles({
      name: 'brenna.legnaris.json',
      mimeType: 'application/json',
      buffer: Buffer.from(EXPORTED),
    });
    await page.getByRole('button', { name: 'Import sheet' }).click();

    await expect(page.getByRole('heading', { name: 'Sheet imported' })).toBeVisible();
    await expect(page.getByText('Brenna')).toBeVisible();
    expect(importedBody).toContain('Brenna');

    await page.getByRole('button', { name: 'Open the sheet' }).click();
    await expect(page.getByRole('heading', { name: 'Brenna' })).toBeVisible();
  });
});
