/* Talking to the server. It has an address of its own, which every page names in its <head>. */
import type { Plan } from './core.ts';

/** A chart as the server keeps it. */
export interface SavedChart extends Plan {
  id: string;
  allLocked: boolean;
  /** Goes up with every change. A save has to name the one it was made from. */
  revision: number;
}
/** A round of student turns, as its teacher sees it. Every time is in seconds; see time.ts. */
export interface Round {
  link: string;
  status: 'running' | 'ended';
  endReason: 'finished' | 'closed' | 'teacher' | 'locked' | 'teacher_removed' | null;
  openAt: number;
  closeAt: number;
  limitSeconds: number;
  /** The closing time that leaves every waiting student the chances they have left. */
  needsUntil: number;
  /** The student whose period it is, or ''. */
  choosing: string;
  students: RoundStudent[];
}
export interface RoundStudent {
  studentId: string;
  code: string;
  misses: number;
  pick: { row: number; col: number; at: number } | null;
  startAt: number | null;
  endAt: number | null;
}
/** What the server answers about a chart. */
export interface ChartAnswer { chart: SavedChart; round: Round | null; now: number }

export interface Problem {
  code: 'all_locked' | 'unknown_student' | 'seated_student' | 'no_students' | 'seats_missing' | 'limit' | 'open_past' | 'too_far' | 'too_short';
  n?: number;
}
export interface TurnsCheck {
  periods: { studentId: string; startAt: number; endAt: number }[];
  problems: Problem[];
  needsUntil: number;
  now: number;
}

export interface ChartSummary { id: string; title: string; updatedAt: number; deletedAt: number | null }
export interface Teacher { email: string; createdAt: number; removedAt: number | null }
export interface Me { email: string; admin: boolean }

/** The server said no, or could not be reached at all ('unavailable'). */
export class Refused extends Error {
  readonly code: string;
  readonly answer: Record<string, unknown>;
  constructor(code: string, options: ErrorOptions & { answer?: Record<string, unknown> } = {}) {
    super(code, options);
    this.code = code;
    this.answer = options.answer ?? {};
  }
}
export const codeOf = (err: unknown) => (err instanceof Refused ? err.code : 'unavailable');

const server = () => document.querySelector<HTMLMetaElement>('meta[name=api]')?.content ?? '';

export async function ask<T>(method: 'GET' | 'POST' | 'PUT' | 'DELETE', path: string, body?: unknown): Promise<T> {
  let answer: Response;
  let content: unknown;
  try {
    answer = await fetch(server() + path, {
      method,
      credentials: 'include', // the cookie that keeps a teacher signed in belongs to the server's address
      ...(body !== undefined && { body: JSON.stringify(body), headers: { 'Content-Type': 'application/json' } }),
      signal: AbortSignal.timeout(20_000),
    });
    content = await answer.json();
  } catch (cause) {
    throw new Refused('unavailable', { cause }); // no connection, no server, or something in between answered instead
  }
  if (answer.ok) return content as T;
  const refusal = content as Record<string, unknown> | null;
  throw new Refused(typeof refusal?.error === 'string' ? refusal.error : 'unavailable', { answer: refusal ?? {} });
}

/** The part of a chart that a teacher edits, as the server expects it. Always in the same order, so that
 *  two charts can be compared as text. */
export const contentOf = ({ title, cols, rows, frontAtTop, students, seats, locked }: Plan): Plan => ({
  title, cols, rows, frontAtTop, students: students.map(({ id, no, name }) => ({ id, no, name })), seats, locked,
});
