import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { test as base } from '@playwright/test';

const HOLD_MS = 900;

type Step = (name: string) => Promise<void>;

function slug(name: string): string {
  return name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '');
}

export const test = base.extend<{ step: Step }>({
  step: async ({ page, viewport, deviceScaleFactor }, provide, testInfo) => {
    const out = process.env.CAPTURE_OUT ?? testInfo.outputDir;
    const device = testInfo.project.name;
    const scale = deviceScaleFactor ?? 1;
    const { width, height } = viewport ?? { width: 1280, height: 800 };
    mkdirSync(out, { recursive: true });
    let count = 0;

    await provide(async (name) => {
      count += 1;
      if (count === 1) {
        await page.evaluate(() => document.fonts.ready);
        await page.waitForTimeout(HOLD_MS);
        await page.screencast.start({
          path: join(out, `${device}.webm`),
          size: { width: width * scale, height: height * scale },
          quality: 95,
        });
      }
      await page.waitForTimeout(HOLD_MS);
      const order = String(count).padStart(2, '0');
      await page.screenshot({ path: join(out, `${device}-${order}-${slug(name)}.png`) });
    });

    if (count > 0) {
      await page.screencast.stop();
    }
  },
});

export { expect } from '@playwright/test';
