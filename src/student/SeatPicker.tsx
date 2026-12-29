/* The room as the student sees it: which seats are free, the same way round as on the teacher's chart. */
import { type CSSProperties, Fragment, useState } from 'react';
import { neighbour } from '../arrows.ts';
import * as Core from '../core.ts';
import { useWords } from '../language.tsx';
import type { RoomView } from './useTurn.ts';

interface Props { room: RoomView; busy: boolean; onPick: () => void; onConfirm: (row: number, col: number) => void }

export function SeatPicker({ room, busy, onPick, onConfirm }: Props) {
  const { T, t } = useWords();
  const { cols, rows, frontAtTop, taken } = room;
  const order = Core.displayOrder(room);
  const [picked, setPicked] = useState<number | null>(null);
  const [focus, setFocus] = useState(() => order.find((i) => !taken[i]) ?? 0);
  const locked = (i: number) => taken[i] || busy; // while a seat is being confirmed, no other can be picked
  const free = picked !== null && !taken[picked] ? picked : null; // the seat may have been taken since
  const place = (i: number) => [Math.floor(i / cols) + 1, (i % cols) + 1] as const;

  const seat = (i: number) => (
    <button
      type="button" key={i} data-seat={i} className={`seat${taken[i] ? ' full' : ''}${free === i ? ' picked' : ''}`}
      aria-label={T.seatLabel(T.seatName(...place(i)), taken[i] ? T.taken : undefined)}
      aria-pressed={free === i} aria-disabled={locked(i)} tabIndex={i === focus ? 0 : -1}
      onClick={() => { setFocus(i); if (!locked(i)) { setPicked(i); onPick(); } }}
      onKeyDown={(e) => {
        const next = neighbour(room, i, e.key);
        if (next === undefined) return;
        e.preventDefault();
        if (next === null) return;
        setFocus(next);
        document.querySelector<HTMLElement>(`[data-seat="${next}"]`)?.focus();
      }}
    >
      {taken[i] && <span className="word">{T.taken}</span>}
    </button>
  );
  const axis = (key: string, n?: number) => <div className="axis" aria-hidden="true" key={key}>{n}</div>;
  const columns = [axis('corner'), ...Array.from({ length: cols }, (_, c) => axis(`c${c}`, frontAtTop ? cols - c : c + 1))];
  const lines = Array.from({ length: rows }, (_, k) => {
    const line = order.slice(k * cols, (k + 1) * cols);
    const r = Math.floor(line[0] / cols);
    return <Fragment key={r}>{axis('row', r + 1)}{line.map(seat)}</Fragment>;
  });
  return (
    <>
      <div className={`student-room${frontAtTop ? '' : ' front-bottom'}`} style={{ '--cols': cols } as CSSProperties}>
        <div className="board" {...t('front')} />
        <div className="student-grid" role="group" aria-label={T.seats}>{frontAtTop && columns}{lines}{!frontAtTop && columns}</div>
      </div>
      <div className="confirm">
        <span role="status">{free === null ? T.pickSeat : T.yourChoice(T.seatName(...place(free)))}</span>
        <button
          type="button" id="confirm" className="primary" disabled={free === null || busy}
          onClick={() => { if (free !== null) onConfirm(...place(free)); }} {...t('confirmSeat')}
        />
      </div>
    </>
  );
}
