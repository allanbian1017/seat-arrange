/* The teacher's charts: open, make, delete and restore. */
import { useEffect, useState } from 'react';
import { ask as request, type ChartSummary, codeOf, type Me, type SavedChart } from '../api.ts';
import * as Core from '../core.ts';
import { useWords } from '../language.tsx';
import { toDate } from '../time.ts';
import { useAsk } from './Ask.tsx';
import { PageBar, useTrouble } from './PageBar.tsx';

export function Charts({ me }: { me: Me }) {
  const { T, t } = useWords();
  const ask = useAsk();
  const explain = useTrouble();
  const [charts, setCharts] = useState<ChartSummary[] | null>(null);
  const [trouble, setTrouble] = useState<string | null>(null);

  async function load(method: 'GET' | 'POST' | 'DELETE' = 'GET', path = '/charts') {
    try {
      setCharts((await request<{ charts: ChartSummary[] }>(method, path)).charts);
      setTrouble(null);
    } catch (err) { setTrouble(codeOf(err)); }
  }
  // biome-ignore lint/correctness/useExhaustiveDependencies: once, when the screen opens
  useEffect(() => { load(); }, []);

  async function create() {
    try {
      const { chart } = await request<{ chart: SavedChart }>('POST', '/charts', Core.newPlan());
      location.hash = chart.id;
    } catch (err) { setTrouble(codeOf(err)); }
  }
  const nameOf = (chart: ChartSummary) => chart.title.trim() || T.untitled;
  async function remove(chart: ChartSummary) {
    if (await ask({ text: T.deleteChartAsk(nameOf(chart)), yes: T.deleteChart })) load('DELETE', `/charts/${chart.id}`);
  }

  const kept = charts?.filter((c) => !c.deletedAt) ?? [];
  const deleted = charts?.filter((c) => c.deletedAt) ?? [];
  return (
    <>
      <PageBar me={me} title="myCharts" />
      <main className="page">
        {trouble && <p className="issue" role="alert">{explain(trouble)}</p>}
        <button type="button" id="new-chart" className="primary" onClick={create} {...t('newChart')} />
        {!charts && !trouble && <p {...t('loading')} />}
        {charts && !kept.length && <p {...t('noCharts')} />}
        <ul className="cards" id="charts">
          {kept.map((c) => (
            <li key={c.id}>
              <a href={`/#${c.id}`}>{nameOf(c)}</a>
              <span className="note">{T.savedAt(T.dateTime(toDate(c.updatedAt)))}</span>
              <button type="button" className="quiet" aria-label={T.deleteChartNamed(nameOf(c))} onClick={() => remove(c)}>{T.deleteChart}</button>
            </li>
          ))}
        </ul>
        {/* Closed until the teacher opens it, so that nothing is restored by mistake. */}
        {deleted.length > 0 && (
          <details className="put-away">
            <summary {...t('deletedCharts')} />
            <ul className="cards" id="deleted">
              {deleted.map((c) => (
                <li key={c.id}>
                  <span>{nameOf(c)}</span>
                  <span className="note">{T.deletedOn(T.dateTime(toDate(c.deletedAt ?? 0)))}</span>
                  <button type="button" aria-label={T.restoreChartNamed(nameOf(c))} onClick={() => load('POST', `/charts/${c.id}/restore`)}>{T.restoreChart}</button>
                </li>
              ))}
            </ul>
          </details>
        )}
      </main>
    </>
  );
}
