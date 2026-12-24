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
  const working = useRef(false);
  const path = `/api/charts/${chart.saved.id}`;

  /** Sends something about this chart. Returns the refusal, if it is one the caller has to explain. */
  async function send(method: 'PUT' | 'POST', to: string, body: unknown, answered: (answer: ChartAnswer) => void) {
    if (working.current) return null;
    working.current = true;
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
      working.current = false;
      setBusy(false);
    }
    return null;
  }
  const mine = () => ({ ...contentOf(chart.plan), revision: chart.saved.revision });

  usePolling(chart.running ? 5 : 30, async () => {
    if (working.current || paused) return;
    working.current = true;
    try {
      const answer = await request<ChartAnswer>('GET', path);
      setTrouble(null);
      chart.news(answer);
    } catch (err) {
      const code = codeOf(err);
      setTrouble(code === 'signed_out' || code === 'not_found' ? code : 'unavailable');
    } finally {
      working.current = false;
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
