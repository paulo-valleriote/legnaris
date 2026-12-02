import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const IMPORTED_SHEET_ID = '01a14236-21c9-7546-945e-40c46d1fcd92';

const EXPORTED = JSON.stringify(
  {
    schema_version: 1,
    exported_at: '2026-12-02T12:00:00Z',
    sheet: {
      template_id: 'fifth_character_v1',
      kind: 'character',
      name: 'Brenna',
      data: FIFTH_SHEET.data,
      dice: { section: {}, row: {} },
      created_at: '2026-10-01T21:38:54.635Z',
      updated_at: '2026-10-02T09:00:00.000Z',
    },
  },
  null,
  2,
);

async function seedRoutes(page: Page): Promise<void> {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [FIFTH_TEMPLATE] } }));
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

async function readDownload(file: import('@playwright/test').Download): Promise<string> {
  const stream = await file.createReadStream();
  const chunks: Buffer[] = [];
  for await (const chunk of stream) {
    chunks.push(chunk as Buffer);
  }
  return Buffer.concat(chunks).toString('utf8');
}

test.describe('moving a sheet in and out of the app', () => {
  test('a person exports a sheet as a JSON document', async ({ page }) => {
    await seedRoutes(page);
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
    expect(JSON.parse(await readDownload(file))).toMatchObject({
      schema_version: 1,
      sheet: { template_id: 'fifth_character_v1', name: 'Brenna' },
    });
  });

  test('a person imports a sheet document and opens the imported sheet', async ({ page }) => {
    await seedRoutes(page);

    // The generic route is registered first so the import route below wins.
    await page.route('**/sheets/*', (route) => {
      if (route.request().resourceType() === 'document') {
        return route.fallback();
      }
      const imported = route.request().url().includes(IMPORTED_SHEET_ID)
        ? { ...FIFTH_SHEET, id: IMPORTED_SHEET_ID }
        : FIFTH_SHEET;
      return route.fulfill({ json: { data: imported } });
    });
    await page.route('**/sheets/import', (route) =>
      route.fulfill({
        status: 201,
        json: { data: { ...FIFTH_SHEET, id: IMPORTED_SHEET_ID } },
      }),
    );

    const imports: string[] = [];
    page.on('request', (request) => {
      if (request.url().endsWith('/v1/sheets/import')) {
        imports.push(request.postData() ?? '');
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
    expect(imports).toHaveLength(1);
    expect(JSON.parse(imports[0])).toMatchObject({
      schema_version: 1,
      sheet: { template_id: 'fifth_character_v1', name: 'Brenna' },
    });

    await page.getByRole('button', { name: 'Open the sheet' }).click();
    await expect(page).toHaveURL(new RegExp(IMPORTED_SHEET_ID));
    await expect(page.getByRole('heading', { name: 'Brenna' })).toBeVisible();
  });
});
