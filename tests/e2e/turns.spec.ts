/* The teacher's side of student turns. R numbers are in docs/student-seat-choice-spec.md. */
import type { Locator, Page } from '@playwright/test';
import jsqr from 'jsqr';
import { contentOf, type Round } from '../../src/api.ts';
import { languages } from '../../src/i18n.ts';
import { periodText, toBox } from '../../src/time.ts';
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

/** Prints without a printer. The slips stay on the page. */
const catchPrinting = (page: Page) => page.evaluate(() => { window.print = () => { document.body.dataset.printed = 'yes'; }; });

/** Reads a printed QR code from a picture of it, as a phone does. */
async function scan(page: Page, code: Locator) {
  await page.emulateMedia({ media: 'print' });
  const picture = (await code.screenshot({ scale: 'css' })).toString('base64');
  await page.emulateMedia({ media: null });
  const { width, height, data } = await page.evaluate(async (base64) => {
    const bytes = Uint8Array.from(atob(base64), (c) => c.charCodeAt(0));
    const image = await createImageBitmap(new Blob([bytes], { type: 'image/png' }));
    const drawing = new OffscreenCanvas(image.width, image.height).getContext('2d')!;
    drawing.drawImage(image, 0, 0);
    return { width: image.width, height: image.height, data: [...drawing.getImageData(0, 0, image.width, image.height).data] };
  }, picture);
  return jsqr.default(Uint8ClampedArray.from(data), width, height)?.data;
}

/** Another computer of the same teacher does something to the running turns. */
async function elsewhere(page: Page, what: string, body: object) {
  const answer = await page.request.post(`${api}/charts/${page.url().split('#')[1]}${what}`, { data: body });
  expect(answer.ok()).toBe(true);
  return (await answer.json() as { round: Round }).round;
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
  await catchPrinting(page);
  await page.locator('#print-slips').click();
  await expect(page.locator('body')).toHaveAttribute('data-printed', 'yes');
  const code = round.students[0]!.code;
  await expect(page.locator('.slip')).toHaveCount(2);
  for (const [i, who] of ['1 S1', '3 S3'].entries()) {
    const slip = page.locator('.slip').nth(i);
    const s = round.students[i]!;
    await expect(slip).toContainText(who);
    await expect(slip).toContainText(s.code);
    await expect(slip).toContainText(`/c/${round.link}`);
    await expect(slip).toContainText(periodText(languages['zh-Hant'], s.startAt!, s.endAt!));
    expect(await scan(page, slip.locator('.qr'))).toBe(`${site.url}/c/${round.link}#${s.code}`);
  }
  const pdf = (await page.pdf({ preferCSSPageSize: true })).toString('latin1');
  const [width, height] = pdf.match(/\/MediaBox\s*\[\s*0 0 ([\d.]+) ([\d.]+)/)!.slice(1).map(Number);
  expect(width!).toBeLessThan(height!); // portrait

  // Someone uses the stolen code of student 1. The teacher cancels, and student 1 gets a new one (R6).
  await page.evaluate(() => { navigator.clipboard.writeText = async (text) => { document.body.dataset.copied = text; }; });
  const copyLink = page.getByRole('button', { name: '複製連結：1 S1' });
  const copyCode = page.getByRole('button', { name: '複製代碼：1 S1' });
  const copied = (text: string) => expect(page.locator('body')).toHaveAttribute('data-copied', text);
  await copyLink.click();
  await expect(copyLink).toHaveText('已複製');
  await expect(copyCode).toHaveText('複製代碼');
  await copied(`${site.url}/c/${round.link}#${code}`);
  await copyCode.click();
  await expect(copyCode).toHaveText('已複製');
  await expect(copyLink).toHaveText('複製連結');
  await copied(code);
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
  await expect(copyCode).toHaveText('複製代碼'); // the one copied before is the old code
  await copyCode.click();
  await copied(renewed);
  await copyLink.click();
  await copied(`${site.url}/c/${round.link}#${renewed}`);
  expect((await confirmSeat(site, round, renewed, 2, 2)).state).toBe('seated');
  await comeBack(page);
  await expect(page.locator('#order li').first()).toContainText('已選第 2 橫排第 2 直排');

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

test('a refusal to start goes away with the next change', async ({ page, teacher, site }) => {
  await choose(page, teacher);
  await expect(page.locator('#turns-start')).toBeEnabled();
  const now = await site.later(3600); // the opening time passes while the page is open
  await page.locator('#turns-start').click();
  await expect(page.locator('#turns-problems .issue')).toHaveText(languages['zh-Hant'].problems.open_past());
  await page.locator('#opens').fill(toBox(now + 3600));
  await expect(page.locator('#turns-start')).toBeEnabled();
  await expect(page.locator('#turns-problems .issue')).toHaveCount(0);
});

test('saving works while the page asks for news', async ({ page, teacher }) => {
  await openSeated(page, teacher, 6);
  await save(page);
  await page.locator('#title').fill('三年二班');
  let letGo = () => {};
  const held = new Promise<void>((done) => { letGo = done; });
  let answered = () => {};
  const old = new Promise<void>((done) => { answered = done; });
  const chart = /\/charts\/[^/]+$/;
  // The server has answered already, so what is held back is the chart from before
  await page.route(chart, async (route) => { const response = await route.fetch(); answered(); await held; await route.fulfill({ response }); }, { times: 1 });
  await comeBack(page);
  await old;
  await save(page);
  const late = page.waitForResponse(chart);
  letGo();
  await late;
  await expect(page.locator('#title')).toHaveValue('三年二班');
  expect((await fromServer(page)).chart.title).toBe('三年二班');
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

test('nothing changes until the turns have started', async ({ page, teacher }) => {
  await choose(page, teacher);
  await expect(page.locator('#turns-start')).toBeEnabled();
  const title = await page.locator('#title').inputValue();
  let answer = () => {};
  const held = new Promise<void>((done) => { answer = done; });
  await page.route('**/turns', async (route) => { await held; await route.continue(); });
  await page.locator('#turns-start').click();
  await expect(page.locator('#title')).toHaveAttribute('readonly');
  for (const box of ['turns-cancel', 'opens', 'limit', 'closes']) await expect(page.locator(`#${box}`), box).toBeDisabled();
  await page.locator('.person', { hasText: 'S2' }).click(); // does nothing
  await page.locator('[data-front]:not([aria-pressed=true])').click(); // the same
  await expect(page.locator('#order li')).toHaveCount(2);
  answer();
  await expect(page.locator('#print-slips')).toBeVisible();
  await expect(page.locator('#order li')).toHaveCount(2);
  await expect(page.locator('#title')).toHaveValue(title);
  await expect(page.locator('#saving')).toHaveText('已儲存');
});

/** The page does nothing about an old question, and says so until the teacher loads the newest chart. */
async function refusedAsOld(page: Page) {
  await page.locator('#ask-yes').click();
  await expect(page.locator('#banner')).toContainText(languages['zh-Hant'].changedMeanwhile);
  await comeBack(page); // the page asks for news, but takes nothing over by itself
  await page.waitForResponse(/\/charts\/[^/]+$/);
  await expect(page.locator('#banner')).toBeVisible();
  for (const control of ['turns-end', 'lock-all', 'closing']) await expect(page.locator(`#${control}`), control).toBeDisabled();
  await page.locator('#show-newest').click();
  await expect(page.locator('#banner')).toHaveCount(0);
}

test('an old question cancels no newer pick', async ({ page, teacher, site }) => { // R26
  await choose(page, teacher);
  const round = await start(page, site);
  const { studentId, code } = round.students[0]!;
  await confirmSeat(site, round, code, 1, 1);
  await comeBack(page);
  await page.getByRole('button', { name: '取消 3 S3 的選位' }).click();
  await expect(page.locator('#ask-yes')).toBeVisible();
  const { chart } = await fromServer(page);
  const renewed = await elsewhere(page, '/turns/cancel', { revision: chart.revision, studentId });
  await confirmSeat(site, round, renewed.students[0]!.code, 2, 2);
  // The page hears of it while the question is still open. The answer is still about what was asked.
  await comeBack(page);
  await expect(page.locator('#order li').first()).toContainText('已選第 2 橫排第 2 直排');
  await refusedAsOld(page);
  await expect(page.locator('#order li').first()).toContainText('已選第 2 橫排第 2 直排');
  await expect(page.locator('#new-code')).toHaveCount(0);
  expect((await fromServer(page)).round!.students[0]!.pick).not.toBeNull();
});

test('a pick is not cancelled once another computer has ended the turns', async ({ page, teacher, site }) => { // R26
  await choose(page, teacher);
  const round = await start(page, site);
  await confirmSeat(site, round, round.students[0]!.code, 1, 1);
  await comeBack(page);
  await page.getByRole('button', { name: '取消 3 S3 的選位' }).click();
  await expect(page.locator('#ask-yes')).toBeVisible();
  await elsewhere(page, '/turns/end', { revision: (await fromServer(page)).chart.revision });
  await refusedAsOld(page);
  await expect(page.locator('#status')).toContainText('已提前結束學生選位');
  await expect(page.locator('#turns-end')).toHaveCount(0);
});

test('locking ends only the turns that are shown', async ({ page, teacher, site }) => { // R26, R42
  await choose(page, teacher);
  const first = await start(page, site);
  await page.locator('#lock-all').click();
  await expect(page.locator('#ask-yes')).toBeVisible();
  // Another computer ends these turns and starts new ones
  await elsewhere(page, '/turns/end', { revision: (await fromServer(page)).chart.revision });
  const { chart, now } = await fromServer(page);
  const openAt = now + 3600;
  await elsewhere(page, '/turns', {
    chart: { ...contentOf(chart), revision: chart.revision }, students: [first.students[0]!.studentId],
    openAt, closeAt: openAt + 7200, limitSeconds: 600,
  });
  await refusedAsOld(page);
  await expect(page.locator('#order li')).toHaveCount(1);
  expect((await fromServer(page)).round!.status).toBe('running');
  await page.locator('#lock-all').click(); // now about the turns on screen
  await page.locator('#ask-yes').click();
  await expect(page.locator('#unlock-all')).toBeVisible();
});

test('nothing can be changed on an old page until the newest chart is loaded', async ({ page, teacher }) => { // R26, R33
  await openSeated(page, teacher, 6);
  await save(page);
  const { chart } = await fromServer(page);
  const saved = await page.request.put(`${api}/charts/${chart.id}`, { data: { ...contentOf(chart), title: '三年二班', revision: chart.revision } });
  expect(saved.ok()).toBe(true);
  await page.locator('#lock-all').click();
  await expect(page.locator('#banner')).toContainText(languages['zh-Hant'].changedMeanwhile);
  const off = ['shuffle', 'by-number', 'clear', 'edit-list', 'add-student', 'delete-students', 'undo', 'lock-all', 'choose-students', 'save'];
  for (const button of off) await expect(page.locator(`#${button}`), button).toBeDisabled();
  await expect(page.locator('#title')).toHaveAttribute('readonly');
  await expect(page.locator('[data-front]:not([aria-pressed=true])')).toBeDisabled();
  await page.locator('#show-newest').click();
  await expect(page.locator('#title')).toHaveValue('三年二班');
  await expect(page.locator('#shuffle')).toBeEnabled();
});

test('a refusal keeps who was being chosen', async ({ page, teacher }) => {
  await choose(page, teacher);
  await page.locator('#limit').fill('7');
  await expect(page.locator('#turns-start')).toBeEnabled();
  const { chart } = await fromServer(page);
  const saved = await page.request.put(`${api}/charts/${chart.id}`, { data: { ...contentOf(chart), title: '三年二班', revision: chart.revision } });
  expect(saved.ok()).toBe(true);
  await page.locator('#turns-start').click();
  await expect(page.locator('#banner')).toBeVisible();
  await expect(page.locator('#order li')).toHaveCount(2);
  await page.locator('.person', { hasText: 'S2' }).click(); // does nothing
  await expect(page.locator('#order li')).toHaveCount(2);
  await expect(page.locator('#limit')).toHaveValue('7');
  for (const box of ['turns-cancel', 'opens', 'limit', 'closes']) await expect(page.locator(`#${box}`), box).toBeDisabled();
  for (const name of ['往後移', '不讓']) await expect(page.locator('#order li').first().getByRole('button', { name })).toBeDisabled();
});

test('an old question about the class list changes no newer chart', async ({ page, teacher }) => { // R26
  await openSeated(page, teacher, 6);
  await save(page);
  await page.locator('#edit-list').click();
  await page.locator('#list-text').fill('');
  await page.locator('#list-save').click();
  await expect(page.locator('#ask-yes')).toBeVisible();
  const { chart } = await fromServer(page);
  const saved = await page.request.put(`${api}/charts/${chart.id}`, { data: { ...contentOf(chart), title: '三年二班', revision: chart.revision } });
  expect(saved.ok()).toBe(true);
  await comeBack(page);
  await expect(page.locator('#title')).toHaveValue('三年二班');
  await page.locator('#ask-yes').click();
  await expect(page.locator('#ask-yes')).toBeHidden();
  await page.waitForTimeout(300); // nothing may happen
  await expect(page.locator('#title')).toHaveValue('三年二班');
  await expect(page.locator('.seat.taken')).toHaveCount(6);
});

test('news that was on its way does not replace a class list being edited', async ({ page, teacher }) => { // R26
  await openSeated(page, teacher, 6);
  await save(page);
  const { chart } = await fromServer(page);
  const content = contentOf(chart);
  const students = [...content.students, { id: 'added', no: '7', name: 'S7' }];
  const saved = await page.request.put(`${api}/charts/${chart.id}`, { data: { ...content, students, revision: chart.revision } });
  expect(saved.ok()).toBe(true);
  let letGo = () => {};
  const held = new Promise<void>((done) => { letGo = done; });
  const path = /\/charts\/[^/]+$/;
  const asked = page.waitForRequest(path);
  await page.route(path, async (route) => { await held; await route.continue(); }, { times: 1 });
  await comeBack(page);
  await asked;
  await page.locator('#edit-list').click();
  const late = page.waitForResponse(path);
  letGo();
  await (await late).finished();
  await page.waitForTimeout(300); // nothing may happen
  await page.locator('#list-text').fill(listOf(5));
  await page.locator('#list-save').click();
  await page.locator('#save').click();
  await expect(page.locator('#banner')).toContainText(languages['zh-Hant'].newerCopy);
  expect((await fromServer(page)).chart.students).toHaveLength(7);
});

test('no window about the class list opens while something is being saved', async ({ page, teacher }) => {
  await openSeated(page, teacher, 6);
  let letGo = () => {};
  const held = new Promise<void>((done) => { letGo = done; });
  await page.route(/\/charts\/[^/]+$/, async (route) => { await held; await route.continue(); }, { times: 1 });
  await page.locator('#add-student').focus();
  await page.keyboard.press('ControlOrMeta+s');
  for (const button of ['edit-list', 'add-student', 'delete-students']) await expect(page.locator(`#${button}`), button).toBeDisabled();
  await page.keyboard.press('Enter');
  await page.evaluate(() => {
    const dataTransfer = new DataTransfer();
    dataTransfer.items.add(new File(['1,S1'], 'class.csv'));
    document.body.dispatchEvent(new DragEvent('drop', { dataTransfer, bubbles: true, cancelable: true }));
  });
  await page.waitForTimeout(300); // nothing may happen
  await expect(page.locator('dialog[open]')).toHaveCount(0);
  letGo();
  await expect(page.locator('#saving')).toHaveText('已儲存');
  await expect(page.locator('#add-student')).toBeEnabled();
  await page.keyboard.press('Enter'); // the button still has keyboard focus
  await expect(page.locator('#add-dialog')).toBeVisible();
});

test('an old question frees no seat while a newer chart waits', async ({ page, teacher }) => { // R33
  await openSeated(page, teacher, 6);
  await save(page);
  await page.locator('#title').fill('三年一班'); // not saved, so the page keeps it when it hears of a newer chart
  await page.locator('#choose-students').click();
  await page.locator('[data-seat="4"]').click();
  await expect(page.locator('#ask-yes')).toBeVisible();
  const { chart } = await fromServer(page);
  const saved = await page.request.put(`${api}/charts/${chart.id}`, { data: { ...contentOf(chart), title: '三年二班', revision: chart.revision } });
  expect(saved.ok()).toBe(true);
  await comeBack(page);
  await expect(page.locator('#banner')).toContainText(languages['zh-Hant'].newerCopy);
  await page.locator('#ask-yes').click();
  await expect(page.locator('#ask-yes')).toBeHidden();
  await page.waitForTimeout(300); // nothing may happen
  await expect(page.locator('.seat.taken')).toHaveCount(6);
  await expect(page.locator('#order li')).toHaveCount(0);
});

test('turns whose time ran out while a question was open are simply over', async ({ page, teacher, site }) => { // R12
  await choose(page, teacher);
  const round = await start(page, site);
  await page.locator('#turns-end').click();
  await expect(page.locator('#ask-yes')).toBeVisible();
  await site.later(round.closeAt - round.openAt + 1);
  await page.locator('#ask-yes').click();
  await expect(page.locator('#status')).toContainText('學生選位已結束。2 位學生沒有選位');
  await expect(page.locator('#banner')).toHaveCount(0);
  await expect(page.locator('#turns-end')).toHaveCount(0);
});

test('slips show only the time that is left', async ({ page, teacher, site }) => { // R64
  await choose(page, teacher);
  const round = await start(page, site); // 10 minutes each, closing after 40
  await confirmSeat(site, round, round.students[0]!.code, 1, 1);
  await site.later(25 * 60); // the second student has missed one
  await comeBack(page);
  await page.getByRole('button', { name: '取消 3 S3 的選位' }).click();
  await page.locator('#ask-yes').click();
  await expect(page.locator('#new-code')).toBeVisible();
  const [first, second] = (await fromServer(page)).round!.students;
  expect(second!.endAt).toBeGreaterThan(round.closeAt);
  const shown = periodText(languages['zh-Hant'], second!.startAt!, round.closeAt);
  await expect(page.locator('#order li').nth(1)).toContainText(shown);
  await catchPrinting(page);
  await page.locator('#print-slips').click();
  await expect(page.locator('.slip')).toHaveCount(2);
  await expect(page.locator('.slip').nth(1)).toContainText(shown);
  await expect(page.locator('.slips')).not.toContainText('再有一次機會');

  // Now even the start of the second period comes after the closing time
  await confirmSeat(site, round, first!.code, 1, 1);
  await site.later(8 * 60);
  await comeBack(page);
  await page.getByRole('button', { name: '取消 3 S3 的選位' }).click();
  await page.locator('#ask-yes').click();
  await expect(page.locator('#order li').nth(1)).toContainText('關閉前輪不到');
  await confirmSeat(site, round, (await fromServer(page)).round!.students[0]!.code, 1, 1);
  await comeBack(page);
  await expect(page.locator('#print-slips')).toBeDisabled(); // nobody is left to print for
  await expect(page.locator('#order li').nth(1).getByRole('button')).toHaveCount(0);
});

test('a new code is no longer announced once its student has missed every chance', async ({ page, teacher, site }) => {
  await choose(page, teacher);
  const round = await start(page, site);
  await confirmSeat(site, round, round.students[0]!.code, 1, 1);
  await comeBack(page);
  await page.getByRole('button', { name: '取消 3 S3 的選位' }).click();
  await page.locator('#ask-yes').click();
  await expect(page.locator('#new-code')).toBeVisible();
  await site.later(31 * 60);
  await comeBack(page);
  await expect(page.locator('#order li').first()).toContainText('錯過兩次');
  await expect(page.locator('#new-code')).toHaveCount(0);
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
  await page.locator('#closing').fill('2090-01-01T10:00');
  await page.locator('#set-closing').click();
  await expect(page.locator('#too-far')).toHaveText(languages['zh-Hant'].problems.too_far());
  await expect(page.locator('#banner')).toHaveCount(0); // the page is not behind
  await page.locator('#closing').fill(toBox(closeAt + 3600));
  await expect(page.locator('#too-far')).toHaveCount(0);
  await page.locator('#set-closing').click();
  await expect.poll(async () => (await fromServer(page)).round!.closeAt).toBe(closeAt + 3600);
});

test('locking all seats ends the turns, and turns cannot start again until unlocking', async ({ page, teacher, site }) => { // R42, R11
  await choose(page, teacher);
  const round = await start(page, site);
  await confirmSeat(site, round, round.students[0]!.code, 1, 1); // the page does not know yet
  await page.locator('#lock-all').click();
  await refusedAsOld(page);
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
