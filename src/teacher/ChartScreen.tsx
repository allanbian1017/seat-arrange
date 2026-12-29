/* The seating chart screen: one class, its room and every tool. */
import { useEffect, useEffectEvent, useState } from 'react';
import { ask as request, codeOf, type SavedChart } from '../api.ts';
import { LanguageButton, useWords } from '../language.tsx';
import { useAsk } from './Ask.tsx';
import { Banner } from './Banner.tsx';
import { ListDialog } from './ListDialog.tsx';
import { useUnsaved } from './leaving.ts';
import { downloadPdf, printChart } from './output.ts';
import { Room } from './Room.tsx';
import { Roster } from './Roster.tsx';
import { AddDialog, DeleteDialog } from './StudentDialogs.tsx';
import { Foot, Tools } from './Tools.tsx';
import { useChart } from './useChart.ts';
import { useDrag } from './useDrag.ts';
import { useSaving } from './useSaving.ts';

/** Loads the chart before showing it. */
export function ChartPage({ id }: { id: string }) {
  const { T, t } = useWords();
  const [start, setStart] = useState<SavedChart | null>(null);
  const [trouble, setTrouble] = useState<string | null>(null);
  async function load() {
    setTrouble(null);
    try {
      setStart((await request<{ chart: SavedChart }>('GET', `/charts/${encodeURIComponent(id)}`)).chart);
    } catch (err) {
      if (codeOf(err) === 'signed_out') location.replace('/sign-in');
      setTrouble(codeOf(err));
    }
  }
  // biome-ignore lint/correctness/useExhaustiveDependencies: once, when the chart opens
  useEffect(() => { load(); }, []);
  if (start) return <ChartScreen start={start} />;
  return (
    <main className="page">
      {!trouble ? <p {...t('loading')} /> : <p role="alert">{trouble === 'not_found' ? T.chartGone : T.unreachable}</p>}
      {trouble && trouble !== 'not_found' && <button type="button" onClick={load} {...t('tryAgain')} />}
      {trouble && <a href="/#" {...t('myCharts')} />}
    </main>
  );
}

type Window = { list: File | null } | 'add' | 'delete';

function ChartScreen({ start }: { start: SavedChart }) {
  const { T, t } = useWords();
  const ask = useAsk();
  const chart = useChart(start);
  const { plan, frozen, dirty } = chart;
  const [open, setOpen] = useState<Window | null>(null);
  const [busy, setBusy] = useState(false);
  const saving = useSaving(chart, open !== null);
  useDrag(chart);
  useUnsaved(dirty);
  useEffect(() => { document.title = T.pageTitle(plan.title.trim()); }, [T, plan.title]);

  const canSave = dirty && !chart.newer && !saving.busy;
  const keyDown = useEffectEvent((e: globalThis.KeyboardEvent) => {
    if (document.querySelector('dialog[open]')) return;
    if (e.key === 'Escape' && chart.picked) chart.pick(null);
    if (!(e.metaKey || e.ctrlKey) || e.altKey) return;
    const typing = e.target instanceof Element && e.target.closest('input, textarea');
    if (e.key.toLowerCase() === 'z' && !typing) {
      e.preventDefault();
      if (e.shiftKey) chart.redo(); else chart.undo();
    }
    if (e.key.toLowerCase() === 's') {
      e.preventDefault();
      if (canSave) saving.save();
    }
  });
  // A file dropped anywhere opens the class list window. It must never replace the page.
  const dropFile = useEffectEvent((e: DragEvent) => {
    if (e.defaultPrevented) return;
    e.preventDefault();
    const file = e.dataTransfer?.files[0];
    if (file && !frozen && !document.querySelector('dialog[open]')) setOpen({ list: file });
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
  async function unlock() {
    if (await ask({ text: T.unlockAsk, yes: T.unlockAll })) saving.unlock();
  }

  const cannotOutput = busy || !plan.students.length;
  const close = () => setOpen(null);
  return (
    <>
      <header className="bar">
        <a className="button quiet" id="my-charts" href="/#" {...t('myCharts')} />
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
          <button type="button" id="pdf" disabled={cannotOutput} onClick={() => output(() => downloadPdf(plan, T))} {...t('downloadPdf')} />
          <button type="button" id="save" className="primary" disabled={!canSave} onClick={saving.save} {...t('save')} />
          <span id="saving" className="note" role="status">{dirty ? T.unsaved : T.allSaved}</span>
        </div>
      </header>
      <Banner chart={chart} trouble={saving.trouble} />
      <main>
        <Roster chart={chart} onEdit={() => setOpen({ list: null })} onAdd={() => setOpen('add')} onDelete={() => setOpen('delete')} />
        <section className="room" aria-label={T.classroom}>
          <Tools chart={chart}>
            {frozen ? <button type="button" id="unlock-all" disabled={saving.busy} onClick={unlock} {...t('unlockAll')} />
              : <button type="button" id="lock-all" disabled={saving.busy || !!chart.newer} onClick={saving.lock} {...t('lockAll')} />}
          </Tools>
          <Room chart={chart} />
          <Foot chart={chart} />
        </section>
      </main>
      {open === 'add' && <AddDialog chart={chart} onClose={close} />}
      {open === 'delete' && <DeleteDialog chart={chart} onClose={close} />}
      {open && typeof open === 'object' && (
        <ListDialog
          students={plan.students} file={open.list ?? undefined} onClose={close}
          onSave={async (students) => {
            const { length } = plan.students;
            const seated = plan.seats.filter(Boolean).length;
            if (students.length || await ask({ text: T.clearListAsk(length, seated), yes: T.clearList })) chart.adopt(students);
          }}
        />
      )}
    </>
  );
}
