/* The server counts time in whole seconds since 1970 (UTC), and JavaScript in milliseconds. */
import type { Words } from './i18n.ts';

export const toDate = (seconds: number) => new Date(seconds * 1000);

/** Moments of a student's turn show their seconds, unless there are none: a student can use every one of them. */
const hasSeconds = (...moments: number[]) => moments.some((n) => n % 60 !== 0);
export const momentText = (T: Words, seconds: number) => T.dateTime(toDate(seconds), hasSeconds(seconds));

/** "24 Dec 12:40 – 12:50", with the date twice only if it changes. */
export function periodText(T: Words, start: number, end: number) {
  const [from, to, exact] = [toDate(start), toDate(end), hasSeconds(start, end)];
  return T.period(T.dateTime(from, exact), from.toDateString() === to.toDateString() ? T.time(to, exact) : T.dateTime(to, exact));
}

const two = (n: number) => String(n).padStart(2, '0');

/** The value of a date and time box (<input type="datetime-local">), in this computer's time zone. */
export function toBox(seconds: number): string {
  const d = toDate(seconds);
  return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}T${two(d.getHours())}:${two(d.getMinutes())}`;
}
/** Returns null while the box is not filled in. */
export function fromBox(value: string): number | null {
  const time = new Date(value).getTime();
  return value && Number.isFinite(time) ? Math.floor(time / 1000) : null;
}
/** The first round 5 minutes that is at least so many seconds away. */
export const nextRound = (now: number, away: number) => Math.ceil((now + away) / 300) * 300;
/** The boxes hold whole minutes. */
export const upToMinute = (seconds: number) => Math.ceil(seconds / 60) * 60;
