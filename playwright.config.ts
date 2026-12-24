import { defineConfig, devices } from '@playwright/test';

const url = 'http://127.0.0.1:4517';

export default defineConfig({
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  reporter: 'list',
  timeout: 15_000,
  use: { ...devices['Desktop Chrome'], baseURL: url, trace: 'retain-on-failure' },
  projects: [
    { name: 'page', testDir: 'tests/page' },
    { name: 'e2e', testDir: 'tests/e2e' },
  ],
  // Tests run against a fresh build.
  // An existing server is never reused, because it could be serving an old build.
  webServer: {
    command: 'npx vite build --outDir ../.test-site --logLevel warn && npx vite preview --outDir ../.test-site --host 127.0.0.1 --port 4517 --strictPort',
    url,
    reuseExistingServer: false,
  },
});
