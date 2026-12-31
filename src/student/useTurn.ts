/* What the student page knows. The server decides everything: whose period it is, which seats are free, and what
 * time it is. The code lives only here, in memory, so closing or reloading the page forgets it. */
import { useCallback, useEffect, useEffectEvent, useRef, useState } from 'react';
import { ask as request, codeOf, Refused } from '../api.ts';
import { readCode } from '../code.ts';
import { usePolling } from '../poll.ts';

export interface RoomView { cols: number; rows: number; frontAtTop: boolean; taken: boolean[] }
export interface Status {
  state: 'waiting' | 'choosing' | 'seated' | 'out' | 'ended' | 'closed';
  now: number;
  /** The student's own number. */
  no?: string;
  startAt?: number;
  endAt?: number;
  closeAt: number;
  misses: number;
  seat?: { row: number; col: number };
  room?: RoomView;
}
export type Trouble = 'wrong_code' | 'code_ended' | 'not_found' | 'wait' | 'unavailable' | 'unsure' | 'taken' | null;

/** Seconds that go by whatever the clock of this device says. */
const ticking = () => performance.now() / 1000;

/** The code from a student's own link, copied or scanned. It is taken out of the address at once. */
function codeFromAddress() {
  const code = readCode(location.hash);
  if (code) history.replaceState(null, '', location.pathname);
  return code;
}

export function useTurn() {
  const path = location.pathname.replace(/\/$/, ''); // the same on the server: /c/{link}
  const [typed, setTyped] = useState('');
  const [code, setCode] = useState<string | null>(null); // once the server has accepted it
  const [status, setStatus] = useState<Status | null>(null);
  const [trouble, setTrouble] = useState<Trouble>(null);
  const [busy, setBusy] = useState(false);
  const [waitUntil, setWaitUntil] = useState(0); // after too many wrong codes, by ticking()
  const [, redraw] = useState(0);
  /** From ticking() to the server's time. It is somewhere between these two, which come closer with every quick answer. */
  const offset = useRef({ least: -Infinity, most: Infinity });
  const round = useRef(0); // goes up when the page is cleared, so that late answers are dropped
  const sent = useRef(0); // requests so far
  const heard = useRef(0); // the newest request answered: answers to older ones are out of date

  /** The server's time. Never too early to ask for what happens at this moment. */
  const now = () => ticking() + offset.current.least;

  const clear = useCallback((next = '') => {
    round.current++;
    setTyped(next);
    setCode(null);
    setStatus(null);
    setTrouble(null);
    setBusy(false);
  }, []);
  /** A student's own link enters the code by itself. If that does not work, the code is still in the box. */
  const fromLink = useEffectEvent(() => {
    const next = codeFromAddress();
    if (!next) return;
    clear(next); // also stops waiting for an answer about an earlier code
    work(() => send('status', next, {}, true));
  });
  useEffect(() => {
    const opened = () => fromLink();
    opened();
    // Browsers can bring back a page they kept in memory. It must not still hold someone's code.
    const shown = (e: PageTransitionEvent) => { if (e.persisted) clear(); };
    window.addEventListener('hashchange', opened);
    window.addEventListener('pageshow', shown);
    return () => { window.removeEventListener('hashchange', opened); window.removeEventListener('pageshow', shown); };
  }, [clear]);

  function take(next: Status, askedAt: number) {
    // The answer names a whole second between asking and now. So a slow answer says less than a quick one before it.
    const [least, most] = [Math.max(offset.current.least, next.now - ticking()), Math.min(offset.current.most, next.now + 1 - askedAt)];
    // Nothing is between them if a clock was changed, or if this device slept. Then only this answer counts.
    offset.current = least <= most ? { least, most } : { least: next.now - ticking(), most: next.now + 1 - askedAt };
    setStatus(next);
  }

  /** Asks or confirms. `first` is the attempt that enters the code. */
  async function send(what: 'status' | 'confirm', using: string, body: object, first = false) {
    const mine = round.current;
    const askedAt = ticking();
    const turn = ++sent.current;
    const late = () => {
      if (mine !== round.current || turn < heard.current) return true;
      heard.current = turn;
      return false;
    };
    try {
      const answer = await request<Status>('POST', `${path}/${what}`, { code: using, ...body });
      if (late()) return;
      setCode(using);
      take(answer, askedAt);
      // "Already taken" stays until another seat is picked, not just until the next check.
      setTrouble((was) => (was === 'taken' && what === 'status' && answer.state === 'choosing' ? was : null));
    } catch (err) {
      if (late()) return;
      const why = codeOf(err);
      const answer = err instanceof Refused ? err.answer : {};
      if (why === 'taken') { take(answer.status as Status, askedAt); setTrouble('taken'); }
      else if (why === 'wrong_code' && first) setTrouble('wrong_code');
      else if (why === 'wrong_code') { clear(); setTrouble('code_ended'); }
      else if (why === 'not_found') { clear(); setTrouble('not_found'); }
      else if (why === 'wait') {
        setWaitUntil(ticking() + Number(answer.seconds));
        setTrouble('wait');
      } else setTrouble(what === 'confirm' ? 'unsure' : 'unavailable');
    }
  }
  async function work(job: () => Promise<void>) {
    const mine = round.current;
    setBusy(true);
    await job();
    if (mine === round.current) setBusy(false);
  }
  const act = async (job: () => Promise<void>) => { if (!busy) await work(job); };

  const state = status?.state;
  const { startAt = 0, endAt = 0 } = status ?? {};
  // After the closing time nothing changes any more. Until then every page asks, so that it can say so.
  const refresh = () => {
    if (!code || busy || state === 'closed') return false;
    send('status', code, {});
    return true;
  };
  // Often during the student's own period, just before it, and while there is no connection. Seldom otherwise.
  const soon = state === 'choosing' || trouble === 'unavailable' || (state === 'waiting' && startAt - now() < 70);
  usePolling(soon ? 5 : 60, refresh);

  // Once a second: the time left, and asking at the exact moment something changes.
  const asked = useRef(0);
  const tick = useEffectEvent(() => {
    redraw((n) => n + 1);
    const { closeAt = 0 } = status ?? {};
    const next = state === 'waiting' ? Math.min(startAt, closeAt) : state === 'choosing' ? endAt : closeAt;
    if (!next || now() < next || asked.current === next) return;
    if (refresh()) asked.current = next; // otherwise again in a second: a seat is being confirmed
  });
  useEffect(() => {
    const timer = setInterval(() => tick(), 1000);
    return () => clearInterval(timer);
  }, []);

  const waiting = Math.max(0, Math.ceil(waitUntil - ticking()));
  return {
    typed,
    setTyped,
    status: code ? status : null,
    trouble: trouble === 'wait' && !waiting ? null : trouble,
    busy,
    /** Seconds left of the wait after wrong codes. */
    waiting,
    /** What time it is for a countdown. It rather shows a moment too little than one the student no longer has. */
    now: ticking() + offset.current.most,
    clear: () => clear(),
    picked: () => setTrouble((was) => (was === 'taken' ? null : was)),
    enter: () => act(() => send('status', readCode(typed), {}, true)),
    confirm: (row: number, col: number) => act(async () => { if (code) await send('confirm', code, { row, col }); }),
  };
}
export type Turn = ReturnType<typeof useTurn>;
