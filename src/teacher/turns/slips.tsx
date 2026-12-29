/* What each student gets: a printed slip, or the same as text to paste into a message. */
import qrcode from 'qrcode-generator';
import { flushSync } from 'react-dom';
import { createRoot } from 'react-dom/client';
import type { Round, RoundStudent } from '../../api.ts';
import { grouped } from '../../code.ts';
import type { Plan, Student } from '../../core.ts';
import type { Words } from '../../i18n.ts';
import { periodText } from '../../time.ts';
import { printPage } from '../output.ts';
import { hasSecondChance, periodLeft } from './period.ts';

export const classLink = (round: Round) => `${location.origin}/c/${round.link}`;

/** The part after # stays in the browser: it is never sent to a server, so it is in no log. */
const personalLink = (round: Round, s: RoundStudent) => `${classLink(round)}#${s.code}`;

function periodOf(round: Round, s: RoundStudent, T: Words) {
  const period = periodLeft(round, s);
  return period ? periodText(T, period.startAt, period.endAt) : '';
}
/** Promises only what the student still has. */
const chancesText = (round: Round, s: RoundStudent, T: Words) => (hasSecondChance(round, s) ? `${T.slipSecond} ` : '') + T.slipLatest;

export function slipText(plan: Plan, round: Round, s: RoundStudent, T: Words) {
  return [T.pageTitle(plan.title.trim()), `${T.slipPeriod}: ${periodOf(round, s, T)}`, chancesText(round, s, T), personalLink(round, s), `${T.slipCode}: ${s.code}`, T.slipSecret].join('\n');
}

function QrCode({ text }: { text: string }) {
  const code = qrcode(0, 'M');
  code.addData(text);
  code.make();
  const size = code.getModuleCount();
  let path = '';
  for (let y = 0; y < size; y++) for (let x = 0; x < size; x++) if (code.isDark(y, x)) path += `M${x} ${y}h1v1h-1z`;
  // The white edge of 4 squares is part of the code.
  return <svg className="qr" viewBox={`-4 -4 ${size + 8} ${size + 8}`} data-text={text} shapeRendering="crispEdges" aria-hidden="true"><path d={path} /></svg>;
}

function Slip({ plan, round, s, who, T }: { plan: Plan; round: Round; s: RoundStudent; who: Student | undefined; T: Words }) {
  return (
    <section className="slip">
      <div>
        <p className="slip-class">{plan.title.trim()} {T.slipFor}</p>
        <h2>{who?.no} {who?.name}</h2>
        <p>{T.slipPeriod}<strong>{periodOf(round, s, T)}</strong></p>
        <p>{T.slipLink}<strong className="mono">{classLink(round).replace(/^https?:\/\//, '')}</strong></p>
        <p>{T.slipCode}<strong className="mono">{grouped(s.code)}</strong></p>
        <p className="small">{chancesText(round, s, T)} {T.slipSecret}</p>
      </div>
      <figure><QrCode text={personalLink(round, s)} /><figcaption>{T.slipScan}</figcaption></figure>
    </section>
  );
}

/** One slip for everyone who can still choose. */
export function printSlips(plan: Plan, round: Round, list: { student: RoundStudent; who: Student | undefined }[], T: Words) {
  return printPage((page) => {
    flushSync(() => createRoot(page).render(
      <div className="slips">
        {list.filter(({ student }) => periodLeft(round, student)).map(({ student, who }) => (
          <Slip key={student.studentId} plan={plan} round={round} s={student} who={who} T={T} />
        ))}
      </div>,
    ));
  });
}
