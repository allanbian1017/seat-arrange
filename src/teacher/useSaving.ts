/* Keeps the chart on this page and the one on the server together. Nothing is saved until the teacher says so,
 * and a copy that is not the newest can never replace it. */
import { useRef, useState } from 'react';
import { ask as request, codeOf, contentOf, Refused, type SavedChart } from '../api.ts';
import { usePolling } from '../poll.ts';
import type { Chart } from './useChart.ts';

export type Trouble = 'unavailable' | 'signed_out' | 'not_found' | 'refused';

/** `paused`: a window is open that works with the chart as it is now, so do not replace it. */
export function useSaving(chart: Chart, paused: boolean) {
  const [trouble, setTrouble] = useState<Trouble | null>(null);
  const [busy, setBusy] = useState(false);
  const working = useRef(false);
  const path = `/api/charts/${chart.saved.id}`;

  function explain(err: unknown) {
    const code = codeOf(err);
    setTrouble(code === 'unavailable' || code === 'signed_out' || code === 'not_found' ? code : 'refused');
  }

  async function send(method: 'PUT' | 'POST', to: string, answered: (saved: SavedChart) => void) {
    if (working.current) return;
    working.current = true;
    setBusy(true);
    try {
      const answer = await request<{ chart: SavedChart }>(method, path + to, { ...contentOf(chart.plan), revision: chart.saved.revision });
      setTrouble(null);
      answered(answer.chart);
    } catch (err) {
      if (err instanceof Refused && err.code === 'stale') {
        setTrouble(null);
        chart.newest(err.answer.chart as SavedChart);
      } else explain(err);
    } finally {
      working.current = false;
      setBusy(false);
    }
  }

  usePolling(30, async () => {
    if (working.current || paused) return;
    working.current = true;
    try {
      const answer = await request<{ chart: SavedChart }>('GET', path);
      setTrouble(null);
      if (answer.chart.revision > chart.saved.revision) chart.newest(answer.chart);
    } catch (err) {
      explain(err);
    } finally {
      working.current = false;
    }
  });

  return {
    trouble,
    busy,
    save: () => send('PUT', '', chart.wasSaved),
    lock: () => send('POST', '/lock', chart.wasSaved),
    unlock: () => send('POST', '/unlock', chart.wasSaved),
  };
}
