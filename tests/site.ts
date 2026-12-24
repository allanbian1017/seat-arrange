/* Shared by the browser tests: the page under test, and short names for what teachers do on it. */
import { test as base, expect, type Page } from '@playwright/test';

export { expect };

/** Every test fails if the page throws, or contacts anything but its own address (spec constraint 9). */
export const test = base.extend<{ recorded: undefined; watched: undefined }>({
  /** Records which code runs on the page, if COVERAGE says where to; see scripts/coverage.ts. */
  recorded: [async ({ page }, use) => {
    const outputDir = process.env.COVERAGE;
    if (!outputDir) { await use(undefined); return; }
    await page.coverage.startJSCoverage({ resetOnNavigation: false });
    await use(undefined);
    const scripts = (await page.coverage.stopJSCoverage())
      .filter(({ url }) => /\/app\.js(\?|$)/.test(url)) // the Excel reader is not ours
      .map((script) => ({ ...script, url: 'http://site/app.js' })); // one test opens it from the folder
    if (!scripts.length) return;
    const { MCR } = await import('monocart-coverage-reports');
    await MCR({ outputDir, logging: 'error' }).add(scripts);
  }, { auto: true }],
  watched: [async ({ page, baseURL }, use) => {
    const problems: string[] = [];
    page.on('pageerror', (error) => problems.push(`Page error: ${error.message}`));
    page.on('request', (request) => {
      if (/^https?:/.test(request.url()) && !request.url().startsWith(`${baseURL}/`)) {
        problems.push(`Request to another address: ${request.url()}`);
      }
    });
    await use(undefined);
    expect(problems).toEqual([]);
  }, { auto: true }],
});

/** "1<tab>S1", "2<tab>S2", … as pasted from a spreadsheet. */
export const listOf = (count: number) =>
  Array.from({ length: count }, (_, i) => `${i + 1}\tS${i + 1}`).join('\n');

export async function pasteList(page: Page, text: string) {
  await page.locator('#edit-list').click();
  await page.locator('#list-text').fill(text);
  await page.locator('#list-save').click();
  await expect(page.locator('#list-dialog')).toBeHidden();
}

/** Opens the site with a class of this size, seated by number. */
export async function openSeated(page: Page, count: number) {
  await page.goto('/');
  await pasteList(page, listOf(count));
  await page.locator('#by-number').click();
}

/** Student numbers as drawn, one list per row from the top of the screen. Empty seats are ''. */
export async function room(page: Page) {
  const cols = Number(await page.locator('#cols').inputValue());
  const numbers = await page.locator('#grid [data-seat]').evaluateAll((seats) =>
    seats.map((seat) => seat.querySelector('.no')?.textContent ?? ''));
  return Array.from({ length: numbers.length / cols }, (_, r) => numbers.slice(r * cols, (r + 1) * cols));
}

/** A seat by its place on screen, counted from the top left, starting at 0. */
export async function seatAt(page: Page, row: number, col: number) {
  const cols = Number(await page.locator('#cols').inputValue());
  return page.locator('#grid [data-seat]').nth(row * cols + col);
}
