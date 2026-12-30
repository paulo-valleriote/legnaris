import { seedSession } from '../auth_seed';
import { expect, test } from './flow';

const TEMPLATE = {
  id: 'fifth_character_v1',
  name: 'Dungeons & Dragons 5e',
  default: true,
  kinds: ['character', 'npc', 'enemy'],
  fields: {},
};

const sheet = (id: string, kind: string, name: string, summary: string, day: string) => ({
  id,
  template_id: TEMPLATE.id,
  kind,
  name,
  summary,
  data: {},
  created_at: `2026-12-${day}T10:00:00Z`,
  updated_at: `2026-12-${day}T10:00:00Z`,
});

const OWNED: Record<string, ReturnType<typeof sheet>[]> = {
  character: [
    sheet('c-1', 'character', 'Ysolde Ashgrave', 'Cleric 3', '28'),
    sheet('c-2', 'character', 'Brannor Flint', 'Fighter 5', '21'),
    sheet('c-3', 'character', 'Nim Quickstep', 'Rogue 2', '14'),
  ],
  npc: [sheet('n-1', 'npc', 'Old Maren', 'Innkeeper', '19')],
  enemy: [sheet('e-1', 'enemy', 'Marsh Troll', 'Challenge 5', '11')],
};

test('a player lands on the Sheets home, empty and then with sheets', async ({ page, step }) => {
  let filled = false;
  const count = (kind: string) => (filled ? (OWNED[kind]?.length ?? 0) : 0);
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: TEMPLATE } }));
  await page.route('**/templates', (route) => route.fulfill({ json: { data: [TEMPLATE] } }));
  await page.route('**/me/plan', (route) =>
    route.fulfill({
      json: {
        data: {
          plan: 'free',
          sheets: {
            character: { used: count('character'), limit: 10 },
            npc: { used: count('npc'), limit: 50 },
            enemy: { used: count('enemy'), limit: 50 },
          },
          llm_consent_at: null,
          llm_consent_version: null,
        },
      },
    }),
  );
  await page.route(/\/sheets\/owned\?kind=/, (route) => {
    const kind = new URL(route.request().url()).searchParams.get('kind') ?? '';
    return route.fulfill({ json: { data: filled ? (OWNED[kind] ?? []) : [] } });
  });

  await page.goto('/sheets');
  await expect(page.getByRole('heading', { name: 'Sheets' })).toBeVisible();
  await page.waitForLoadState('networkidle');
  await step('Empty home');

  filled = true;
  await page.reload();
  await expect(page.getByRole('link', { name: 'Brannor Flint', exact: true })).toBeVisible();
  await page.waitForLoadState('networkidle');
  await step('Home with sheets');

  await page.getByRole('button', { name: 'More actions for Brannor Flint' }).click({
    timeout: 3000,
  });
  await step('Row menu');

  filled = false;
  await page.reload();
  await page.getByLabel('Sheet name').fill('Vex');
  await page.getByRole('button', { name: 'change template' }).click();
  await expect(page.getByRole('dialog', { name: 'New sheet' })).toBeVisible();
  await step('Change template from the empty home');
});
