/* The room as drawn on screen: the front, the numbered columns and rows, and every seat. */
import { type CSSProperties, Fragment, type KeyboardEvent } from 'react';
import * as Core from '../core.ts';
import { useWords } from '../language.tsx';
import { type Chart, label } from './useChart.ts';

const STEPS: Record<string, [number, number]> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };

const Lock = () => (
  <svg className="lock" viewBox="0 0 12 14" aria-hidden="true"><path d="M2 6V4a4 4 0 0 1 8 0v2h1v8H1V6zm2 0h4V4a2 2 0 0 0-4 0z" /></svg>
);

export function Room({ chart }: { chart: Chart }) {
  const { T, t } = useWords();
  const { plan, picked, focusSeat } = chart;
  const { cols, rows, frontAtTop } = plan;

  function keyDown(e: KeyboardEvent<HTMLElement>, i: number) {
    const id = plan.seats[i];
    if ((e.key === 'Delete' || e.key === 'Backspace') && id) {
      e.preventDefault();
      chart.focusOn(i);
      chart.takeOff(id);
      return;
    }
    const step = STEPS[e.key];
    if (!step) return;
    e.preventDefault();
    const turn = frontAtTop ? 1 : -1;
    const c = (i % cols) - step[0] * turn;
    const r = Math.floor(i / cols) + step[1] * turn;
    if (c < 0 || c >= cols || r < 0 || r >= rows) return;
    chart.focusOn(r * cols + c);
    document.querySelector<HTMLElement>(`[data-seat="${r * cols + c}"]`)?.focus();
  }

  const seat = (i: number) => {
    const s = chart.person(plan.seats[i]);
    const isLocked = s !== undefined && (chart.allLocked || plan.locked.includes(s.id));
    const isPicked = picked !== null && (picked.seat === i || (s !== undefined && picked.student === s.id));
    return (
      <button
        type="button" key={i} data-seat={i} data-student={s?.id} title={s && label(s)} tabIndex={i === focusSeat ? 0 : -1}
        className={`seat${s ? ' taken' : ''}${isPicked ? ' picked' : ''}`} aria-pressed={isPicked}
        aria-label={T.seatLabel(chart.seatName(T, i), s && label(s)) + (isLocked ? T.andLocked : '')}
        onClick={() => chart.clickSeat(i)} onKeyDown={(e) => keyDown(e, i)}
      >
        {s?.no && <span className="no">{s.no}</span>}
        {s && <span className="name">{s.name}</span>}
        {isLocked && <Lock />}
      </button>
    );
  };

  const axis = (key: string, n?: number) => <div className="axis" aria-hidden="true" key={key}>{n}</div>;
  const columns = [axis('corner'), ...Array.from({ length: cols }, (_, c) => axis(`c${c}`, frontAtTop ? cols - c : c + 1))];
  const order = Core.displayOrder(plan);
  const lines = Array.from({ length: rows }, (_, k) => {
    const line = order.slice(k * cols, (k + 1) * cols);
    const r = Math.floor(line[0] / cols);
    return <Fragment key={r}>{axis('row', r + 1)}{line.map(seat)}</Fragment>;
  });

  return (
    <div className="floor" id="floor">
      <div
        className={`chart${frontAtTop ? '' : ' front-bottom'}${picked ? ' picking' : ''}`} id="chart"
        style={{ '--cols': cols, '--rows': rows } as CSSProperties}
      >
        <div className="board" {...t('front')} />
        <div className="grid" id="grid" role="group" aria-label={T.seats}>
          {frontAtTop && columns}{lines}{!frontAtTop && columns}
        </div>
      </div>
    </div>
  );
}
