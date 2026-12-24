import { expect, test } from '@playwright/test';
import type { Page } from '@playwright/test';
import { seedSession } from './auth_seed';
import { FIFTH_SHEET, FIFTH_SHEET_ID, FIFTH_TEMPLATE } from './fifth_play';

test.use({ serviceWorkers: 'block' });

const LONG_NAME = 'Seraphina Nightbreeze of the Ashen Vale the Eternal Watcher of Gates';
const OTHER_ID = '01a14236-21c9-7546-945e-40c46d1fcd91';
const CAMPAIGN_ID = '0190c5a0-0000-7000-8000-00000000c001';
const TIMESTAMP = '2026-12-01T00:00:00Z';

function ownedSheet(id: string, name: string, summary?: string) {
  return {
    id,
    template_id: FIFTH_TEMPLATE.id,
    kind: 'character',
    name,
    data: {},
    ...(summary === undefined ? {} : { summary }),
    created_at: TIMESTAMP,
    updated_at: TIMESTAMP,
  };
}

async function routeTrail(page: Page, owned: unknown[]) {
  await seedSession(page);
  await page.route('**/v1/**', (route) => {
    const url = new URL(route.request().url());
    const pathname = url.pathname.replace('/v1', '');
    const ok = (data: unknown) => route.fulfill({ json: { data } });
    if (pathname === '/auth/me') {
      return ok({
        id: '0190c5a0-0000-7000-8000-00000000c004',
        email: 'mara@example.test',
        username: 'mara',
        email_verified: true,
        created_at: TIMESTAMP,
      });
    }
    if (pathname === '/templates') return ok([FIFTH_TEMPLATE]);
    if (pathname === `/templates/${FIFTH_TEMPLATE.id}`) return ok(FIFTH_TEMPLATE);
    if (pathname === '/sheets/owned') {
      return ok(url.searchParams.get('kind') === 'character' ? owned : []);
    }
    if (pathname === `/sheets/${FIFTH_SHEET_ID}`) return ok(FIFTH_SHEET);
    if (pathname === '/campaigns') {
      return ok([
        {
          id: CAMPAIGN_ID,
          name: 'The Sunken Keep',
          scope_name: '5E Character',
          template_id: FIFTH_TEMPLATE.id,
          version: 1,
          viewer_role: 'gm',
          viewer_owner: true,
          updated_at: TIMESTAMP,
        },
      ]);
    }
    return route.fallback();
  });
}

async function openSheet(page: Page, width: number, owned: unknown[]) {
  await page.setViewportSize({ width, height: 800 });
  await routeTrail(page, owned);
  await page.goto(`/sheets/${FIFTH_SHEET_ID}`);
  await expect(page.getByTestId('sheet-play')).toBeVisible();
}

function chevron(page: Page) {
  return page.getByRole('button', { name: 'Switch sheet' });
}

test.describe('trail switcher: change sheet from the sheet level', () => {
  test('Happy path: the chevron lists own sheets, typing narrows them and Enter opens the chosen one', async ({
    page,
  }) => {
    await openSheet(page, 1280, [
      ownedSheet(FIFTH_SHEET_ID, 'Brenna', 'Half-elf ranger, level 5'),
      ownedSheet(OTHER_ID, 'Old Harrow', 'Human fighter 3'),
    ]);

    await chevron(page).click();
    const search = page.getByRole('combobox', { name: 'Search sheets' });
    await expect(search).toBeFocused();
    await expect(page.getByRole('option', { name: /Old Harrow/ })).toBeVisible();

    await search.fill('harrow');
    await expect(page.getByRole('option')).toHaveCount(1);
    await page.keyboard.press('Enter');

    await expect(page).toHaveURL(new RegExp(`/sheets/${OTHER_ID}$`));
  });

  test('Edge: Escape closes the panel and focus returns to the chevron', async ({ page }) => {
    await openSheet(page, 1280, [
      ownedSheet(FIFTH_SHEET_ID, 'Brenna'),
      ownedSheet(OTHER_ID, 'Old Harrow'),
    ]);

    await chevron(page).click();
    await expect(page.getByRole('combobox', { name: 'Search sheets' })).toBeFocused();
    await page.keyboard.press('Escape');

    await expect(page.getByRole('combobox', { name: 'Search sheets' })).toHaveCount(0);
    await expect(chevron(page)).toBeFocused();
  });

  test('Edge: at 640 px a long name and a 60-row list keep the panel inside the viewport and scrolling', async ({
    page,
  }) => {
    const many = Array.from({ length: 60 }, (_, index) =>
      ownedSheet(`00000000-0000-7000-8000-${String(index).padStart(12, '0')}`, `Hero ${index}`),
    );
    await openSheet(page, 640, [ownedSheet(FIFTH_SHEET_ID, LONG_NAME), ...many]);

    await chevron(page).click();
    const list = page.getByRole('listbox', { name: 'Your sheets' });
    await expect(page.getByRole('option')).toHaveCount(61);

    const panel = await page.locator('.lg-switcher').boundingBox();
    expect(panel).not.toBeNull();
    expect(panel?.x ?? -1).toBeGreaterThanOrEqual(0);
    expect((panel?.x ?? 0) + (panel?.width ?? 0)).toBeLessThanOrEqual(640);
    expect((panel?.y ?? 0) + (panel?.height ?? 0)).toBeLessThanOrEqual(800);

    const scrolls = await list.evaluate((node) => node.scrollHeight > node.clientHeight);
    expect(scrolls).toBe(true);

    await page.keyboard.press('ArrowUp');
    await expect(page.locator('.lg-switcher__option--active')).toHaveText('Hero 59');
    await expect(page.getByRole('option', { name: 'Hero 59' })).toBeInViewport({ ratio: 0.95 });
  });

  test('Edge: a lone sheet hides the chevron once the list is known, and focus moves to the sheet title', async ({
    page,
  }) => {
    await openSheet(page, 1280, [ownedSheet(FIFTH_SHEET_ID, 'Brenna')]);
    await chevron(page).click();
    await expect(page.getByRole('option')).toHaveCount(1);
    await page.keyboard.press('Escape');

    await expect(chevron(page)).toHaveCount(0);
    await expect(page.locator('h1.lg-trail__title')).toBeFocused();
  });
});
