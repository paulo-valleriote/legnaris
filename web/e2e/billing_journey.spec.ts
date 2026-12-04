import { expect, test } from '@playwright/test';
import type { Page, Route } from '@playwright/test';
import { seedSession } from './auth_seed';

test.use({ serviceWorkers: 'block' });

const CHECKOUT_URL = 'https://checkout.example.test/paid';
const PORTAL_URL = 'https://portal.example.test/manage';

const FREE_PLAN = {
  plan: 'free',
  sheets: { character: { used: 0, limit: 1 } },
  llm_consent_at: null,
  llm_consent_version: null,
  subscription_status: null,
  payment_issue: false,
  refund_eligible: false,
  refund_state: null,
};

const PAID_PLAN = {
  ...FREE_PLAN,
  plan: 'paid',
  sheets: { character: { used: 0, limit: 10 } },
  subscription_status: 'active',
  current_period_end: '2026-12-16T00:00:00Z',
  cancel_at_period_end: false,
};

async function apiRoute(
  page: Page,
  pattern: string,
  handler: (route: Route) => Promise<void> | void,
): Promise<void> {
  await page.route(pattern, (route) =>
    route.request().resourceType() === 'document' ? route.fallback() : handler(route),
  );
}

test.describe('the billing journey', () => {
  test('a free account starts the checkout and lands on the provider page', async ({ page }) => {
    await seedSession(page);
    let checkoutCalled = false;

    await apiRoute(page, '**/me/plan', (route) => route.fulfill({ json: { data: FREE_PLAN } }));
    await apiRoute(page, '**/billing/checkout', (route) => {
      checkoutCalled = true;
      return route.fulfill({
        json: { data: { url: CHECKOUT_URL, expires_at: '2026-12-02T12:10:00Z' } },
      });
    });
    await page.route(`${CHECKOUT_URL}`, (route) =>
      route.fulfill({
        status: 200,
        headers: { 'content-type': 'text/html' },
        body: '<!doctype html><title>Provider</title><p>Secure payment page</p>',
      }),
    );

    await page.goto('/plans');
    await expect(page.getByRole('heading', { name: 'Plans and billing' })).toBeVisible();

    await page.getByRole('button', { name: /Subscribe for/ }).click();

    await expect(page).toHaveURL(CHECKOUT_URL);
    await expect(page.getByText('Secure payment page')).toBeVisible();
    expect(checkoutCalled).toBe(true);
  });

  test('a paid account opens the provider portal', async ({ page }) => {
    await seedSession(page);
    let portalCalled = false;

    await apiRoute(page, '**/me/plan', (route) => route.fulfill({ json: { data: PAID_PLAN } }));
    await apiRoute(page, '**/billing/portal', (route) => {
      portalCalled = true;
      return route.fulfill({
        json: { data: { url: PORTAL_URL, expires_at: '2026-12-02T12:10:00Z' } },
      });
    });
    await page.route(PORTAL_URL, (route) =>
      route.fulfill({
        status: 200,
        headers: { 'content-type': 'text/html' },
        body: '<!doctype html><title>Portal</title><p>Manage your subscription</p>',
      }),
    );

    await page.goto('/plans');
    await page.getByRole('button', { name: 'Manage subscription' }).click();

    await expect.poll(() => portalCalled).toBe(true);
    await expect(page).toHaveURL(PORTAL_URL);
    await expect(page.getByText('Manage your subscription')).toBeVisible();
  });

  test('a paid account asks for a refund and the plans page shows it in progress', async ({
    page,
  }) => {
    await seedSession(page);
    let refundCalled = 0;
    const plans = [
      { ...PAID_PLAN, refund_eligible: true },
      { ...PAID_PLAN, refund_eligible: false, refund_state: 'requested' },
    ];

    await apiRoute(page, '**/me/plan', (route) =>
      route.fulfill({ json: { data: plans[Math.min(refundCalled, 1)] } }),
    );
    await apiRoute(page, '**/billing/refund', (route) => {
      refundCalled += 1;
      return route.fulfill({ status: 202, json: { data: { status: 'requested' } } });
    });

    await page.goto('/plans');
    await page.getByRole('button', { name: 'Request a refund' }).click();
    await expect(page.getByRole('dialog')).toBeVisible();
    await page.getByRole('button', { name: 'Yes, request the refund' }).click();

    await expect.poll(() => refundCalled).toBe(1);
    await expect(
      page.getByText('Your refund is in progress. Your paid plan ends once it completes.'),
    ).toBeVisible();
  });
});
