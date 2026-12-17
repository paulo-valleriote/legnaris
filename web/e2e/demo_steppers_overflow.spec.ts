import { expect, test, type Page } from '@playwright/test';
import { revealInTabs } from './sheet_tabs';

test.use({ serviceWorkers: 'block' });

async function openField(page: Page, width: number, label: string) {
  await page.setViewportSize({ width, height: 900 });
  await page.goto('/demo');
  await page.locator('#sheet-edit-toggle').click();
  const selector =
    label === 'Level'
      ? 'li[data-field-path="identity.level"] input[aria-label="Level"]'
      : `input[aria-label="${label}"]`;
  const field = page.locator(selector).first();
  await revealInTabs(page, field);
  await field.evaluate((el) => {
    let details = el.closest('details');
    while (details) {
      details.open = true;
      details = details.parentElement?.closest('details') ?? null;
    }
    el.scrollIntoView({ block: 'center' });
  });
  return field;
}

async function sitsInRow(field: ReturnType<Page['locator']>) {
  const row = field.locator('xpath=ancestor::li[1]');
  const label = row.locator('.lg-compose-fields__label');
  const wrapper = field.locator('xpath=..');
  const labelBox = await label.boundingBox();
  const wrapperBox = await wrapper.boundingBox();
  if (labelBox === null || wrapperBox === null) {
    throw new Error('a box is missing');
  }
  return wrapperBox.y < labelBox.y + labelBox.height;
}

for (const width of [320, 390, 1280]) {
  test(`at ${width} px a short value ${width === 320 ? 'stacks, the three buttons cannot share the row' : 'stays on the label row'} (LGN-628)`, async ({
    page,
  }) => {
    const field = await openField(page, width, 'Level');
    await field.hover();
    const row = await sitsInRow(field);
    if (width === 320) {
      expect(await field.locator('xpath=..').getAttribute('data-overflow')).toBe('true');
      expect(row).toBe(false);
    } else {
      expect(await field.locator('xpath=..').getAttribute('data-overflow')).toBeNull();
      expect(row).toBe(true);
    }
  });

  test(`at ${width} px a large experience value stacks under its label and shows whole (LGN-628)`, async ({
    page,
  }) => {
    const field = await openField(page, width, 'Experience points');
    await field.fill('355000');
    await field.press('Tab');
    await field.hover();
    if (width === 1280) {
      // LGN-664: xp sits in a half-width Bio column, so the value fits its label row.
      expect(await field.locator('xpath=..').getAttribute('data-overflow')).toBeNull();
    } else {
      await expect(field.locator('xpath=..')).toHaveAttribute('data-overflow', 'true');
      expect(await sitsInRow(field)).toBe(false);
    }
    expect(await field.inputValue()).toBe('355000');
    const fits = await field.evaluate((el) => el.scrollWidth <= el.clientWidth + 1);
    expect(fits).toBe(true);
  });
}
