/* The seating chart screen: one class, its room and every tool. */
import { useEffect, useEffectEvent, useState } from 'react';
import * as Core from '../core.ts';
import type { Plan } from '../core.ts';
import { LanguageButton, useWords } from '../language.tsx';
import { ListDialog } from './ListDialog.tsx';
import { downloadPdf, printChart } from './output.ts';
import { Room } from './Room.tsx';
import { Roster } from './Roster.tsx';
import { Foot, Tools } from './Tools.tsx';
import { useChart } from './useChart.ts';
import { useDrag } from './useDrag.ts';

const STORE = 'seat-arrange/v1';

function load(): Plan {
  try { return Core.restore(JSON.parse(localStorage.getItem(STORE) ?? 'null')) ?? Core.newPlan(); } catch { return Core.newPlan(); }
}

export function ChartScreen() {
  const { T, t } = useWords();
  const chart = useChart(load);
  const { plan } = chart;
  const [saveFailed, setSaveFailed] = useState(false);
  const [list, setList] = useState<{ file?: File | undefined } | null>(null);
  const [busy, setBusy] = useState(false);
  useDrag(chart);

  useEffect(() => {
    try { localStorage.setItem(STORE, JSON.stringify(Core.toSave(plan))); setSaveFailed(false); } catch { setSaveFailed(true); }
  }, [plan]);
  useEffect(() => { document.title = T.pageTitle(plan.title.trim()); }, [T, plan.title]);

  const keyDown = useEffectEvent((e: globalThis.KeyboardEvent) => {
    if (list) return;
    if (e.key === 'Escape' && chart.picked) chart.pick(null);
    const typing = e.target instanceof Element && e.target.closest('input, textarea');
    if ((e.metaKey || e.ctrlKey) && !e.altKey && e.key.toLowerCase() === 'z' && !typing) {
      e.preventDefault();
      if (e.shiftKey) chart.redo(); else chart.undo();
    }
  });
  // A file dropped anywhere opens the class list window. It must never replace the page.
  const dropFile = useEffectEvent((e: DragEvent) => {
    if (e.defaultPrevented) return;
    e.preventDefault();
    const file = e.dataTransfer?.files[0];
    if (file) setList({ file });
  });
  useEffect(() => {
    const stop = new AbortController();
    const { signal } = stop;
    document.addEventListener('keydown', (e) => keyDown(e), { signal });
    document.addEventListener('dragover', (e) => e.preventDefault(), { signal });
    document.addEventListener('drop', (e) => dropFile(e), { signal });
    return () => stop.abort();
  }, []);

  async function output(work: () => void | Promise<void>) {
    setBusy(true);
    try {
      await work();
    } catch (err) {
      console.error(err);
      chart.say((words) => words.outputFailed);
    }
    setBusy(false);
  }

  const cannotOutput = busy || !plan.students.length;
  return (
    <>
      <header className="bar">
        <h1 className="title">
          <input
            id="title" aria-label={T.className} placeholder={T.className} maxLength={80} autoComplete="off" spellCheck={false}
            value={plan.title} onChange={(e) => chart.tweak({ title: e.target.value })}
            onKeyDown={(e) => { if (e.key === 'Enter') e.currentTarget.blur(); }}
          />
        </h1>
        <div className="bar-actions">
          <LanguageButton />
          <button type="button" id="undo" className="quiet" disabled={!chart.canUndo} onClick={chart.undo} {...t('undo')} />
          <button type="button" id="redo" className="quiet" disabled={!chart.canRedo} onClick={chart.redo} {...t('redo')} />
          <button type="button" id="print" disabled={cannotOutput} onClick={() => output(() => printChart(plan, T))} {...t('print')} />
          <button type="button" id="pdf" className="primary" disabled={cannotOutput} onClick={() => output(() => downloadPdf(plan, T))} {...t('downloadPdf')} />
        </div>
      </header>
      <main>
        <Roster chart={chart} onEdit={() => setList({})} />
        <section className="room" aria-label={T.classroom}>
          <Tools chart={chart} />
          <Room chart={chart} />
          <Foot chart={chart} problem={saveFailed ? T.saveFailed : undefined} />
        </section>
      </main>
      {list && <ListDialog students={plan.students} file={list.file} onSave={chart.adopt} onClose={() => setList(null)} />}
    </>
  );
}
