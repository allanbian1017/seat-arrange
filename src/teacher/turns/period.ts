/* What a waiting student can still count on. The server plans every period without looking at the closing time,
 * because the teacher can still move that. */
import type { Round, RoundStudent } from '../../api.ts';

type Times = Pick<Round, 'closeAt' | 'needsUntil'>;
type Waiting = Pick<RoundStudent, 'startAt' | 'endAt' | 'misses'>;

/** The part of a student's period before the closing time. Null if there is none, or if nobody waits. */
export function periodLeft(round: Times, s: Waiting) {
  if (s.startAt === null || s.endAt === null || s.startAt >= round.closeAt) return null;
  return { startAt: s.startAt, endAt: Math.min(s.endAt, round.closeAt) };
}

/** Whether a student who misses the period surely gets another one. */
export const hasSecondChance = (round: Times, s: Waiting) => s.misses === 0 && round.needsUntil <= round.closeAt;
