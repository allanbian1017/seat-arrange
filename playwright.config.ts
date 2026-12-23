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
  // Tests run against a fresh build, served the way the school's server would.
  // An existing server is never reused, because it could be serving an old build.
  webServer: {
    command: 'node build.ts --test && npx esbuild --servedir=.test-site --serve=127.0.0.1:4517 --log-level=warning',
    url,
    reuseExistingServer: false,
  },
});
