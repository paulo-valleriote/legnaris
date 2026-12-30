import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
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

function luminance(color: string): number {
  const [r, g, b] = (color.match(/\d+/g) ?? []).slice(0, 3).map((value) => {
    const channel = Number(value) / 255;
    return channel <= 0.03928 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * (r ?? 0) + 0.7152 * (g ?? 0) + 0.0722 * (b ?? 0);
}

function contrast(foreground: string, background: string): number {
  const a = luminance(foreground);
  const b = luminance(background);
  const lighter = Math.max(a, b);
  const darker = Math.min(a, b);
  return (lighter + 0.05) / (darker + 0.05);
}

async function backLinkColors(page: Page) {
  const link = page.locator('.lg-auth__back', { hasText: 'Back to sign-in' });
  await expect(link).toBeVisible();
  return link.evaluate((element) => {
    const probe = (property: 'color' | 'backgroundColor', value: string) => {
      const node = document.createElement('span');
      node.style[property] = value;
      document.body.appendChild(node);
      const computed = getComputedStyle(node)[property];
      node.remove();
      return computed;
    };
    return {
      color: getComputedStyle(element).color,
      muted: probe('color', 'var(--lg-color-stage-text-muted)'),
      accent: probe('color', 'var(--lg-color-stage-accent)'),
      background: probe('backgroundColor', 'var(--lg-color-stage-band)'),
    };
  });
}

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

  test('the back link is quiet and still AA on the auth screens', async ({ page }) => {
    await page.route('**/auth/refresh', (route) =>
      route.fulfill({
        status: 401,
        json: { error: { code: 'UNAUTHORIZED', message: 'no cookie' } },
      }),
    );

    for (const path of ['/forgot-password', '/reset-password?email=a%40b.test']) {
      await page.goto(path);
      const colors = await backLinkColors(page);
      expect(colors.color, path).toBe(colors.muted);
      expect(colors.color, path).not.toBe(colors.accent);
      expect(contrast(colors.color, colors.background), path).toBeGreaterThanOrEqual(4.5);
    }
  });

  test('the forgot link follows the password field and precedes the submit', async ({ page }) => {
    await page.route('**/auth/refresh', (route) =>
      route.fulfill({
        status: 401,
        json: { error: { code: 'UNAUTHORIZED', message: 'no cookie' } },
      }),
    );
    await page.goto('/sign-in');

    const email = page.getByRole('textbox', { name: 'Email' });
    const password = page.getByLabel('Password', { exact: true });
    const reveal = page.getByRole('button', { name: 'Show password' });
    const forgot = page.getByRole('link', { name: 'Forgot password?' });
    const submit = page.getByRole('button', { name: 'Sign in' });

    const boxes = await Promise.all(
      [password, forgot, submit].map((element) => element.boundingBox()),
    );
    expect(boxes[1]!.y).toBeGreaterThan(boxes[0]!.y);
    expect(boxes[1]!.y).toBeLessThan(boxes[2]!.y);
    expect(Math.round(boxes[1]!.height)).toBeGreaterThanOrEqual(44);

    await email.focus();
    await page.keyboard.press('Tab');
    await expect(password).toBeFocused();
    await page.keyboard.press('Tab');
    await expect(reveal).toBeFocused();
    await page.keyboard.press('Tab');
    await expect(forgot).toBeFocused();
    await page.keyboard.press('Tab');
    await expect(submit).toBeFocused();
  });

  test('the signed-in shell has no critical violations and names the session controls', async ({
    page,
  }) => {
    await seedSession(page);
    await page.route('**/templates', (route) => route.fulfill({ json: { data: CATALOG } }));
    await page.goto('/');

    await expect(page.getByRole('navigation', { name: 'Primary' })).toBeVisible();
    await expect(page.getByRole('link', { name: 'Sheets' })).toBeVisible();
    await page.getByRole('button', { name: 'Account' }).click();
    await expect(page.getByRole('button', { name: 'Sign out' })).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
  });

  test('the own-sheet surface has no critical violations and names its controls', async ({
    page,
  }) => {
    await seedSession(page);
    await page.route(/\/sheets\/owned\?kind=/, (route) => {
      const kind = new URL(route.request().url()).searchParams.get('kind');
      route.fulfill({
        json: {
          data:
            kind === 'character'
              ? [SHEET, { ...SHEET, id: '01a14236-21c9-7546-945e-40c46d1fcd1e', name: 'Brenna' }]
              : [],
        },
      });
    });
    await page.goto('/sheets');

    await expect(page.getByRole('heading', { name: 'Sheets' })).toBeVisible();
    await expect(page.getByRole('region', { name: 'Characters' })).toBeVisible();
    await expect(page.getByRole('link', { name: 'Open sheet: Aragorn' })).toBeVisible();
    await expect(page.getByRole('button', { name: /^More actions for / }).first()).toBeVisible();

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);
  });

  test('every API call the app makes carries the /v1 prefix and the operational routes do not', async ({
    page,
  }) => {
    const calls: string[] = [];
    page.on('request', (request) => {
      const url = new URL(request.url());
      if (request.resourceType() === 'document') {
        return;
      }
      const path = url.pathname.replace(/^\/v1(?=\/)/, '');
      if (
        /^\/(auth|templates|sheets|campaigns|generations|me|billing|realtime|funnel|health)/.test(
          path,
        )
      ) {
        calls.push(url.pathname);
      }
    });

    await page.route('**/auth/refresh', (route) =>
      route.fulfill({
        status: 401,
        json: { error: { code: 'UNAUTHORIZED', message: 'no cookie' } },
      }),
    );
    await page.route('**/auth/login', (route) =>
      route.fulfill({
        json: { data: { access_token: 'e2e-access-token', token_type: 'Bearer', expires_in: 900 } },
      }),
    );
    await page.route('**/me/plan', (route) =>
      route.fulfill({
        json: {
          data: {
            plan: 'free',
            sheets: {
              character: { used: 0, limit: 3 },
              npc: { used: 0, limit: 3 },
              enemy: { used: 0, limit: 3 },
            },
          },
        },
      }),
    );
    await page.route('**/templates', (route) => route.fulfill({ json: { data: CATALOG } }));
    await page.route(/\/sheets\/owned\?kind=/, (route) => route.fulfill({ json: { data: [] } }));

    await page.goto('/sign-in');
    const templatesLoaded = page.waitForResponse(
      (response) =>
        new URL(response.url()).pathname === '/v1/sheets/owned' &&
        response.request().method() === 'GET',
      { timeout: 15_000 },
    );
    await page.getByLabel('Email').fill('a@b.test');
    await page.getByLabel('Password').fill('secret');
    await page.getByRole('button', { name: 'Sign in' }).click();
    await expect(page.getByTestId('sheets-screen')).toBeVisible();
    await templatesLoaded;

    const unversioned = calls.filter((path) => !path.startsWith('/v1/') && path !== '/health');
    expect(unversioned).toEqual([]);
    expect(calls.some((path) => path.startsWith('/v1/auth/login'))).toBe(true);
    expect(calls.some((path) => path.startsWith('/v1/sheets/owned'))).toBe(true);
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
    const codeBack = await backLinkColors(page);
    expect(codeBack.color).toBe(codeBack.muted);
    expect(contrast(codeBack.color, codeBack.background)).toBeGreaterThanOrEqual(4.5);

    const results = await new AxeBuilder({ page }).analyze();
    expect(criticalViolations(results)).toEqual([]);

    await code.fill('042917');
    await page.getByRole('button', { name: 'Verify' }).click();

    await expect(page.getByTestId('sheets-screen')).toBeVisible();

    const toast = page.getByRole('status').filter({ hasText: 'Email confirmed' });
    await expect(toast).toBeVisible();
    const toastResults = await new AxeBuilder({ page }).withRules(['aria-allowed-role']).analyze();
    expect(toastResults.violations).toEqual([]);
  });
});
