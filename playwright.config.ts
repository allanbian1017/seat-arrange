import { defineConfig, devices } from '@playwright/test';
import { filming } from './scripts/record.ts';

/* WebKit is the engine of every browser on iPhones and iPads. */
const students = [
  { name: 'student-phone-webkit', use: devices['iPhone 15'] },
  { name: 'student-phone-chromium', use: devices['Pixel 7'] },
  { name: 'student-tablet-webkit', use: devices['iPad (gen 7)'] },
  { name: 'student-tablet-chromium', use: devices['Galaxy Tab S4'] },
  { name: 'student-computer-webkit', use: devices['Desktop Safari'] },
  { name: 'student-computer-chromium', use: devices['Desktop Chrome'] },
].map((project) => ({ ...project, use: { ...project.use, contextOptions: filming(project.use.viewport) }, testDir: 'tests/student' }));

export default defineConfig({
  globalSetup: './tests/setup.ts',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  reporter: 'list',
  timeout: process.env.RECORD ? 60_000 : 15_000, // npm run record stops at each click to show it
  use: {
    ...devices['Desktop Chrome'],
    trace: 'retain-on-failure',
    contextOptions: filming(devices['Desktop Chrome'].viewport),
  },
  projects: [
    { name: 'page', testDir: 'tests/page' },
    { name: 'e2e', testDir: 'tests/e2e' },
    ...students,
  ],
});
