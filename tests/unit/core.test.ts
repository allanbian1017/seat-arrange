import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import * as C from '../../src/core.ts';
import type { ClassList, Plan } from '../../src/core.ts';
import * as Text from '../../src/i18n.ts';
import { pdfFromJpeg } from '../../src/sheet.ts';

const pairs = (r: ClassList) => r.students.map((s) => [s.no, s.name]);
let n = 0;
const planWith = (count: number, cols = 7, rows = 6) => C.resize(C.replaceStudents(C.newPlan(),
  Array.from({ length: count }, (_, i) => ({ no: String(i + 1), name: 'S' + (i + 1) })), () => 'id' + n++), cols, rows);

test('reads common list shapes', () => {
  const want = [['01', 'Alice Wong'], ['02', 'Ben Li']];
  for (const text of [
    'No,Name\n01,Alice Wong\n02,Ben Li',
    '01\tAlice Wong\r\n02\tBen Li\r\n',
    '01 Alice Wong\n02. Ben Li',
    'Name;Student ID\nAlice Wong;01\nBen Li;02',
    'No.,First name,Last name\n01,Alice,Wong\n02,Ben,Li',
    'Class 3B\n\nNo,Name\n01,"Alice Wong"\n02,Ben Li',
    '01,F,Alice Wong\n02,F,Ben Li',
  ]) assert.deepEqual(pairs(C.parseText(text)), want, text);
});

test('reads Chinese lists, prefers student number, handles side-by-side blocks', () => {
  assert.deepEqual(pairs(C.parseText('序号\t学号\t姓名\n1\t2024001\t王小明\n2\t2024002\t李华')),
    [['2024001', '王小明'], ['2024002', '李华']]);
  assert.deepEqual(pairs(C.parseText('学号,姓名,学号,姓名\n1,王小明,3,张伟\n2,李华,,')),
    [['1', '王小明'], ['2', '李华'], ['3', '张伟']]);
});

test('student numbers can be text such as A1015', () => {
  const want = [['A1015', '王小明'], ['A1002', 'Alice Wong']];
  for (const text of [
    '學號,姓名\nA1015,王小明\nA1002,Alice Wong',
    'A1015\t王小明\nA1002\tAlice Wong',
    'A1015  王小明\nA1002  Alice Wong',
    '座號,學號,姓名\n1,A1015,王小明\n2,A1002,Alice Wong',
    '1,A1015,王小明\n2,A1002,Alice Wong', // a row counter, with no headings to say so
    'A1015,1,王小明\nA1002,2,Alice Wong',
  ]) assert.deepEqual(pairs(C.parseText(text)), want, text);

  // With no other name column, the second column is the name even if it looks like a number.
  assert.deepEqual(pairs(C.parseText('1\tS1\n2\tS2')), [['1', 'S1'], ['2', 'S2']]);

  const list = ['A1015', 'B1001', 'A1002', 'A999'].map((no) => ({ no, name: 'S' + no }));
  const p = C.seatByNumber(C.replaceStudents(C.newPlan(), list, () => 'id' + n++));
  assert.deepEqual(p.seats.slice(0, 4).map((id) => p.students.find((s) => s.id === id)?.no), ['A999', 'A1002', 'A1015', 'B1001']);
  assert.deepEqual(C.restore(JSON.parse(JSON.stringify(C.toSave(p)))), p);
});

test('joins separate family and given name columns', () => {
  assert.deepEqual(pairs(C.parseText('座號,姓,名\n1,陳,怡君\n2,歐陽,思遠')), [['1', '陳怡君'], ['2', '歐陽思遠']]);
});

test('reads UTF-8, Big5 and GBK files', () => {
  const big5 = [0xbe, 0xc7, 0xb8, 0xb9, 0x2c, 0xa9, 0x6d, 0xa6, 0x57, 0x0a, 0x31, 0x2c, 0xb3, 0xaf, 0xa9, 0xc9, 0xa7, 0x67];
  assert.equal(C.decodeText(Uint8Array.from(big5)), '學號,姓名\n1,陳怡君');
  const gbk = [0xd1, 0xa7, 0xba, 0xc5, 0x2c, 0xd0, 0xd5, 0xc3, 0xfb, 0x0a, 0x31, 0x2c, 0xc0, 0xee, 0xbb, 0xaa];
  assert.equal(C.decodeText(Uint8Array.from(gbk)), '学号,姓名\n1,李华');
  assert.equal(C.decodeText(new TextEncoder().encode('\uFEFF學號')), '學號');
});

test('every label named in index.html exists as fixed text in both languages', () => {
  assert.equal(Text.DEFAULT, 'zh-Hant');
  const html = readFileSync(new URL('../../src/index.html', import.meta.url), 'utf8');
  const keys = [...html.matchAll(/data-t(?:-label|-placeholder)?="(\w+)"/g)].map((m) => m[1]!);
  assert.ok(keys.length > 20);
  for (const words of Object.values(Text.languages)) {
    for (const key of keys) assert.equal(typeof (words as Record<string, unknown>)[key], 'string', key);
  }
});

test('names alone get numbers', () => {
  assert.deepEqual(pairs(C.parseText('Alice\nBen')), [['1', 'Alice'], ['2', 'Ben']]);
  assert.deepEqual(pairs(C.parseText('Wong, Alice\nLi, Ben')), [['1', 'Wong Alice'], ['2', 'Li Ben']]);
});

test('reports skipped and doubtful lines', () => {
  const r = C.parseText('No,Name\n1,Ann\n1,Ann\n2,\n3,Bob\n3,Cy\n,Di');
  assert.equal(r.students.length, 4);
  assert.deepEqual(r.issues, [['nameless', 1], ['repeated', 1], ['shared', ['3'], false], ['unnumbered', 1]]);
  assert.deepEqual(C.parseText('  \n'), { students: [], issues: [] });
});

test('list text survives a round trip', () => {
  const s = [{ no: '01', name: 'Alice Wong' }, { no: '', name: 'Ben' }, { no: '03', name: "O'Neil, Cy" }];
  assert.deepEqual(C.parseText(C.studentsToText(s)).students, s);
});

test('placing swaps, or sends the previous student back to the list', () => {
  let p = C.seatByNumber(planWith(3));
  const [a, b, c] = p.students.map((s) => s.id) as [string, string, string];
  p = C.place(p, a, 1);
  assert.deepEqual(p.seats.slice(0, 3), [b, a, c]);
  p = C.place(C.unseat(p, c), c, 0);
  assert.deepEqual(p.seats.slice(0, 3), [c, a, null]);
  assert.deepEqual(C.unseated(p).map((s) => s.id), [b]);
});

test('resize keeps seats that still exist', () => {
  const p = C.seatByNumber(planWith(42));
  const q = C.resize(p, 8, 5);
  assert.equal(q.seats.length, 40);
  assert.equal(q.seats[8], p.seats[7]);
  assert.equal(C.unseated(q).length, 7);
});

test('shuffle seats everyone once and leaves gaps alone', () => {
  let p = C.seatByNumber(planWith(10));
  p = C.place(p, p.students[0]!.id, 30);
  const q = C.shuffle(p);
  assert.deepEqual(q.seats.map(Boolean), p.seats.map(Boolean));
  assert.equal(new Set(q.seats.filter(Boolean)).size, 10);
  const over = C.shuffle(planWith(10, 3, 3));
  assert.equal(new Set(over.seats).size, 9);
  assert.equal(C.unseated(over).length, 1);
});

test('editing a list keeps seats; a different class does not inherit them', () => {
  const p = C.seatByNumber(planWith(4));
  const list = p.students.map(({ no, name }) => ({ no, name }));
  list[1]!.name = 'Renamed';
  assert.deepEqual(C.replaceStudents(p, list, () => 'x').seats, p.seats);
  const other = C.replaceStudents(p, list.map((s) => ({ no: s.no, name: 'Z' + s.no })), () => 'new' + n++);
  assert.equal(other.seats.filter(Boolean).length, 0);
});

test('restore rejects damaged data', () => {
  const p = C.seatByNumber(planWith(4));
  assert.deepEqual(C.restore(JSON.parse(JSON.stringify(C.toSave(p)))), p);
  assert.equal(C.restore({ ...p, frontAtTop: true, version: 2 })?.frontAtTop, true);
  assert.equal(C.restore({ ...p, frontAtTop: true })?.frontAtTop, false);
  assert.equal(C.restore({ ...p, cols: 3 }), null);
  assert.equal(C.restore(null), null);
});

test('seat by number starts at the bottom left with the front at the bottom', () => {
  const p = C.seatByNumber(planWith(42));
  const nos = (plan: Plan) => C.displayOrder(plan).map((i) => plan.students.find((s) => s.id === plan.seats[i])?.no);
  assert.deepEqual(nos(p).slice(-7), ['1', '2', '3', '4', '5', '6', '7']);
  assert.deepEqual(nos({ ...p, frontAtTop: true }).slice(0, 7), ['7', '6', '5', '4', '3', '2', '1']);
});

test('nobody moves when an older saved chart is opened', () => {
  const p = C.resize(C.seatByNumber(planWith(5)), 4, 3);
  for (const frontAtTop of [false, true]) {
    const old = { ...p, frontAtTop, version: 2 };
    const order = p.seats.map((_, i) => i); // how version 2 drew the room
    const before = (frontAtTop ? order : order.reverse()).map((i) => p.seats[i]);
    const now = C.restore(old);
    assert.ok(now);
    assert.deepEqual(C.displayOrder(now).map((i) => now.seats[i]), before);
  }
});

test('PDF cross-reference offsets point at objects', () => {
  const s = Buffer.from(pdfFromJpeg(new Uint8Array([255, 216, 255, 217]), 1, 1, '三班')).toString('latin1');
  const offsets = [...s.matchAll(/^(\d{10}) 00000 n/gm)].map((m) => +m[1]!);
  offsets.forEach((o, i) => { assert.ok(s.startsWith(`${i + 1} 0 obj`, o)); });
  assert.ok(s.startsWith('xref', +s.match(/startxref\n(\d+)/)![1]!));
});
