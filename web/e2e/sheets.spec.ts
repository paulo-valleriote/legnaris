import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { seedSession } from './auth_seed';

test.use({ serviceWorkers: 'block' });

const TEMPLATES = [
  {
    id: 'dnd5e',
    name: 'Dungeons & Dragons 5e',
    default: true,
    kinds: ['character', 'npc', 'enemy'],
    fields: {},
  },
  {
    id: 'pbta',
    name: 'Powered by the Apocalypse',
    default: false,
    kinds: ['character', 'npc', 'enemy'],
    fields: {},
  },
];

const DETAIL = {
  id: 'dnd5e',
  name: 'Dungeons & Dragons 5e',
  default: true,
  kinds: ['character', 'npc', 'enemy'],
  fields: {},
};

function criticalViolations(results: Awaited<ReturnType<AxeBuilder['analyze']>>) {
  return results.violations.filter((violation) => violation.impact === 'critical');
}

test.describe('sheets accessibility', () => {
  test.beforeEach(async ({ page }) => {
    await seedSession(page);
    await page.route('**/templates/*', (route) => route.fulfill({ json: { data: DETAIL } }));
    await page.route('**/templates', (route) => route.fulfill({ json: { data: TEMPLATES } }));
    await page.route(/\/sheets\/owned\?kind=/, (route) => route.fulfill({ json: { data: [] } }));
  });

  test('the Sheets home has no critical accessibility violations', async ({ page }) => {
    await page.goto('/sheets');

    await expect(page.getByRole('heading', { name: 'Sheets' })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Who are you playing?' })).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
  });

  test('the New sheet modal has no critical accessibility violations', async ({ page }) => {
    await page.goto('/sheets?new=1');

    await expect(page.getByRole('dialog', { name: 'New sheet' })).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
  });

  test('the dialog leaves room for the whole focus ring of its name field', async ({ page }) => {
    await page.goto('/sheets?new=1');
    const field = page.getByRole('dialog').getByRole('textbox', { name: 'Sheet name' });
    await field.focus();

    const room = await field.evaluate((input) => {
      const style = getComputedStyle(input);
      const ring = parseFloat(style.outlineWidth) + parseFloat(style.outlineOffset);
      const body = input.closest('.lg-dialog__body')!.getBoundingClientRect();
      const box = input.getBoundingClientRect();
      return { left: box.left - body.left - ring, right: body.right - box.right - ring };
    });

    const subpixel = -0.5;
    expect(room.left).toBeGreaterThan(subpixel);
    expect(room.right).toBeGreaterThan(subpixel);
  });

  test('the root redirects to Sheets and the old catalog path lands there too', async ({
    page,
  }) => {
    await page.goto('/');
    await expect(page).toHaveURL(/\/sheets$/);

    await page.goto('/catalog?q=dnd');
    await expect(page).toHaveURL(/\/sheets$/);
    await expect(page.getByRole('heading', { name: 'Sheets' })).toBeVisible();
  });
});

const LONG_NAME = 'Ysolde Ashgravemoonwhisper the Unbroken of the Eastern Marshes';

const OWNED: Record<string, Array<Record<string, unknown>>> = {
  character: [
    {
      id: 'c-1',
      template_id: 'dnd5e',
      kind: 'character',
      name: LONG_NAME,
      summary: 'Cleric 3',
      data: {},
      created_at: '2026-10-01T10:00:00Z',
      updated_at: '2026-10-05T10:00:00Z',
    },
    {
      id: 'c-2',
      template_id: 'fantasy_v1',
      kind: 'character',
      name: 'Caelen Thornwood',
      summary: '',
      data: {},
      created_at: '2026-10-01T10:00:00Z',
      updated_at: '2026-10-05T10:00:00Z',
    },
  ],
  npc: [
    {
      id: 'n-1',
      template_id: 'dnd5e',
      kind: 'npc',
      name: 'Mira Vossel',
      summary: 'CR 1/4',
      data: {},
      created_at: '2026-10-01T10:00:00Z',
      updated_at: '2026-10-05T10:00:00Z',
    },
  ],
};

test.describe('sheets grouped list', () => {
  test.beforeEach(async ({ page }) => {
    await seedSession(page);
    await page.route('**/templates/*', (route) => route.fulfill({ json: { data: DETAIL } }));
    await page.route('**/templates', (route) => route.fulfill({ json: { data: TEMPLATES } }));
    await page.route('**/templates/fantasy_v1', (route) =>
      route.fulfill({ status: 404, json: { error: { code: 'NOT_FOUND', message: 'missing' } } }),
    );
    await page.route(/\/sheets\/owned\?kind=/, (route) => {
      const kind = new URL(route.request().url()).searchParams.get('kind') ?? '';
      return route.fulfill({ json: { data: OWNED[kind] ?? [] } });
    });
    await page.route('**/me/plan', (route) =>
      route.fulfill({
        json: {
          data: {
            plan: 'free',
            sheets: {
              character: { used: 2, limit: 10 },
              npc: { used: 1, limit: 50 },
            },
            llm_consent_at: null,
            llm_consent_version: null,
          },
        },
      }),
    );
  });

  test('desktop: groups show the plan count, template and summary with no overflow', async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto('/sheets');

    const characters = page.getByRole('region', { name: 'Characters' });
    await expect(characters.getByText('2 of 10')).toBeVisible();
    await expect(page.getByRole('region', { name: 'NPCs' }).getByText('1 of 50')).toBeVisible();
    await expect(page.getByRole('region', { name: 'Enemies' })).toHaveCount(0);
    await expect(characters.getByRole('link', { name: 'Caelen Thornwood' })).toBeVisible();
    await expect(characters.getByText('fantasy_v1')).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
    ).toBe(true);
  });

  test('320 px: long names wrap and nothing overflows horizontally', async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 640 });
    await page.goto('/sheets');

    await expect(page.getByRole('link', { name: LONG_NAME })).toBeVisible();
    await expect(
      page.getByRole('region', { name: 'Characters' }).getByText('2 of 10'),
    ).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
    ).toBe(true);
  });
});

test.describe('new sheet Back navigation', () => {
  test('Back after creating a Blank sheet lands on the Sheets list without reopening the modal', async ({
    page,
  }) => {
    const SHEET_ID = '01a14236-21c9-7546-945e-40c46d1fcd1d';
    await seedSession(page);
    await page.route('**/templates/*', (route) => route.fulfill({ json: { data: DETAIL } }));
    await page.route('**/templates', (route) => route.fulfill({ json: { data: TEMPLATES } }));
    await page.route('**/sheets', (route) =>
      route.request().method() !== 'POST'
        ? route.fallback()
        : route.fulfill({
            status: 201,
            json: {
              data: {
                id: SHEET_ID,
                template_id: DETAIL.id,
                name: 'Aragorn',
                data: {},
                created_at: '2026-10-01T21:38:54.635Z',
                updated_at: '2026-10-01T21:38:54.635Z',
              },
            },
          }),
    );
    await page.route(`**/sheets/${SHEET_ID}`, (route) =>
      route.request().resourceType() === 'document'
        ? route.fallback()
        : route.fulfill({ status: 404, json: { error: { code: 'NOT_FOUND', message: 'gone' } } }),
    );
    await page.route(/\/sheets\/owned\?kind=/, (route) => route.fulfill({ json: { data: [] } }));

    await page.goto('/sheets');
    await page.getByRole('button', { name: 'change template' }).click();
    const dialog = page.getByRole('dialog', { name: 'New sheet' });
    await dialog.getByRole('textbox', { name: 'Sheet name' }).fill('Aragorn');
    await dialog.getByRole('button', { name: 'Create sheet' }).click();

    await expect(page).toHaveURL(new RegExp(`/sheets/${SHEET_ID}$`));
    await page.goBack();

    await expect(page).toHaveURL(/\/sheets$/);
    await expect(page.getByRole('dialog', { name: 'New sheet' })).toHaveCount(0);
  });
});
