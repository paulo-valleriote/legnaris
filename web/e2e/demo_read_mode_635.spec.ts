import { expect, test, type Page } from '@playwright/test';

test.use({ serviceWorkers: 'block' });

async function openDemo(page: Page, width: number) {
  await page.setViewportSize({ width, height: 900 });
  await page.goto('/demo');
  await expect(page.locator('#sheet-edit-toggle')).toBeVisible();
}

const EDITABLE_IN_EDIT = [
  'identity.name',
  'identity.class',
  'combat.hp.current',
  'combat.hp.temp',
  'abilities.strength.score',
  'abilities.dexterity.score',
  'abilities.constitution.score',
  'abilities.intelligence.score',
  'abilities.wisdom.score',
  'abilities.charisma.score',
];

async function editablePaths(page: Page): Promise<string[]> {
  return page.evaluate(() =>
    Array.from(document.querySelectorAll<HTMLElement>('.lg-demo-sheet button.lg-inline-edit'))
      .map((el) => el.getAttribute('data-edit-path') ?? '')
      .sort(),
  );
}

for (const width of [320, 390, 1280]) {
  test(`at ${width} px the demo opens in read mode, Edit releases fields, and Done returns to read (LGN-635)`, async ({
    page,
  }) => {
    await openDemo(page, width);
    await page.evaluate(() => {
      (window as unknown as { __marker: number }).__marker = 1;
    });

    const toggle = page.locator('#sheet-edit-toggle');
    await expect(toggle).toHaveAttribute('aria-pressed', 'false');
    await expect(
      page.locator('.lg-demo-sheet span.lg-inline-edit--locked[data-edit-path="identity.name"]'),
    ).toHaveCount(1);
    await expect(
      page.locator(
        '.lg-demo-sheet span.lg-inline-edit--locked[data-edit-path="abilities.strength.score"]',
      ),
    ).toHaveCount(1);

    const readPaths = await editablePaths(page);
    expect(readPaths).toEqual(['combat.hp.current', 'combat.hp.temp']);

    await toggle.click();
    await expect(toggle).toHaveAttribute('aria-pressed', 'true');
    await expect(toggle).toHaveText('Done editing');
    expect(await editablePaths(page)).toEqual([...EDITABLE_IN_EDIT].sort());

    await toggle.click();
    await expect(toggle).toHaveAttribute('aria-pressed', 'false');
    await expect(toggle).toHaveText('Edit sheet');
    expect(await editablePaths(page)).toEqual(readPaths);

    const marker = await page.evaluate(() => (window as unknown as { __marker?: number }).__marker);
    expect(marker).toBe(1);
  });

  test(`at ${width} px the sign-up CTA is not the Edit sheet control (LGN-635)`, async ({
    page,
  }) => {
    await openDemo(page, width);
    const toggle = page.locator('#sheet-edit-toggle');
    const cta = page.getByTestId('demo-pending-cta');
    await expect(page.getByRole('link', { name: 'Start my sheet' }).first()).toBeVisible();
    await expect(page.getByRole('link', { name: 'Start my sheet' }).first()).not.toHaveAttribute(
      'aria-pressed',
    );
    await expect(toggle).not.toHaveText('Start my sheet');
    await toggle.click();
    await expect(toggle).toHaveText('Done editing');
    await expect(toggle).toHaveAttribute('aria-pressed', 'true');
    await expect(cta).toHaveCount(0);
  });
}
