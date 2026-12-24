/* Moving between seats with the arrow keys, on the teacher's chart and on the student page. */
import type { Plan } from './core.ts';

const STEPS: Record<string, [number, number]> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };

/** The seat next to this one on screen: null at the edge, undefined if the key is not an arrow. */
export function neighbour({ cols, rows, frontAtTop }: Pick<Plan, 'cols' | 'rows' | 'frontAtTop'>, seat: number, key: string) {
  const step = STEPS[key];
  if (!step) return undefined;
  const turn = frontAtTop ? 1 : -1;
  const c = (seat % cols) - step[0] * turn;
  const r = Math.floor(seat / cols) + step[1] * turn;
  return c < 0 || c >= cols || r < 0 || r >= rows ? null : r * cols + c;
}
