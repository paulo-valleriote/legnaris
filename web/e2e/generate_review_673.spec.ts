import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_TEMPLATE, FIFTH_TEMPLATE_ID } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const GENERATION_ID = 'gen-673';

async function openReview(page: Page, width: number, height: number) {
  await page.setViewportSize({ width, height });
  await page.route(`**/generations/${GENERATION_ID}/accept`, (route) =>
    route.fulfill({ status: 201, json: { data: { sheet_id: 'sheet-673' } } }),
  );
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/me/plan', (route) =>
    route.fulfill({
      json: {
        data: {
          plan: 'paid',
          sheets: { character: { used: 0, limit: 10 } },
          llm_consent_required: false,
          active_generation_id: null,
        },
      },
    }),
  );
  await page.route('**/generations', (route) =>
    route.request().method() === 'POST'
      ? route.fulfill({ status: 202, json: { data: { id: GENERATION_ID } } })
      : route.fallback(),
  );
  await page.route(`**/generations/${GENERATION_ID}`, (route) =>
    route.fulfill({
      json: {
        data: {
          id: GENERATION_ID,
          status: 'succeeded',
          kind: 'character',
          template_id: FIFTH_TEMPLATE_ID,
          values: FIFTH_SHEET.data,
          suggested_name: 'Aragorn',
          created_at: '2026-11-14T10:00:00Z',
        },
      },
    }),
  );
  await page.goto(`/generate/${FIFTH_TEMPLATE_ID}?kind=character`);
  await page.getByLabel('Describe your character').fill('A wandering ranger of the north');
  await page.getByRole('button', { name: 'Generate' }).click();
  await expect(page.getByRole('heading', { name: 'Review your character' })).toBeVisible();
}

for (const width of [320, 390, 1280]) {
  test(`Happy path: the review bar and tab band stack without overlap at ${width}px`, async ({
    page,
  }) => {
    await openReview(page, width, width < 500 ? 740 : 800);

    const bar = await page.locator('.lg-review__bar').boundingBox();
    const band = await page.locator('.lg-preset__band').boundingBox();
    expect(bar).not.toBeNull();
    expect(band).not.toBeNull();
    await page.mouse.wheel(0, 600);
    await expect
      .poll(async () => {
        const barBox = await page.locator('.lg-review__bar').boundingBox();
        const bandBox = await page.locator('.lg-preset__band').boundingBox();
        return barBox !== null && bandBox !== null && bandBox.y >= barBox.y + barBox.height - 1;
      })
      .toBe(true);

    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(overflow).toBeLessThanOrEqual(0);

    for (const button of await page.locator('.lg-review__actions button').all()) {
      const box = await button.boundingBox();
      expect(box?.height ?? 0).toBeGreaterThanOrEqual(44);
    }
  });
}

test('Happy path: a name edited in the header at 390px is the sheet name on save', async ({
  page,
}) => {
  await openReview(page, 390, 740);
  const accepted = page.waitForRequest(
    (request) => request.method() === 'POST' && request.url().endsWith('/accept'),
  );

  await page.getByTestId('sheet-name').getByRole('button').click();
  const input = page.getByRole('textbox', { name: 'Name', exact: true });
  await input.fill('Strider');
  await input.press('Enter');
  await page.getByRole('button', { name: 'Save to my sheets' }).click();

  const request = await accepted;
  expect(request.postDataJSON().sheet_name).toBe('Strider');
});
