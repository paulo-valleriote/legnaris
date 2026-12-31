import { seedSession } from '../auth_seed';
import { FIFTH_TEMPLATE, FIFTH_TEMPLATE_ID } from '../fifth_play';
import { expect, test } from './flow';

test('a paid player reads the AI consent before generating', async ({ page, step }) => {
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/me/plan', (route) =>
    route.fulfill({
      json: {
        data: {
          plan: 'paid',
          sheets: { character: { used: 0, limit: 10 } },
          llm_consent_required: true,
          active_generation_id: null,
        },
      },
    }),
  );
  await page.goto(`/generate/${FIFTH_TEMPLATE_ID}?kind=character`);
  await page.getByLabel('Describe your character').fill('A ranger from the northern road');
  await page.getByRole('button', { name: /^Generate/ }).click();

  const consent = page.getByRole('dialog', { name: /to an AI model\?$/ });
  await expect(consent).toBeVisible();
  await step('Read the summary');

  await consent.getByRole('button', { name: 'Show all details' }).click();
  await step('Open the details');

  await consent.getByRole('button', { name: 'Read the privacy policy' }).click();
  await expect(page.getByRole('dialog', { name: /Privacy policy/i })).toBeVisible();
  await step('Open the privacy policy');
});
