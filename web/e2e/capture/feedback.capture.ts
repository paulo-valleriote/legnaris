import { seedSession } from '../auth_seed';
import { expect, test } from './flow';

test('a player sends feedback from the user menu', async ({ page, step }) => {
  let failing = true;
  await seedSession(page);
  await page.route('**/auth/me', (route) =>
    route.fulfill({
      json: {
        data: {
          id: '00000000-0000-7000-8000-000000000001',
          email: 'player@example.test',
          username: 'player',
          email_verified: true,
          created_at: '2026-12-01T00:00:00Z',
        },
      },
    }),
  );
  await page.route('**/me/plan', (route) =>
    route.fulfill({
      json: {
        data: {
          plan: 'free',
          sheets: {},
          llm_consent_at: null,
          llm_consent_version: null,
        },
      },
    }),
  );
  await page.route('**/v1/feedback', (route) =>
    failing
      ? route.fulfill({ status: 500, json: { error: { code: 'INTERNAL', message: 'x' } } })
      : route.fulfill({ status: 204 }),
  );

  await page.goto('/plans');
  await page.getByRole('button', { name: 'player' }).click();
  await step('Open the user menu');

  await page.getByRole('link', { name: 'Send feedback' }).click();
  await expect(page.getByRole('heading', { name: 'What’s on your mind?' })).toBeVisible();
  await step('Open feedback');

  await page.getByText('Idea', { exact: true }).click();
  await page.getByRole('textbox', { name: 'Your feedback' }).fill('A dark set of dice.');
  await step('Write an idea');

  await page.getByRole('button', { name: 'Send feedback' }).click();
  await expect(page.getByText(/Your text is still here/)).toBeVisible();
  await step('Sending fails');

  failing = false;
  await page.getByRole('button', { name: 'Send feedback' }).click();
  await expect(page.getByText('Feedback sent. Thank you.')).toBeVisible();
  await step('Sent');
});
