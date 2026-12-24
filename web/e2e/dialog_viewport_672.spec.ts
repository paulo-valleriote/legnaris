import { expect, test } from '@playwright/test';
import type { Locator, Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_TEMPLATE, FIFTH_TEMPLATE_ID } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const CONCEPT = 'A wandering ranger of the north';

function plan(overrides: Record<string, unknown>) {
  return {
    plan: 'paid',
    sheets: { character: { used: 0, limit: 10 } },
    llm_consent_required: true,
    active_generation_id: null,
    ...overrides,
  };
}

async function openGenerate(page: Page, planOverrides: Record<string, unknown>) {
  let generations = 0;
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/me/plan', (route) => route.fulfill({ json: { data: plan(planOverrides) } }));
  await page.route('**/generations', (route) => {
    if (route.request().method() === 'POST') generations += 1;
    return route.fulfill({ status: 202, json: { data: { id: 'gen-1' } } });
  });
  await page.goto(`/generate/${FIFTH_TEMPLATE_ID}?kind=character`);
  await page.getByLabel('Describe your character').fill(CONCEPT);
  return () => generations;
}

async function box(locator: Locator) {
  const rect = await locator.boundingBox();
  if (rect === null) throw new Error('no box');
  return { top: rect.y, bottom: rect.y + rect.height, left: rect.x, right: rect.x + rect.width };
}

async function expectInside(locator: Locator, width: number, height: number) {
  const rect = await box(locator);
  expect(rect.top).toBeGreaterThanOrEqual(0);
  expect(rect.left).toBeGreaterThanOrEqual(0);
  expect(rect.bottom).toBeLessThanOrEqual(height);
  expect(rect.right).toBeLessThanOrEqual(width);
}

async function scrimDoesNotScroll(page: Page) {
  const overflow = await page
    .locator('.lg-dialog__scrim')
    .first()
    .evaluate((element) => {
      return element.scrollHeight - element.clientHeight;
    });
  expect(overflow).toBeLessThanOrEqual(1);
}

for (const [width, height] of [
  [390, 844],
  [320, 568],
  [844, 390],
]) {
  test(`at ${width}x${height} the consent dialog keeps title and actions in view and scrolls its body`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height });
    const generations = await openGenerate(page, {});
    await page.getByRole('button', { name: 'Generate' }).click();

    const dialog = page.getByRole('dialog').first();
    await expect(dialog).toBeVisible();
    const title = dialog.getByRole('heading').first();
    const notNow = dialog.getByRole('button', { name: 'Not now' });
    const accept = dialog.getByRole('button', { name: 'I agree' });
    await expectInside(title, width, height);
    await expectInside(notNow, width, height);
    await expectInside(accept, width, height);
    await scrimDoesNotScroll(page);

    await dialog.getByRole('button', { name: 'Show all details' }).click();
    const body = dialog.locator('.lg-dialog__body');
    const overflows = await body.evaluate((element) => element.scrollHeight > element.clientHeight);
    expect(overflows).toBe(true);
    await expect(body).toHaveAttribute('tabindex', '0');

    const before = await body.evaluate((element) => element.scrollTop);
    await body.hover();
    await page.mouse.wheel(0, 400);
    await expect.poll(() => body.evaluate((element) => element.scrollTop)).toBeGreaterThan(before);
    await expectInside(title, width, height);
    await expectInside(accept, width, height);

    const details = dialog.getByRole('button', { name: 'Read the privacy policy' });
    await dialog.locator('.lg-dialog__body').evaluate((element) => {
      element.scrollTop = 0;
    });
    await details.focus();
    await expect(details).toBeFocused();
    const bodyRect = await box(body);
    const detailsRect = await box(details);
    expect(detailsRect.top).toBeGreaterThanOrEqual(bodyRect.top - 1);
    expect(detailsRect.bottom).toBeLessThanOrEqual(bodyRect.bottom + 1);

    await page.keyboard.press('Tab');
    await expect(notNow).toBeFocused();
    await expectInside(notNow, width, height);
    expect(generations()).toBe(0);
  });
}

test('the nested privacy policy stays inside the viewport at 390x844', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await openGenerate(page, {});
  await page.getByRole('button', { name: 'Generate' }).click();
  const consent = page.getByRole('dialog').first();
  await consent.getByRole('button', { name: 'Read the privacy policy' }).click();

  const privacy = page.getByRole('dialog').last();
  await expect(privacy).toBeVisible();
  await expectInside(privacy.getByRole('button', { name: 'Close' }), 390, 844);
  await expectInside(privacy.getByRole('heading').first(), 390, 844);
  const scroll = privacy.getByTestId('privacy-dialog-body');
  await expect(scroll).toBeVisible();
  await scrimDoesNotScroll(page);
  const privacyBody = privacy.locator('.lg-dialog__body');
  const overflows = await privacyBody.evaluate(
    (element) => element.scrollHeight > element.clientHeight,
  );
  expect(overflows).toBe(true);
});

test('a short dialog on desktop is as tall as its content', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  const generations = await openGenerate(page, { plan: 'free', llm_consent_required: false });
  await page.getByRole('button', { name: 'Generate' }).click();
  const dialog = page.getByRole('dialog').first();
  await expect(dialog).toBeVisible();
  const body = dialog.locator('.lg-dialog__body');
  await expect(body).toBeAttached();
  await expect(body).not.toHaveAttribute('tabindex');
  const fit = await dialog.evaluate((panel) => {
    const body = panel.querySelector('.lg-dialog__body');
    const last = panel.lastElementChild;
    const style = getComputedStyle(panel);
    const bottomEdge = panel.getBoundingClientRect().bottom - parseFloat(style.borderBottomWidth);
    const lastBottom = last ? last.getBoundingClientRect().bottom : 0;
    return {
      gap: bottomEdge - lastBottom - parseFloat(style.paddingBottom),
      overflow: body ? body.scrollHeight - body.clientHeight : 0,
    };
  });
  expect(Math.abs(fit.gap)).toBeLessThanOrEqual(2);
  expect(fit.overflow).toBeLessThanOrEqual(1);
  expect(generations()).toBe(0);
});
