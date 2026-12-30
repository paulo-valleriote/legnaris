import { defineConfig, devices } from '@playwright/test';

const port = process.env.CAPTURE_PORT ?? '4273';
const origin = `http://localhost:${port}`;
const dist = process.env.CAPTURE_DIST ?? 'dist';

export default defineConfig({
  testDir: './e2e/capture',
  testMatch: '**/*.capture.ts',
  outputDir: `./test-results/capture-${port}`,
  fullyParallel: true,
  timeout: 120_000,
  reporter: 'line',
  use: { baseURL: origin, actionTimeout: 10_000, serviceWorkers: 'block' },
  projects: [
    {
      name: 'phone',
      use: {
        ...devices['Desktop Chrome'],
        viewport: { width: 390, height: 844 },
        deviceScaleFactor: 2,
        isMobile: true,
        hasTouch: true,
        launchOptions: { args: ['--force-device-scale-factor=2'] },
      },
    },
    {
      name: 'desktop',
      use: { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 800 } },
    },
  ],
  webServer: {
    command: `npx --no-install vite build --emptyOutDir --outDir '${dist}' && npx --no-install vite preview --outDir '${dist}' --port ${port} --strictPort`,
    cwd: process.env.CAPTURE_APP ?? '.',
    url: origin,
    reuseExistingServer: false,
    timeout: 120_000,
    env: { VITE_API_BASE_URL: origin },
  },
});
