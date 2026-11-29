import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import { message } from '../src/l10n/strings';
import { seedSession } from './auth_seed';

test.use({ serviceWorkers: 'block' });

const TEMPLATE_ID = 'fantasy_v1';
const SHEET_ID = '01a14236-21c9-7546-945e-40c46d1fcd1d';

const CATALOG = [
  {
    id: TEMPLATE_ID,
    name: 'Fantasy',
    default: true,
    kinds: ['character', 'npc', 'enemy'],
    fields: {},
  },
];

const SHEET = {
  id: SHEET_ID,
  template_id: TEMPLATE_ID,
  name: 'Aragorn',
  data: {},
  created_at: '2026-10-01T21:38:54.635Z',
  updated_at: '2026-10-02T09:00:00.000Z',
};

function criticalViolations(results: Awaited<ReturnType<AxeBuilder['analyze']>>) {
  return results.violations.filter((violation) => violation.impact === 'critical');
}

test.describe('auth surface, signed-in shell and own-sheet accessibility', () => {
  test('the landing has no critical violations, names its landmarks and leads to the auth paths', async ({
    page,
  }) => {
    await page.route('**/auth/refresh', (route) =>
      route.fulfill({
        status: 401,
        json: { error: { code: 'UNAUTHORIZED', message: 'no cookie' } },
      }),
    );
    await page.goto('/');

    await expect(
      page.getByRole('heading', { level: 1, name: message('landing.heroTitle') }),
    ).toBeVisible();
    await expect(page.getByRole('main')).toBeVisible();
    await expect(page.getByRole('link', { name: message('landing.create') }).first()).toBeVisible();
    await expect(page.getByRole('link', { name: message('landing.tryDemo') })).toHaveAttribute(
      'href',
      '/demo',
    );
    await expect(page.getByTestId('landing-demo-sheet')).toHaveCount(0);

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);

    await page
      .getByRole('link', { name: message('landing.create') })
      .first()
      .click();
    await expect(page).toHaveURL(/\/sign-up\?start=fifth$/);
    await expect(page.getByRole('textbox', { name: 'Username' })).toBeVisible();
  });

  test('the live sheet has its own public page away from the landing', async ({ page }) => {
    await page.route('**/auth/refresh', (route) =>
      route.fulfill({
        status: 401,
        json: { error: { code: 'UNAUTHORIZED', message: 'no cookie' } },
      }),
    );
    await page.goto('/demo');

    await expect(
      page.getByRole('heading', { level: 1, name: message('demo.title') }),
    ).toBeVisible();
    await expect(page.getByTestId('landing-demo-sheet')).toBeVisible();
    await expect(page.getByRole('link', { name: message('demo.backHome') })).toHaveAttribute(
      'href',
      '/',
    );

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
  });

  test('the auth surface has no critical violations and names its controls', async ({ page }) => {
    await page.route('**/auth/refresh', (route) =>
      route.fulfill({
        status: 401,
        json: { error: { code: 'UNAUTHORIZED', message: 'no cookie' } },
      }),
    );
    await page.goto('/sign-in');

    await expect(page.getByRole('heading', { name: 'Sign in to your sheets' })).toBeVisible();
    await expect(page.getByRole('textbox', { name: 'Email' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
  });

  test('the four auth screens keep every landmark rule satisfied', async ({ page }) => {
    await page.route('**/auth/refresh', (route) =>
      route.fulfill({
        status: 401,
        json: { error: { code: 'UNAUTHORIZED', message: 'no cookie' } },
      }),
    );

    for (const path of [
      '/sign-in',
      '/sign-up',
      '/forgot-password',
      '/reset-password?email=a%40b.test',
    ]) {
      await page.goto(path);
      await expect(page.getByRole('main')).toBeVisible();
      await expect(page.getByRole('banner')).toBeVisible();

      const results = await new AxeBuilder({ page })
        .withRules(['region', 'landmark-one-main', 'landmark-unique'])
        .analyze();
      expect(
        results.violations.map((violation) => violation.id),
        path,
      ).toEqual([]);
    }
  });

  test('the signed-in shell has no critical violations and names the session controls', async ({
    page,
  }) => {
    await seedSession(page);
    await page.route('**/templates', (route) => route.fulfill({ json: { data: CATALOG } }));
    await page.goto('/');

    await expect(page.getByRole('navigation', { name: 'Primary' })).toBeVisible();
    await expect(page.getByRole('link', { name: 'Your sheet' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Sign out' })).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
  });

  test('the own-sheet surface has no critical violations and names its controls', async ({
    page,
  }) => {
    await seedSession(page);
    await page.route('**/sheets', (route) => route.fulfill({ json: { data: SHEET } }));
    await page.goto('/your-sheet');

    await expect(page.getByRole('heading', { name: 'Your character sheet' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Open sheet' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Delete sheet' })).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
  });

  test('the code step renders the code surface, names the address and the lifetime, and completes', async ({
    page,
  }) => {
    await page.route('**/auth/refresh', (route) =>
      route.fulfill({
        status: 401,
        json: { error: { code: 'UNAUTHORIZED', message: 'no cookie' } },
      }),
    );
    await page.route('**/auth/login', (route) =>
      route.fulfill({
        status: 202,
        json: {
          data: { challenge_id: 'challenge-1', expires_in: 600, resend_after: 60 },
        },
      }),
    );
    await page.route('**/auth/challenge/verify', (route) =>
      route.fulfill({
        status: 200,
        json: { data: { access_token: 'e2e-access-token', token_type: 'Bearer', expires_in: 900 } },
      }),
    );
    await page.route('**/templates', (route) => route.fulfill({ json: { data: CATALOG } }));

    await page.goto('/sign-in');

    await page.getByLabel('Email').fill('a@b.test');
    await page.getByLabel('Password').fill('secret');
    await page.getByRole('button', { name: 'Sign in' }).click();

    const code = page.getByLabel('6-digit code');
    await expect(code).toBeVisible();
    await expect(code).toBeFocused();
    await expect(page.getByText('We sent a 6-digit code to a@b.test.')).toBeVisible();
    await expect(page.getByText('It expires in 10 minutes.')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Resend code' })).toBeVisible();
    await expect(page.getByText('Resend in 60s')).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);

    await code.fill('042917');
    await page.getByRole('button', { name: 'Verify' }).click();

    await expect(page.getByTestId('catalog')).toBeVisible();
  });
});
