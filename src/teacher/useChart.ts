/* The chart being edited: the plan itself, undo and redo, and what is selected. */
import { useReducer } from 'react';
import * as Core from '../core.ts';
import type { Plan, Student } from '../core.ts';
import type { Words } from '../i18n.ts';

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
}

type Action =
  | { do: 'change'; next: Plan; note: Message | null }
  | { do: 'tweak'; next: Partial<Pick<Plan, 'title' | 'frontAtTop'>> }
  | { do: 'undo' | 'redo' }
  | { do: 'pick'; next: Picked | null }
  | { do: 'say'; note: Message | null }
  | { do: 'focus'; seat: number };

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
  }
}

export const label = (s: Student) => `${s.no} ${s.name}`.trim();

export function useChart(start: () => Plan) {
  const [state, dispatch] = useReducer(update, null, (): State => (
    { plan: start(), past: [], future: [], picked: null, message: null, focusSeat: 0 }));
  const { plan, picked } = state;

  const change = (next: Plan, note: Message | null = null) => dispatch({ do: 'change', next, note });
  const pick = (next: Picked | null) => dispatch({ do: 'pick', next });
  const seatStudent = (id: string, seat: number) => {
    if (plan.seats[seat] === id) pick(null);
    else change(Core.place(plan, id, seat));
  };
  const takeOff = (id: string) => { if (plan.seats.includes(id)) change(Core.unseat(plan, id)); };

  return {
    ...state,
    focusSeat: Math.min(state.focusSeat, plan.seats.length - 1),
    canUndo: state.past.length > 0,
    canRedo: state.future.length > 0,
    person: (id: string | null | undefined) => plan.students.find((s) => s.id === id),
    seatName: (T: Words, i: number) => T.seatName(Math.floor(i / plan.cols) + 1, (i % plan.cols) + 1),
    change,
    pick,
    takeOff,
    seatStudent,
    tweak: (next: Partial<Pick<Plan, 'title' | 'frontAtTop'>>) => dispatch({ do: 'tweak', next }),
    undo: () => dispatch({ do: 'undo' }),
    redo: () => dispatch({ do: 'redo' }),
    say: (note: Message | null) => dispatch({ do: 'say', note }),
    focusOn: (seat: number) => dispatch({ do: 'focus', seat }),

    clickSeat(i: number) {
      dispatch({ do: 'focus', seat: i });
      const id = plan.seats[i];
      if (picked?.student) seatStudent(picked.student, i);
      else if (picked?.seat === i) pick(null);
      else if (picked?.seat !== undefined && id) seatStudent(id, picked.seat);
      else pick(id ? { student: id } : { seat: i });
    },
    clickPerson(id: string) {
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
  };
}
export type Chart = ReturnType<typeof useChart>;

export const newId = () => 's' + Date.now().toString(36) + Math.random().toString(36).slice(2, 8);
