/* The page itself: what loads, how it looks at each size, and whether everyone can use it. */
import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { AxeBuilder } from '@axe-core/playwright';
import type { Page } from '@playwright/test';
import { languages } from '../../src/i18n.ts';
import { ADMIN, expect, listOf, openChart, openSeated, pasteList, signIn, test } from '../site.ts';

const site = fileURLToPath(new URL('../../.test-site/web/', import.meta.url));

test('first visit is in Chinese, 7 × 6, front at the bottom', { tag: '@smoke' }, async ({ page, teacher }) => {
  const errors: string[] = [];
  page.on('console', (m) => { if (m.type() === 'error') errors.push(m.text()); });
  await openChart(page, teacher);
  await expect(page).toHaveTitle('座位表');
  await expect(page.locator('html')).toHaveAttribute('lang', 'zh-Hant');
  await expect(page.locator('#cols')).toHaveValue('7');
  await expect(page.locator('#rows')).toHaveValue('6');
  await expect(page.locator('[data-seat]')).toHaveCount(42);
  const board = await page.locator('.board').boundingBox();
  const lastSeat = await page.locator('[data-seat]').last().boundingBox();
  expect(board!.y).toBeGreaterThan(lastSeat!.y + lastSeat!.height);
  expect(errors).toEqual([]);
});

test('switching to English changes all wording and is remembered', async ({ page, teacher }) => {
  await openChart(page, teacher);
  await page.locator('#language').click();
  await page.reload();
  await expect(page.locator('html')).toHaveAttribute('lang', 'en');
  await expect(page).toHaveTitle('Seating chart');
  const shown = await page.locator('[data-t]').evaluateAll((nodes) =>
    nodes.map((n) => [(n as HTMLElement).dataset.t!, n.textContent] as const));
  expect(shown.length).toBeGreaterThan(10);
  for (const [key, text] of shown) expect(text).toBe((languages.en as Record<string, unknown>)[key]);
});

test('the Excel reader is downloaded only when an Excel file is opened', async ({ page, teacher }) => {
  const scripts: string[] = [];
  page.on('request', (r) => { if (r.resourceType() === 'script') scripts.push(r.url()); });
  await openChart(page, teacher);
  await page.getByRole('button', { name: '試用範例班級' }).click();
  await page.locator('#by-number').click();
  await expect(page.locator('.seat.taken')).toHaveCount(38);
  expect(scripts.join()).not.toMatch(/xlsx|cpexcel/);
});

test('the build holds only the site', () => {
  const files = readdirSync(site, { recursive: true }).map((f) => String(f).replaceAll('\\', '/').replace(/-[\w-]{8}\./, '.')).sort();
  expect(files).toEqual([
    '_headers', '_redirects', 'assets', 'assets/api.css', 'assets/api.js', 'assets/cpexcel.full.js', 'assets/index.js',
    'assets/licenses-student.md', 'assets/licenses.md', 'assets/sign-in.js', 'assets/student.css', 'assets/student.js', 'assets/xlsx.js',
    'index.html', 'sign-in.html', 'student.html',
  ]);
});

test('the student page holds no code of the teacher\'s', () => {
  const read = (file: string) => readFileSync(`${site}${file}`, 'utf8');
  const usedBy = (html: string) => [...read(html).matchAll(/\/assets\/([^"]+)/g)].map((m) => m[1]!);
  const scriptsOf = (html: string) => usedBy(html).filter((f) => f.endsWith('.js')).map((f) => read(`assets/${f}`)).join('\n');
  expect(usedBy('student.html')).toHaveLength(2); // one script, one style sheet
  const student = scriptsOf('student.html');
  const others = scriptsOf('index.html') + scriptsOf('sign-in.html');
  expect(student).not.toContain('import(');
  for (const address of ['/charts', '/teachers', '/me', '/auth/']) {
    expect(others).toContain(address); // so that this test notices when an address changes
    expect(student).not.toContain(address);
  }
});

test.describe('accessibility', () => {
  const check = async (page: Page) => {
    // This rule misreads seats: number and name are separate lines, which it joins as "1S1" and then
    // cannot find in the label "… 1 S1".
    const { violations } = await new AxeBuilder({ page }).disableRules('label-content-name-mismatch').analyze();
    expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`)).toEqual([]);
  };
  test('empty page', async ({ page, teacher }) => { await openChart(page, teacher); await check(page); });
  test('seated class', async ({ page, teacher }) => { await openSeated(page, teacher, 20); await check(page); });
  test('sign-in page', async ({ page }) => { await page.goto('/sign-in'); await check(page); });
  test('list of charts, and the admin page', async ({ page, teacher }) => {
    await openChart(page, teacher);
    await page.locator('#my-charts').click();
    await expect(page.locator('#charts li')).toHaveCount(1);
    await check(page);
    await page.locator('#charts button').click();
    await page.locator('#ask-yes').click();
    await page.locator('summary').click();
    await expect(page.locator('#deleted li')).toHaveCount(1);
    await check(page);
    await signIn(page.context(), ADMIN);
    await page.goto('/admin');
    await expect(page.locator('#teachers li').first()).toBeVisible();
    await check(page);
  });
  test('setting up and running student turns', async ({ page, teacher }) => {
    await openChart(page, teacher);
    await pasteList(page, listOf(3));
    await page.locator('#choose-students').click();
    for (const person of await page.locator('.person').all()) await person.click();
    await expect(page.locator('#turns-start')).toBeEnabled();
    await check(page);
    await page.locator('#turns-start').click();
    await expect(page.locator('#print-slips')).toBeVisible();
    await check(page);
  });
  test('dialogs for one student, and a question', async ({ page, teacher }) => {
    await openSeated(page, teacher, 3);
    await page.locator('#add-student').click();
    await check(page);
    await page.keyboard.press('Escape');
    await page.locator('#delete-students').click();
    await check(page);
    await page.locator('#clear-list').click();
    await check(page);
  });
  test('list dialog', async ({ page, teacher }) => {
    await openChart(page, teacher);
    await page.locator('#edit-list').click();
    await check(page);
  });
});

for (const [name, width, height] of [['desktop', 1280, 800], ['tablet', 768, 1024], ['phone', 375, 700]] as const) {
  test(`fits a ${name} screen without scrolling sideways`, async ({ page, teacher }) => {
    await page.setViewportSize({ width, height });
    await openSeated(page, teacher, 42);
    const fits = async () => {
      const extra = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      expect(extra).toBe(0);
    };
    await fits();
    for (const id of ['pdf', 'by-number', 'edit-list']) await expect(page.locator(`#${id}`)).toBeVisible();
    await page.locator('#language').click(); // English needs more room
    await page.locator('[data-seat="0"]').click();
    for (const button of await page.locator('#status-actions button').all()) {
      const box = (await button.boundingBox())!;
      expect(box.x + box.width).toBeLessThanOrEqual(width);
    }
    await fits();
  });
}

test('prints one A4 landscape page', async ({ page, teacher }) => {
  await page.addInitScript(() => { window.print = () => { document.body.dataset.printed = 'yes'; }; });
  await openSeated(page, teacher, 42);
  await page.locator('#print').click();
  await expect(page.locator('body')).toHaveAttribute('data-printed', 'yes');
  const pdf = (await page.pdf({ preferCSSPageSize: true })).toString('latin1');
  expect(pdf.match(/\/Type\s*\/Page\b(?!s)/g)).toHaveLength(1);
  const [width, height] = pdf.match(/\/MediaBox\s*\[\s*0 0 ([\d.]+) ([\d.]+)/)!.slice(1).map(Number);
  expect(width).toBeCloseTo(842, -1);
  expect(height).toBeCloseTo(595, -1);
});
