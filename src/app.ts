import * as Core from './core.ts';
import type { ClassList, Entry, Issue, Plan, Student } from './core.ts';
import * as Text from './i18n.ts';
import type { Label, Language, Words } from './i18n.ts';
import * as Sheet from './sheet.ts';

interface ExcelCell { v?: unknown; w?: string } // the stored value, and the text Excel shows
type ExcelSheet = Record<string, ExcelCell> | undefined; // undefined: SheetJS could not read it
/** The parts of SheetJS used here. It is loaded only when an Excel file is opened. */
interface ExcelReader {
  read(data: Uint8Array, options: { type: 'array' }): { SheetNames: string[]; Sheets: Record<string, ExcelSheet> };
  utils: { sheet_to_json(sheet: ExcelSheet, options: { header: 1; raw: false; defval: '' }): unknown[][] };
}
declare global {
  interface Window { XLSX?: ExcelReader }
}

const STORE = 'seat-arrange/v1';
const LANGUAGE = 'seat-arrange/language';

/** Looks up a part of index.html, failing at once if it is missing or the wrong kind. */
function find<E extends HTMLElement>(id: string, type: new () => E): E {
  const node = document.getElementById(id);
  if (!(node instanceof type)) throw new Error(`index.html has no matching #${id}`);
  return node;
}
const $ = (id: string) => find(id, HTMLElement);
const button = (id: string) => find(id, HTMLButtonElement);
const input = (id: string) => find(id, HTMLInputElement);
const all = <E extends HTMLElement = HTMLElement>(selector: string) => document.querySelectorAll<E>(selector);
const closest = (e: Event, selector: string) =>
  (e.target instanceof Element ? e.target.closest<HTMLElement>(selector) : null);

function el<K extends keyof HTMLElementTagNameMap>(
  tag: K, props: Partial<HTMLElementTagNameMap[K]> = {}, ...children: (Node | string)[]
): HTMLElementTagNameMap[K] {
  const node = Object.assign(document.createElement(tag), props);
  node.append(...children);
  return node;
}

/* ---------- Language ---------- */

let language: Language = Text.DEFAULT;
try {
  const saved = localStorage.getItem(LANGUAGE);
  if (saved && Object.hasOwn(Text.languages, saved)) language = saved as Language;
} catch { /* storage is blocked; stay with the default */ }
let T: Words = Text.languages[language];

function applyLanguage() {
  document.documentElement.lang = language;
  all('[data-t]').forEach((n) => { n.textContent = T[n.dataset.t as Label]; });
  all('[data-t-label]').forEach((n) => { n.setAttribute('aria-label', T[n.dataset.tLabel as Label]); });
  all<HTMLInputElement>('[data-t-placeholder]').forEach((n) => { n.placeholder = T[n.dataset.tPlaceholder as Label]; });
  $('language').textContent = T.otherLanguage;
  $('language').lang = language === 'en' ? 'zh-Hant' : 'en';
}

$('language').onclick = () => {
  language = language === 'en' ? 'zh-Hant' : 'en';
  T = Text.languages[language];
  try { localStorage.setItem(LANGUAGE, language); } catch { /* lasts until the page closes */ }
  applyLanguage();
  render();
};

/* ---------- State ---------- */

type Picked = { student: string; seat?: undefined } | { seat: number; student?: undefined }; // seat: an empty one
type Message = (words: Words) => string;

let plan = load() || Core.newPlan();
const past: Plan[] = [];
let future: Plan[] = [];
let picked: Picked | null = null;
let focusSeat = 0;
let message: Message | null = null; // a function, so it follows a language change
let saveFailed = false;

function load() {
  try { return Core.restore(JSON.parse(localStorage.getItem(STORE) ?? 'null')); } catch { return null; }
}

function save() {
  try { localStorage.setItem(STORE, JSON.stringify(Core.toSave(plan))); saveFailed = false; } catch { saveFailed = true; }
}

function change(next: Plan, note: Message | null = null) {
  past.push(plan);
  if (past.length > 100) past.shift();
  future = [];
  plan = next;
  picked = null;
  message = note;
  save();
  render();
}

function travel(from: Plan[], to: Plan[]) {
  const next = from.pop();
  if (!next) return;
  to.push(plan);
  // The view and class name aren't part of history, so undo never changes them.
  plan = { ...next, frontAtTop: plan.frontAtTop, title: plan.title };
  picked = null;
  message = null;
  save();
  render();
}
const undo = () => travel(past, future);
const redo = () => travel(future, past);

const person = (id: string | null) => plan.students.find((s) => s.id === id);
const label = (s: Student) => `${s.no} ${s.name}`.trim();
const seatName = (i: number) => T.seatName(Math.floor(i / plan.cols) + 1, (i % plan.cols) + 1);

/* ---------- Drawing the screen ---------- */

function render() {
  const active = document.activeElement instanceof HTMLElement ? document.activeElement : null;
  const refocus = active?.dataset.seat !== undefined ? `[data-seat="${focusSeat}"]`
    : active?.dataset.student ? `#lists [data-student="${CSS.escape(active.dataset.student)}"]` : null;

  if (active !== input('title')) input('title').value = plan.title;
  document.title = T.pageTitle(plan.title.trim());
  input('cols').value = String(plan.cols);
  input('rows').value = String(plan.rows);
  all<HTMLButtonElement>('[data-step]').forEach((b) => {
    const next = plan[b.dataset.step as 'cols' | 'rows'] + Number(b.dataset.by);
    b.disabled = next < Core.MIN_SIDE || next > Core.MAX_SIDE;
  });
  all('[data-front]').forEach((b) => {
    b.setAttribute('aria-pressed', String((b.dataset.front === 'top') === plan.frontAtTop));
  });

  const none = !plan.students.length;
  button('undo').disabled = !past.length;
  button('redo').disabled = !future.length;
  ['by-number', 'shuffle', 'pdf', 'print'].forEach((id) => { button(id).disabled = none; });
  button('clear').disabled = !plan.seats.some(Boolean);

  renderGrid();
  renderLists();
  renderStatus();
  if (refocus) document.querySelector<HTMLElement>(refocus)?.focus({ preventScroll: true });
}

function renderGrid() {
  const { cols, rows, frontAtTop } = plan;
  focusSeat = Math.min(focusSeat, plan.seats.length - 1);
  const chart = $('chart');
  chart.style.setProperty('--cols', String(cols));
  chart.style.setProperty('--rows', String(rows));
  chart.classList.toggle('front-bottom', !frontAtTop);
  chart.classList.toggle('picking', !!picked);

  const order = Core.displayOrder(plan);
  const axis = (n: number | '') => el('div', { className: 'axis', textContent: String(n), ariaHidden: 'true' });
  const header = [axis('')];
  for (let c = 0; c < cols; c++) header.push(axis(frontAtTop ? cols - c : c + 1));
  const cells: HTMLElement[] = [];
  order.forEach((i, k) => {
    if (k % cols === 0) cells.push(axis(Math.floor(i / cols) + 1));
    cells.push(seatNode(i));
  });
  $('grid').replaceChildren(...(frontAtTop ? [...header, ...cells] : [...cells, ...header]));
}

function seatNode(i: number) {
  const s = person(plan.seats[i]);
  const node = el('button', { type: 'button', className: 'seat' });
  node.dataset.seat = String(i);
  node.tabIndex = i === focusSeat ? 0 : -1;
  node.setAttribute('aria-label', T.seatLabel(seatName(i), s && label(s)));
  if (s) {
    node.dataset.student = s.id;
    node.title = label(s);
    node.classList.add('taken');
    if (s.no) node.append(el('span', { className: 'no', textContent: s.no }));
    node.append(el('span', { className: 'name', textContent: s.name }));
  }
  const isPicked = picked !== null && (picked.seat === i || (s !== undefined && picked.student === s.id));
  node.classList.toggle('picked', isPicked);
  node.setAttribute('aria-pressed', String(isPicked));
  return node;
}

function renderLists() {
  const box = $('lists');
  if (!plan.students.length) {
    const importBtn = el('button', { className: 'primary', textContent: T.importList, onclick: openList });
    const sample = el('button', { textContent: T.trySample, onclick: useSample });
    box.replaceChildren(el('div', { className: 'empty' },
      el('p', { textContent: T.emptyList }), importBtn, sample));
    return;
  }
  const seatOf = new Map<string, number>();
  plan.seats.forEach((id, i) => { if (id) seatOf.set(id, i); });
  const sorted = plan.students.slice().sort(Core.byNumber);
  const section = (title: (n: number) => string, cls: string, people: Student[]) => [
    el('h3', { textContent: title(people.length) }),
    el('ul', { className: cls }, ...people.map((s) => {
      const seat = seatOf.get(s.id);
      const btn = el('button', { type: 'button', className: 'person', title: s.name },
        el('span', { className: 'no', textContent: s.no }), el('span', { className: 'name', textContent: s.name }));
      if (seat !== undefined) {
        btn.append(el('span', {
          className: 'where', textContent: T.seatShort(Math.floor(seat / plan.cols) + 1, (seat % plan.cols) + 1),
          ariaLabel: seatName(seat),
        }));
      }
      btn.dataset.student = s.id;
      btn.classList.toggle('picked', picked?.student === s.id);
      btn.setAttribute('aria-pressed', String(picked?.student === s.id));
      return el('li', {}, btn);
    })),
  ];
  const waiting = sorted.filter((s) => !seatOf.has(s.id));
  const seated = sorted.filter((s) => seatOf.has(s.id));
  const scroll = box.scrollTop;
  box.replaceChildren(
    ...(waiting.length ? section(T.notSeated, 'waiting', waiting) : []),
    ...(seated.length ? section(T.seated, 'seated', seated) : []));
  box.scrollTop = scroll;
}

function renderStatus() {
  const actions: HTMLElement[] = [];
  const s = picked?.student ? person(picked.student) : undefined;
  let text: string;
  if (s) {
    text = T.studentPicked(label(s));
    if (plan.seats.includes(s.id)) {
      actions.push(el('button', { textContent: T.takeOff, onclick: () => change(Core.unseat(plan, s.id)) }));
    }
  } else if (picked?.seat !== undefined) {
    text = T.seatPicked(seatName(picked.seat));
  } else if (saveFailed) {
    text = T.saveFailed;
  } else if (message) {
    text = message(T);
  } else if (plan.students.length) {
    text = T.filled(plan.seats.filter(Boolean).length, plan.seats.length);
  } else {
    text = T.seatCount(plan.seats.length);
  }
  if (picked) actions.push(el('button', { textContent: T.cancel, onclick: () => pick(null) }));
  if ($('status').textContent !== text) $('status').textContent = text;
  $('status-actions').replaceChildren(...actions);
}

/* ---------- Choosing and moving ---------- */

function pick(next: Picked | null) {
  picked = next;
  message = null;
  render();
}

function seatStudent(id: string, seat: number) {
  if (plan.seats[seat] === id) return pick(null);
  change(Core.place(plan, id, seat));
}

function clickSeat(i: number) {
  focusSeat = i;
  const id = plan.seats[i];
  if (picked?.student) seatStudent(picked.student, i);
  else if (picked?.seat === i) pick(null);
  else if (picked?.seat !== undefined && id) seatStudent(id, picked.seat);
  else pick(id ? { student: id } : { seat: i });
}

function clickPerson(id: string) {
  if (picked?.seat !== undefined) seatStudent(id, picked.seat);
  else pick(picked?.student === id ? null : { student: id });
}

let ignoreClick = false;
document.addEventListener('click', (e) => {
  if (ignoreClick) { ignoreClick = false; e.preventDefault(); e.stopPropagation(); }
}, true);
$('grid').addEventListener('click', (e) => {
  const seat = closest(e, '[data-seat]');
  if (seat) clickSeat(Number(seat.dataset.seat));
});
$('lists').addEventListener('click', (e) => {
  const id = closest(e, '[data-student]')?.dataset.student;
  if (id) clickPerson(id);
});

/* Dragging uses pointer events so it works the same with mouse, pen and touch. */
interface Point { x: number; y: number }
interface Drag {
  id: string;
  source: HTMLElement | null;
  pointer: number;
  start: Point;
  at: Point;
  ghost: HTMLElement | null; // null until the pointer has moved far enough to count as a drag
  over: HTMLElement | null;
}
let drag: Drag | null = null;

document.addEventListener('pointerdown', (e) => {
  ignoreClick = false;
  const source = closest(e, '[data-student]');
  if (!source?.dataset.student || e.button !== 0 || !e.isPrimary) return;
  const start = { x: e.clientX, y: e.clientY };
  drag = { id: source.dataset.student, source, pointer: e.pointerId, start, at: start, ghost: null, over: null };
});

document.addEventListener('pointermove', (e) => {
  if (!drag || e.pointerId !== drag.pointer) return;
  drag.at = { x: e.clientX, y: e.clientY };
  if (!drag.ghost) {
    const who = person(drag.id);
    if (!who) return;
    if (Math.hypot(e.clientX - drag.start.x, e.clientY - drag.start.y) < 6) return;
    if (picked) pick(null);
    drag.source = document.querySelector<HTMLElement>(`[data-student="${CSS.escape(drag.id)}"]`);
    drag.ghost = el('div', { className: 'ghost', textContent: label(who) });
    document.body.append(drag.ghost);
    document.body.classList.add('dragging');
    drag.source?.classList.add('lifted');
    requestAnimationFrame(scrollNearEdge);
  }
  e.preventDefault();
  drag.ghost.style.transform = `translate(${e.clientX}px, ${e.clientY}px) translate(-50%, -60%)`;
  updateOver(drag);
});

function updateOver(drag: Drag) {
  const under = document.elementFromPoint(drag.at.x, drag.at.y);
  const over = under?.closest<HTMLElement>('[data-seat]') ?? under?.closest<HTMLElement>('#roster') ?? null;
  if (over !== drag.over) {
    drag.over?.classList.remove('over', 'drop');
    over?.classList.add(over.dataset.seat !== undefined ? 'over' : 'drop');
    drag.over = over;
  }
}

// Large rooms scroll; holding a student near the edge brings the rest into view.
function scrollNearEdge() {
  if (!drag?.ghost) return;
  const floor = $('floor');
  const box = floor.getBoundingClientRect();
  const pull = (at: number, from: number, to: number) => (at < from + 40 ? -8 : at > to - 40 ? 8 : 0);
  const { x, y } = drag.at;
  if (x > box.left && x < box.right) {
    floor.scrollBy(pull(x, box.left, box.right), pull(y, box.top, box.bottom));
    updateOver(drag);
  }
  requestAnimationFrame(scrollNearEdge);
}

function endDrag() {
  if (!drag) return null;
  const done = drag;
  drag = null;
  if (!done.ghost) return null;
  done.ghost.remove();
  done.over?.classList.remove('over', 'drop');
  done.source?.classList.remove('lifted');
  document.body.classList.remove('dragging');
  return done;
}

document.addEventListener('pointerup', (e) => {
  if (!drag || e.pointerId !== drag.pointer) return;
  const done = endDrag();
  if (!done) return;
  ignoreClick = true;
  setTimeout(() => { ignoreClick = false; }, 0);
  if (!done.over) return;
  if (done.over.dataset.seat !== undefined) {
    focusSeat = Number(done.over.dataset.seat);
    seatStudent(done.id, focusSeat);
  } else if (plan.seats.includes(done.id)) change(Core.unseat(plan, done.id));
});
document.addEventListener('pointercancel', endDrag);

/* ---------- Keyboard ---------- */

$('grid').addEventListener('keydown', (e) => {
  const seat = closest(e, '[data-seat]');
  if (!seat) return;
  const i = Number(seat.dataset.seat);
  const id = plan.seats[i];
  if ((e.key === 'Delete' || e.key === 'Backspace') && id) {
    e.preventDefault();
    focusSeat = i;
    change(Core.unseat(plan, id));
    return;
  }
  const steps: Record<string, [number, number]> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };
  const step = steps[e.key];
  if (!step) return;
  e.preventDefault();
  const turn = plan.frontAtTop ? 1 : -1;
  const c = (i % plan.cols) - step[0] * turn;
  const r = Math.floor(i / plan.cols) + step[1] * turn;
  if (c < 0 || c >= plan.cols || r < 0 || r >= plan.rows) return;
  seat.tabIndex = -1;
  focusSeat = r * plan.cols + c;
  const next = document.querySelector<HTMLElement>(`[data-seat="${focusSeat}"]`);
  if (!next) return;
  next.tabIndex = 0;
  next.focus();
});

document.addEventListener('keydown', (e) => {
  if (dialog.open) return;
  if (e.key === 'Escape') {
    if (drag) endDrag();
    else if (picked) pick(null);
  }
  const typing = closest(e, 'input, textarea');
  if ((e.metaKey || e.ctrlKey) && !e.altKey && e.key.toLowerCase() === 'z' && !typing) {
    e.preventDefault();
    if (e.shiftKey) redo(); else undo();
  }
});

/* ---------- Toolbar ---------- */

$('undo').onclick = undo;
$('redo').onclick = redo;

$('title').addEventListener('input', () => {
  plan = { ...plan, title: input('title').value };
  save();
  document.title = T.pageTitle(plan.title.trim());
});
$('title').addEventListener('keydown', (e) => { if (e.key === 'Enter') input('title').blur(); });

function setLayout(cols: number, rows: number) {
  const next = Core.resize(plan, cols, rows);
  if (next.cols === plan.cols && next.rows === plan.rows) return render();
  const lost = Core.unseated(next).length - Core.unseated(plan).length;
  change(next, lost > 0 ? (words) => words.lostSeats(lost) : null);
}
all<HTMLButtonElement>('[data-step]').forEach((b) => {
  b.onclick = () => {
    const side = { cols: plan.cols, rows: plan.rows };
    side[b.dataset.step as 'cols' | 'rows'] += Number(b.dataset.by);
    setLayout(side.cols, side.rows);
  };
});
['cols', 'rows'].forEach((id) => {
  const box = input(id);
  box.addEventListener('focus', () => box.select());
  box.addEventListener('keydown', (e) => { if (e.key === 'Enter') box.blur(); });
  box.addEventListener('change', () => {
    const n = parseInt(box.value, 10);
    if (!(n > 0)) return render();
    setLayout(id === 'cols' ? n : plan.cols, id === 'rows' ? n : plan.rows);
  });
});

all('[data-front]').forEach((b) => {
  b.onclick = () => {
    plan = { ...plan, frontAtTop: b.dataset.front === 'top' };
    save();
    render();
  };
});

function arrange(next: Plan) {
  const left = Core.unseated(next).length;
  change(next, left ? (words) => words.noRoom(left) : null);
}
$('by-number').onclick = () => arrange(Core.seatByNumber(plan));
$('shuffle').onclick = () => arrange(Core.shuffle(plan));
$('clear').onclick = () => change(Core.clearSeats(plan));

/* ---------- PDF and print ---------- */

async function output(from: HTMLButtonElement, work: () => void | Promise<void>) {
  from.disabled = true;
  try {
    await work();
  } catch (err) {
    console.error(err);
    message = (words) => words.outputFailed;
    picked = null;
  }
  render();
}

$('pdf').onclick = () => output(button('pdf'), () => {
  const url = URL.createObjectURL(Sheet.pdfBlob(plan, T));
  const d = new Date();
  const day = [d.getFullYear(), d.getMonth() + 1, d.getDate()].map((n) => String(n).padStart(2, '0')).join('-');
  const name = plan.title.trim().replace(/[\\/:*?"<>|]+/g, '-');
  const link = el('a', { href: url, download: T.fileName(name, day) });
  document.body.append(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 60000);
});

$('print').onclick = () => output(button('print'), async () => {
  const img = el('img', { src: Sheet.imageUrl(plan, T), alt: '' });
  $('print-page').replaceChildren(img);
  await img.decode();
  window.addEventListener('afterprint', () => $('print-page').replaceChildren(), { once: true });
  window.print();
});

/* ---------- Class list dialog ---------- */

const dialog = find('list-dialog', HTMLDialogElement);
const text = find('list-text', HTMLTextAreaElement);
let parsed: ClassList = { students: [], issues: [] };
let fileTurn = 0;

function openList() {
  text.value = Core.studentsToText(plan.students);
  $('file-name').textContent = T.dropHere;
  fileTurn++;
  readText();
  dialog.showModal();
}

const issueText = (issue: Issue) =>
  (issue[0] === 'shared' ? T.issues.shared(issue[1], issue[2]) : T.issues[issue[0]](issue[1]));

function report(result: ClassList, problem?: string) {
  parsed = result;
  const lines: HTMLElement[] = [];
  if (problem) lines.push(el('div', { className: 'issue', textContent: problem }));
  else if (result.students.length) lines.push(el('div', { textContent: T.found(result.students.length) }));
  lines.push(...result.issues.map((issue) => el('div', { className: 'issue', textContent: issueText(issue) })));
  $('list-report').replaceChildren(...lines);
  // An empty box is only worth saving when it clears an existing list.
  button('list-save').disabled = !!problem || (!result.students.length && (text.value.trim() !== '' || !plan.students.length));
  $('list-save').textContent = !result.students.length && plan.students.length && !text.value.trim() ? T.removeAll : T.saveList;
}
const readText = () => report(Core.parseText(text.value));
text.addEventListener('input', () => { fileTurn++; readText(); });

function loadExcelReader(): Promise<ExcelReader> {
  if (window.XLSX) return Promise.resolve(window.XLSX);
  return new Promise((resolve, reject) => {
    const s = el('script', { src: 'vendor/xlsx.full.min.js' });
    const fail = () => { s.remove(); reject(new Error('Excel reader did not load')); };
    s.onload = () => { if (window.XLSX) resolve(window.XLSX); else fail(); };
    s.onerror = fail;
    document.head.append(s);
  });
}

/** Excel shows a number of 12 or more digits as 1.12024E+11. Put its digits back. */
function showAllDigits(sheet: ExcelSheet) {
  for (const cell of Object.values(sheet ?? {})) {
    if (Number.isSafeInteger(cell.v) && /E\+\d+$/i.test(cell.w ?? '')) cell.w = String(cell.v);
  }
  return sheet;
}

async function readFile(file: File) {
  const turn = ++fileTurn;
  $('file-name').textContent = file.name;
  let result: ClassList = { students: [], issues: [] };
  try {
    const bytes = new Uint8Array(await file.arrayBuffer());
    const isZip = bytes[0] === 0x50 && bytes[1] === 0x4b;
    const isOldExcel = bytes[0] === 0xd0 && bytes[1] === 0xcf;
    if (isZip || isOldExcel) {
      const excel = await loadExcelReader();
      const book = excel.read(bytes, { type: 'array' });
      for (const name of book.SheetNames) { // the first sheet that has students
        result = Core.rowsToStudents(excel.utils.sheet_to_json(showAllDigits(book.Sheets[name]), { header: 1, raw: false, defval: '' }));
        if (result.students.length) break;
      }
    } else if (/\.(xlsx?|csv|tsv|txt)$/i.test(file.name) && !bytes.subarray(0, 1000).some((b) => b === 0 && bytes[0] !== 0xff)) {
      result = Core.parseText(Core.decodeText(bytes));
    } else {
      throw new Error('Not a spreadsheet or text file');
    }
  } catch (err) {
    console.error(err);
    if (turn === fileTurn) report({ students: [], issues: [] }, T.unreadable);
    return;
  }
  if (turn !== fileTurn) return; // something newer was chosen or typed meanwhile
  if (!result.students.length) return report(result, T.noNames);
  text.value = Core.studentsToText(result.students);
  text.scrollTop = 0;
  report(result);
}

$('edit-list').onclick = openList;
$('list-cancel').onclick = () => dialog.close();
$('choose-file').onclick = () => input('file').click();
input('file').addEventListener('change', () => {
  const file = input('file').files?.[0];
  input('file').value = '';
  if (file) readFile(file);
});
dialog.addEventListener('dragover', (e) => { e.preventDefault(); dialog.classList.add('drop'); });
dialog.addEventListener('dragleave', (e) => { if (!dialog.contains(e.relatedTarget as Node | null)) dialog.classList.remove('drop'); });
dialog.addEventListener('drop', (e) => {
  e.preventDefault();
  dialog.classList.remove('drop');
  const file = e.dataTransfer?.files[0];
  const dropped = e.dataTransfer?.getData('text');
  if (file) readFile(file);
  else if (dropped) { text.value = dropped; fileTurn++; readText(); }
});
// A file dropped outside the dialog shouldn't navigate away from the chart.
document.addEventListener('dragover', (e) => e.preventDefault());
document.addEventListener('drop', (e) => {
  if (e.defaultPrevented) return;
  e.preventDefault();
  const file = e.dataTransfer?.files[0];
  if (file) { openList(); readFile(file); }
});

$('list-form').addEventListener('submit', (e) => {
  if (button('list-save').disabled) { e.preventDefault(); return; }
  adopt(parsed.students);
});

const newId = () => 's' + Date.now().toString(36) + Math.random().toString(36).slice(2, 8);

function adopt(students: Entry[]) {
  const next = Core.replaceStudents(plan, students, newId);
  const extra = students.length - next.seats.length;
  change(next, extra > 0 ? (words) => words.tooMany(students.length, next.seats.length) : null);
}

function useSample() {
  adopt(T.sample.map((name, i) => ({ no: `A${1001 + i}`, name })));
}

applyLanguage();
render();
