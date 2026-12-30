/* What can go wrong for a student, and a whole round with everyone in it. R numbers are in docs/student-seat-choice-spec.md. */
import { readFileSync } from 'node:fs';
import { devices, type Page } from '@playwright/test';
import type { ChartAnswer } from '../../src/api.ts';
import { languages } from '../../src/i18n.ts';
import { periodText } from '../../src/time.ts';
import { api, comeBack, confirmSeat, enterCode, expect, fromServer, listOf, openChart, pasteList, room, shows, type Site, startTurns, test, type Turns } from '../site.ts';

/** The teacher does something to the running turns, with the newest chart on screen. */
async function change(site: Site, { cookie, path }: Pick<Turns, 'cookie' | 'path'>, what: string, body: object = {}) {
  const { chart } = await (await fetch(api + path, { headers: { cookie } })).json() as ChartAnswer;
  const answer = await site.post(`${path}/turns/${what}`, { revision: chart.revision, ...body }, cookie);
  return (answer.body as unknown as ChartAnswer).round!;
}

const state = (page: Page, name: string) => expect(page.locator('main')).toHaveAttribute('data-state', name);

test('wrong codes, and a link that does not exist', async ({ page, teacher, site }) => { // R40, R41
  const { round } = await startTurns(site, teacher);
  const code = round!.students[0]!.code;
  await enterCode(page, round!.link, code.toLowerCase());
  await expect(page.locator('#trouble')).toContainText('代碼不正確');
  for (let i = 0; i < 4; i++) {
    await page.locator('#code').fill(`wrong${i}`);
    const answer = page.waitForResponse(/status$/);
    await page.locator('#enter').click();
    await answer;
  }
  await expect(page.locator('#trouble')).toContainText(/請等 (30|2\d) 秒/);
  await expect(page.locator('#enter')).toBeDisabled();

  await page.context().clearCookies();
  await enterCode(page, 'k7m2q9x4w8np', code);
  await expect(page.locator('#trouble')).toContainText('找不到這個連結');
});

test('a cancelled code stops working on an open page', async ({ page, teacher, site }) => { // R6
  const { round, cookie, path } = await startTurns(site, teacher);
  const { studentId, code } = round!.students[0]!;
  await confirmSeat(site, round!, code, 3, 3);
  await enterCode(page, round!.link, code);
  await state(page, 'seated');
  await change(site, { cookie, path }, 'cancel', { studentId });
  await comeBack(page);
  await state(page, 'code');
  await expect(page.locator('#trouble')).toContainText('這個代碼已失效');
  let asked = 0;
  page.on('request', () => { asked++; });
  await comeBack(page);
  await page.waitForTimeout(300);
  expect(asked).toBe(0); // an old page must not use up the browser's five wrong codes
});

test('a seat taken in the meantime', async ({ page, teacher, site }) => {
  const { round } = await startTurns(site, teacher);
  await enterCode(page, round!.link, round!.students[0]!.code);
  await state(page, 'choosing');
  // Only the server can see this happen, so its answer is made up here.
  await page.route('**/confirm', async (route) => {
    const status = await (await page.request.post(route.request().url().replace('confirm', 'status'), {
      data: { code: round!.students[0]!.code },
    })).json();
    status.room.taken[9] = true;
    await route.fulfill({
      status: 409, json: { error: 'taken', status },
      headers: { 'Access-Control-Allow-Origin': site.url, 'Access-Control-Allow-Credentials': 'true' },
    });
  }, { times: 1 });
  await page.locator('[data-seat="9"]').click();
  await page.locator('#confirm').click();
  await expect(page.locator('#trouble')).toContainText('已經有人了');
  await expect(page.locator('[data-seat="9"]')).toHaveClass(/full/);
  await expect(page.locator('#confirm')).toBeDisabled();
  await page.locator('[data-seat="10"]').click();
  await expect(page.locator('#trouble')).toHaveCount(0);
  await page.locator('#confirm').click();
  await state(page, 'seated');
});

test('while a seat is being confirmed, no other can be picked', async ({ page, teacher, site }) => { // R46
  const { round } = await startTurns(site, teacher);
  await enterCode(page, round!.link, round!.students[0]!.code);
  await state(page, 'choosing');
  let answer = () => {};
  const held = new Promise<void>((done) => { answer = done; });
  await page.route('**/confirm', async (route) => { await held; await route.abort(); }, { times: 1 });
  await page.locator('[data-seat="9"]').click();
  await page.locator('#confirm').click();
  await expect(page.locator('#confirm')).toBeDisabled();
  await page.locator('[data-seat="10"]').click({ force: true });
  answer();
  await expect(page.locator('#trouble')).toContainText('還不確定座位是否已儲存');
  await expect(page.locator('[data-seat="9"]')).toHaveAttribute('aria-pressed', 'true');
  await expect(page.locator('[data-seat="10"]')).toHaveAttribute('aria-pressed', 'false');
});

test('a page left open says when choosing is closed', async ({ page, teacher, site }) => { // R35
  const { round, cookie, path } = await startTurns(site, teacher);
  await enterCode(page, round!.link, round!.students[0]!.code);
  await state(page, 'choosing');
  await change(site, { cookie, path }, 'end');
  await comeBack(page);
  await state(page, 'ended');
  await site.later(round!.closeAt - round!.openAt + 1);
  await comeBack(page);
  await state(page, 'closed');
  await expect(page.locator('h1')).toHaveText('選座位'); // no longer the student's number
});

test('a page of a student who missed every chance says when choosing is closed', async ({ page, teacher, site }) => { // R35
  await page.clock.install();
  const { round, cookie, path } = await startTurns(site, teacher, ['s1']);
  const closeAt = round!.closeAt + 600;
  await change(site, { cookie, path }, 'closing', { closeAt });
  const now = await site.later(round!.closeAt - round!.openAt + 1);
  await enterCode(page, round!.link, round!.students[0]!.code);
  await state(page, 'out');
  await wait(page, site, closeAt - now + 1);
  await state(page, 'closed');
});

/** Holds back the next answer of this kind, which the server has given already. Returns how to let it through. */
async function holdAnswer(page: Page, to: 'status' | 'confirm') {
  let letGo = () => {};
  const held = new Promise<void>((done) => { letGo = done; });
  let answered = () => {};
  const answer = new Promise<void>((done) => { answered = done; });
  await page.route(`**/${to}`, async (route) => {
    const response = await route.fetch();
    answered();
    await held;
    await route.fulfill({ response });
  }, { times: 1 });
  return { answer, letGo };
}
/** The clocks of the server and the page both go on. What the page asks meanwhile reaches the server afterwards, because until then the two clocks do not agree. */
async function wait(page: Page, site: Site, seconds: number) {
  let goOn = () => {};
  const moved = new Promise<void>((done) => { goOn = done; });
  await page.route('**/status', async (route) => { await moved; await route.fallback(); }); // holds nothing back afterwards
  await site.later(seconds);
  await page.clock.runFor(seconds * 1000);
  goOn();
}
/** The page asks for news and has heard the answer. Only then may its clock go on, or the answer would seem to be a slow one. */
async function hearNews(page: Page) {
  const answer = page.waitForResponse('**/status');
  await comeBack(page);
  await (await answer).finished();
  await page.waitForTimeout(100); // for the page to read it
}
const secondsLeft = async (page: Page) => {
  const [, minutes, seconds] = (await page.locator('#time-left').textContent())!.match(/(\d+):(\d\d)/)!;
  return Number(minutes) * 60 + Number(seconds);
};

test('a slow answer never gives more time than there is', async ({ page, teacher, site }) => { // R68
  await page.clock.install();
  const { round } = await startTurns(site, teacher);
  const first = await holdAnswer(page, 'status');
  await enterCode(page, round!.link, round!.students[0]!.code);
  await first.answer;
  await wait(page, site, 15);
  first.letGo();
  await state(page, 'choosing');
  expect(await secondsLeft(page)).toBeLessThanOrEqual(585);

  await page.locator('#another').click(); // the same page, now with quick answers
  await page.locator('#code').fill(round!.students[0]!.code);
  await page.locator('#enter').click();
  await state(page, 'choosing');
  const later = await holdAnswer(page, 'status');
  await comeBack(page);
  await later.answer;
  await wait(page, site, 4); // less than 5, when the page would ask again and no longer listen to this answer
  later.letGo();
  await page.waitForTimeout(300); // nothing may happen
  expect(await secondsLeft(page)).toBeLessThanOrEqual(581);
});

test('one slow request does not shorten the time for good', async ({ page, teacher, site }) => {
  await page.clock.install();
  const { round } = await startTurns(site, teacher);
  let goOn = () => {};
  const held = new Promise<void>((done) => { goOn = done; });
  await page.route('**/status', async (route) => { await held; await route.continue(); }, { times: 1 });
  await enterCode(page, round!.link, round!.students[0]!.code);
  await wait(page, site, 15); // on its way to the server
  goOn();
  await state(page, 'choosing');
  for (let i = 0; i < 3; i++) {
    const answer = page.waitForResponse('**/status');
    await comeBack(page);
    await answer;
  }
  await expect.poll(() => secondsLeft(page)).toBeGreaterThan(575);
  expect(await secondsLeft(page)).toBeLessThanOrEqual(585);
});

test('a page says at once when choosing closes, also after a slow confirmation', async ({ page, teacher, site }) => { // R35
  await page.clock.install();
  const { round } = await startTurns(site, teacher, ['s1']);
  await site.later(1190); // the second period, which ends at the closing time
  await enterCode(page, round!.link, round!.students[0]!.code);
  await state(page, 'choosing');
  const confirmed = await holdAnswer(page, 'confirm');
  await page.locator('[data-seat="9"]').click();
  await page.locator('#confirm').click();
  await confirmed.answer;
  await wait(page, site, 15);
  confirmed.letGo();
  await state(page, 'closed'); // without waiting for the check once a minute
});

test('a moved period is read out, also when it no longer starts before choosing closes', async ({ page, teacher, site }) => { // R35, R43
  await page.clock.install();
  const { round, cookie, path } = await startTurns(site, teacher, ['s1', 's2']); // 10 minutes each, closing after 40
  const { studentId, code } = round!.students[0]!;
  const news = page.locator('#news');
  await enterCode(page, round!.link, round!.students[1]!.code);
  await state(page, 'waiting');
  // Someone uses the first student's code again and again, and each time the teacher cancels that after so many minutes.
  let stolen = code;
  const moved: string[] = [];
  for (const minutes of [5, 19, 9]) {
    await confirmSeat(site, round!, stolen, 3, 3);
    await site.later(minutes * 60);
    const [first, second] = (await change(site, { cookie, path }, 'cancel', { studentId })).students;
    stolen = first!.code;
    await comeBack(page);
    moved.push(periodText(languages['zh-Hant'], second!.startAt!, Math.min(second!.endAt!, round!.closeAt)));
    await expect(news).toContainText(moved.length < 3 ? moved.at(-1)! : '在輪到你之前，選位就會關閉');
  }
  expect(new Set(moved).size).toBe(3);

  // The same for a student who is choosing, when the teacher moves the closing time
  await page.locator('#another').click();
  await page.locator('#code').fill(stolen);
  await page.locator('#enter').click();
  await state(page, 'choosing');
  const before = await news.textContent();
  await change(site, { cookie, path }, 'closing', { closeAt: round!.closeAt + 60 });
  await comeBack(page);
  await expect(news).not.toHaveText(before!);
  await expect(news).toContainText(await page.locator('#period').textContent() ?? '');
  await page.locator('#another').click();
  await page.locator('#code').fill(round!.students[1]!.code);
  await page.locator('#enter').click();
  await state(page, 'waiting');

  await site.later(450);
  await hearNews(page);
  await wait(page, site, 31);
  await state(page, 'closed'); // without waiting for the check once a minute
});

test('no answer to a student holds a name or anyone else\'s number', async ({ page, teacher, site }) => { // R13, R60
  const answers: string[] = [];
  page.on('response', async (r) => { if (r.url().startsWith(`${api}/c/`)) answers.push(await r.text()); });
  const { round } = await startTurns(site, teacher);
  const code = round!.students[1]!.code; // 102
  await enterCode(page, round!.link, 'wrong');
  await expect(page.locator('#trouble')).toBeVisible();
  await enterCode(page, round!.link, code);
  await state(page, 'waiting');
  await site.later(600);
  await comeBack(page);
  await state(page, 'choosing');
  await page.locator('[data-seat="9"]').click();
  await page.locator('#confirm').click();
  await state(page, 'seated');
  await site.later(4 * 1200);
  await comeBack(page);
  await state(page, 'closed');
  await expect.poll(() => answers.length).toBe(5);
  const all = answers.join('\n');
  expect(all).toContain('"102"');
  expect(all).not.toContain('王小');
  for (const no of ['101', '103', '104', '105', '106']) expect(all).not.toContain(`"${no}"`);
  for (const id of ['s1', 's2', 's3', 's5']) expect(all).not.toContain(`"${id}"`);
  for (const other of round!.students) if (other.code !== code) expect(all).not.toContain(other.code);
});

test('a whole round: a teacher, a phone and a computer', { tag: '@smoke' }, async ({ page, teacher, site, someoneElse }) => {
  test.slow();
  shows(page, 'The teacher adds four students and starts their turns');
  await openChart(page, teacher);
  await pasteList(page, listOf(4));
  await page.locator('#choose-students').click();
  for (const no of ['1', '2', '3', '4']) await page.locator('.person', { hasText: `S${no}` }).click();
  await expect(page.locator('#turns-start')).toBeEnabled();
  await page.locator('#turns-start').click();
  await expect(page.locator('#print-slips')).toBeVisible();
  const { round } = await fromServer(page);
  /** To so many minutes after the opening. The periods of 10 minutes stay where they are, however early anyone chooses (R2). */
  const to = async (minutes: number) => site.later(round!.openAt + minutes * 60 + 1 - await site.later(0));
  const [one, two, three, four] = round!.students.map((s) => s.code) as [string, string, string, string];
  const phone = await someoneElse(devices['Pixel 7']);
  const computer = await someoneElse();
  const pick = async (on: Page, seat: number) => {
    await state(on, 'choosing');
    await on.locator(`[data-seat="${seat}"]`).click();
    await on.locator('#confirm').click();
  };

  shows(phone, 'Student 1 opens the page before the turns start. The seats appear by themselves');
  await phone.goto(`/c/${round!.link}#${one}`);
  await state(phone, 'waiting');
  await to(0);
  await comeBack(phone);
  shows(phone, 'The connection drops while student 1 confirms a seat. The page says it is not sure, and trying again works'); // R46
  // The server has the seat already, but the phone does not hear about it
  await phone.route('**/confirm', async (route) => { await route.fetch(); await route.abort(); }, { times: 1 });
  await phone.route('**/status', (route) => route.abort());
  await pick(phone, 0);
  await expect(phone.locator('#trouble')).toContainText('還不確定座位是否已儲存');
  await phone.locator('#confirm').click();
  await state(phone, 'seated');
  await expect(phone.locator('#my-seat')).toHaveText('第 1 橫排第 1 直排');
  await phone.unroute('**/status');
  shows(page, 'The seat of student 1 appears in the list');
  await comeBack(page);
  await expect(page.locator('#order li').first()).toContainText('已選第 1 橫排第 1 直排');

  shows(computer, 'Student 2 misses the first period and is told when the second chance is'); // R3
  await to(10);
  await enterCode(computer, round!.link, two);
  await state(computer, 'choosing');
  await to(20);
  await comeBack(computer);
  await expect(computer.locator('h2')).toHaveText('你錯過了第一次的時段');
  await expect(computer.locator('#period')).toContainText('–');
  shows(phone, 'Student 3 confirms a seat, on the same phone');
  await phone.locator('#another').click();
  await phone.locator('#code').fill(three);
  await phone.locator('#enter').click();
  await pick(phone, 1);
  await state(phone, 'seated');
  shows(computer, 'Student 2 confirms a seat in the second chance');
  await to(40); // the second chances start after the last student
  await comeBack(computer);
  await pick(computer, 7);
  await expect(computer.locator('#my-seat')).toHaveText('第 2 橫排第 1 直排');

  shows(phone, 'Student 4 picks a seat, but confirms it only after the closing time and does not get it'); // R24, R35
  await to(50);
  await enterCode(phone, round!.link, four);
  await state(phone, 'choosing');
  await phone.locator('[data-seat="8"]').click();
  await to(80);
  await phone.locator('#confirm').click();
  await state(phone, 'closed');

  shows(page, 'The turns are over. The teacher sees who has no seat, seats student 4 and makes the PDF');
  await page.bringToFront();
  await comeBack(page);
  await expect(page.locator('#status')).toContainText('學生選位已結束。1 位學生沒有選位');
  const seats = (await room(page)).slice(-2);
  expect(seats).toEqual([['2', '', '', '', '', '', ''], ['1', '3', '', '', '', '', '']]);
  await page.locator('.waiting .person').click();
  await page.locator('[data-seat="8"]').click();
  const download = page.waitForEvent('download');
  await page.locator('#pdf').click();
  expect(readFileSync(await (await download).path()).toString('latin1')).toMatch(/^%PDF-/);
});
