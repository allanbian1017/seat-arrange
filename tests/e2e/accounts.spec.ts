/* Signing in, saving to the account, locks and the class list. R numbers are in docs/student-seat-choice-spec.md. */
import type { Page } from '@playwright/test';
import { ADMIN, api, comeBack, expect, listOf, openChart, openSeated, pasteList, room, save, seatAt, shows, signIn, test } from '../site.ts';

test('signing in, and being refused', { tag: '@smoke' }, async ({ page, teacher }) => {
  await page.goto('/');
  await expect(page).toHaveTitle('教師登入');
  await page.locator('#email').fill('stranger@gmail.com');
  await page.getByRole('button', { name: '登入' }).click();
  await expect(page.getByRole('alert')).toContainText('這個帳號沒有使用權限'); // R17
  await page.locator('#email').fill(teacher);
  await page.getByRole('button', { name: '登入' }).click();
  await expect(page).toHaveTitle('我的座位表');
  await page.locator('#sign-out').click();
  await expect(page).toHaveTitle('教師登入');
  for (const path of ['/', '/admin', '/#K2JTw8eNF2LeQwqpPG5nto']) {
    await page.goto(path);
    await expect(page).toHaveURL('/sign-in');
  }
});

/** Opens the sign-in page with a stand-in for Google's button, which needs a real account. Like Google's script, it styles the
 * button in three ways: a <style> element, a style attribute in its HTML, and a stylesheet from Google's address. */
async function openWithGoogle(page: Page, website: string) {
  await page.route(`${api}/auth/config`, (route) => route.fulfill({
    json: { clientId: 'client', dev: false }, headers: { 'Access-Control-Allow-Origin': website, 'Access-Control-Allow-Credentials': 'true' },
  }));
  await page.route('https://accounts.google.com/gsi/style', (route) => route.fulfill({ contentType: 'text/css', body: '.g-button { letter-spacing: 3px }' }));
  await page.route('https://accounts.google.com/gsi/client', (route) => route.fulfill({
    contentType: 'text/javascript',
    body: `window.google = { accounts: { id: {
      initialize(options) { this.options = options; },
      renderButton(place) {
        place.innerHTML = '<button class="g-button"><svg viewBox="0 0 48 48"><g style="clip-path: circle(20px)"><rect width="48" height="48"/></g></svg>Google</button>';
        place.firstChild.onclick = () => this.options.callback({ credential: 'forged' });
      },
    } } };
    document.head.append(
      Object.assign(document.createElement('style'), { textContent: '.g-button svg { width: 18px; height: 18px }' }),
      Object.assign(document.createElement('link'), { rel: 'stylesheet', href: 'https://accounts.google.com/gsi/style' }),
    );`,
  }));
  await page.goto('/sign-in');
  return page.getByRole('button', { name: 'Google' });
}

// This goes up to the server's own check of the token.
test('signing in with Google sends its token to the server once', async ({ site, someoneElse }) => {
  const page = await someoneElse(); // `page` may not contact Google
  const sent: unknown[] = [];
  page.on('request', (request) => { if (request.method() === 'POST' && request.url() === `${api}/auth/google`) sent.push(request.postDataJSON()); });
  await (await openWithGoogle(page, site.url)).click();
  await expect(page.getByRole('alert')).toContainText('登入沒有成功');
  expect(sent).toEqual([{ credential: 'forged' }]);
});

test("the page's security policy lets Google style its button", async ({ site, someoneElse }) => { // ADR 0048
  const page = await someoneElse();
  const errors: string[] = []; // the browser reports there what the policy blocks
  page.on('console', (message) => { if (message.type() === 'error') errors.push(message.text()); });
  const button = await openWithGoogle(page, site.url);
  await expect(button.locator('svg'), 'the <style> element').toHaveCSS('width', '18px');
  await expect(button.locator('g'), 'the style attribute').toHaveCSS('clip-path', 'circle(20px)');
  await expect(button, 'the stylesheet from Google').toHaveCSS('letter-spacing', '3px');
  expect(errors).toEqual([]);
});

test('several charts: make, name, delete and restore', async ({ page, teacher }) => {
  await signIn(page.context(), teacher);
  await page.goto('/');
  shows(page, 'The teacher makes two charts');
  for (const name of ['三年甲班', '三年乙班']) { // R19
    await page.locator('#new-chart').click();
    await page.locator('#title').fill(name);
    await save(page);
    await page.locator('#my-charts').click();
  }
  await expect(page.locator('#charts a')).toHaveText(['三年乙班', '三年甲班']);
  shows(page, 'The teacher deletes one of them. It is gone from the list, and only the closed line "Deleted charts" is left');
  await page.getByRole('button', { name: '刪除「三年甲班」' }).click();
  await page.locator('#ask-yes').click();
  await expect(page.locator('#charts a')).toHaveText(['三年乙班']);
  const restore = page.getByRole('button', { name: '還原「三年甲班」' });
  await expect(restore).toBeHidden(); // R50: out of sight until the teacher opens the section
  shows(page, 'The teacher opens that line on purpose, restores the chart, and opens it');
  await page.getByText('已刪除的座位表', { exact: true }).click();
  await restore.click();
  await expect(page.locator('#charts a')).toHaveCount(2);
  await page.getByRole('link', { name: '三年甲班' }).click();
  await expect(page.locator('#title')).toHaveValue('三年甲班');
});

test('two computers: one refreshes, or is refused if it has unsaved changes', async ({ page, teacher, someoneElse }) => {
  await openSeated(page, teacher, 6);
  await expect(page.locator('#saving')).toHaveText('有未儲存的變更'); // R31
  await save(page);

  const school = await someoneElse();
  await signIn(school.context(), teacher);
  await school.goto(page.url());
  await expect(school.locator('.seat.taken')).toHaveCount(6); // R20

  await page.locator('#title').fill('home');
  await save(page);
  await comeBack(school);
  await expect(school.locator('#title')).toHaveValue('home'); // R33: nothing unsaved, so it refreshes
  await expect(school.locator('#status')).toHaveText('已更新為最新的座位表。');

  await school.locator('#clear').click();
  await page.locator('#title').fill('home again');
  await save(page);
  await school.locator('#save').click(); // R26
  await expect(school.locator('#banner')).toContainText('其他地方已儲存較新的座位表');
  await expect(school.locator('.seat.taken')).toHaveCount(0); // its changes stay until the teacher decides
  await expect(school.locator('#save')).toBeDisabled();
  await school.locator('#show-newest').click();
  await expect(school.locator('.seat.taken')).toHaveCount(6);
  await expect(school.locator('#title')).toHaveValue('home again');
  await expect(school.locator('#undo')).toBeDisabled();
});

test('leaving with unsaved changes asks first', async ({ page, teacher }) => {
  await openSeated(page, teacher, 3);
  await page.locator('#my-charts').click();
  await page.locator('#ask-no').click();
  await expect(page.locator('.seat.taken')).toHaveCount(3);
  let warned = 0;
  page.on('dialog', (d) => { warned++; d.accept(); });
  await page.reload();
  expect(warned).toBe(1);
  await expect(page.locator('.seat.taken')).toHaveCount(0);
  await page.locator('#title').fill('x');
  await page.locator('#my-charts').click();
  await page.locator('#ask-yes').click();
  await expect(page).toHaveTitle('我的座位表');
});

test('when the sign-in runs out, unsaved changes stay and can still be saved', async ({ page, teacher, site }) => {
  await openSeated(page, teacher, 3);
  await site.later(12 * 3600 + 1); // R67
  await page.locator('#save').click();
  await expect(page.locator('#banner')).toContainText('登入已過期');
  const [tab] = await Promise.all([page.waitForEvent('popup'), page.getByRole('link', { name: '在新分頁登入' }).click()]);
  await tab.locator('#email').fill(teacher);
  await tab.getByRole('button', { name: '登入' }).click();
  await expect(tab).toHaveTitle('我的座位表');
  await save(page);
  await expect(page.locator('#banner')).toBeHidden();
});

test('when the server stops, the page says so and nothing is lost', async ({ page, teacher, site }) => {
  await openSeated(page, teacher, 3);
  await save(page);
  await page.locator('#clear').click();
  await page.route(`${api}/**`, (route) => route.abort());
  await page.locator('#save').click();
  await expect(page.locator('#banner')).toContainText('無法連線到伺服器'); // R47
  await page.unroute(`${api}/**`);
  expect((await room(page)).flat().filter(Boolean)).toEqual([]);
  await save(page);
  await site.stop();
  await page.reload(); // the website is elsewhere, so the page still opens
  await expect(page.getByRole('alert')).toContainText('無法連線到伺服器');
  await site.start();
  await signIn(page.context(), teacher); // the test server makes a new signing key each time
  await page.reload();
  await expect(page.locator('#saving')).toHaveText('已儲存');
  await expect(page.locator('.waiting .person')).toHaveCount(3);
});

test('adding, deleting and clearing students, one of them in a locked seat', async ({ page, teacher }) => {
  await openSeated(page, teacher, 4);
  // R58: the same number is a warning, the same student is refused.
  await page.locator('#add-student').click();
  await page.locator('#new-no').fill('4');
  await page.locator('#new-name').fill('S4');
  await expect(page.locator('#add-dialog .issue')).toContainText('相同學號和姓名');
  await expect(page.locator('#add-save')).toBeDisabled();
  await page.locator('#new-name').fill('Another');
  await expect(page.locator('#add-dialog .issue')).toContainText('仍可新增');
  await page.locator('#add-save').click();
  await expect(page.locator('.waiting .person')).toHaveText(['4Another']); // R56

  await (await seatAt(page, 5, 1)).click();
  await page.locator('#lock-seat').click();
  await expect(page.locator('.seat .lock')).toHaveCount(1);

  await page.locator('#clear').click(); // R8
  await expect(page.locator('.seat.taken .no')).toHaveText(['2']);
  await page.locator('#undo').click();

  const remove = async (...names: string[]) => {
    await page.locator('#delete-students').click();
    for (const name of names) await page.locator('#delete-dialog').getByLabel(name).check();
    await page.locator('#delete-save').click();
  };
  await remove('1 S1', '4 Another');
  await expect(page.locator('.person .no')).toHaveText(['2', '3', '4']);
  await remove('2 S2');
  await expect(page.locator('#ask-text')).toContainText('2 S2的座位已鎖定'); // R57, R9
  await page.locator('#ask-no').click();
  await expect(page.locator('.person')).toHaveCount(3);
  await remove('2 S2');
  await page.locator('#ask-yes').click();
  await expect(page.locator('.person')).toHaveCount(2);
  await page.locator('#undo').click();
  await expect(page.locator('.seat .lock')).toHaveCount(1); // back in the same seat, still locked

  await page.locator('#delete-students').click();
  await page.locator('#clear-list').click();
  await expect(page.locator('#ask-text')).toHaveText('要刪除全部 3 位學生嗎？3 個座位會空出來。');
  await page.locator('#ask-yes').click();
  await page.locator('#ask-yes').click(); // the locked seat
  await expect(page.locator('#lists .empty')).toBeVisible();
  await page.locator('#undo').click();
  await expect(page.locator('.person')).toHaveCount(3);
});

test('moving a locked student, or shrinking the room under one, asks first', async ({ page, teacher }) => {
  await openSeated(page, teacher, 7);
  await (await seatAt(page, 5, 6)).click();
  await page.locator('#lock-seat').click();
  await expect(page.locator('.seat .lock')).toHaveCount(1);
  await page.locator('[data-step="cols"][data-by="-1"]').click();
  await page.locator('#ask-no').click();
  await expect(page.locator('#cols')).toHaveValue('7');
  await (await seatAt(page, 5, 6)).dragTo(await seatAt(page, 0, 0));
  await page.locator('#ask-yes').click();
  await expect.poll(async () => (await room(page))[0]![0]).toBe('7');
  await expect(page.locator('.seat .lock')).toHaveCount(1); // the lock goes along

  await (await seatAt(page, 5, 0)).dragTo(await seatAt(page, 0, 0)); // a swap with a locked student is one question
  await expect(page.locator('#ask-text')).toHaveText(
    '1 S1 和 7 S7 會對調座位。7 S7的座位已鎖定。這項變更會移動或取消這些座位，要繼續嗎？',
  );
  await page.locator('#ask-yes').click();
  await expect(page.locator('#ask')).toHaveCount(0);
  expect([(await room(page))[0]![0], (await room(page))[5]![0]]).toEqual(['1', '7']);
});

test('the teacher locks one student, and unlocks them again', async ({ page, teacher }) => { // R69
  await openSeated(page, teacher, 6);
  await pasteList(page, listOf(7));
  const lock = page.locator('#lock-seat');
  await page.locator('.waiting .person').click();
  await expect(lock).toHaveCount(0); // 7 has no seat
  await page.keyboard.press('Escape');

  await page.locator('.seated .person', { hasText: 'S3' }).click(); // from the list, too
  await lock.click();
  await expect(page.locator('#status')).toContainText('已鎖定 3 S3 的座位');
  await expect(page.getByRole('button', { name: /3 S3.*已鎖定/ })).toHaveCount(1);
  await page.locator('#undo').click();
  await expect(page.locator('.seat .lock')).toHaveCount(0);
  await page.locator('#redo').click();
  await expect(page.locator('.seat .lock')).toHaveCount(1);

  await save(page);
  await page.reload();
  await expect(page.locator('.seat .lock')).toHaveCount(1);
  for (let i = 0; i < 5; i++) {
    await page.locator('#shuffle').click();
    expect((await room(page))[5]![2]).toBe('3');
  }
  await page.locator('#clear').click();
  await expect(page.locator('.seat.taken .no')).toHaveText(['3']);

  await (await seatAt(page, 5, 2)).click();
  await expect(lock).toHaveText('解除鎖定');
  await lock.click();
  await expect(page.locator('#status')).toHaveText('已解除 3 S3 的座位鎖定。');
  await page.locator('#clear').click();
  await expect(page.locator('.seat.taken')).toHaveCount(0);
});

test('with all seats locked, no tool can move anyone', async ({ page, teacher }) => {
  await openChart(page, teacher);
  await pasteList(page, listOf(4));
  await page.locator('#by-number').click();
  const before = await room(page);
  await page.locator('#lock-all').click(); // R54, and it saves first (R32)
  await expect(page.locator('#unlock-all')).toBeVisible();
  await expect(page.locator('#saving')).toHaveText('已儲存');
  for (const tool of ['by-number', 'shuffle', 'clear', 'undo', 'redo', 'edit-list', 'add-student', 'delete-students']) {
    await expect(page.locator(`#${tool}`), tool).toBeDisabled();
  }
  for (const step of await page.locator('[data-step]').all()) await expect(step).toBeDisabled();
  await (await seatAt(page, 5, 0)).dragTo(await seatAt(page, 0, 0));
  await (await seatAt(page, 5, 0)).focus();
  await page.keyboard.press('Delete');
  await page.keyboard.press('ControlOrMeta+z');
  expect(await room(page)).toEqual(before);
  await expect(page.locator('#pdf')).toBeEnabled();
  await page.locator('#unlock-all').click();
  await page.locator('#ask-yes').click();
  await page.locator('#clear').click();
  await expect(page.locator('.seat.taken')).toHaveCount(0);
});

test('only the admin manages the list of teachers', async ({ page, teacher }) => {
  await signIn(page.context(), teacher);
  await page.goto('/');
  await expect(page.locator('#sign-out')).toBeVisible();
  await expect(page.locator('#admin')).toHaveCount(0);
  await page.goto('/admin');
  await expect(page.locator('main')).toContainText('只有管理員');

  await signIn(page.context(), ADMIN);
  await page.goto('/');
  await page.locator('#admin').click();
  const added = `new-${teacher}`;
  await page.locator('#teacher-email').fill(added);
  await page.getByRole('button', { name: '加入教師' }).click();
  await expect(page.locator('#teachers')).toContainText(added); // R51
  await page.getByRole('button', { name: `移除 ${added}` }).click();
  await page.locator('#ask-yes').click();
  await expect(page.locator('#removed-teachers')).toContainText(added);
  await page.getByRole('button', { name: `重新加入 ${added}` }).click();
  await expect(page.locator('#teachers')).toContainText(added);
});
