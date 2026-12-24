/* Room size, the one-click seating tools, and the line of news under the room. */
import { type ReactNode, useState } from 'react';
import * as Core from '../core.ts';
import { useWords } from '../language.tsx';
import { type Chart, label } from './useChart.ts';

interface StepperProps { id: 'cols' | 'rows'; value: number; less: string; more: string; onSet: (n: number) => void }

function Stepper({ id, value, less, more, onSet }: StepperProps) {
  const { T } = useWords();
  const name = id === 'cols' ? 'columns' : 'rows';
  const [typed, setTyped] = useState<string | null>(null);
  const step = (by: number, name: string, sign: string) => (
    <button
      type="button" data-step={id} data-by={by} aria-label={name} onClick={() => onSet(value + by)}
      disabled={value + by < Core.MIN_SIDE || value + by > Core.MAX_SIDE}
    >{sign}</button>
  );
  return (
    <div className="stepper">
      <label htmlFor={id} data-t={name}>{T[name]}</label>
      {step(-1, less, '−')}
      <input
        id={id} inputMode="numeric" autoComplete="off" value={typed ?? value}
        onFocus={(e) => e.target.select()} onChange={(e) => setTyped(e.target.value)}
        onKeyDown={(e) => { if (e.key === 'Enter') e.currentTarget.blur(); }}
        onBlur={() => {
          const n = parseInt(typed ?? '', 10);
          setTyped(null);
          if (n > 0) onSet(n);
        }}
      />
      {step(1, more, '+')}
    </div>
  );
}

export function Tools({ chart }: { chart: Chart }) {
  const { T, t } = useWords();
  const { plan } = chart;
  const none = !plan.students.length;
  return (
    <div className="tools">
      <div className="tool-group" role="group" aria-label={T.layout}>
        <Stepper id="cols" value={plan.cols} less={T.removeColumn} more={T.addColumn} onSet={(n) => chart.setLayout(n, plan.rows)} />
        <Stepper id="rows" value={plan.rows} less={T.removeRow} more={T.addRow} onSet={(n) => chart.setLayout(plan.cols, n)} />
      </div>
      <div className="tool-group">
        <button type="button" id="by-number" disabled={none} onClick={() => chart.arrange(Core.seatByNumber(plan))} {...t('byNumber')} />
        <button type="button" id="shuffle" disabled={none} onClick={() => chart.arrange(Core.shuffle(plan))} {...t('shuffle')} />
        <button
          type="button" id="clear" disabled={!plan.seats.some(Boolean)} onClick={() => chart.change(Core.clearSeats(plan))}
          {...t('clearSeats')}
        />
      </div>
    </div>
  );
}

export function Foot({ chart, problem }: { chart: Chart; problem?: string | undefined }) {
  const { T, t } = useWords();
  const { plan, picked, message } = chart;
  const s = chart.person(picked?.student);
  let text: string;
  if (s) text = T.studentPicked(label(s));
  else if (picked?.seat !== undefined) text = T.seatPicked(chart.seatName(T, picked.seat));
  else if (problem) text = problem;
  else if (message) text = message(T);
  else if (plan.students.length) text = T.filled(plan.seats.filter(Boolean).length, plan.seats.length);
  else text = T.seatCount(plan.seats.length);

  const front = (top: boolean, name: ReactNode) => (
    <button type="button" data-front={top ? 'top' : 'bottom'} aria-pressed={plan.frontAtTop === top} onClick={() => chart.tweak({ frontAtTop: top })}>
      {name}
    </button>
  );
  return (
    <div className="foot">
      <div className="status">
        <span id="status" role="status">{text}</span>
        <span id="status-actions">
          {s && plan.seats.includes(s.id) && <button type="button" onClick={() => chart.takeOff(s.id)}>{T.takeOff}</button>}
          {picked && <button type="button" onClick={() => chart.pick(null)}>{T.cancel}</button>}
        </span>
      </div>
      <div className="segmented" role="group" aria-label={T.frontView}>
        {front(false, <span {...t('frontBottom')} />)}
        {front(true, <span {...t('frontTop')} />)}
      </div>
    </div>
  );
}
