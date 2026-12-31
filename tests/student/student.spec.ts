/* The student page, in the browsers of phones, tablets and computers. R numbers are in docs/student-seat-choice-spec.md. */
import { AxeBuilder } from '@axe-core/playwright';
import type { Page } from '@playwright/test';
import { languages } from '../../src/i18n.ts';
import { periodText } from '../../src/time.ts';
import { confirmSeat, enterCode, expect, startTurns, test } from '../site.ts';

const state = (page: Page, name: string) => expect(page.locator('main')).toHaveAttribute('data-state', name);
const seat = (page: Page, i: number) => page.locator(`[data-seat="${i}"]`);

/** Everyone can use it, and nothing sticks out of the screen. */
async function check(page: Page) {
  const { violations } = await new AxeBuilder({ page }).analyze();
  expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`)).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0);
}

test('from the code to a seat', async ({ page, teacher, site }) => {
  const { round } = await startTurns(site, teacher);
  const { link, students: [first, second] } = round!;

  // Too early: student 2 sees their period and no seats (R13, R22, R24)
  await page.goto(`/c/${link}`);
  await expect(page).toHaveTitle('選座位');
  await check(page);
  await page.locator('#code').fill(` ${second!.code.slice(0, 5)} ${second!.code.slice(5)} `);
  await page.keyboard.press('Enter');
  await state(page, 'waiting');
  const itsPeriod = periodText(languages['zh-Hant'], second!.startAt!, second!.endAt!);
  await expect(page.locator('#news')).toHaveText(`還沒輪到你. 你的時段： ${itsPeriod}`);
  await expect(page.locator('h1')).toHaveText('學號 102'); // R60
  await expect(page.locator('#period')).toHaveText(itsPeriod);
  await expect(page.locator('[data-seat]')).toHaveCount(0);
  await check(page);

  // The next student uses the same screen (R65)
  await page.locator('#another').click();
  await expect(page.locator('#code')).toHaveValue('');
  await page.locator('#code').fill(first!.code);
  await page.locator('#enter').click();
  await state(page, 'choosing');
  await expect(page.locator('#time-left')).toHaveText(/^剩下 (10:00|9:\d\d)$/);
  await expect(page.locator('#period')).toHaveText(periodText(languages['zh-Hant'], first!.startAt!, first!.endAt!)); // R22
  await expect(page.getByRole('status').first()).toHaveText(`輪到你了，請選一個座位. 你的時段： ${await page.locator('#period').textContent()}`); // without the time, which changes every second
  await expect(page.locator('[data-seat]')).toHaveCount(42);
  await expect(page.locator('.seat.full')).toHaveCount(2);
  await check(page);

  // The same way round as the teacher's chart with the front at the bottom: row 1 is lowest, column 1 is on the left.
  const [mine, right, behind, board] = await Promise.all([seat(page, 0), seat(page, 1), seat(page, 7), page.locator('.board')].map((l) => l.boundingBox()));
  expect(right!.x).toBeGreaterThan(mine!.x);
  expect(behind!.y).toBeLessThan(mine!.y);
  expect(board!.y).toBeGreaterThan(mine!.y);
  expect(mine!.height).toBeGreaterThanOrEqual(40);

  await seat(page, 0).click({ force: true }); // taken
  await expect(page.locator('#confirm')).toBeDisabled();
  await seat(page, 9).click();
  await expect(page.locator('.confirm')).toContainText('第 2 橫排第 3 直排');
  await check(page);
  await seat(page, 10).click(); // still free to change before confirming
  await page.locator('#confirm').click();
  await state(page, 'seated');
  await expect(page.locator('#my-seat')).toHaveText('第 2 橫排第 4 直排');
  await expect(page.locator('#news')).toHaveText('你的座位: 第 2 橫排第 4 直排');
  await check(page);

  await page.reload(); // R65
  await state(page, 'code');
  await expect(page.locator('#code')).toHaveValue('');
});

test('the largest room fits, and works in English', async ({ page, teacher, site }) => {
  const { round } = await startTurns(site, teacher, undefined, { cols: 12, rows: 12, frontAtTop: true });
  await page.goto(`/c/${round!.link}`);
  await page.locator('#language').click();
  await page.locator('#code').fill(round!.students[0]!.code);
  await page.locator('#enter').click();
  await expect(page.locator('[data-seat]')).toHaveCount(144);
  await expect(page.locator('h1')).toHaveText('Student 101');
  await seat(page, 143).click();
  await expect(page.locator('.confirm')).toContainText('row 12, column 12', { ignoreCase: true });
  await expect(page.locator('#confirm')).toBeInViewport();
  await check(page);
  const [first, last] = [await seat(page, 0).boundingBox(), await seat(page, 143).boundingBox()];
  expect(first!.y).toBeLessThan(last!.y); // the front is at the top
  expect(first!.x).toBeGreaterThan(last!.x);
});

test('keyboard only', async ({ page, teacher, site }) => {
  const { round } = await startTurns(site, teacher);
  await enterCode(page, round!.link, round!.students[0]!.code);
  await state(page, 'choosing');
  await seat(page, 2).focus();
  await page.keyboard.press('ArrowUp');
  await page.keyboard.press('ArrowRight');
  await expect(seat(page, 10)).toBeFocused();
  await page.keyboard.press('Space');
  await expect(seat(page, 10)).toHaveAttribute('aria-pressed', 'true');
  await page.locator('#confirm').focus();
  await page.keyboard.press('Enter');
  await expect(page.locator('#my-seat')).toHaveText('第 2 橫排第 4 直排');
});

test('a student\'s own link enters the code, which leaves the address at once', async ({ page, teacher, site }) => { // R64
  const { round } = await startTurns(site, teacher);
  const code = round!.students[0]!.code;
  await page.goto(`/c/${round!.link}#${code}`);
  await state(page, 'choosing');
  expect(page.url()).toBe(`${site.url}/c/${round!.link}`);
  const kept = await page.evaluate(() => JSON.stringify([{ ...localStorage }, { ...sessionStorage }, document.cookie, history.state]));
  expect(kept).not.toContain(code); // R65
  await page.goto('about:blank');
  await page.goBack();
  await state(page, 'code');
  await expect(page.locator('#code')).toHaveValue('');
});

test('another link in the same tab, an old one, and one without a connection', async ({ page, teacher, site }) => { // R64
  const { round } = await startTurns(site, teacher);
  const [first, second] = round!.students;
  const open = (code: string) => page.evaluate((to) => { location.hash = to; }, code);
  await page.goto(`/c/${round!.link}#${first!.code}`);
  await expect(page.locator('h1')).toHaveText('學號 101');

  // The first student's page is still asking when the second student's link is opened
  let letGo = () => {};
  const held = new Promise<void>((done) => { letGo = done; });
  await page.route('**/status', async (route) => {
    if (route.request().postDataJSON().code === first!.code) await held;
    await route.continue();
  });
  await open(first!.code);
  await expect(page.locator('#enter')).toBeDisabled();
  await open(second!.code);
  await expect(page.locator('h1')).toHaveText('學號 102');
  letGo();
  await page.unrouteAll({ behavior: 'wait' });
  await expect(page.locator('h1')).toHaveText('學號 102');

  await open('old');
  await state(page, 'code');
  await expect(page.locator('#trouble')).toHaveText(languages['zh-Hant'].wrongCode);

  await page.route('**/status', (route) => route.abort());
  await open(first!.code);
  await expect(page.locator('#trouble')).toHaveText(languages['zh-Hant'].noConnectionYet);
  await expect(page.locator('#code')).toHaveValue(first!.code); // nothing to type once it is back
  await page.unrouteAll();
  await page.locator('#enter').click();
  await state(page, 'choosing');
});

for (const hours of [-3, 3]) {
  test(`a device clock ${hours} hours off changes nothing`, async ({ page, teacher, site }) => { // R68
    await page.addInitScript((ms) => {
      const real = Date.now;
      Date.now = () => real() + ms;
    }, hours * 3_600_000);
    const { round } = await startTurns(site, teacher);
    const [first, second] = round!.students;
    await enterCode(page, round!.link, second!.code);
    await state(page, 'waiting');
    await expect(page.locator('main')).toContainText(/(10:00|9:\d\d) 後開始/);
    // Asking anyway, as a changed page could
    expect((await confirmSeat(site, round!, second!.code, 3, 3)).state).toBe('waiting');

    await page.locator('#another').click();
    await page.locator('#code').fill(first!.code);
    await page.locator('#enter').click();
    await state(page, 'choosing');
    await seat(page, 9).click();
    await site.later(600); // the page does not know that the period is over
    await page.locator('#confirm').click();
    await state(page, 'waiting');
    await expect(page.locator('h2')).toHaveText('你錯過了第一次的時段');
    expect((await confirmSeat(site, round!, first!.code, 3, 3)).state).toBe('waiting');
  });
}
