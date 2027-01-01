import test from 'node:test';
import assert from 'node:assert/strict';
import * as C from '../../src/core.ts';
import type { ClassList, Plan } from '../../src/core.ts';
import { pdfFromJpeg } from '../../src/sheet.ts';

const pairs = (r: ClassList) => r.students.map((s) => [s.no, s.name]);
let n = 0;
const planWith = (count: number, cols = 7, rows = 6) => C.resize(C.replaceStudents(C.newPlan(),
  Array.from({ length: count }, (_, i) => ({ no: String(i + 1), name: `S${i + 1}` })), () => `id${n++}`), cols, rows);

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

  const list = ['A1015', 'B1001', 'A1002', 'A999'].map((no) => ({ no, name: `S${no}` }));
  const p = C.seatByNumber(C.replaceStudents(C.newPlan(), list, () => `id${n++}`));
  assert.deepEqual(p.seats.slice(0, 4).map((id) => p.students.find((s) => s.id === id)?.no), ['A999', 'A1002', 'A1015', 'B1001']);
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
  const other = C.replaceStudents(p, list.map((s) => ({ no: s.no, name: `Z${s.no}` })), () => `new${n++}`);
  assert.equal(other.seats.filter(Boolean).length, 0);
});

test('seat by number starts at the bottom left with the front at the bottom', () => {
  const p = C.seatByNumber(planWith(42));
  const nos = (plan: Plan) => C.displayOrder(plan).map((i) => plan.students.find((s) => s.id === plan.seats[i])?.no);
  assert.deepEqual(nos(p).slice(-7), ['1', '2', '3', '4', '5', '6', '7']);
  assert.deepEqual(nos({ ...p, frontAtTop: true }).slice(0, 7), ['7', '6', '5', '4', '3', '2', '1']);
});

test('a room size that is not a number is refused, not kept', () => {
  assert.throws(() => C.resize(C.newPlan(), Number.NaN, 3), RangeError);
});

test('PDF cross-reference offsets point at objects', () => {
  const s = Buffer.from(pdfFromJpeg(new Uint8Array([255, 216, 255, 217]), 1, 1, '三班')).toString('latin1');
  const offsets = [...s.matchAll(/^(\d{10}) 00000 n/gm)].map((m) => Number(m[1]!));
  offsets.forEach((o, i) => { assert.ok(s.startsWith(`${i + 1} 0 obj`, o)); });
  assert.ok(s.startsWith('xref', Number(s.match(/startxref\n(\d+)/)![1]!)));
});

/** 1 to `count` seated by number in a 4 × 3 room, with some of them locked. */
const lockedPlan = (count: number, ...numbers: number[]) => {
  const p = C.seatByNumber(planWith(count, 4, 3));
  return { ...p, locked: numbers.map((no) => p.students[no - 1]!.id) };
};
const seatsOf = (p: Plan) => p.seats.map((id) => p.students.find((s) => s.id === id)?.no ?? '');

test('the one-click tools leave locked students where they are', () => { // R8
  const p = lockedPlan(6, 2, 5);
  const moved = C.place(p, p.students[1]!.id, 11); // 2 stays locked in its new seat
  assert.deepEqual(moved.locked, p.locked);
  assert.deepEqual(seatsOf(C.clearSeats(moved)), ['', '', '', '', '5', '', '', '', '', '', '', '2']);
  assert.deepEqual(seatsOf(C.seatByNumber(moved)), ['1', '3', '4', '6', '5', '', '', '', '', '', '', '2']);
  for (let i = 0; i < 50; i++) {
    const mixed = C.shuffle(moved);
    assert.equal(seatsOf(mixed)[4], '5');
    assert.equal(seatsOf(mixed)[11], '2');
    assert.deepEqual(seatsOf(mixed).filter(Boolean).sort(), ['1', '2', '3', '4', '5', '6']);
    assert.deepEqual(C.lockedMoved(moved, mixed), []);
  }
});

test('with a full room, tools still seat around the locked students', () => {
  const p = lockedPlan(14, 12); // 12 seats: 13 and 14 have none
  assert.deepEqual(C.unseated(p).map((s) => s.no), ['13', '14']);
  assert.equal(seatsOf(C.seatByNumber(C.clearSeats(p)))[11], '12');
  const mixed = C.shuffle(p);
  assert.equal(mixed.seats.filter(Boolean).length, 12);
  assert.equal(seatsOf(mixed)[11], '12');
});

test('lockedMoved finds every locked student a change would move', () => { // R9
  const p = lockedPlan(8, 1, 4, 8);
  const names = (after: Plan) => C.lockedMoved(p, after).map((s) => s.no);
  const id = (no: number) => p.students[no - 1]!.id;
  assert.deepEqual(names(C.place(p, id(2), 10)), []);
  assert.deepEqual(names(C.place(p, id(2), 0)), ['1']); // swapped away
  assert.deepEqual(names(C.unseat(p, id(4))), ['4']);
  // Seats 5 to 8 get other places in the list when the room is wider, but nobody moves.
  assert.deepEqual(names(C.resize(p, 5, 3)), []);
  assert.deepEqual(names(C.resize(p, 3, 3)), ['4', '8']);
  assert.deepEqual(names(C.replaceStudents(p, [{ no: '9', name: 'Other' }], () => 'new')), ['1', '4', '8']);
  assert.deepEqual(names(C.removeStudents(p, new Set([id(1), id(2)]))), ['1']);
});

test('one student can be locked and unlocked', () => { // R69
  const p = lockedPlan(13, 1);
  const [one, two] = p.students.map((s) => s.id) as [string, string];
  const both = C.setLocked(p, two, true);
  assert.deepEqual(both.locked, [one, two]);
  assert.deepEqual(C.setLocked(both, two, true).locked, [one, two]); // not twice
  assert.deepEqual(C.setLocked(both, one, false).locked, [two]);
  assert.deepEqual(both.seats, p.seats);
  assert.deepEqual(C.setLocked(p, p.students[12]!.id, true).locked, [one]); // 13 has no seat
});

test('losing a seat ends the lock', () => {
  const p = lockedPlan(4, 1, 2);
  const [one, two] = p.locked;
  assert.deepEqual(C.unseat(p, one!).locked, [two]);
  assert.deepEqual(C.removeStudents(p, new Set([two!])).locked, [one]);
  assert.deepEqual(C.resize(p, 1, 3).locked, [one]);
});

test('adding a student: a repeated number is allowed, the same student is not', () => { // R58
  const p = lockedPlan(3);
  assert.equal(C.alreadyThere(p, { no: '3', name: 'S3' }), 'student');
  assert.equal(C.alreadyThere(p, { no: '3', name: 'Other' }), 'number');
  assert.equal(C.alreadyThere(p, { no: '', name: 'Other' }), null);
  const more = C.addStudent(p, { no: '3', name: 'Other' }, 'new');
  assert.equal(more.students.length, 4);
  assert.deepEqual(more.seats, p.seats);
});
