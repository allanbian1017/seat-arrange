/* Getting a class list in: Excel, CSV, paste, and what happens when the list is wrong or imported again. */
import * as XLSX from 'xlsx';
import type { Page } from '@playwright/test';
import { expect, listOf, openSeated, pasteList, room, test } from '../site.ts';

async function chooseFile(page: Page, name: string, buffer: Buffer) {
  await page.goto('/');
  await page.locator('#edit-list').click();
  await page.locator('#file').setInputFiles({ name, mimeType: 'application/octet-stream', buffer });
}

for (const type of ['xlsx', 'xls'] as const) {
  test(`imports an Excel .${type} file`, async ({ page }) => {
    const book = XLSX.utils.book_new();
    XLSX.utils.book_append_sheet(book, XLSX.utils.aoa_to_sheet([['學號', '姓名'], ['01', '王小明'], ['02', '陳怡君']]));
    await chooseFile(page, `class.${type}`, XLSX.write(book, { type: 'buffer', bookType: type }));
    await expect(page.locator('#list-report')).toHaveText('找到 2 位學生');
    await page.locator('#list-save').click();
    await expect(page.locator('.waiting .person')).toHaveText(['01王小明', '02陳怡君']);
  });
}

test('imports a Big5 CSV from Traditional Chinese Windows', async ({ page }) => {
  await chooseFile(page, 'class.csv', Buffer.from('bec7b8b92ca96da6570a312cb3afa9c9a767', 'hex'));
  await expect(page.locator('#list-text')).toHaveValue('1\t陳怡君');
});

test('refuses a file that is not a list', async ({ page }) => {
  await chooseFile(page, 'photo.png', Buffer.from([0x89, 0x50, 0x4e, 0x47, 0, 0]));
  await expect(page.locator('#list-report')).toHaveText('無法讀取這個檔案，請使用 Excel（.xlsx、.xls）或 CSV 檔案。');
  await expect(page.locator('#list-save')).toBeDisabled();
});

test('warns about doubtful lines before saving', async ({ page }) => {
  await page.goto('/');
  await page.locator('#edit-list').click();
  await page.locator('#list-text').fill('No,Name\n1,Ann\n2,\n3,Bob\n3,Cy\n,Di'); // R22
  await expect(page.locator('#list-report .issue')).toHaveText([
    '已略過 1 行：有學號但沒有姓名。', '有多位學生使用相同學號：3', '1 位學生沒有學號。',
  ]);
});

test('importing again keeps seats; a different class starts unseated', async ({ page }) => {
  await openSeated(page, 6);
  const before = await room(page);
  await pasteList(page, listOf(6).replace('S5', 'New student')); // R10
  expect(await room(page)).toEqual(before);
  await expect(page.locator('.seat .name', { hasText: 'New student' })).toBeVisible();
  await pasteList(page, listOf(6).replaceAll('S', 'Other')); // R11
  await expect(page.locator('.seat.taken')).toHaveCount(0);
  await expect(page.locator('.waiting .person')).toHaveCount(6);
});

test('cancel changes nothing, and an emptied list removes everyone', async ({ page }) => {
  await openSeated(page, 3);
  await page.locator('#edit-list').click();
  await page.locator('#list-text').fill('');
  await page.locator('#list-cancel').click();
  await expect(page.locator('.seat.taken')).toHaveCount(3);
  await page.locator('#edit-list').click();
  await page.locator('#list-text').fill('');
  await expect(page.locator('#list-save')).toHaveText('移除所有學生');
  await page.locator('#list-save').click();
  await expect(page.locator('.seat.taken')).toHaveCount(0);
  await expect(page.locator('#lists .empty')).toBeVisible();
});
