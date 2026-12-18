import { expect, test } from '@playwright/test';
import type { Locator, Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

type SheetFixture = typeof FIFTH_SHEET;

function clone(level: number, attacks: Record<string, unknown>): SheetFixture {
  const copy = JSON.parse(JSON.stringify(FIFTH_SHEET)) as SheetFixture;
  (copy.data.identity as Record<string, unknown>).level = level;
  (copy.data as Record<string, unknown>).attacks = { list: attacks };
  return copy;
}

function longAttacks(): Record<string, unknown> {
  const list: Record<string, unknown> = {};
  for (let index = 0; index < 8; index += 1) {
    list[`r${String(index).padStart(32, '0')}`] = {
      abilityStrength: 1,
      abilityDexterity: 0,
      abilityConstitution: 0,
      abilityIntelligence: 0,
      abilityWisdom: 0,
      abilityCharisma: 0,
      proficient: 1,
      misc: 0,
      toHit: 5,
      damageBonus: 0,
      name: `Espada longa de ferro encantada com runas antigas do reino perdido ${index}`,
      damage: '1d8 + 3',
      notes: '',
      position: index,
    };
  }
  return list;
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

async function openTab(page: Page, name: string) {
  await page.getByRole('tab', { name }).click();
}

async function sectionBox(
  page: Page,
  key: string,
): Promise<{ x: number; y: number; width: number }> {
  const box = await page.locator(`[data-preset-section="${key}"]`).first().boundingBox();
  expect(box).not.toBeNull();
  return box!;
}

async function noHorizontalOverflow(page: Page, width: number) {
  const scroll = await page.evaluate(() => document.documentElement.scrollWidth);
  expect(scroll).toBeLessThanOrEqual(width);
}

test('LGN-663 at 1280 px attacks and resources are full-width tables in Actions', async ({
  page,
}) => {
  await openSheet(page, 1280, 844, FIFTH_SHEET);
  await openTab(page, 'Actions');

  const attacks = await sectionBox(page, 'attacks');
  const resources = await sectionBox(page, 'resources');
  expect(resources.y).toBeGreaterThan(attacks.y);
  expect(Math.abs(attacks.x - resources.x)).toBeLessThan(2);
  expect(Math.abs(attacks.width - resources.width)).toBeLessThan(2);
  await noHorizontalOverflow(page, 1280);

  const death = await sectionBox(page, 'deathSavesSuccesses');
  const hit = await sectionBox(page, 'hitDicePrimary');
  expect(death.y).toBeGreaterThan(attacks.y);
  expect(Math.abs(death.y - hit.y)).toBeLessThan(2);
  expect(hit.x).toBeGreaterThan(death.x);
});

test('LGN-663 at 390 px Actions is one column in the same order', async ({ page }) => {
  await openSheet(page, 390, 844, FIFTH_SHEET);
  await openTab(page, 'Actions');

  const keys = ['attacks', 'resources', 'deathSavesSuccesses', 'hitDicePrimary'];
  const boxes = [];
  for (const key of keys) {
    boxes.push(await sectionBox(page, key));
  }
  for (let index = 1; index < boxes.length; index += 1) {
    expect(boxes[index].y).toBeGreaterThan(boxes[index - 1].y);
  }
  for (const box of boxes) {
    expect(box.x).toBeGreaterThanOrEqual(0);
  }
});

for (const level of [1, 20]) {
  test(`LGN-663 eight attacks with a long name and level ${level} stay inside 320 px in Actions`, async ({
    page,
  }) => {
    await openSheet(page, 320, 568, clone(level, longAttacks()));
    await openTab(page, 'Actions');

    await expect(page.locator('[data-preset-section="attacks"]').first()).toBeVisible();
    await noHorizontalOverflow(page, 320);
    const attacks = await sectionBox(page, 'attacks');
    expect(attacks.x + attacks.width).toBeLessThanOrEqual(320);
  });
}

test('LGN-663 an empty attack list keeps Actions usable at 320 px', async ({ page }) => {
  await openSheet(page, 320, 568, clone(5, {}));
  await openTab(page, 'Actions');

  await expect(page.getByRole('button', { name: 'Long rest' })).toBeVisible();
  await noHorizontalOverflow(page, 320);
});

test('LGN-663 at 390 px the Magic readout shows read-only values with no field path', async ({
  page,
}) => {
  await openSheet(page, 390, 844, FIFTH_SHEET);
  await openTab(page, 'Magic');

  const readout = page.getByTestId('compose-readout');
  await expect(readout).toBeVisible();
  await expect(readout.locator('dt')).toHaveCount(4);
  await expect(readout.locator('[data-field-path]')).toHaveCount(0);
  await expect(readout.locator('input, button')).toHaveCount(0);
  await noHorizontalOverflow(page, 390);
});

test('LGN-663 at 1280 px Magic stacks the readout, then slots, then spells full width', async ({
  page,
}) => {
  await openSheet(page, 1280, 844, FIFTH_SHEET);
  await openTab(page, 'Magic');

  const readout = await sectionBox(page, 'spellcastingReadout');
  const slots = await sectionBox(page, 'spellSlots');
  const spells = await sectionBox(page, 'spells');
  expect(readout.y).toBeLessThan(slots.y);
  expect(slots.y).toBeLessThan(spells.y);
  expect(Math.abs(slots.width - spells.width)).toBeLessThan(2);
});

test('LGN-663 at 320 px Gear shows the coins in rows of three then two with 44 px targets', async ({
  page,
}) => {
  await openSheet(page, 320, 568, FIFTH_SHEET);
  await openTab(page, 'Gear');

  const panel = page.locator('.lg-preset__panel').first();
  await expect(panel).toBeVisible();
  const coins = ['cp', 'sp', 'ep', 'gp', 'pp'];
  const boxes: { x: number; y: number; height: number }[] = [];
  for (const coin of coins) {
    const input: Locator = panel.locator(`[data-field-path="coins.${coin}"] input`).first();
    boxes.push((await input.boundingBox())!);
  }
  expect(Math.abs(boxes[0].y - boxes[1].y)).toBeLessThan(2);
  expect(Math.abs(boxes[1].y - boxes[2].y)).toBeLessThan(2);
  expect(boxes[3].y).toBeGreaterThan(boxes[0].y);
  expect(Math.abs(boxes[3].y - boxes[4].y)).toBeLessThan(2);
  for (const box of boxes) {
    expect(box.height).toBeGreaterThanOrEqual(44);
  }
  await noHorizontalOverflow(page, 320);
});

test('LGN-663 Gear shows each coin field once and the inventory below the panel', async ({
  page,
}) => {
  await openSheet(page, 390, 844, FIFTH_SHEET);
  await openTab(page, 'Gear');

  await expect(page.locator('[data-field-path="coins.gp"]')).toHaveCount(1);
  const panel = await page.locator('.lg-preset__panel').first().boundingBox();
  const inventory = await sectionBox(page, 'inventory');
  expect(inventory.y).toBeGreaterThan(panel!.y + panel!.height - 1);
});

for (const width of [320, 390]) {
  test(`LGN-663 the demo Magic readout and Gear panel fit at ${width} px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 844 });
    await page.goto('/demo');
    await openTab(page, 'Magic');
    await expect(page.getByTestId('compose-readout')).toBeVisible();
    await noHorizontalOverflow(page, width);

    await openTab(page, 'Gear');
    await expect(page.locator('.lg-preset__panel').first()).toBeVisible();
    await noHorizontalOverflow(page, width);
  });
}
