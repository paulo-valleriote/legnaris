import { expect, test, type Page } from '@playwright/test';
import { readFile } from 'node:fs/promises';

test.use({ serviceWorkers: 'block' });

async function openDemo(page: Page, width: number) {
  await page.setViewportSize({ width, height: 900 });
  await page.goto('/demo');
}

for (const width of [320, 390, 1280]) {
  test(`at ${width} px the demo More menu exports the sheet JSON and has no Delete (LGN-637)`, async ({
    page,
  }) => {
    await openDemo(page, width);
    const saves: string[] = [];
    page.on('request', (req) => {
      if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(req.method())) saves.push(req.url());
    });

    await page.locator('button[aria-haspopup="menu"]').first().click();
    const menu = page.getByRole('menu');
    await expect(menu.getByRole('menuitem', { name: 'Export JSON' })).toBeVisible();
    await expect(menu.getByRole('menuitem', { name: 'Delete sheet' })).toHaveCount(0);

    const downloadPromise = page.waitForEvent('download');
    await menu.getByRole('menuitem', { name: 'Export JSON' }).click();
    const download = await downloadPromise;
    expect(download.suggestedFilename()).toBe('ysolde-ashgrave.json');
    const body = JSON.parse(await readFile((await download.path()) as string, 'utf8'));
    expect(body.schema_version).toBe(1);
    expect(body.sheet.name).toBe('Ysolde Ashgrave');
    expect(body.sheet.data.identity.name).toBe('Ysolde Ashgrave');

    await page.waitForTimeout(300);
    expect(saves).toEqual([]);
  });

  test(`at ${width} px the demo Help opens the same help panel as the sheet (LGN-637)`, async ({
    page,
  }) => {
    await openDemo(page, width);
    await page.getByRole('button', { name: 'Help' }).click();
    await expect(page.getByTestId('sheet-help')).toBeVisible();
    await page.getByTestId('sheet-help').getByRole('button', { name: 'Close' }).click();
    await expect(page.getByTestId('sheet-help')).toHaveCount(0);
  });
}

test('the demo pending card shows Start my sheet where the sheet has Save and no Save button (LGN-637)', async ({
  page,
}) => {
  await openDemo(page, 1280);
  await page.locator('#sheet-edit-toggle').click();
  const current = page.locator('button.lg-inline-edit[data-edit-path="combat.hp.current"]').first();
  await current.evaluate((el) => el.scrollIntoView({ block: 'center' }));
  await current.click();
  const input = page.locator('input.lg-inline-edit').first();
  await input.fill('5');
  await input.press('Enter');
  const cta = page.getByTestId('demo-pending-cta');
  await expect(cta).toHaveText('Start my sheet');
  await expect(page.locator('.lg-pending-card').getByRole('button', { name: 'Save' })).toHaveCount(
    0,
  );
  await expect(page.getByRole('button', { name: 'Delete sheet' })).toHaveCount(0);
});
