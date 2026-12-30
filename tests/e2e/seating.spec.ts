/* Arranging a class, from a pasted list to the PDF. R numbers are requirements in docs/seating-chart-spec.md. */
import { readFileSync } from 'node:fs';
import { expect, listOf, openChart, openSeated, pasteList, room, save, seatAt, shows, test } from '../site.ts';

test('from pasted list to PDF', { tag: '@smoke' }, async ({ page, teacher }) => {
  await openChart(page, teacher);
  await page.locator('#title').fill('三年甲班');
  await pasteList(page, listOf(42));
  await expect(page.locator('.waiting .person')).toHaveCount(42);
  await page.locator('#by-number').click();
  expect((await room(page)).at(-1)).toEqual(['1', '2', '3', '4', '5', '6', '7']); // R12

  await (await seatAt(page, 5, 0)).dragTo(await seatAt(page, 0, 6));
  await page.locator('#ask-yes').click(); // R70
  await expect(page.locator('#ask')).toHaveCount(0);
  const swapped = await room(page);
  expect([swapped[5]![0], swapped[0]![6]]).toEqual(['42', '1']); // R5

  await save(page);
  await page.reload();
  await expect(page.locator('.seat.taken')).toHaveCount(42);
  expect(await room(page)).toEqual(swapped); // R8
  await expect(page.locator('#title')).toHaveValue('三年甲班');

  const download = page.waitForEvent('download');
  await page.locator('#pdf').click();
  const file = await download;
  expect(file.suggestedFilename()).toMatch(/^三年甲班 座位表 \d{4}-\d\d-\d\d\.pdf$/);
  const pdf = readFileSync(await file.path()).toString('latin1');
  expect(pdf).toMatch(/^%PDF-/);
  expect(pdf).toContain('/MediaBox [0 0 841.89 595.28]'); // A4 landscape
  expect(pdf.length).toBeGreaterThan(50_000); // the drawn page is in there
});

test('dragging to an empty seat, then back to the list', async ({ page, teacher }) => {
  await openSeated(page, teacher, 3);
  await (await seatAt(page, 5, 0)).dragTo(await seatAt(page, 2, 3)); // R4
  let now = await room(page);
  expect([now[5]![0], now[2]![3]]).toEqual(['', '1']);
  await (await seatAt(page, 2, 3)).dragTo(page.locator('.roster-head'));
  now = await room(page);
  expect(now[2]![3]).toBe('');
  await expect(page.locator('.waiting .no')).toHaveText(['1']);
});

test('a student from the list replaces whoever is in the seat', async ({ page, teacher }) => {
  await openSeated(page, teacher, 2);
  await pasteList(page, listOf(3));
  shows(page, 'Student 3 has no seat. The teacher drags them onto the seat of student 1, and the page asks first');
  await page.locator('.waiting .person').dragTo(await seatAt(page, 5, 0)); // R5
  await expect(page.locator('#ask-text')).toHaveText('3 S3 會坐到 1 S1 的座位，1 S1 會移回「未入座」名單。要取代嗎？'); // R70
  await page.locator('#ask-yes').click();
  await expect(page.locator('#ask')).toHaveCount(0);
  expect((await room(page))[5]!.slice(0, 2)).toEqual(['3', '2']);
  await expect(page.locator('.waiting .no')).toHaveText(['1']);
});

test('clicking a student and then a seat', async ({ page, teacher }) => {
  await openChart(page, teacher);
  await pasteList(page, listOf(2));
  await page.locator('.waiting .person').first().click();
  await expect(page.locator('#status')).toHaveText('已選取 1 S1，請選擇座位。');
  await (await seatAt(page, 0, 0)).click();
  expect((await room(page))[0]![0]).toBe('1');
});

test('swapping two students asks first, and moving to an empty seat does not', async ({ page, teacher }) => { // R70
  await openSeated(page, teacher, 3);
  const before = await room(page);
  const first = await seatAt(page, 5, 0);
  shows(page, 'The teacher drags student 1 onto the seat of student 2. The page asks first, and after "cancel" nobody has moved');
  await first.dragTo(await seatAt(page, 5, 1));
  await expect(page.locator('#ask-text')).toHaveText('1 S1 和 2 S2 會對調座位。要對調嗎？');
  await page.locator('#ask-no').click();
  await expect(page.locator('#ask')).toHaveCount(0);
  expect(await room(page)).toEqual(before);

  shows(page, 'The same by clicking one student, then the other. This time the teacher agrees, and the two swap');
  await first.click(); // the same by clicking one student, then the other
  await (await seatAt(page, 5, 1)).click();
  await page.keyboard.press('Escape');
  await expect(page.locator('#ask')).toHaveCount(0);
  expect(await room(page)).toEqual(before);
  await (await seatAt(page, 5, 1)).click(); // the first student is still selected
  await page.locator('#ask-yes').click();
  await expect(page.locator('#ask')).toHaveCount(0);
  expect((await room(page))[5]!.slice(0, 3)).toEqual(['2', '1', '3']);

  shows(page, 'Moving student 2 to an empty seat does not ask');
  await first.dragTo(await seatAt(page, 0, 0));
  await expect(page.locator('#ask')).toHaveCount(0);
  expect((await room(page))[0]![0]).toBe('2');
});

test('arrow keys and Delete work on seats', async ({ page, teacher }) => {
  await openSeated(page, teacher, 7);
  await (await seatAt(page, 5, 0)).focus();
  await page.keyboard.press('ArrowRight');
  await expect(await seatAt(page, 5, 1)).toBeFocused();
  await page.keyboard.press('Delete');
  expect((await room(page))[5]).toEqual(['1', '', '3', '4', '5', '6', '7']);
});

test('undo and redo', async ({ page, teacher }) => {
  await openSeated(page, teacher, 5);
  const before = await room(page);
  await page.locator('#clear').click();
  await expect(page.locator('.seat.taken')).toHaveCount(0);
  await page.locator('#undo').click();
  expect(await room(page)).toEqual(before);
  await page.locator('#redo').click();
  await expect(page.locator('.seat.taken')).toHaveCount(0);
  await page.keyboard.press('ControlOrMeta+z');
  expect(await room(page)).toEqual(before);
});

test('shuffle keeps everyone seated', async ({ page, teacher }) => {
  await openSeated(page, teacher, 42);
  await page.locator('#shuffle').click();
  const numbers = (await room(page)).flat().map(Number).sort((a, b) => a - b);
  expect(numbers).toEqual(Array.from({ length: 42 }, (_, i) => i + 1));
});

test('a smaller room sends students back to the list and says so', async ({ page, teacher }) => {
  await openSeated(page, teacher, 42);
  await page.locator('[data-step="cols"][data-by="1"]').click();
  await page.locator('[data-step="rows"][data-by="-1"]').click(); // R6, R7: 7 × 6 to 8 × 5
  await expect(page.locator('#status')).toHaveText('7 位學生的座位已移除，並移回「未入座」名單。');
  await expect(page.locator('.waiting .person')).toHaveCount(7);
  await expect(page.locator('[data-seat]')).toHaveCount(40);
});

test('with more students than seats, the highest number is left out', async ({ page, teacher }) => {
  await openSeated(page, teacher, 43); // R14
  await expect(page.locator('#status')).toHaveText('還有 1 位學生沒有座位，請增加直排或橫排。');
  await expect(page.locator('.waiting .no')).toHaveText(['43']);
});

test('front at top turns the room around without moving anyone', async ({ page, teacher }) => {
  await openSeated(page, teacher, 42);
  const before = await room(page);
  await page.locator('[data-front="top"]').click(); // R21
  const after = await room(page);
  expect(after[0]![6]).toBe('1');
  expect(after).toEqual(before.map((row) => row.toReversed()).toReversed());
});
