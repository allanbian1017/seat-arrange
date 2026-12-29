/* Keeps the chart on this page and the one on the server together. Nothing is saved until the teacher says so,
 * and a copy that is not the newest can never replace it. */
import { useRef, useState } from 'react';
import { ask as request, type ChartAnswer, codeOf, contentOf, Refused } from '../api.ts';
import { usePolling } from '../poll.ts';
import type { Chart } from './useChart.ts';

export type Trouble = 'unavailable' | 'signed_out' | 'not_found' | 'refused';

/** Refusals that only mean this page was behind. The server sends the newest chart along. */
const BEHIND = ['stale', 'turns_running', 'turns_ended', 'all_locked', 'no_pick', 'not_later'];

/** `paused`: a window is open that works with the chart as it is now, so do not replace it. */
export function useSaving(chart: Chart, paused: boolean) {
  const [trouble, setTrouble] = useState<Trouble | null>(null);
  const [busy, setBusy] = useState(false);
  const sending = useRef(false);
  const asking = useRef(false);
  const sent = useRef(0); // goes up with every change that is sent
  const path = `/charts/${chart.saved.id}`;

  /** Sends something about this chart. Returns the refusal, if it is one the caller has to explain. */
  async function send(method: 'PUT' | 'POST', to: string, body: unknown, answered: (answer: ChartAnswer) => void) {
    if (sending.current) return null;
    sending.current = true;
    sent.current++;
    setBusy(true);
    try {
      const answer = await request<ChartAnswer>(method, path + to, body);
      setTrouble(null);
      answered(answer);
    } catch (err) {
      const code = codeOf(err);
      if (code === 'unavailable' || code === 'signed_out' || code === 'not_found') setTrouble(code);
      else if (err instanceof Refused && BEHIND.includes(code) && err.answer.chart) {
        setTrouble(null);
        chart.news(err.answer as unknown as ChartAnswer);
      } else if (code === 'cannot_start') return err as Refused;
      else setTrouble('refused');
    } finally {
      sending.current = false;
      setBusy(false);
    }
    return null;
  }
  const mine = () => ({ ...contentOf(chart.plan), revision: chart.saved.revision });

  usePolling(chart.running ? 5 : 30, async () => {
    if (sending.current || asking.current || paused) return;
    asking.current = true;
    // Nobody has to wait for this check. If something is sent meanwhile, the answer to that is newer than this one.
    const before = sent.current;
    try {
      const answer = await request<ChartAnswer>('GET', path);
      if (before !== sent.current) return;
      setTrouble(null);
      chart.news(answer);
    } catch (err) {
      if (before !== sent.current) return;
      const code = codeOf(err);
      setTrouble(code === 'signed_out' || code === 'not_found' ? code : 'unavailable');
    } finally {
      asking.current = false;
    }
  });

  return {
    trouble,
    busy,
    path,
    mine,
    send,
    save: () => send('PUT', '', mine(), chart.wasSaved),
    // Locking ends the turns. The seats students chose meanwhile are then in the answer.
    lock: () => send('POST', '/lock', mine(), chart.running ? chart.news : chart.wasSaved),
    unlock: () => send('POST', '/unlock', mine(), chart.wasSaved),
  };
}
export type Saving = ReturnType<typeof useSaving>;
