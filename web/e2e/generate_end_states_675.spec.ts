import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_TEMPLATE, FIFTH_TEMPLATE_ID } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const GENERATION_ID = 'gen-675';
const CONCEPT =
  'A calm human cleric who keeps the lamps of a mountain shrine and heals anyone who climbs up to ask.';

const VIEWPORTS = [
  { width: 390, height: 844 },
  { width: 1280, height: 800 },
];

interface Mock {
  readonly pending?: string | null;
  readonly generation?: Record<string, unknown>;
  readonly active?: string;
}

async function mockApi(page: Page, mock: Mock) {
  const pending = mock.pending ?? null;
  await seedSession(page);
  await page.route('**/templates/*', (route) => route.fulfill({ json: { data: FIFTH_TEMPLATE } }));
  await page.route('**/me/plan', (route) =>
    route.fulfill({
      json: {
        data: {
          plan: 'paid',
          sheets: { character: { used: 0, limit: 10 } },
          llm_consent_required: false,
          active_generation_id: mock.active ?? null,
          pending_generation_id: pending,
        },
      },
    }),
  );
  await page.route(`**/generations/${GENERATION_ID}`, (route) =>
    route.request().method() === 'DELETE'
      ? route.fulfill({ status: 204, body: '' })
      : route.fulfill({ json: { data: mock.generation ?? {} } }),
  );
  await page.route('**/generations', (route) =>
    route.request().method() === 'POST'
      ? route.fulfill({
          status: 409,
          json: { error: { code: 'GENERATION_IN_PROGRESS', message: 'busy' } },
        })
      : route.fallback(),
  );
}

function draft(overrides: Record<string, unknown> = {}) {
  return {
    id: GENERATION_ID,
    status: 'succeeded',
    kind: 'character',
    template_id: FIFTH_TEMPLATE_ID,
    concept: CONCEPT,
    values: {},
    finished_at: new Date(Date.now() - 3 * 60_000).toISOString(),
    ...overrides,
  };
}

async function expectNoOverflow(page: Page) {
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
  expect(overflow).toBeLessThanOrEqual(0);
}

for (const viewport of VIEWPORTS) {
  test.describe(`generation end states at ${viewport.width}px`, () => {
    test.beforeEach(async ({ page }) => {
      await page.setViewportSize(viewport);
    });

    test(`Happy path: the pending notice offers Discard and Review it without overflow at ${viewport.width}px`, async ({
      page,
    }) => {
      await mockApi(page, { pending: GENERATION_ID, generation: draft() });
      await page.goto(`/generate/${FIFTH_TEMPLATE_ID}?kind=character`);

      await expect(page.getByText('A generated character is ready')).toBeVisible();
      await expect(page.getByRole('button', { name: 'Review it' })).toBeInViewport();
      await expect(page.getByRole('button', { name: 'Discard' })).toBeVisible();
      await expectNoOverflow(page);
    });

    test(`Edge: the discard dialog keeps Keep it and Discard on screen at ${viewport.width}px`, async ({
      page,
    }) => {
      await mockApi(page, { pending: GENERATION_ID, generation: draft() });
      await page.goto(`/generate/${FIFTH_TEMPLATE_ID}?kind=character`);

      await page.getByRole('button', { name: 'Discard' }).click();
      const dialog = page.getByRole('dialog', { name: 'Discard this character?' });
      await expect(dialog).toBeVisible();
      await expect(dialog.getByRole('button', { name: 'Discard' })).toBeInViewport();
      await expect(dialog.getByRole('button', { name: 'Keep it' })).toBeInViewport();
      await expectNoOverflow(page);
    });

    test(`Edge: a very long concept with emoji keeps the pending notice inside the viewport at ${viewport.width}px`, async ({
      page,
    }) => {
      const longConcept = `${'\u{1F9D9}'.repeat(70)} ${'wanderer '.repeat(40)}`;
      await mockApi(page, { pending: GENERATION_ID, generation: draft({ concept: longConcept }) });
      await page.goto(`/generate/${FIFTH_TEMPLATE_ID}?kind=character`);

      await expect(page.getByRole('button', { name: 'Review it' })).toBeInViewport();
      await expectNoOverflow(page);
    });

    test(`Happy path: an already saved draft offers Open sheet at ${viewport.width}px`, async ({
      page,
    }) => {
      await mockApi(page, {
        active: GENERATION_ID,
        generation: draft({
          status: 'accepted',
          sheet_id: 'sheet-675',
          values: { identity: { name: 'Ysolde Ashgrave' } },
        }),
      });
      await page.goto(`/generate/${FIFTH_TEMPLATE_ID}?kind=character`);
      await page.getByLabel('Describe your character').fill(CONCEPT);
      await page.getByRole('button', { name: 'Generate' }).click();

      await expect(page.getByText('Ysolde Ashgrave is already in your sheets.')).toBeVisible();
      await expect(page.getByRole('link', { name: 'Open sheet' })).toBeInViewport();
      await expectNoOverflow(page);
    });

    test(`Error: a failed generation keeps the concept and offers Try again at ${viewport.width}px`, async ({
      page,
    }) => {
      await mockApi(page, {
        active: GENERATION_ID,
        generation: draft({ status: 'failed', error_code: 'invalid_output', values: undefined }),
      });
      await page.goto(`/generate/${FIFTH_TEMPLATE_ID}?kind=character`);
      await page.getByLabel('Describe your character').fill(CONCEPT);
      await page.getByRole('button', { name: 'Generate' }).click();

      await expect(page.getByText("We couldn't generate it")).toBeVisible();
      await expect(page.getByText('Your concept is kept')).toBeVisible();
      await expect(page.getByRole('button', { name: 'Try again' })).toBeInViewport();
      await expectNoOverflow(page);
    });
  });
}
