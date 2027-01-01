/* While students choose: who is choosing, who has chosen or missed, and what the teacher can do about it. */
import { useState } from 'react';
import type { Round, RoundStudent } from '../../api.ts';
import { useWords } from '../../language.tsx';
import { fromBox, momentText, periodText, toBox, upToMinute } from '../../time.ts';
import { useAsk } from '../Ask.tsx';
import { type Chart, label } from '../useChart.ts';
import type { Saving } from '../useSaving.ts';
import { periodLeft } from './period.ts';
import { classLink, personalLink, printSlips } from './slips.tsx';

export function Running({ chart, saving, round }: { chart: Chart; saving: Saving; round: Round }) {
  const { T, t } = useWords();
  const ask = useAsk();
  /** The text copied last, or 'failed'. A student's link and code change with a new code, and then count as not copied. */
  const [copied, setCopied] = useState<string | null>(null);
  const [closing, setClosing] = useState('');
  const [tooFar, setTooFar] = useState<string | null>(null); // the closing time the server refused
  const [fresh, setFresh] = useState<string | null>(null); // the student whose code was just replaced

  const blocked = saving.busy || chart.newer !== null;
  const when = (seconds: number) => momentText(T, seconds);
  const nameOf = (s: RoundStudent) => { const who = chart.person(s.studentId); return who ? label(who) : '?'; };
  /** The revision is the one from when the teacher was asked, also if this page has heard of a newer chart since. */
  const send = (to: string, body: object = {}, worked = () => { /* mostly there is nothing more to do */ }) =>
    saving.send('POST', `/turns${to}`, { revision: chart.saved.revision, ...body }, (answer) => { chart.news(answer); worked(); });
  const slips = (students: RoundStudent[]) => students.map((student) => ({ student, who: chart.person(student.studentId) }));

  async function copy(text: string) {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(text);
    } catch { setCopied('failed'); }
  }
  async function cancel(s: RoundStudent) {
    if (!await ask({ text: T.cancelPickAsk(nameOf(s)), yes: T.cancelPick })) return;
    await send('/cancel', { studentId: s.studentId }, () => setFresh(s.studentId));
  }
  async function end() {
    if (await ask({ text: T.endTurnsAsk, yes: T.endTurns })) send('/end');
  }

  async function setClosingTime() {
    const no = await send('/closing', { closeAt: later }, () => setClosing(''));
    setTooFar(no && closing);
  }

  function news(s: RoundStudent) {
    if (s.pick) return T.hasChosen(T.seatName(s.pick.row, s.pick.col));
    if (s.startAt === null) return T.lostChance;
    const left = periodLeft(round, s);
    if (!left) return T.closesFirst;
    if (round.choosing === s.studentId) return T.choosingNow(when(left.endAt));
    const period = periodText(T, left.startAt, left.endAt);
    return s.misses ? T.secondChance(period) : T.waitsFor(period);
  }
  const link = classLink(round);
  const later = fromBox(closing);
  const needed = upToMinute(round.needsUntil);
  const freshOne = round.students.find((s) => s.studentId === fresh && !s.pick && periodLeft(round, s));

  return (
    <aside className="turns" id="turns" aria-label={T.turnsNow}>
      <h2 {...t('turnsNow')} />
      <p>{T.openFrom(periodText(T, round.openAt, round.closeAt))}</p>
      <div className="field">
        <span {...t('classLink')} />
        <span className="pair">
          <a href={link} id="class-link" target="_blank" rel="noreferrer">{link.replace(/^https?:\/\//, '')}</a>
          <button type="button" onClick={() => copy(link)}>{copied === link ? T.copied : T.copy}</button>
        </span>
      </div>
      <button type="button" id="print-slips" className="primary" disabled={!round.students.some((s) => periodLeft(round, s))} onClick={() => printSlips(chart.plan, round, slips(round.students), T)} {...t('printSlips')} />
      {copied === 'failed' && <p className="issue" role="alert" {...t('copyFailed')} />}

      {round.needsUntil > round.closeAt && (
        <div className="notice" role="alert" id="not-enough-time">
          <span>{T.notEnoughTime(when(needed))}</span>
          <button type="button" disabled={blocked} onClick={() => send('/closing', { closeAt: needed })}>{T.extendTo(when(needed))}</button>
        </div>
      )}
      {freshOne && <div className="notice" role="alert" id="new-code">{T.newCode(nameOf(freshOne))}</div>}

      <p className="note" {...t('ownLinks')} />
      <ol className="order" id="order">
        {round.students.map((s) => {
          const who = nameOf(s);
          const own = personalLink(round, s);
          return (
            <li key={s.studentId} className={round.choosing === s.studentId ? 'now' : undefined}>
              <span className="who">{who}</span>
              <span className="when">{news(s)}</span>
              {s.pick ? (
                <span className="buttons">
                  <button type="button" className="quiet" disabled={blocked} aria-label={T.cancelPickFor(who)} onClick={() => cancel(s)}>{T.cancelPick}</button>
                </span>
              ) : periodLeft(round, s) && (
                <span className="buttons share">
                  <button type="button" aria-label={T.copyLinkFor(who)} onClick={() => copy(own)}>{copied === own ? T.copied : T.copyLink}</button>
                  <button type="button" aria-label={T.copyCodeFor(who)} onClick={() => copy(s.code)}>{copied === s.code ? T.copied : T.copyCode}</button>
                  <button type="button" aria-label={T.printFor(who)} onClick={() => printSlips(chart.plan, round, slips([s]), T)}>{T.print}</button>
                </span>
              )}
            </li>
          );
        })}
      </ol>

      <div className="field"><label htmlFor="closing" data-t="laterClosing">{T.laterClosing}</label>
        <span className="pair">
          <input id="closing" type="datetime-local" min={toBox(round.closeAt)} disabled={blocked} value={closing} onChange={(e) => setClosing(e.target.value)} />
          <button
            type="button" id="set-closing" disabled={blocked || later === null || later <= round.closeAt}
            onClick={setClosingTime} {...t('setClosing')}
          />
        </span>
        {tooFar === closing && <span className="issue" role="alert" id="too-far">{T.problems.too_far()}</span>}</div>
      <button type="button" id="turns-end" disabled={blocked} onClick={end} {...t('endTurns')} />
    </aside>
  );
}
