import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { seedSession } from './auth_seed';

test.use({ serviceWorkers: 'block' });

const CATALOG = [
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

const LICENSED = [
  {
    id: 'fifth_character_v1',
    name: '5E Character',
    license: 'cc-by-4.0',
    default: true,
    kinds: ['character', 'npc', 'enemy'],
    fields: {},
  },
];

test.describe('catalog accessibility', () => {
  test.beforeEach(async ({ page }) => {
    await seedSession(page);
    await page.route('**/templates/*', (route) => route.fulfill({ json: { data: DETAIL } }));
    await page.route('**/templates', (route) => route.fulfill({ json: { data: CATALOG } }));
  });

  test('the catalog has no critical accessibility violations', async ({ page }) => {
    await page.goto('/');

    await expect(page.getByRole('button', { name: /Dungeons & Dragons 5e/ })).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
  });

  test('a licensed row names its license and the slug, so the visible text matches its name', async ({
    page,
  }) => {
    await page.route('**/templates', (route) => route.fulfill({ json: { data: LICENSED } }));
    await page.goto('/');

    await expect(
      page.getByRole('button', { name: '5E Character, CC BY 4.0, fifth_character_v1' }),
    ).toBeVisible();

    const results = await new AxeBuilder({ page })
      .withRules(['label-content-name-mismatch'])
      .analyze();
    expect(results.violations).toEqual([]);
  });

  test('the creation surface has no critical accessibility violations', async ({ page }) => {
    await page.goto('/');

    await page.getByRole('button', { name: /Dungeons & Dragons 5e/ }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await expect(page.getByRole('textbox', { name: 'Sheet name' })).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
  });
});
