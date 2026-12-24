/* Getting a class list in: Excel, CSV, paste, and what happens when the list is wrong or imported again. */
import * as XLSX from 'xlsx';
import type { Page } from '@playwright/test';
import { expect, listOf, openChart, openSeated, pasteList, room, test } from '../site.ts';

async function chooseFile(page: Page, teacher: string, name: string, buffer: Buffer) {
  await openChart(page, teacher);
  await page.locator('#edit-list').click();
  await page.locator('#file').setInputFiles({ name, mimeType: 'application/octet-stream', buffer });
}

const excelFile = (sheet: XLSX.WorkSheet, bookType: 'xlsx' | 'xls'): Buffer => {
  const book = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(book, sheet);
  return XLSX.write(book, { type: 'buffer', bookType });
};

for (const type of ['xlsx', 'xls', 'csv'] as const) {
  test(`student numbers such as A1015 import from .${type}`, async ({ page, teacher }) => {
    const rows = [['座號', '學號', '姓名'], ['1', 'A1015', '王小明'], ['2', 'A1002', '陳怡君']];
    const file = type === 'csv' ? Buffer.from(rows.join('\r\n')) : excelFile(XLSX.utils.aoa_to_sheet(rows), type);
    await chooseFile(page, teacher, `class.${type}`, file);
    await expect(page.locator('#list-text')).toHaveValue('A1015\t王小明\nA1002\t陳怡君');
  });
}

for (const type of ['xlsx', 'xls'] as const) {
  test(`student numbers stored as numbers in .${type} keep every digit`, async ({ page, teacher }) => {
    const sheet = XLSX.utils.aoa_to_sheet([['學號', '姓名'], [1015, '王小明'], [15, '陳怡君'], [112024001001, '林志豪']]);
    sheet.A3.z = '0000'; // Excel shows 15 as 0015
    await chooseFile(page, teacher, `class.${type}`, excelFile(sheet, type));
    await expect(page.locator('#list-text')).toHaveValue('1015\t王小明\n0015\t陳怡君\n112024001001\t林志豪');
  });

  test(`imports an Excel .${type} file`, async ({ page, teacher }) => {
    const book = XLSX.utils.book_new();
    XLSX.utils.book_append_sheet(book, XLSX.utils.aoa_to_sheet([['學號', '姓名'], ['01', '王小明'], ['02', '陳怡君']]));
    await chooseFile(page, teacher, `class.${type}`, XLSX.write(book, { type: 'buffer', bookType: type }));
    await expect(page.locator('#list-report')).toHaveText('找到 2 位學生');
    await page.locator('#list-save').click();
    await expect(page.locator('.waiting .person')).toHaveText(['01王小明', '02陳怡君']);
  });
}

test('imports a Big5 CSV from Traditional Chinese Windows', async ({ page, teacher }) => {
  await chooseFile(page, teacher, 'class.csv', Buffer.from('bec7b8b92ca96da6570a312cb3afa9c9a767', 'hex'));
  await expect(page.locator('#list-text')).toHaveValue('1\t陳怡君');
});

test('refuses a file that is not a list', async ({ page, teacher }) => {
  await chooseFile(page, teacher, 'photo.png', Buffer.from([0x89, 0x50, 0x4e, 0x47, 0, 0]));
  await expect(page.locator('#list-report')).toHaveText('無法讀取這個檔案，請使用 Excel（.xlsx、.xls）或 CSV 檔案。');
  await expect(page.locator('#list-save')).toBeDisabled();
});

test('warns about doubtful lines before saving', async ({ page, teacher }) => {
  await openChart(page, teacher);
  await page.locator('#edit-list').click();
  await page.locator('#list-text').fill('No,Name\n1,Ann\n2,\n3,Bob\n3,Cy\n,Di'); // R22
  await expect(page.locator('#list-report .issue')).toHaveText([
    '已略過 1 行：有學號但沒有姓名。', '有多位學生使用相同學號：3', '1 位學生沒有學號。',
  ]);
});

test('importing again keeps seats; a different class starts unseated', async ({ page, teacher }) => {
  await openSeated(page, teacher, 6);
  const before = await room(page);
  await pasteList(page, listOf(6).replace('S5', 'New student')); // R10
  expect(await room(page)).toEqual(before);
  await expect(page.locator('.seat .name', { hasText: 'New student' })).toBeVisible();
  await pasteList(page, listOf(6).replaceAll('S', 'Other')); // R11
  await expect(page.locator('.seat.taken')).toHaveCount(0);
  await expect(page.locator('.waiting .person')).toHaveCount(6);
});

test('cancel changes nothing, and an emptied list removes everyone', async ({ page, teacher }) => {
  await openSeated(page, teacher, 3);
  await page.locator('#edit-list').click();
  await page.locator('#list-text').fill('');
  await page.locator('#list-cancel').click();
  await expect(page.locator('.seat.taken')).toHaveCount(3);
  await page.locator('#edit-list').click();
  await page.locator('#list-text').fill('');
  await expect(page.locator('#list-save')).toHaveText('移除所有學生');
  await page.locator('#list-save').click();
  await expect(page.locator('#ask-text')).toHaveText('要刪除全部 3 位學生嗎？3 個座位會空出來。');
  await page.locator('#ask-yes').click();
  await expect(page.locator('.seat.taken')).toHaveCount(0);
  await expect(page.locator('#lists .empty')).toBeVisible();
});
