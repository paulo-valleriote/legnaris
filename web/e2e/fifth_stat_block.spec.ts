import { readFileSync } from 'node:fs';
import path from 'node:path';
import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';

test.use({ serviceWorkers: 'block' });

const TEMPLATE_ID = 'fifth_stat_block_v1';
const SHEET_ID = '01a14236-21c9-7546-945e-40c46d1fcd72';
const GENERATION_ID = 'gen-689';
const RECORD_ID = 'r00000000000000000000000000000001';

const TEMPLATE = (
  JSON.parse(
    readFileSync(
      path.resolve(import.meta.dirname, '../../testdata/templates/fifth_stat_block_v1.json'),
      'utf8',
    ),
  ) as { data: Record<string, unknown> }
).data;

const DATA = {
  identity: { name: 'Ashmaw Drake', challengeRating: 5, proficiencyBonus: 3 },
  hitPoints: { count: 10, size: 10, conBonus: 30, maximum: 85, current: 58, temp: 0 },
  speed: { walk: 30, walkTotal: 30, fly: 60, flyTotal: 60 },
  actions: {
    [RECORD_ID]: {
      name: 'Bite',
      abilityStrength: 1,
      proficient: 1,
      misc: 0,
      toHit: 7,
      damage: '2d10 + 4',
      saveStrength: 1,
      saveMisc: 0,
      saveDC: 15,
      notes: 'On a failed save, the target is Prone.',
      position: 0,
    },
  },
};

const SHEET = {
  id: SHEET_ID,
  template_id: TEMPLATE_ID,
  kind: 'enemy',
  name: 'Ashmaw Drake',
  data: DATA,
  dice: { section: {}, row: {} },
  created_at: '2026-11-20T10:00:00Z',
  updated_at: '2026-11-20T10:00:00Z',
};

async function mockApi(page: Page) {
  await seedSession(page);
  await page.route('**/me/plan', (route) =>
    route.fulfill({
      json: {
        data: {
          plan: 'paid',
          sheets: { enemy: { used: 0, limit: 50 } },
          llm_consent_required: false,
          active_generation_id: null,
        },
      },
    }),
  );
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: TEMPLATE } }));
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: SHEET } }),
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
          kind: 'enemy',
          template_id: TEMPLATE_ID,
          values: DATA,
          suggested_name: 'Ashmaw Drake',
          created_at: '2026-11-14T10:00:00Z',
        },
      },
    }),
  );
}

async function openSheet(page: Page, width: number) {
  await page.setViewportSize({ width, height: 900 });
  await mockApi(page);
  await page.goto(`/sheets/${SHEET_ID}`);
  await expect(page.getByRole('group', { name: 'Actions', exact: true })).toBeVisible();
}

function overflow(page: Page) {
  return page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
}

async function leftOf(page: Page, selector: string) {
  const box = await page
    .getByRole('group', { name: 'Actions', exact: true })
    .locator(selector)
    .first()
    .boundingBox();
  expect(box).not.toBeNull();
  return box?.x ?? 0;
}

for (const width of [1024, 1440]) {
  test(`Happy path: a creature shows its actions on the first screen at ${width}px`, async ({
    page,
  }) => {
    await openSheet(page, width);

    const actions = page.getByRole('group', { name: 'Actions', exact: true });
    await expect(actions.getByText('STR DC 15')).toBeInViewport();
    const header = actions.locator('.lg-compose-record__header .lg-compose-record__label');
    await expect(header).toHaveText(['Name', 'To hit', 'Damage', 'Save', '']);
    const toHit = await header.nth(1).boundingBox();
    const roll = await leftOf(page, '.lg-compose-record__row .lg-compose-record__roll');
    expect(Math.abs(roll - (toHit?.x ?? 0))).toBeLessThanOrEqual(2);
    expect(await overflow(page)).toBeLessThanOrEqual(0);
  });
}

for (const width of [320, 390, 768]) {
  test(`Edge: a creature fits a ${width}px viewport in play and in Edit sheet`, async ({
    page,
  }) => {
    await openSheet(page, width);
    expect(await overflow(page)).toBeLessThanOrEqual(0);

    await page.getByRole('button', { name: 'Edit sheet', exact: true }).click();
    await expect(page.getByRole('combobox', { name: /Save ability/ })).toBeVisible();
    expect(await overflow(page)).toBeLessThanOrEqual(0);
  });
}

for (const width of [320, 390, 1024]) {
  test(`Edge: damage written as long text wraps inside its cell at ${width}px`, async ({
    page,
  }) => {
    const damage = '1d8 + 4 slashing plus 2d6 fire damage to every creature in a line';
    await page.setViewportSize({ width, height: 900 });
    await mockApi(page);
    await page.route('**/sheets/*', (route) =>
      route.request().resourceType() === 'document'
        ? route.fallback()
        : route.fulfill({
            json: {
              data: {
                ...SHEET,
                data: { ...DATA, actions: { [RECORD_ID]: { ...DATA.actions[RECORD_ID], damage } } },
              },
            },
          }),
    );
    await page.goto(`/sheets/${SHEET_ID}`);

    const text = page.getByRole('group', { name: 'Actions', exact: true }).getByText(damage);
    await expect(text).toBeVisible();
    const spill = await text.evaluate((node) => {
      const cell = node.closest('.lg-compose-record__cell');
      return node.getBoundingClientRect().right - (cell?.getBoundingClientRect().right ?? 0);
    });
    expect(spill).toBeLessThanOrEqual(1);
    expect(await overflow(page)).toBeLessThanOrEqual(0);
  });
}

test('Edge: the sheet root neither sizes as a container nor scrolls on its own', async ({
  page,
}) => {
  await openSheet(page, 1440);

  const style = await page.getByTestId('sheet-play').evaluate((node) => {
    const computed = getComputedStyle(node);
    return [computed.containerType, computed.overflowX, computed.overflowY];
  });

  expect(style).toEqual(['normal', 'visible', 'visible']);
});

test('Edge: resources stay inside their column at every width around the layout switch', async ({
  page,
}) => {
  await openSheet(page, 1440);
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({
          json: {
            data: {
              ...SHEET,
              data: {
                ...DATA,
                resources: {
                  [RECORD_ID]: {
                    name: 'Cinder Breath',
                    max: 1,
                    used: 0,
                    rechargeLong: 1,
                    position: 0,
                  },
                },
              },
            },
          },
        }),
  );
  await page.reload();
  const resources = page.getByRole('group', { name: 'Resources', exact: true });
  await expect(resources).toBeVisible();

  for (let width = 860; width <= 1000; width += 4) {
    await page.setViewportSize({ width, height: 900 });
    const spill = await resources.evaluate((group) => {
      const right = group.getBoundingClientRect().right;
      const cells = [...group.querySelectorAll('.lg-compose-record__cell')];
      return Math.max(...cells.map((cell) => cell.getBoundingClientRect().right - right));
    });
    expect(spill, `viewport ${width}`).toBeLessThanOrEqual(1);
  }
});

test('Happy path: Edit sheet keeps to hit on the line of the fields beside it', async ({
  page,
}) => {
  await openSheet(page, 1440);
  await page.getByRole('button', { name: 'Edit sheet', exact: true }).click();

  const line = page
    .getByRole('group', { name: 'Actions', exact: true })
    .locator('.lg-compose-record__form-line')
    .nth(1);
  const tops = await line
    .locator('.lg-compose-record__cell')
    .evaluateAll((cells) => cells.map((cell) => Math.round(cell.getBoundingClientRect().top)));
  expect(tops).toHaveLength(5);
  expect(new Set(tops).size).toBe(1);
});

for (const width of [390, 1440]) {
  test(`Happy path: the generation review draws the creature layout at ${width}px`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    await mockApi(page);
    await page.goto(`/generate/${TEMPLATE_ID}?kind=enemy`);
    await page.getByLabel('Describe your enemy').fill('A drake that sheds ash');
    await page.getByRole('button', { name: 'Generate' }).click();
    await expect(page.getByRole('heading', { name: 'Review your enemy' })).toBeVisible();

    const actions = page.getByRole('group', { name: 'Actions', exact: true });
    await expect(actions.getByRole('combobox', { name: /Save ability/ })).toHaveValue(
      /\.saveStrength$/,
    );
    await expect(actions.getByText('STR DC 15')).toBeVisible();
    await expect(page.getByText('Hit points and Hit Dice setup')).toBeVisible();
    expect(await overflow(page)).toBeLessThanOrEqual(0);
  });
}
