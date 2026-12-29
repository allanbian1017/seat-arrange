/* The class list beside the room: who still needs a seat, and where everyone else sits. */
import { useLayoutEffect, useRef } from 'react';
import * as Core from '../core.ts';
import type { Student } from '../core.ts';
import { useWords } from '../language.tsx';
import type { Chart } from './useChart.ts';

interface Props {
  chart: Chart;
  /** Something is being sent, so ChartScreen opens no window now. The buttons only say so: disabling them would take
   * keyboard focus away from them. */
  busy: boolean;
  /** Students chosen for student turns, in order. */
  order: readonly string[];
  onEdit: () => void;
  onAdd: () => void;
  onDelete: () => void;
}

export function Roster({ chart, busy, order, onEdit, onAdd, onDelete }: Props) {
  const { T, t } = useWords();
  const { plan, picked } = chart;
  const seatOf = new Map<string, number>();
  plan.seats.forEach((id, i) => { if (id) seatOf.set(id, i); });
  const sorted = plan.students.slice().sort(Core.byNumber);

  // Taking a seat moves a student to the other part of the list. Keyboard focus goes with them.
  const focused = useRef<string | null>(null);
  useLayoutEffect(() => {
    if (!focused.current || document.activeElement !== document.body) return;
    document.querySelector<HTMLElement>(`#lists [data-student="${CSS.escape(focused.current)}"]`)?.focus({ preventScroll: true });
  });

  const person = (s: Student) => {
    const seat = seatOf.get(s.id);
    const place = order.indexOf(s.id) + 1;
    const isPicked = picked?.student === s.id || place > 0;
    return (
      <li key={s.id}>
        <button
          type="button" className={isPicked ? 'person picked' : 'person'} title={s.name} data-student={s.id} aria-pressed={isPicked}
          onClick={() => chart.clickPerson(s.id)}
          onFocus={() => { focused.current = s.id; }} onBlur={() => { focused.current = null; }}
        >
          <span className="no">{s.no}</span><span className="name">{s.name}</span>
          {place > 0 && <span className="place">{place}</span>}
          {seat !== undefined && (
            <span className="where">
              <span aria-hidden="true">{T.seatShort(Math.floor(seat / plan.cols) + 1, (seat % plan.cols) + 1)}</span>
              <span className="unseen">{chart.seatName(T, seat)}</span>
            </span>
          )}
        </button>
      </li>
    );
  };
  const section = (title: (n: number) => string, name: string, people: Student[]) => people.length > 0 && (
    <>
      <h3>{title(people.length)}</h3>
      <ul className={name}>{people.map(person)}</ul>
    </>
  );

  return (
    <aside className="roster" id="roster" aria-label={T.classList}>
      <div className="roster-head">
        <h2 {...t('classList')} />
        <button type="button" id="edit-list" disabled={chart.frozen} aria-disabled={busy} onClick={onEdit} {...t('editList')} />
        <button type="button" id="add-student" disabled={chart.frozen} aria-disabled={busy} onClick={onAdd} {...t('addStudent')} />
        <button type="button" id="delete-students" aria-disabled={busy} disabled={chart.frozen || !plan.students.length} onClick={onDelete} {...t('deleteStudents')} />
      </div>
      <div id="lists">
        {plan.students.length ? (
          <>
            {section(T.notSeated, 'waiting', sorted.filter((s) => !seatOf.has(s.id)))}
            {section(T.seated, 'seated', sorted.filter((s) => seatOf.has(s.id)))}
          </>
        ) : (
          <div className="empty">
            <p>{T.emptyList}</p>
            <button type="button" className="primary" disabled={chart.frozen} aria-disabled={busy} onClick={onEdit}>{T.importList}</button>
            <button type="button" disabled={chart.frozen} onClick={() => chart.adopt(T.sample.map((name, i) => ({ no: `A${1001 + i}`, name })))}>{T.trySample}</button>
          </div>
        )}
      </div>
    </aside>
  );
}
