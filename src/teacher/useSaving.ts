/* Keeps the chart on this page and the one on the server together. Nothing is saved until the teacher says so,
 * and a copy that is not the newest can never replace it. */
import { useLayoutEffect, useRef, useState } from 'react';
import { ask as request, type ChartAnswer, codeOf, contentOf, Refused } from '../api.ts';
import { usePolling } from '../poll.ts';
import type { Chart } from './useChart.ts';

export type Trouble = 'unavailable' | 'signed_out' | 'not_found' | 'refused';

/** `paused`: a window is open that works with the chart as it is now, so do not replace it. */
export function useSaving(chart: Chart, paused: boolean) {
  const [trouble, setTrouble] = useState<Trouble | null>(null);
  const [doing, setDoing] = useState<string | null>(null); // where the request on its way goes
  const sending = useRef(false);
  const asking = useRef(false);
  const sent = useRef(0); // goes up with every change that is sent
  const waits = useRef(paused); // for an answer that comes after the window was opened
  useLayoutEffect(() => { waits.current = paused; });
  const path = `/charts/${chart.saved.id}`;

  /** Sends something about this chart. Returns the refusal, if it is one the caller has to explain. */
  async function send(method: 'PUT' | 'POST', to: string, body: unknown, answered: (answer: ChartAnswer) => void) {
    if (sending.current) return null;
    sending.current = true;
    sent.current++;
    setDoing(to);
    try {
      const answer = await request<ChartAnswer>(method, path + to, body);
      setTrouble(null);
      answered(answer);
    } catch (err) {
      const code = codeOf(err);
      if (code === 'unavailable' || code === 'signed_out' || code === 'not_found') setTrouble(code);
      else if (err instanceof Refused && code === 'turns_ended') { // their time ran out, and nothing else has changed
        setTrouble(null);
        chart.news(err.answer as unknown as ChartAnswer);
      } else if (err instanceof Refused && err.answer.chart) { // this page was behind, and the newest chart came along
        setTrouble(null);
        chart.wasBehind(err.answer as unknown as ChartAnswer);
      } else if (code === 'cannot_start' || code === 'too_far') return err as Refused;
      else setTrouble('refused');
    } finally {
      sending.current = false;
      setDoing(null);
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
      if (before !== sent.current || waits.current) return;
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
    busy: doing !== null,
    /** The answer to starting the turns replaces the whole chart, so nothing may be edited until it has come. */
    starting: doing === '/turns',
    path,
    mine,
    send,
    save: () => send('PUT', '', mine(), chart.wasSaved),
    lock: () => send('POST', '/lock', mine(), chart.running ? chart.news : chart.wasSaved),
    unlock: () => send('POST', '/unlock', mine(), chart.wasSaved),
  };
}
export type Saving = ReturnType<typeof useSaving>;
