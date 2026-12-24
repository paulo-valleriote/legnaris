import { expect, test } from '@playwright/test';
import { revealInTabs } from './sheet_tabs';

test.use({ serviceWorkers: 'block' });

const widths = [
  { width: 320, height: 700 },
  { width: 412, height: 839 },
  { width: 1280, height: 800 },
];

for (const { width, height } of widths) {
  test(`at ${width} px the demo lists add, move and remove rows without horizontal overflow`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height });
    await page.goto('/demo');

    await page.locator('#sheet-edit-toggle').click();
    await revealInTabs(page, page.getByTestId('compose-record-table').first());
    const attacks = page.getByTestId('compose-record-table').first();
    await attacks.scrollIntoViewIfNeeded();

    const before = await attacks.getByTestId('compose-record-row').count();
    await attacks.getByRole('button', { name: /^Add to / }).click();
    await expect(attacks.getByTestId('compose-record-row')).toHaveCount(before + 1);

    const rows = attacks.getByTestId('compose-record-row');
    const lastRow = rows.last();
    const lastName = await lastRow.getAttribute('data-record-key');
    await lastRow.getByRole('button', { name: /^Move .* up$/ }).click();
    await expect(page.getByText(/Record moved to position/)).toBeVisible();
    await expect(rows.nth(before - 1)).toHaveAttribute('data-record-key', lastName ?? '');

    await attacks
      .getByRole('button', { name: /^Remove / })
      .last()
      .click();
    await expect(attacks.getByTestId('compose-record-row')).toHaveCount(before);

    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(overflow).toBeLessThanOrEqual(0);
  });
}

test('at 320 px long text fields in the demo lists take the full row width (LGN-634 P3)', async ({
  page,
}) => {
  await page.setViewportSize({ width: 320, height: 700 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
  await revealInTabs(page, page.locator('.lg-compose-record textarea.lg-field'));
  const textCells = page.locator('.lg-compose-record__cell--text:visible');
  await expect(textCells.first()).toBeVisible();
  const cell = await textCells.first().boundingBox();
  const row = await page.getByTestId('compose-record-row').first().boundingBox();
  expect(cell).not.toBeNull();
  expect(row).not.toBeNull();
  if (cell === null || row === null) return;
  expect(cell.width).toBeGreaterThan(row.width * 0.6);
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
  expect(overflow).toBeLessThanOrEqual(0);
});

test('at 320 px notes are a textarea and names stay single-line inputs (LGN-634)', async ({
  page,
}) => {
  await page.setViewportSize({ width: 320, height: 700 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
  await revealInTabs(page, page.locator('.lg-compose-record textarea.lg-field'));
  const notes = page.locator('.lg-compose-record textarea.lg-field:visible').first();
  await expect(notes).toBeVisible();
  const long =
    'Ends one disconnected effect at the start of the turn, then lasts until the next long rest.';
  await notes.fill(long);
  const grows = await notes.evaluate((node) => {
    const el = node as HTMLTextAreaElement;
    return el.scrollHeight <= el.clientHeight + 1 && el.clientHeight > 20;
  });
  expect(grows).toBe(true);
  const name = page.locator('.lg-compose-record input.lg-field:visible').first();
  await expect(name).toBeVisible();
  const tag = await name.evaluate((node) => node.tagName);
  expect(tag).toBe('INPUT');
});

test('at 1280 px a short note keeps its row to one line tall (LGN-634)', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
  await revealInTabs(page, page.locator('.lg-compose-record textarea.lg-field'));
  const notes = page.locator('.lg-compose-record textarea.lg-field:visible').first();
  await expect(notes).toBeVisible();
  const box = await notes.boundingBox();
  expect(box).not.toBeNull();
  if (box === null) return;
  expect(box.height).toBeLessThan(80);
});

for (const width of [320, 390, 1280]) {
  test(`at ${width} px an empty note starts one control tall (LGN-634)`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.goto('/demo');
    await page.locator('#sheet-edit-toggle').click();
    await revealInTabs(page, page.locator('.lg-compose-record textarea.lg-field'));
    const empty = page
      .locator('.lg-compose-record textarea.lg-field:visible')
      .filter({ hasText: '' })
      .first();
    await expect(empty).toBeVisible();
    await empty.fill('');
    await empty.blur();
    const box = await empty.boundingBox();
    expect(box).not.toBeNull();
    if (box === null) return;
    expect(box.height).toBeLessThanOrEqual(56);
  });
}

for (const width of [320, 390, 1280]) {
  test(`at ${width} px row actions stay beside the label in every demo list (LGN-634)`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.goto('/demo');
    await page.locator('#sheet-edit-toggle').click();
    const tabs = page.getByRole('tab');
    const tabCount = Math.max(await tabs.count(), 1);
    for (let tab = 0; tab < tabCount; tab += 1) {
      if ((await page.getByRole('tab').count()) > 0) {
        await page.getByRole('tab').nth(tab).click();
      }
      const rows = page.locator('.lg-compose-record [data-testid="compose-record-row"]:visible');
      const count = await rows.count();
      if (count === 0) {
        continue;
      }
      for (let index = 0; index < count; index += 1) {
        const row = rows.nth(index);
        const actions = row.locator('.lg-compose-record__actions');
        const buttons = actions.locator('button');
        const n = await buttons.count();
        if (n === 0) continue;
        const boxes = [];
        for (let b = 0; b < n; b += 1) {
          const box = await buttons.nth(b).boundingBox();
          expect(box).not.toBeNull();
          if (box === null) return;
          expect(box.width).toBeGreaterThanOrEqual(44);
          expect(box.height).toBeGreaterThanOrEqual(44);
          boxes.push(box);
        }
        const tops = boxes.map((box) => Math.round(box.y));
        expect(new Set(tops).size).toBe(1);
        const name = await row.locator('.lg-compose-record__name').boundingBox();
        const group = await actions.boundingBox();
        expect(name).not.toBeNull();
        expect(group).not.toBeNull();
        if (name === null || group === null) return;
        const inLeadColumn = Math.abs(group.x - name.x) < 1;
        if (inLeadColumn) {
          const rowBox = await row.boundingBox();
          expect(group.y - (name.y + name.height)).toBeLessThanOrEqual(8);
          expect(group.y + group.height).toBeLessThanOrEqual(rowBox!.y + rowBox!.height);
        } else {
          expect(group.y).toBeLessThan(name.y + name.height);
        }
      }
    }
  });
}
