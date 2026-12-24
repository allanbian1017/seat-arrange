import { defineConfig, devices } from '@playwright/test';

/* WebKit is the engine of every browser on iPhones and iPads. */
const students = [
  { name: 'student-phone-webkit', use: devices['iPhone 15'] },
  { name: 'student-phone-chromium', use: devices['Pixel 7'] },
  { name: 'student-tablet-webkit', use: devices['iPad (gen 7)'] },
  { name: 'student-tablet-chromium', use: devices['Galaxy Tab S4'] },
  { name: 'student-computer-webkit', use: devices['Desktop Safari'] },
  { name: 'student-computer-chromium', use: devices['Desktop Chrome'] },
].map((project) => ({ ...project, testDir: 'tests/student' }));

export default defineConfig({
  globalSetup: './tests/setup.ts',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  reporter: 'list',
  timeout: 15_000,
  use: { ...devices['Desktop Chrome'], trace: 'retain-on-failure' },
  projects: [
    { name: 'page', testDir: 'tests/page' },
    { name: 'e2e', testDir: 'tests/e2e' },
    ...students,
  ],
});
