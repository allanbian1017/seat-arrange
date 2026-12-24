import test from 'node:test';
import assert from 'node:assert/strict';
import { DEFAULT, languages } from '../../src/i18n.ts';

const { en, 'zh-Hant': zh } = languages;

test('Chinese is the default, and nothing in it is left empty or in English only', () => {
  assert.equal(DEFAULT, 'zh-Hant');
  const same = (Object.keys(en) as (keyof typeof en)[]).filter((key) => en[key] === '' || zh[key] === '' || en[key] === zh[key]);
  assert.deepEqual(same, []);
});

test('English uses singular and plural', () => {
  assert.equal(en.found(1), '1 student found');
  assert.equal(en.found(2), '2 students found');
  assert.equal(en.noRoom(1), '1 student does not fit. Add a row or column.');
  assert.equal(en.noRoom(3), '3 students do not fit. Add a row or column.');
  assert.equal(en.sheetSummary(1, 1, 6), '1 student, 1 column × 6 rows');
});

test('page and file names work with and without a class name', () => {
  assert.equal(zh.pageTitle('三年甲班'), '三年甲班 座位表');
  assert.equal(zh.pageTitle(''), '座位表');
  assert.equal(zh.fileName('', '2026-01-05'), '座位表 2026-01-05.pdf');
  assert.equal(en.fileName('3B', '2026-01-05'), '3B seating chart 2026-01-05.pdf');
  assert.equal(en.fileName('', '2026-01-05'), 'Class seating chart 2026-01-05.pdf');
});

test('an empty seat is described as empty', () => {
  assert.equal(zh.seatLabel(zh.seatName(1, 2)), '第 1 橫排第 2 直排：空位');
  assert.equal(en.seatLabel(en.seatName(1, 2)), 'Row 1, column 2: empty');
  assert.equal(en.seatLabel(en.seatName(1, 2), '5 Ben'), 'Row 1, column 2: 5 Ben');
});
