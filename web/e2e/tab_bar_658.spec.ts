import { expect, test, type Page } from '@playwright/test';
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { createElement } from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { TabBar, TabPanel, type TabBarTab } from '../src/ui/tab_bar';

test.use({ serviceWorkers: 'block' });

const TABS: TabBarTab[] = [
  { id: 'overview', label: 'Overview' },
  { id: 'actions', label: 'Actions', count: 2, countLabel: 'Checks, 2 recalculated' },
  { id: 'magic', label: 'Magic' },
];

function read(file: string): string {
  return readFileSync(path.resolve(process.cwd(), 'src', file), 'utf8');
}

function demoMarkup(): string {
  const bar = renderToStaticMarkup(
    createElement(TabBar, {
      label: 'Sheet sections',
      tabs: TABS,
      activeId: 'overview',
      idPrefix: 'sheet',
      onSelect: () => undefined,
    }),
  );
  const panels = TABS.map((tab) =>
    renderToStaticMarkup(
      TabPanel({
        idPrefix: 'sheet',
        tabId: tab.id,
        active: tab.id === 'overview',
        children: createElement('p', null, `${tab.label} content`),
      }),
    ),
  ).join('');
  return `${bar}${panels}`;
}

async function openDemo(page: Page, width: number) {
  const css = ['theme/tokens.css', 'theme/base.css', 'ui/ui.css'].map(read).join('\n');
  await page.setViewportSize({ width, height: 800 });
  await page.setContent(
    `<!doctype html><html lang="en"><head><meta charset="utf-8"><style>${css}</style></head><body><main class="lg-tab-demo">${demoMarkup()}</main></body></html>`,
  );
}

for (const width of [320, 390, 1280]) {
  test(`at ${width} px the tab bar shows one panel, a count point, and full-size touch targets (LGN-658)`, async ({
    page,
  }) => {
    await openDemo(page, width);

    const tablist = page.getByRole('tablist', { name: 'Sheet sections' });
    await expect(tablist).toBeVisible();
    await expect(page.getByRole('tab')).toHaveCount(3);
    await expect(page.getByRole('tab', { name: 'Overview' })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    await expect(page.getByRole('tab', { name: /^Actions/ })).toContainText('2');
    await expect(page.getByRole('tabpanel', { name: 'Overview' })).toBeVisible();
    await expect(page.locator('#sheet-panel-actions')).toBeHidden();

    const sizes = await page.evaluate(() => {
      const control = getComputedStyle(document.documentElement).getPropertyValue(
        '--lg-size-control',
      );
      const tabs = Array.from(document.querySelectorAll<HTMLElement>('[role="tab"]'));
      return {
        control: parseFloat(control),
        heights: tabs.map((tab) => tab.getBoundingClientRect().height),
        overflow: document.documentElement.scrollWidth - window.innerWidth,
      };
    });
    for (const height of sizes.heights) {
      expect(height).toBeGreaterThanOrEqual(sizes.control);
    }
    expect(sizes.overflow).toBeLessThanOrEqual(0);
  });

  test(`at ${width} px the tab bar has no transition under reduced motion (LGN-658)`, async ({
    page,
  }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' });
    await openDemo(page, width);

    const durations = await page
      .locator('[role="tab"]')
      .evaluateAll((tabs) => tabs.map((tab) => getComputedStyle(tab).transitionDuration));
    for (const duration of durations) {
      expect(parseFloat(duration)).toBeLessThanOrEqual(0.001);
    }
  });
}
