import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

type SheetFixture = typeof FIFTH_SHEET;

function withBlinded(): SheetFixture {
  const copy = JSON.parse(JSON.stringify(FIFTH_SHEET)) as SheetFixture;
  (copy.data.status.conditions as Record<string, number>).blinded = 1;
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

test('LGN-662 at 320 px the status board is one column, the fifth value spans the row, and the hit points and the vitals stay within their height budget', async ({
  page,
}) => {
  await openSheet(page, 320, 568, FIFTH_SHEET);

  const board = await page.getByTestId('sheet-status-board').boundingBox();
  expect(board!.x).toBeGreaterThanOrEqual(0);
  expect(board!.x + board!.width).toBeLessThanOrEqual(320);
  const hit = await page.locator('[data-preset-section="hitPoints"]').boundingBox();
  const vitals = await page.locator('[data-preset-section="vitals"]').boundingBox();
  const title = await page.locator('.lg-compose-hp__title').boundingBox();
  const readout = await page.locator('.lg-compose-hp__readout').boundingBox();
  const entry = await page.locator('.lg-compose-hp__entry').boundingBox();
  expect(title!.height).toBeLessThan(24);
  const overlap = await page.evaluate(() => {
    const textBox = (el: Element) => {
      const range = document.createRange();
      range.selectNodeContents(el);
      const box = range.getBoundingClientRect();
      return { left: box.left, right: box.right, top: box.top, bottom: box.bottom };
    };
    const title = document.querySelector('.lg-compose-hp__title');
    const label = Array.from(document.querySelectorAll('.lg-form-field__label')).find(
      (node) => node.textContent === 'Amount',
    );
    if (title === null || label === undefined) {
      return true;
    }
    const a = textBox(title);
    const b = textBox(label);
    return a.right > b.left && a.left < b.right && a.bottom > b.top && a.top < b.bottom;
  });
  expect(overlap).toBe(false);
  expect(entry!.y).toBeGreaterThanOrEqual(readout!.y + readout!.height - 1);
  expect(hit!.height).toBeLessThanOrEqual(320);
  expect(vitals!.height).toBeLessThanOrEqual(200);
  expect(board!.height).toBeLessThanOrEqual(hit!.height + vitals!.height + 40);

  const pills = page.locator('[data-testid="compose-stat-pills"] > li');
  await expect(pills).toHaveCount(5);
  const boxes = await pills.evaluateAll((items) =>
    items.map((item) => {
      const rect = item.getBoundingClientRect();
      return { x: rect.x, y: rect.y, width: rect.width };
    }),
  );
  expect(boxes[0].y).toBe(boxes[1].y);
  expect(boxes[2].y).toBe(boxes[3].y);
  expect(boxes[4].width).toBeGreaterThan(boxes[0].width * 1.5);
  for (const box of boxes) {
    expect(box.x).toBeGreaterThanOrEqual(0);
    expect(box.x + box.width).toBeLessThanOrEqual(320);
  }
});

test('LGN-662 at 390 px the five values fill three per row with no empty cell', async ({
  page,
}) => {
  await openSheet(page, 390, 844, FIFTH_SHEET);

  const pills = page.locator('[data-testid="compose-stat-pills"] > li');
  const boxes = await pills.evaluateAll((items) =>
    items.map((item) => {
      const rect = item.getBoundingClientRect();
      return { x: rect.x, y: rect.y, width: rect.width };
    }),
  );
  expect(boxes[0].y).toBe(boxes[2].y);
  expect(boxes[3].y).toBe(boxes[4].y);
  expect(boxes[3].y).toBeGreaterThan(boxes[0].y);
});

test('LGN-662 at 1280 px hit points sit left of the vitals and the summary is hidden', async ({
  page,
}) => {
  await openSheet(page, 1280, 844, withBlinded());

  const hit = await page.locator('[data-preset-section="hitPoints"]').boundingBox();
  const vitals = await page.locator('[data-preset-section="vitals"]').boundingBox();
  expect(hit!.x).toBeLessThan(vitals!.x);
  expect(Math.abs(hit!.y - vitals!.y)).toBeLessThan(2);
  await expect(page.locator('.lg-compose-conditions-summary')).toBeHidden();
});

test('LGN-662 at 390 px the summary shows the active condition and the full list stays editable', async ({
  page,
}) => {
  await openSheet(page, 390, 844, withBlinded());

  const summary = page.locator('.lg-compose-conditions-summary');
  await expect(summary).toBeVisible();
  await expect(summary).toHaveAttribute('aria-hidden', 'true');
  await expect(summary.locator('li')).toHaveCount(1);
  await expect(page.getByRole('button', { name: /blinded/i })).toHaveAttribute(
    'aria-pressed',
    'true',
  );
});

for (const width of [320, 390]) {
  test(`LGN-662 the demo Overview has the status board at ${width} px inside the viewport`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 844 });
    await page.goto('/demo');

    const board = page.getByTestId('sheet-status-board');
    await expect(board).toBeVisible();
    const box = await board.boundingBox();
    expect(box!.x).toBeGreaterThanOrEqual(0);
    expect(box!.x + box!.width).toBeLessThanOrEqual(width);
    const pills = page.locator('[data-testid="compose-stat-pills"] > li');
    await expect(pills).toHaveCount(5);
    const boxes = await pills.evaluateAll((items) =>
      items.map((item) => {
        const rect = item.getBoundingClientRect();
        return { x: rect.x, width: rect.width };
      }),
    );
    for (const item of boxes) {
      expect(item.x).toBeGreaterThanOrEqual(0);
      expect(item.x + item.width).toBeLessThanOrEqual(width);
    }
  });
}
