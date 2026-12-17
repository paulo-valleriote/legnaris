import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';

test.use({ serviceWorkers: 'block' });

const TEMPLATE_ID = 'eight_sections_v1';
const SHEET_ID = '01a14236-21c9-7546-945e-40c46d1fcd2e';
const SECTION_COUNT = 8;

const SECTION_NAMES = [
  'Character background and personal history',
  'Combat statistics and armour class details',
  'Spellcasting ability and slot management',
  'Equipment, carried items and encumbrance',
  'Proficiencies, languages and tool training',
  'Companions, allies and organisation records',
  'Campaign notes, goals and open questions',
  'Appearance, voice and roleplay reference',
];

const FIELDS = Object.fromEntries(
  SECTION_NAMES.map((label, index) => [
    `section${index + 1}`,
    {
      label,
      children: {
        [`value${index + 1}`]: {
          schema: { type: 'number', label: `Value ${index + 1}`, is_editable: true, default: 0 },
        },
      },
    },
  ]),
);

const DETAIL = {
  id: TEMPLATE_ID,
  name: 'Eight sections',
  default: true,
  kinds: ['character', 'npc', 'enemy'],
  fields: FIELDS,
};

const SHEET = {
  id: SHEET_ID,
  template_id: TEMPLATE_ID,
  name: 'Long tabs',
  data: {},
  created_at: '2026-10-01T21:38:54.635Z',
  updated_at: '2026-10-02T09:00:00.000Z',
};

const VIEWPORTS = [
  { name: '320', width: 320, height: 640 },
  { name: '390', width: 390, height: 844 },
  { name: '1280', width: 1280, height: 800 },
];

async function openSheet(page: Page, width: number, height: number) {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: DETAIL } }));
  await page.route('**/templates', (route) =>
    route.fulfill({
      json: {
        data: [
          {
            id: TEMPLATE_ID,
            name: 'Eight sections',
            default: true,
            kinds: ['character', 'npc', 'enemy'],
            fields: {},
          },
        ],
      },
    }),
  );
  await page.route('**/sheets/*', (route) =>
    route.request().resourceType() === 'document'
      ? route.fallback()
      : route.fulfill({ json: { data: SHEET } }),
  );
  await page.setViewportSize({ width, height });
  await page.goto(`/sheets/${SHEET_ID}`);
  await expect(page.getByTestId('sheet-name')).toHaveText('Long tabs');
}

for (const viewport of VIEWPORTS) {
  test.describe(`generic sheet tabs at ${viewport.name} px`, () => {
    test(`one tab per Section, all on one row, and no page overflow`, async ({ page }) => {
      await openSheet(page, viewport.width, viewport.height);

      const tabs = page.getByRole('tab');
      await expect(tabs).toHaveCount(SECTION_COUNT);
      const tops = await tabs.evaluateAll((elements) =>
        elements.map((element) => Math.round(element.getBoundingClientRect().top)),
      );
      expect(new Set(tops).size).toBe(1);

      const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth > window.innerWidth,
      );
      expect(overflow).toBe(false);
    });

    test(`only the active Section is in the page, and the last tab opens its Section`, async ({
      page,
    }) => {
      await openSheet(page, viewport.width, viewport.height);

      await expect(page.locator('[data-section-key]')).toHaveCount(1);
      await page.getByRole('tab').last().click();

      await expect(page.locator('[data-section-key]')).toHaveCount(1);
      await expect(page.locator('[data-section-key="section8"]')).toBeVisible();
      await expect(page.getByRole('tab').last()).toHaveAttribute('aria-selected', 'true');
    });

    test(`Arrange hides the tabs and Done or Cancel brings them back`, async ({ page }) => {
      await openSheet(page, viewport.width, viewport.height);
      await page.getByRole('tab').nth(2).click();

      await page.getByRole('button', { name: 'Arrange', exact: true }).click();
      await expect(page.getByRole('tab')).toHaveCount(0);
      await expect(page.locator('[data-section-key]')).toHaveCount(SECTION_COUNT);

      await page.getByRole('button', { name: 'Cancel', exact: true }).click();
      await expect(page.getByRole('tab')).toHaveCount(SECTION_COUNT);
      await expect(page.getByRole('tab').nth(2)).toHaveAttribute('aria-selected', 'true');
    });
  });
}

test('at 320 px the tab row scrolls sideways and marks the end of the overflow', async ({
  page,
}) => {
  await openSheet(page, 320, 640);

  const list = page.getByRole('tablist');
  const scrolls = await list.evaluate((element) => element.scrollWidth > element.clientWidth);
  expect(scrolls).toBe(true);
  await expect(list).toHaveAttribute('data-more', 'end');
});
