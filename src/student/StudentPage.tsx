/* The page behind a class link. One student at a time enters a private code and chooses only their own seat. */
import { type FormEvent, useEffect } from 'react';
import type { Words } from '../i18n.ts';
import { LanguageButton, useWords } from '../language.tsx';
import { periodText, toDate } from '../time.ts';
import { SeatPicker } from './SeatPicker.tsx';
import { type Status, type Turn, useTurn } from './useTurn.ts';

function EnterCode({ turn }: { turn: Turn }) {
  const { T, t } = useWords();
  function submit(e: FormEvent) {
    e.preventDefault();
    turn.enter();
  }
  return (
    <form className="enter" onSubmit={submit}>
      <label htmlFor="code" data-t="enterCode">{T.enterCode}</label>
      <input
        id="code" type="text" autoComplete="off" autoCapitalize="none" autoCorrect="off" spellCheck={false} maxLength={200}
        value={turn.typed} onChange={(e) => turn.setTyped(e.target.value)} aria-describedby="code-help"
      />
      <p id="code-help" className="note" {...t('codeHelp')} />
      <button type="submit" id="enter" className="primary" disabled={!turn.typed.trim() || turn.busy || turn.waiting > 0} {...t('goOn')} />
    </form>
  );
}

const left = (seconds: number) => {
  const s = Math.max(0, Math.ceil(seconds));
  const two = (n: number) => String(n).padStart(2, '0');
  const [h, m] = [Math.floor(s / 3600), Math.floor((s % 3600) / 60)];
  return h ? `${h}:${two(m)}:${two(s % 60)}` : `${m}:${two(s % 60)}`;
};

function Waiting({ status, now }: { status: Status; now: number }) {
  const { T, t } = useWords();
  const { startAt = 0, endAt = 0, closeAt, misses } = status;
  if (startAt >= closeAt) return <><h2 {...t('notYourTurn')} /><p {...t('closesBefore')} /></>;
  return (
    <>
      <h2>{misses ? T.missedOnce : T.notYourTurn}</h2>
      <p>{misses ? T.yourSecondPeriod : T.yourPeriod}</p>
      <p className="big" id="period">{periodText(T, startAt, endAt)}</p>
      <p className="note">{startAt - now < 3600 ? T.startsIn(left(startAt - now)) : T.staysOpen}</p>
    </>
  );
}

/** What a screen reader says when the page changes, which it often does by itself. A cancelled pick moves periods, so
 *  the period is part of it. The time left is not: it changes every second. */
function news(T: Words, status: Status | null) {
  const { startAt = 0, endAt = 0, closeAt = 0, misses } = status ?? {};
  const period = periodText(T, startAt, endAt);
  switch (status?.state) {
    case 'waiting':
      if (startAt >= closeAt) return `${T.notYourTurn}. ${T.closesBefore}`;
      return misses ? `${T.missedOnce}. ${T.yourSecondPeriod} ${period}` : `${T.notYourTurn}. ${T.yourPeriod} ${period}`;
    case 'choosing': return `${T.yourTurn}. ${T.yourPeriod} ${period}`;
    case 'seated': return status.seat && `${T.yourSeat}: ${T.seatName(status.seat.row, status.seat.col)}`;
    case 'out': return T.noMoreChances;
    case 'ended': return T.choosingOver;
    case 'closed': return T.choosingClosed;
    case undefined: return '';
    default:
      status?.state satisfies undefined; // the compiler refuses a new state that has nothing to say here
      return '';
  }
}

export function StudentPage() {
  const { T, t } = useWords();
  const turn = useTurn();
  const { status, trouble } = turn;
  useEffect(() => { document.title = T.studentTitle; }, [T]);

  const words = {
    wrong_code: T.wrongCode, code_ended: T.codeEnded, not_found: T.linkUnknown, wait: T.waitAfterWrong(turn.waiting),
    unavailable: status ? T.noConnection : T.noConnectionYet, unsure: T.notSure, taken: T.justTaken,
  };
  return (
    <>
      <header className="bar student-bar">
        <h1>{status?.no ? T.studentNumber(status.no) : T.studentTitle}</h1>
        <div className="bar-actions">
          <LanguageButton />
          {status && <button type="button" id="another" onClick={turn.clear} {...t('anotherCode')} />}
        </div>
      </header>
      <main className="page student" data-state={status?.state ?? 'code'}>
        <p id="news" className="sr-only" role="status">{news(T, status)}</p>
        {trouble && <p className="notice" role="alert" id="trouble">{words[trouble]}</p>}
        {!status && <EnterCode turn={turn} />}
        {status?.state === 'waiting' && <Waiting status={status} now={turn.now} />}
        {status?.state === 'choosing' && status.room && (
          <>
            <div className="choose-head">
              <h2 {...t('yourTurn')} />
              <p id="time-left" role="timer">{T.timeLeft(left((status.endAt ?? 0) - turn.now))}</p>
              <p className="note">{T.yourPeriod} <span id="period">{periodText(T, status.startAt ?? 0, status.endAt ?? 0)}</span></p>
            </div>
            <SeatPicker room={status.room} busy={turn.busy} onPick={turn.picked} onConfirm={turn.confirm} />
          </>
        )}
        {status?.state === 'seated' && status.seat && (
          <>
            <h2 {...t('yourSeat')} />
            <p className="big" id="my-seat">{T.seatName(status.seat.row, status.seat.col)}</p>
            <p className="note" {...t('howToCount')} />
            <p {...t('seatIsFinal')} />
          </>
        )}
        {status?.state === 'out' && <><h2 {...t('noMoreChances')} /><p {...t('teacherSeatsYou')} /></>}
        {status?.state === 'ended' && <><h2 {...t('choosingOver')} /><p {...t('teacherSeatsYou')} /></>}
        {status?.state === 'closed' && <><h2 {...t('choosingClosed')} /><p>{T.closedAt(T.dateTime(toDate(status.closeAt)))}</p></>}
      </main>
    </>
  );
}
