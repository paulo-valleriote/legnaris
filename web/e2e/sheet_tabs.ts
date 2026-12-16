import type { Locator, Page } from '@playwright/test';

export async function openSheetTab(page: Page, name: string): Promise<void> {
  await page.getByRole('tab', { name: new RegExp(`^${name}`) }).click();
}

export async function revealInTabs(page: Page, target: Locator): Promise<void> {
  const tabs = page.getByRole('tab');
  const total = await tabs.count();
  for (let index = 0; index < total; index += 1) {
    if ((await target.count()) > 0) {
      return;
    }
    await tabs.nth(index).click();
  }
}
