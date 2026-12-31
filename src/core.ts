/* Class-list parsing and seating rules. No DOM access, so Node can test it.
 */

export interface Entry { no: string; name: string }
export interface Student extends Entry { id: string }

export interface Plan {
  title: string;
  cols: number;
  rows: number;
  frontAtTop: boolean;
  students: Student[];
  /** Student ids, row by row from the front of the room. Within a row they run left
   *  to right as the teacher sees it, standing at the front and facing the class. */
  seats: (string | null)[];
  /** Students the one-click tools leave alone: locked by the teacher, seated before student
   *  turns started, or in a seat they chose. Each one has a seat. Losing the seat ends the lock. */
  locked: string[];
}

export type Issue =
  | [kind: 'nameless' | 'repeated' | 'unnumbered', count: number]
  | [kind: 'shared', numbers: string[], more: boolean];

export interface ClassList { students: Entry[]; issues: Issue[] }

/** Where one list sits in a sheet: column indexes, -1 when absent. */
interface Block { no: number; name: number[]; last?: number }

export const MIN_SIDE = 1;
export const MAX_SIDE = 12;
export const MAX_STUDENTS = 500; // the server refuses more
export const MAX_TEXT = 200; // for a name or a number

/* ---------- Reading a class list ---------- */

// Most specific first: a sheet with both a row counter and a student number
// should use the student number.
const NUMBER_HEADERS = [
  /^(student|pupil)\s*(no|number|num|id)\.?$/i,
  /^(学号|學號|考号|學生編號|学生编号)$/,
  /^(class|roll|seat|reg(ister)?)\s*(no|number|num)\.?$/i,
  /^(座号|座號|班号|班號)$/,
  /^(no|number|num|id|#)\.?$/i,
  /^(编号|編號|序号|序號|号码|號碼)$/,
];
const NAME_HEADER = /^((student|pupil|full)[\s']*s?\s*name|names?|student|pupil|(学生|學生|中文)?姓名|名字|学生|學生)$/i;
const FIRST_NAME = /^(first|given)\s*name$|^名$/i;
const LAST_NAME = /^(last|family|sur)\s*name$|^surname$|^姓氏?$/i;

const LOOKS_LIKE_NUMBER = /^[A-Za-z]{0,4}[-\s]?\d[\w-]*$/;
const LOOKS_LIKE_NAME = /^(?=.*\p{L})[^\d]+$/u;

const clean = (cell: unknown) => String(cell ?? '').replace(/[\s\u3000\uFEFF]+/g, ' ').trim();

function numberRank(cell: string) {
  const rank = NUMBER_HEADERS.findIndex((re) => re.test(cell));
  return rank === -1 ? Infinity : rank;
}

function splitDelimited(text: string, delimiter: string) {
  const rows: string[][] = [];
  let row: string[] = [];
  let cell = '';
  let quoted = false;
  for (let i = 0; i < text.length; i++) {
    const ch = text[i];
    if (quoted) {
      if (ch !== '"') cell += ch;
      else if (text[i + 1] === '"') { cell += '"'; i++; }
      else quoted = false;
    } else if (ch === '"' && cell.trim() === '') { quoted = true; cell = ''; }
    else if (ch === delimiter) { row.push(cell); cell = ''; }
    else if (ch === '\n') { row.push(cell); rows.push(row); row = []; cell = ''; }
    else cell += ch;
  }
  row.push(cell);
  rows.push(row);
  return rows;
}

function textToRows(text: string): string[][] {
  const src = text.replace(/\r\n?/g, '\n').replace(/^\uFEFF/, '');
  const lines = src.split('\n').filter((l) => l.trim());
  if (!lines.length) return [];
  for (const d of ['\t', ',', ';', '\uFF0C', '\u3001']) {
    const hits = lines.filter((l) => l.includes(d)).length;
    if (hits > lines.length / 2) return splitDelimited(src, d);
  }
  // "12 Alice Wong", "12. Alice Wong", or just "Alice Wong"
  return lines.map((line) => {
    const m = line.trim().match(/^([A-Za-z]{0,4}-?\d[\w-]*)[\s.:)\u3001\uFF1A\uFF09\uFF0E]+(.+)$/);
    return m ? [m[1], m[2]] : [line];
  });
}

function findHeader(rows: string[][]): { at: number; blocks: Block[] } | null {
  for (let r = 0; r < Math.min(rows.length, 10); r++) {
    const row = rows[r];
    const names = row.flatMap((c, i) => (NAME_HEADER.test(c) ? [i] : []));
    const first = row.findIndex((c) => FIRST_NAME.test(c));
    const last = row.findIndex((c) => LAST_NAME.test(c));
    if (!names.length && first === -1 && last === -1) continue;

    const numbers = row.flatMap((c, i) => (numberRank(c) < Infinity ? [i] : []));
    const best = (list: number[]) => list.slice().sort((a, b) => numberRank(row[a]) - numberRank(row[b]))[0] ?? -1;
    if (!names.length) {
      return { at: r, blocks: [{ no: best(numbers), name: [first, last].filter((i) => i >= 0), last }] };
    }
    // Printed lists often sit side by side: No | Name | No | Name.
    const blocks = names.map((name, k) => ({
      no: best(numbers.filter((i) => i < name && i > (names[k - 1] ?? -1))),
      name: [name],
    }));
    if (names.length > 1 && blocks.every((b) => b.no >= 0)) return { at: r, blocks };
    return { at: r, blocks: [{ no: best(numbers), name: [names[0]] }] };
  }
  return null;
}

function guessColumns(rows: string[][]): Block[] {
  const width = Math.max(...rows.map((r) => r.length));
  let no: { c: number; distinct: number } | null = null;
  let lettered: { c: number; distinct: number } | null = null;
  let name: { c: number; distinct: number } | null = null;
  let textColumns = 0;
  for (let c = 0; c < width; c++) {
    const cells = rows.map((r) => r[c] || '').filter(Boolean);
    if (!cells.length) continue;
    const distinct = new Set(cells).size;
    const share = (re: RegExp) => cells.filter((v) => re.test(v)).length / cells.length;
    if (share(LOOKS_LIKE_NUMBER) >= 0.8) {
      if (!no || distinct > no.distinct) no = { c, distinct };
      if (cells.every((v) => /^[A-Za-z]/.test(v)) && (!lettered || distinct > lettered.distinct)) lettered = { c, distinct };
    } else if (share(LOOKS_LIKE_NAME) >= 0.5) {
      textColumns++;
      if (!name || distinct > name.distinct) name = { c, distinct };
    }
  }
  // Beside a name, "A1015" is the student number and plain digits are a row counter.
  if (no && name && lettered && lettered.distinct === no.distinct) no = lettered;
  // "Wong, Alice" typed without numbers splits into two text columns.
  if (!no && textColumns === 2 && width === 2) return [{ no: -1, name: [0, 1] }];
  return [{ no: no ? no.c : -1, name: [name ? name.c : no && no.c === 0 ? 1 : 0] }];
}

/** Finds the students in raw spreadsheet rows. */
export function rowsToStudents(rawRows: unknown[][]): ClassList {
  const rows = rawRows.map((r) => Array.from(r, clean)).filter((r) => r.some(Boolean));
  if (!rows.length) return { students: [], issues: [] };

  const header = findHeader(rows);
  const body = header ? rows.slice(header.at + 1) : rows;
  const blocks = header ? header.blocks : guessColumns(rows);

  const students: Entry[] = [];
  const seen = new Set<string>();
  const issues: Issue[] = [];
  let nameless = 0;
  let repeated = 0;
  for (const block of blocks) {
    for (const row of body) {
      const no = block.no >= 0 ? row[block.no] || '' : '';
      let name = block.name.map((c) => row[c] || '').filter(Boolean).join(' ');
      const { last = -1 } = block;
      if (last >= 0 && /^[\p{Script=Han}\s]+$/u.test(name)) { // 姓 and 名 columns: family name first, no space
        name = [last, ...block.name.filter((c) => c !== last)].map((c) => row[c] || '').join('');
      }
      if (!name) { if (no) nameless++; continue; }
      const key = `${no}\t${name}`;
      if (no && seen.has(key)) { repeated++; continue; }
      seen.add(key);
      students.push({ no, name });
    }
  }
  if (students.length && students.every((s) => !s.no)) {
    students.forEach((s, i) => { s.no = String(i + 1); });
  }

  if (nameless) issues.push(['nameless', nameless]);
  if (repeated) issues.push(['repeated', repeated]);
  const counts = new Map<string, number>();
  for (const s of students) if (s.no) counts.set(s.no, (counts.get(s.no) || 0) + 1);
  const shared = [...counts].filter(([, n]) => n > 1).map(([no]) => no);
  if (shared.length) issues.push(['shared', shared.slice(0, 5), shared.length > 5]);
  const unnumbered = students.filter((s) => !s.no).length;
  if (unnumbered) issues.push(['unnumbered', unnumbered]);
  return { students, issues };
}

/** Decodes a text file. Excel saves CSV as Big5 on Traditional Chinese Windows, GBK on Simplified. */
export function decodeText(bytes: Uint8Array): string {
  if (bytes[0] === 0xff && bytes[1] === 0xfe) return new TextDecoder('utf-16le').decode(bytes);
  const attempt = (encoding: string) => {
    try { return new TextDecoder(encoding, { fatal: true }).decode(bytes); } catch { return null; }
  };
  const utf8 = attempt('utf-8');
  if (utf8 !== null) return utf8;
  // About 40% of Big5 characters have a second byte below 0xA1; everyday GBK ones never do.
  let pairs = 0;
  let low = 0;
  for (let i = 0; i < bytes.length; i++) {
    if (bytes[i] < 0x80) continue;
    pairs++;
    if (bytes[++i] < 0xa1) low++;
  }
  const order = low / pairs > 0.15 ? ['big5', 'gb18030'] : ['gb18030', 'big5'];
  return attempt(order[0]) ?? attempt(order[1]) ?? new TextDecoder(order[0]).decode(bytes);
}

export const parseText = (text: string) => rowsToStudents(textToRows(text));
export const studentsToText = (students: Entry[]) => students.map((s) => `${s.no}\t${s.name}`).join('\n');

/* ---------- Seating ---------- */

function emptySeats(cols: number, rows: number): Plan['seats'] {
  const seats: Plan['seats'] = [];
  seats.length = cols * rows; // a RangeError for a size that is not a whole number
  return seats.fill(null);
}

/** The same plan with other seats. Whoever has no seat any more is no longer locked. */
function withSeats(plan: Plan, seats: Plan['seats']): Plan {
  const seated = new Set(seats);
  return { ...plan, seats, locked: plan.locked.filter((id) => seated.has(id)) };
}

/** The seats with only the locked students in them. */
const lockedSeats = (plan: Plan): Plan['seats'] => plan.seats.map((id) => (id !== null && plan.locked.includes(id) ? id : null));

export function newPlan(): Plan {
  return { title: '', cols: 7, rows: 6, frontAtTop: false, students: [], seats: emptySeats(7, 6), locked: [] };
}

export const byNumber = (a: Entry, b: Entry) =>
  Number(a.no === '') - Number(b.no === '') ||
  a.no.localeCompare(b.no, undefined, { numeric: true }) ||
  a.name.localeCompare(b.name);

export const unseated = (plan: Plan) => {
  const seated = new Set(plan.seats);
  return plan.students.filter((s) => !seated.has(s.id));
};

/** Seats a student. Whoever was there takes the student's old seat, or goes back to the list. */
export function place(plan: Plan, studentId: string, seat: number): Plan {
  const seats = plan.seats.slice();
  const from = seats.indexOf(studentId);
  const previous = seats[seat];
  seats[seat] = studentId;
  if (from !== -1 && from !== seat) seats[from] = previous;
  return withSeats(plan, seats);
}

export const unseat = (plan: Plan, studentId: string): Plan =>
  withSeats(plan, plan.seats.map((id) => (id === studentId ? null : id)));

/** Locks a seated student, or ends the lock. Someone without a seat cannot be locked. */
export function setLocked(plan: Plan, studentId: string, on: boolean): Plan {
  const others = plan.locked.filter((id) => id !== studentId);
  return { ...plan, locked: on && plan.seats.includes(studentId) ? [...others, studentId] : others };
}

export const clearSeats = (plan: Plan): Plan => withSeats(plan, lockedSeats(plan));

export function seatByNumber(plan: Plan): Plan {
  const free = plan.students.filter((s) => !plan.locked.includes(s.id)).sort(byNumber);
  let next = 0;
  return withSeats(plan, lockedSeats(plan).map((id) => id ?? free[next++]?.id ?? null));
}

function shuffled<T>(list: T[], random: () => number) {
  const a = list.slice();
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
}

/** Mixes everyone up. Seats left empty stay empty unless someone still needs one. */
export function shuffle(plan: Plan, random = Math.random): Plan {
  let waiting = unseated(plan).length;
  const seats = lockedSeats(plan);
  const used = plan.seats.flatMap((id, i) => (seats[i] === null && (id !== null || waiting-- > 0) ? [i] : []));
  const order = shuffled(plan.students.map((s) => s.id).filter((id) => !plan.locked.includes(id)), random);
  used.forEach((seat, i) => { seats[seat] = order[i] ?? null; });
  return withSeats(plan, seats);
}

/** Students whose seat no longer exists go back to the list. */
export function resize(plan: Plan, cols: number, rows: number): Plan {
  const fit = (n: number) => Math.min(MAX_SIDE, Math.max(MIN_SIDE, Math.round(n)));
  cols = fit(cols);
  rows = fit(rows);
  const seats = emptySeats(cols, rows);
  for (let r = 0; r < Math.min(rows, plan.rows); r++) {
    for (let c = 0; c < Math.min(cols, plan.cols); c++) {
      seats[r * cols + c] = plan.seats[r * plan.cols + c];
    }
  }
  return withSeats({ ...plan, cols, rows }, seats);
}

/** Locked students a change would move or leave without a seat. The teacher is asked before that happens.
 *  It compares row and column, because a seat's place in the list changes with the room's width. */
export function lockedMoved(before: Plan, after: Plan): Student[] {
  const place = (plan: Plan, id: string) => {
    const i = plan.seats.indexOf(id);
    return i === -1 ? '' : `${Math.floor(i / plan.cols)},${i % plan.cols}`;
  };
  return before.students.filter((s) => before.locked.includes(s.id) && place(before, s.id) !== place(after, s.id));
}

/** Swaps in a new class list. Students found in both lists keep their seats. */
export function replaceStudents(plan: Plan, list: Entry[], newId: () => string): Plan {
  const old = new Map(plan.students.map((s) => [s.id, s]));
  const take = (test: (s: Student) => boolean) => {
    for (const s of old.values()) if (test(s)) { old.delete(s.id); return s.id; }
    return null;
  };
  const matched = list.map(({ no, name }) => ({
    no, name, id: take((o) => o.no === no && o.name === name),
  }));
  // Mostly the same people means an edited list, so the same number with a new
  // name is a correction. Otherwise it is another class and nobody carries over.
  const kept = matched.filter((s) => s.id).length;
  if (kept >= matched.length / 2) {
    for (const s of matched) if (!s.id && s.no) s.id = take((o) => o.no === s.no);
  }
  const students = matched.map((s) => ({ ...s, id: s.id ?? newId() }));
  return keepOnly(plan, students);
}

function keepOnly(plan: Plan, students: Student[]): Plan {
  const ids = new Set(students.map((s) => s.id));
  return withSeats({ ...plan, students }, plan.seats.map((id) => (id !== null && ids.has(id) ? id : null)));
}

export const addStudent = (plan: Plan, { no, name }: Entry, id: string): Plan =>
  ({ ...plan, students: [...plan.students, { id, no, name }] });

/** Their seats become free. */
export const removeStudents = (plan: Plan, ids: Set<string>): Plan =>
  keepOnly(plan, plan.students.filter((s) => !ids.has(s.id)));

/** Whether adding this student needs a warning ('number') or is refused ('student'). */
export function alreadyThere(plan: Plan, { no, name }: Entry): 'student' | 'number' | null {
  if (plan.students.some((s) => s.no === no && s.name === name)) return 'student';
  return no && plan.students.some((s) => s.no === no) ? 'number' : null;
}

/** One line of text without stray spaces, as imported lists are read. */
export const cleanText = clean;

/** Seat indexes in reading order on screen. Front at top is the same room turned 180°. */
export function displayOrder({ cols, rows, frontAtTop }: Pick<Plan, 'cols' | 'rows' | 'frontAtTop'>): number[] {
  return Array.from({ length: cols * rows }, (_, k) => {
    const r = Math.floor(k / cols);
    const c = k % cols;
    return frontAtTop ? r * cols + (cols - 1 - c) : (rows - 1 - r) * cols + c;
  });
}
