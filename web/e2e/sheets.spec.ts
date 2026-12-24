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
    await expect(page.getByRole('button', { name: 'New sheet' }).first()).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
  });

  test('the New sheet modal has no critical accessibility violations', async ({ page }) => {
    await page.goto('/sheets?new=1');

    await expect(page.getByRole('dialog', { name: 'New sheet' })).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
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
