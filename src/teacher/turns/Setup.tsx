/* Before student turns: who chooses, in which order, and when. The server works out every period, so what is
 * shown here is exactly what the students will get. */
import { useEffect, useRef, useState } from 'react';
import { ask as request, codeOf, type Problem, type TurnsCheck } from '../../api.ts';
import type { Words } from '../../i18n.ts';
import { useWords } from '../../language.tsx';
import { fromBox, nextRound, periodText, toBox, toDate, upToMinute } from '../../time.ts';
import { type Chart, label } from '../useChart.ts';
import type { Saving } from '../useSaving.ts';

export function problemText(T: Words, { code, n = 0 }: Problem) {
  return code === 'too_short' ? T.problems.too_short(n, T.dateTime(toDate(upToMinute(n)))) : T.problems[code](n);
}

interface Props {
  chart: Chart;
  saving: Saving;
  /** Student ids, in the order they choose. */
  order: readonly string[];
  setOrder: (ids: string[]) => void;
  onClose: () => void;
}

export function Setup({ chart, saving, order, setOrder, onClose }: Props) {
  const { T, t } = useWords();
  const [opens, setOpens] = useState(() => toBox(nextRound(Date.now() / 1000 + chart.ahead, 10 * 60)));
  const [closes, setCloses] = useState<string | null>(null); // null: as early as possible
  const [amount, setAmount] = useState('10');
  const [unit, setUnit] = useState<keyof Words['units']>(60);
  const [checked, setChecked] = useState<{ text: string; answer: TurnsCheck } | null>(null); // `text` is what was asked
  const [trouble, setTrouble] = useState<string | null>(null);

  const openAt = fromBox(opens);
  const wanted = closes === null ? 0 : fromBox(closes);
  const limitSeconds = Math.round(Number(amount) * unit);
  const filledIn = openAt !== null && wanted !== null && Number.isFinite(limitSeconds) && amount.trim() !== '';
  const body = filledIn ? { chart: saving.mine(), students: order, openAt, closeAt: wanted, limitSeconds } : null;

  // Ask again whenever something changes, once the teacher pauses. Only the latest answer counts.
  const asking = useRef(0);
  const text = JSON.stringify(body);
  useEffect(() => {
    const mine = ++asking.current;
    if (text === 'null') return setChecked(null);
    const timer = setTimeout(async () => {
      try {
        const answer = await request<TurnsCheck>('POST', `${saving.path}/turns/check`, JSON.parse(text));
        if (mine !== asking.current) return;
        setChecked({ text, answer });
        setTrouble(null);
      } catch (err) {
        if (mine === asking.current) setTrouble(codeOf(err));
      }
    }, 250);
    return () => clearTimeout(timer);
  }, [text, saving.path]);

  const check = checked?.answer;
  const upToDate = checked?.text === text; // otherwise the periods shown are not the ones the students would get
  // Until the teacher sets a closing time, it is the earliest one that is long enough.
  const soonest = check?.needsUntil ? upToMinute(check.needsUntil) : null;
  const closeAt = closes === null ? soonest : wanted;
  const problems = (check?.problems ?? []).filter((p) => !(closes === null && p.code === 'too_short'));
  const [refusal, setRefusal] = useState<{ text: string; problems: Problem[] } | null>(null);
  const refused = refusal?.text === text ? refusal.problems : [];
  const canStart = upToDate && !problems.length && !trouble && closeAt !== null && !chart.newer && !saving.busy;

  async function start() {
    const no = await saving.send('POST', '/turns', { ...body, closeAt }, (answer) => { onClose(); chart.news(answer, true); });
    setRefusal(no && { text, problems: (no.answer.problems as Problem[] | undefined) ?? [] });
  }
  function swap(i: number, k: number) {
    const next = order.slice();
    [next[i], next[k]] = [next[k] as string, next[i] as string];
    setOrder(next);
  }

  return (
    <aside className="turns" id="turns" aria-label={T.turnsTitle}>
      <fieldset disabled={saving.starting || !!chart.newer}>
        <h2 {...t('turnsTitle')} />
        {!order.length && <p {...t('noneChosen')} />}
        <ol className="order" id="order">
          {order.map((id, i) => {
            const s = chart.person(id);
            const who = s ? label(s) : '?';
            const period = check?.periods.find((p) => p.studentId === id);
            return (
              <li key={id}>
                <span className="who">{who}</span>
                <span className="when">{period && periodText(T, period.startAt, period.endAt)}</span>
                <span className="buttons">
                  <button type="button" className="quiet" aria-label={T.earlier(who)} disabled={i === 0} onClick={() => swap(i, i - 1)}>↑</button>
                  <button type="button" className="quiet" aria-label={T.later(who)} disabled={i === order.length - 1} onClick={() => swap(i, i + 1)}>↓</button>
                  <button type="button" className="quiet" aria-label={T.leaveOut(who)} onClick={() => setOrder(order.filter((x) => x !== id))}>×</button>
                </span>
              </li>
            );
          })}
        </ol>

        <div className="field"><label htmlFor="opens" data-t="opensAt">{T.opensAt}</label>
          <input id="opens" type="datetime-local" value={opens} onChange={(e) => setOpens(e.target.value)} /></div>
        <div className="field"><label htmlFor="limit" data-t="limit">{T.limit}</label>
          <span className="pair">
            <input id="limit" type="number" min="1" step="any" value={amount} onChange={(e) => setAmount(e.target.value)} />
            <select id="limit-unit" aria-label={T.unit} value={unit} onChange={(e) => setUnit(Number(e.target.value) as keyof Words['units'])}>
              {([60, 3600, 86400] as const).map((n) => <option key={n} value={n}>{T.units[n]}</option>)}
            </select>
          </span></div>
        <div className="field"><label htmlFor="closes" data-t="closesAt">{T.closesAt}</label>
          <input id="closes" type="datetime-local" value={closes ?? (soonest && order.length ? toBox(soonest) : '')} onChange={(e) => setCloses(e.target.value)} />
          {closes === null && <span className="note" {...t('closesAuto')} />}</div>

        <div className="report" role="status" id="turns-problems">
          {!filledIn && <div className="issue">{T.fillIn}</div>}
          {trouble && <div className="issue">{T.unreachable}</div>}
          {[...problems, ...(problems.length ? [] : refused)].map((p) => (
            <div className={p.code === 'no_students' ? 'note' : 'issue'} key={p.code}>
              {problemText(T, p)}
              {p.code === 'too_short' && <button type="button" onClick={() => setCloses(null)}>{T.useThis}</button>}
            </div>
          ))}
        </div>
        <div className="dialog-actions">
          <button type="button" id="turns-cancel" onClick={onClose} {...t('cancel')} />
          <button type="button" id="turns-start" className="primary" disabled={!canStart} onClick={start} {...t('start')} />
        </div>
      </fieldset>
    </aside>
  );
}
