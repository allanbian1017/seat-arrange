/* The chart being edited: the plan itself, undo and redo, what is selected, and what the server has. */
import { useLayoutEffect, useReducer, useRef } from 'react';
import { type ChartAnswer, contentOf, type Round, type SavedChart } from '../api.ts';
import * as Core from '../core.ts';
import type { Plan, Student } from '../core.ts';
import type { Words } from '../i18n.ts';
import { useWords } from '../language.tsx';
import { type Question, useAsk } from './Ask.tsx';

/** A selected student, or a selected empty seat. */
export type Picked = { student: string; seat?: undefined } | { seat: number; student?: undefined };
export type Message = (words: Words) => string; // a function, so it follows a language change

interface State {
  plan: Plan;
  past: Plan[];
  future: Plan[];
  picked: Picked | null;
  message: Message | null;
  /** The one seat that Tab stops at. Arrow keys move it. */
  focusSeat: number;
  /** The chart as the server last answered it. */
  saved: SavedChart;
  /** The latest round of student turns, or null if there never was one. */
  round: Round | null;
  /** How far the server's clock is ahead of this computer's, in seconds. */
  ahead: number;
  /** A newer chart from the server that waits until the teacher asks for it: this page has unsaved changes, or it
   * was just refused something because it was behind. */
  newer: ChartAnswer | null;
}

type Action =
  | { do: 'change'; next: Plan; note: Message | null }
  | { do: 'tweak'; next: Partial<Pick<Plan, 'title' | 'frontAtTop'>> }
  | { do: 'undo' | 'redo' }
  | { do: 'pick'; next: Picked | null }
  | { do: 'say'; note: Message | null }
  | { do: 'focus'; seat: number }
  /** This page's own chart was saved. Undo still works. */
  | { do: 'saved'; answer: ChartAnswer }
  /** News from the server. `anyway` gives up unsaved changes. */
  | { do: 'news'; answer: ChartAnswer; anyway: boolean }
  /** The server did nothing, because this page was behind. */
  | { do: 'behind'; answer: ChartAnswer };

const clockOf = (answer: ChartAnswer) => Math.round(answer.now - Date.now() / 1000);
const isRunning = (round: Round | null) => round?.status === 'running';

const open = (answer: ChartAnswer, note: Message | null): State => ({
  plan: contentOf(answer.chart), saved: answer.chart, round: answer.round, ahead: clockOf(answer),
  newer: null, past: [], future: [], picked: null, message: note, focusSeat: 0,
});

/** Says that student turns are over, on the page that saw them run. */
function endNote(round: Round | null): Message | null {
  const reason = round?.endReason;
  if (!round || !reason) return null;
  const without = round.students.filter((s) => !s.pick).length;
  return (words) => words.turnsEnded[reason] + (without ? words.stillWithout(without) : '');
}

const isDirty = ({ plan, saved }: Pick<State, 'plan' | 'saved'>) =>
  JSON.stringify(contentOf(plan)) !== JSON.stringify(contentOf(saved));

function update(state: State, action: Action): State {
  const { plan, past, future } = state;
  const quiet = { picked: null, message: null };
  switch (action.do) {
    case 'change':
      return { ...state, plan: action.next, past: [...past, plan].slice(-100), future: [], picked: null, message: action.note };
    case 'tweak': // The view and class name aren't part of history, so undo never changes them.
      return { ...state, plan: { ...plan, ...action.next } };
    case 'undo':
    case 'redo': {
      const [from, to] = action.do === 'undo' ? [past, future] : [future, past];
      const next = from.at(-1);
      if (!next) return state;
      const rest = from.slice(0, -1);
      const more = [...to, plan];
      return {
        ...state, ...quiet,
        plan: { ...next, frontAtTop: plan.frontAtTop, title: plan.title },
        past: action.do === 'undo' ? rest : more,
        future: action.do === 'undo' ? more : rest,
      };
    }
    case 'pick': return { ...state, picked: action.next, message: null };
    case 'say': return { ...state, picked: null, message: action.note };
    case 'focus': return { ...state, focusSeat: action.seat };
    case 'saved':
      return { ...state, saved: action.answer.chart, round: action.answer.round, ahead: clockOf(action.answer), newer: null };
    case 'behind': return { ...state, newer: action.answer };
    case 'news': {
      const { answer, anyway } = action;
      const { revision } = answer.chart;
      if (revision < state.saved.revision) return state; // an older answer that took longer
      const ended = isRunning(state.round) && !isRunning(answer.round);
      const now = { round: answer.round, ahead: clockOf(answer), ...(ended && { message: endNote(answer.round) }) };
      if (state.newer && !anyway) return { ...state, newer: answer };
      if (revision === state.saved.revision && !anyway) return { ...state, ...now };
      if (isDirty(state) && !anyway) return { ...state, newer: answer };
      const quiet = isRunning(state.round) || isRunning(answer.round);
      return { ...open(answer, ended ? endNote(answer.round) : quiet ? null : (words) => words.refreshed), focusSeat: state.focusSeat };
    }
    default:
      action satisfies never; // the compiler refuses an action that is not handled above
      return state;
  }
}

export const label = (s: Student) => `${s.no} ${s.name}`.trim();

export function useChart(start: ChartAnswer) {
  const { T } = useWords();
  const ask = useAsk();
  const [state, dispatch] = useReducer(update, start, (answer) => open(answer, null));
  const { plan, picked } = state;
  /** The reason why nobody can be moved, and why the class list cannot change. */
  const why: 'turns' | 'locked' | null = isRunning(state.round) ? 'turns' : state.saved.allLocked ? 'locked' : null;
  /** The same while a newer chart waits: whatever is changed here would be lost. */
  const behind = state.newer !== null;
  const frozen = why !== null || behind;
  const seatName = (T: Words, i: number) => T.seatName(Math.floor(i / plan.cols) + 1, (i % plan.cols) + 1);
  const latest = useRef({ plan, behind });
  useLayoutEffect(() => { latest.current = { plan, behind }; });

  /** The chart is still the one on screen when this began, and no newer one waits. A question may have been open since. */
  const current = () => latest.current.plan === plan && !latest.current.behind;
  const agreed = async (question: Question) => await ask(question) && current();

  /** `asking` makes the question for a change that always needs one. It is told what to say about locked seats, so
   * that there is never a second question. */
  async function change(next: Plan, note: Message | null = null, asking?: (locked: string | null) => Question) {
    if (frozen || !current()) return;
    const moved = Core.lockedMoved(plan, next);
    const locked = moved.length ? T.lockedMove(moved.slice(0, 3).map(label), moved.length) : null;
    const question = asking?.(locked) ?? (locked && { text: locked, yes: T.goOn });
    if (question && !await agreed(question)) return;
    dispatch({ do: 'change', next, note });
  }
  const pick = (next: Picked | null) => dispatch({ do: 'pick', next });
  const person = (id: string | null | undefined) => plan.students.find((s) => s.id === id);
  const seatStudent = (id: string, seat: number) => {
    const [who, other] = [person(id), person(plan.seats[seat])];
    if (!who) return;
    if (who === other) return pick(null);
    change(Core.place(plan, id, seat), null, other && ((locked) => (plan.seats.includes(id)
      ? { text: T.swapAsk(label(who), label(other), locked), yes: T.swap }
      : { text: T.replaceAsk(label(who), label(other), locked), yes: T.replace })));
  };
  const takeOff = (id: string) => { if (plan.seats.includes(id)) change(Core.unseat(plan, id)); };

  return {
    ...state,
    frozen,
    why: why as 'turns' | 'locked' | 'choosing' | null, // 'choosing' comes from ChartScreen.tsx
    allLocked: state.saved.allLocked,
    running: why === 'turns' ? state.round : null,
    dirty: isDirty(state),
    focusSeat: Math.min(state.focusSeat, plan.seats.length - 1),
    canUndo: !frozen && state.past.length > 0,
    canRedo: !frozen && state.future.length > 0,
    person,
    seatName,
    change,
    pick,
    takeOff,
    setLocked: (who: Student, on: boolean) =>
      change(Core.setLocked(plan, who.id, on), (words) => (on ? words.nowLocked : words.nowUnlocked)(label(who))),
    seatStudent,
    tweak: (next: Partial<Pick<Plan, 'title' | 'frontAtTop'>>) => { if (why !== 'turns' && !behind) dispatch({ do: 'tweak', next }); },
    undo: () => { if (!frozen) dispatch({ do: 'undo' }); },
    redo: () => { if (!frozen) dispatch({ do: 'redo' }); },
    say: (note: Message | null) => dispatch({ do: 'say', note }),
    wasSaved: (answer: ChartAnswer) => dispatch({ do: 'saved', answer }),
    news: (answer: ChartAnswer, anyway = false) => dispatch({ do: 'news', answer, anyway }),
    wasBehind: (answer: ChartAnswer) => dispatch({ do: 'behind', answer }),
    /** Frees the seat of a student who is going to choose one, if the teacher agrees. */
    async freeSeat(who: Student) {
      if (!await agreed({ text: T.freeSeatAsk(label(who), seatName(T, plan.seats.indexOf(who.id))), yes: T.freeSeat })) return false;
      dispatch({ do: 'change', next: Core.unseat(plan, who.id), note: null });
      return true;
    },
    focusOn: (seat: number) => dispatch({ do: 'focus', seat }),

    clickSeat(i: number) {
      dispatch({ do: 'focus', seat: i });
      if (frozen) return;
      const id = plan.seats[i];
      if (picked?.student) seatStudent(picked.student, i);
      else if (picked?.seat === i) pick(null);
      else if (picked?.seat !== undefined && id) seatStudent(id, picked.seat);
      else pick(id ? { student: id } : { seat: i });
    },
    clickPerson(id: string) {
      if (frozen) return;
      if (picked?.seat !== undefined) seatStudent(id, picked.seat);
      else pick(picked?.student === id ? null : { student: id });
    },
    setLayout(cols: number, rows: number) {
      const next = Core.resize(plan, cols, rows);
      if (next.cols === plan.cols && next.rows === plan.rows) return;
      const lost = Core.unseated(next).length - Core.unseated(plan).length;
      change(next, lost > 0 ? (words) => words.lostSeats(lost) : null);
    },
    arrange(next: Plan) {
      const left = Core.unseated(next).length;
      change(next, left ? (words) => words.noRoom(left) : null);
    },
    adopt(students: Core.Entry[]) {
      const next = Core.replaceStudents(plan, students, newId);
      const extra = students.length - next.seats.length;
      change(next, extra > 0 ? (words) => words.tooMany(students.length, next.seats.length) : null);
    },
    add: (entry: Core.Entry) => change(Core.addStudent(plan, entry, newId())),
    remove(ids: Set<string>) {
      const n = plan.students.filter((s) => ids.has(s.id)).length;
      change(Core.removeStudents(plan, ids), (words) => words.deleted(n));
    },
  };
}
export type Chart = ReturnType<typeof useChart>;

export const newId = () => `s${Date.now().toString(36)}${Math.random().toString(36).slice(2, 8)}`;
