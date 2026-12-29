/* The teacher's side of student turns. R numbers are in docs/student-seat-choice-spec.md. */
import type { Page } from '@playwright/test';
import { contentOf } from '../../src/api.ts';
import { toBox } from '../../src/time.ts';
import { api, comeBack, confirmSeat, expect, fromServer, listOf, openChart, openSeated, pasteList, room, save, type Site, test } from '../site.ts';

/** A class of 6, with 5 and 6 seated in front. Then 3, 1 and 5 are chosen for turns. */
async function choose(page: Page, teacher: string) {
  await openChart(page, teacher);
  await pasteList(page, listOf(6));
  for (const no of ['5', '6']) {
    await page.locator('.waiting .person', { hasText: `S${no}` }).click();
    await page.locator(`[data-seat="${no}"]`).click();
  }
  await page.locator('#choose-students').click();
  for (const no of ['3', '1']) await page.locator('.person', { hasText: `S${no}` }).click();
}

/** Starts the turns and moves the server's clock to the opening time. */
async function start(page: Page, site: Site) {
  await expect(page.locator('#turns-start')).toBeEnabled();
  await page.locator('#turns-start').click();
  await expect(page.locator('#print-slips')).toBeVisible();
  const { round, now } = await fromServer(page);
  await site.later(round!.openAt - now);
  await comeBack(page);
  await expect(page.locator('#order .now')).toHaveCount(1);
  return round!;
}

test('from choosing students to ending the turns', { tag: '@smoke' }, async ({ page, teacher, site }) => {
  await choose(page, teacher);
  await expect(page.locator('#order .who')).toHaveText(['3 S3', '1 S1']); // R29
  await expect(page.locator('.person', { hasText: 'S1' }).locator('.place')).toHaveText('2');
  await expect(page.locator('#shuffle')).toBeDisabled();

  await page.locator('[data-seat="5"]').click(); // R37: student 5 already has a seat
  await page.locator('#ask-no').click();
  await expect(page.locator('#order li')).toHaveCount(2);
  await page.locator('[data-seat="5"]').click();
  await page.locator('#ask-yes').click();
  await expect(page.locator('#order .who')).toHaveText(['3 S3', '1 S1', '5 S5']);
  await page.getByRole('button', { name: '將 1 S1 往前移' }).click();
  await page.getByRole('button', { name: '不讓 5 S5 選位' }).click();
  await expect(page.locator('#order .who')).toHaveText(['1 S1', '3 S3']);
  await expect(page.locator('#order .when')).toHaveText([/–/, /–/]); // R30: every period, before starting

  const round = await start(page, site);
  expect(round.closeAt - round.openAt).toBe(4 * 600); // two periods for each student
  await expect(page.locator('.seat .lock')).toHaveCount(1); // R10
  for (const tool of ['by-number', 'shuffle', 'clear', 'undo', 'edit-list', 'add-student', 'delete-students', 'save', 'choose-students']) {
    await expect(page.locator(`#${tool}`), tool).toBeDisabled(); // R42
  }
  await expect(page.locator('#title')).toHaveAttribute('readonly');
  await expect(page.locator('#pdf')).toBeEnabled();

  // Printed slips (R22, R39, R64)
  await page.evaluate(() => { window.print = () => { document.body.dataset.printed = 'yes'; }; });
  await page.locator('#print-slips').click();
  await expect(page.locator('body')).toHaveAttribute('data-printed', 'yes');
  const code = round.students[0]!.code;
  await expect(page.locator('.slip')).toHaveCount(2);
  const slip = page.locator('.slip').first();
  await expect(slip).toContainText('1 S1');
  await expect(slip).toContainText(`${code.slice(0, 5)} ${code.slice(5, 10)}`);
  await expect(slip).toContainText(`/c/${round.link}`);
  await expect(slip.locator('.qr')).toHaveAttribute('data-text', `${site.url}/c/${round.link}#${code}`);
  const pdf = (await page.pdf({ preferCSSPageSize: true })).toString('latin1');
  const [width, height] = pdf.match(/\/MediaBox\s*\[\s*0 0 ([\d.]+) ([\d.]+)/)!.slice(1).map(Number);
  expect(width!).toBeLessThan(height!); // portrait

  // Someone uses the stolen code of student 1. The teacher cancels, and student 1 gets a new one (R6).
  await confirmSeat(site, round, code, 3, 3);
  await comeBack(page);
  await expect(page.locator('#order li').first()).toContainText('已選第 3 橫排第 3 直排');
  expect((await room(page))[3]![2]).toBe('1'); // R45
  await page.getByRole('button', { name: '取消 1 S1 的選位' }).click();
  await page.locator('#ask-yes').click();
  await expect(page.locator('#new-code')).toContainText('1 S1');
  await expect(page.locator('#order .now')).toContainText('1 S1');
  expect((await room(page))[3]![2]).toBe('');
  const renewed = (await fromServer(page)).round!.students[0]!.code;
  expect(renewed).not.toBe(code);
  expect((await confirmSeat(site, round, renewed, 2, 2)).state).toBe('seated');

  await page.locator('#turns-end').click();
  await page.locator('#ask-yes').click();
  await expect(page.locator('#status')).toHaveText('已提前結束學生選位。1 位學生沒有選位，請為他們安排座位。'); // R44
  await expect(page.locator('#undo')).toBeDisabled(); // R55
  await expect(page.locator('.seat .lock')).toHaveCount(2);
  const seatOf = async (no: string) => (await room(page)).flat().indexOf(no);
  const before = [await seatOf('1'), await seatOf('6')];
  for (let i = 0; i < 5; i++) await page.locator('#shuffle').click(); // R8
  expect([await seatOf('1'), await seatOf('6')]).toEqual(before);
  await expect(page.locator('.seat.taken')).toHaveCount(6); // R15
  await save(page);
});

test('what stands in the way is explained before starting', async ({ page, teacher }) => {
  await choose(page, teacher);
  await page.locator('#opens').fill('2020-01-01T10:00');
  await expect(page.locator('#turns-problems')).toContainText('開放時間已過');
  await expect(page.locator('#turns-start')).toBeDisabled();

  const open = Math.floor(Date.now() / 60_000) * 60 + 86400;
  await page.locator('#opens').fill(toBox(open));
  await page.locator('#limit').fill('2');
  await page.locator('#limit-unit').selectOption('3600');
  await expect(page.locator('#closes')).toHaveValue(toBox(open + 8 * 3600));
  await expect(page.locator('#turns-start')).toBeEnabled();
  await page.locator('#closes').fill(toBox(open + 7 * 3600)); // R34
  await expect(page.locator('#turns-problems')).toContainText('時間不夠');
  await expect(page.locator('#turns-start')).toBeDisabled();
  await page.getByRole('button', { name: '使用這個時間' }).click();
  await expect(page.locator('#turns-start')).toBeEnabled();
  await page.locator('#limit-unit').selectOption('86400');
  await page.locator('#limit').fill('8');
  await expect(page.locator('#turns-problems')).toContainText('1 分鐘到 7 天');
  await page.locator('#turns-cancel').click();
  await expect(page.locator('#turns')).toHaveCount(0);
  await expect(page.locator('#shuffle')).toBeEnabled();
});

test('an answer to an old question does not undo what changed since', async ({ page, teacher }) => { // R26, R37
  await openSeated(page, teacher, 6);
  await save(page);
  await page.locator('#choose-students').click();
  await page.locator('[data-seat="4"]').click();
  await expect(page.locator('#ask-yes')).toBeVisible();
  // Meanwhile another computer takes student 6 off the chart
  const { chart } = await fromServer(page);
  const seats = chart.seats.map((id) => (id === chart.students[5]!.id ? null : id));
  const saved = await page.request.put(`${api}/charts/${chart.id}`, { data: { ...contentOf(chart), seats, revision: chart.revision } });
  expect(saved.ok()).toBe(true);
  await comeBack(page);
  await expect(page.locator('.seat.taken')).toHaveCount(5);
  await page.locator('#ask-yes').click();
  await expect(page.locator('#ask-yes')).toBeHidden();
  await page.waitForTimeout(300); // nothing may happen
  await expect(page.locator('#order li')).toHaveCount(0);
  expect((await room(page)).at(-1)).toEqual(['1', '2', '3', '4', '5', '', '']);
  await expect(page.locator('#saving')).toHaveText('已儲存');
});

test('turns start only with the periods that are shown', async ({ page, teacher }) => { // R30
  await choose(page, teacher);
  await expect(page.locator('#turns-start')).toBeEnabled();
  let answer = () => {};
  const held = new Promise<void>((done) => { answer = done; });
  await page.route('**/turns/check', async (route) => { await held; await route.continue(); });
  await page.locator('#limit').fill('1');
  await expect(page.locator('#turns-start')).toBeDisabled();
  answer();
  await expect(page.locator('#turns-start')).toBeEnabled();
});

test('an action works while the page asks for news', async ({ page, teacher, site }) => {
  await choose(page, teacher);
  const round = await start(page, site);
  let answer = () => {};
  const held = new Promise<void>((done) => { answer = done; });
  const chart = /\/charts\/[^/]+$/;
  const asked = page.waitForRequest(chart);
  await page.route(chart, async (route) => { await held; await route.continue(); }, { times: 1 });
  await comeBack(page);
  await asked;
  await page.locator('#closing').fill(toBox(round.closeAt + 3600));
  await page.locator('#set-closing').click();
  await expect(page.locator('#closing')).toHaveValue('');
  answer();
  await expect.poll(async () => (await fromServer(page)).round!.closeAt).toBe(round.closeAt + 3600);
});

test('too few empty seats', async ({ page, teacher }) => { // R38
  await openSeated(page, teacher, 43);
  await page.locator('#choose-students').click();
  await page.locator('.waiting .person').click();
  await expect(page.locator('#turns-problems')).toContainText('空位不足，還少 1 個');
  await expect(page.locator('#turns-start')).toBeDisabled();
});

test('too little time after a cancelled pick, and a later closing time', async ({ page, teacher, site }) => { // R36
  await choose(page, teacher);
  const round = await start(page, site);
  await confirmSeat(site, round, round.students[0]!.code, 1, 1);
  await site.later(700); // the second student is choosing
  await comeBack(page);
  await expect(page.locator('#not-enough-time')).toHaveCount(0);
  await page.getByRole('button', { name: '取消 3 S3 的選位' }).click();
  await page.locator('#ask-yes').click();
  await expect(page.locator('#not-enough-time')).toBeVisible();
  await page.locator('#not-enough-time button').click();
  await expect(page.locator('#not-enough-time')).toHaveCount(0);
  const { closeAt } = (await fromServer(page)).round!;
  expect(closeAt).toBeGreaterThan(round.closeAt);
  await page.locator('#closing').fill(toBox(closeAt + 3600));
  await page.locator('#set-closing').click();
  await expect.poll(async () => (await fromServer(page)).round!.closeAt).toBe(closeAt + 3600);
});

test('locking all seats ends the turns, and turns cannot start again until unlocking', async ({ page, teacher, site }) => { // R42, R11
  await choose(page, teacher);
  const round = await start(page, site);
  await confirmSeat(site, round, round.students[0]!.code, 1, 1); // the page does not know yet
  await page.locator('#lock-all').click();
  await page.locator('#ask-yes').click();
  await expect(page.locator('#status')).toContainText('已鎖定所有座位，學生選位已結束');
  expect((await room(page)).at(-1)![0]).toBe('3');
  await expect(page.locator('#choose-students')).toBeDisabled();
  await page.locator('#unlock-all').click();
  await page.locator('#ask-yes').click();
  await expect(page.locator('#choose-students')).toBeEnabled();
});

test('the turns go on when the page is closed, and end by themselves', async ({ page, teacher, site }) => { // R12, R45
  await choose(page, teacher);
  const round = await start(page, site);
  const chart = page.url();
  await page.goto('about:blank');
  await confirmSeat(site, round, round.students[0]!.code, 1, 1);
  await site.later(601);
  await page.goto(chart);
  await expect(page.locator('#order .now')).toContainText('1 S1');
  await site.later(1200);
  await comeBack(page);
  await expect(page.locator('#status')).toContainText('學生選位已結束。1 位學生沒有選位');
});
