/* Adding one student to the class list, and deleting some or all of them. */
import { type FormEvent, type ReactNode, useEffect, useRef, useState } from 'react';
import * as Core from '../core.ts';
import type { Label } from '../i18n.ts';
import { useWords } from '../language.tsx';
import { useAsk } from './Ask.tsx';
import { type Chart, label } from './useChart.ts';

interface DialogProps { id: string; title: Label; onSubmit: (e: FormEvent) => void; onClose: () => void; children: ReactNode }

function Dialog({ id, title, onSubmit, onClose, children }: DialogProps) {
  const { t } = useWords();
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => dialog.current?.showModal(), []);
  return (
    <dialog id={id} ref={dialog} aria-labelledby={`${id}-title`} onClose={onClose}>
      <form method="dialog" className="dialog-form" onSubmit={onSubmit}>
        <h2 id={`${id}-title`} {...t(title)} />
        {children}
      </form>
    </dialog>
  );
}

export function AddDialog({ chart, onClose }: { chart: Chart; onClose: () => void }) {
  const { T, t } = useWords();
  const [no, setNo] = useState('');
  const [name, setName] = useState('');
  const entry = { no: Core.cleanText(no), name: Core.cleanText(name) };
  const there = entry.name ? Core.alreadyThere(chart.plan, entry) : null;
  const full = chart.plan.students.length >= Core.MAX_STUDENTS;
  const canAdd = entry.name !== '' && there !== 'student' && !full;
  return (
    <Dialog
      id="add-dialog" title="addStudent" onClose={onClose}
      onSubmit={(e) => { if (canAdd) chart.add(entry); else e.preventDefault(); }}
    >
      <div className="field"><label htmlFor="new-no" data-t="studentNo">{T.studentNo}</label><input id="new-no" maxLength={Core.MAX_TEXT} autoComplete="off" value={no} onChange={(e) => setNo(e.target.value)} /></div>
      <div className="field"><label htmlFor="new-name" data-t="studentName">{T.studentName}</label><input id="new-name" maxLength={Core.MAX_TEXT} autoComplete="off" value={name} onChange={(e) => setName(e.target.value)} /></div>
      <div className="report" role="status">
        {there && <div className="issue">{there === 'student' ? T.sameStudent : T.sameNumber}</div>}
        {full && <div className="issue">{T.listTooLong(chart.plan.students.length + 1, Core.MAX_STUDENTS)}</div>}
      </div>
      <div className="dialog-actions">
        <button type="button" onClick={(e) => e.currentTarget.closest('dialog')?.close()} {...t('cancel')} />
        <button type="submit" id="add-save" className="primary" disabled={!canAdd} {...t('add')} />
      </div>
    </Dialog>
  );
}

export function DeleteDialog({ chart, onClose }: { chart: Chart; onClose: () => void }) {
  const { T, t } = useWords();
  const ask = useAsk();
  const { students, seats } = chart.plan;
  const [chosen, setChosen] = useState<ReadonlySet<string>>(new Set());
  const toggle = (id: string) => setChosen((old) => {
    const next = new Set(old);
    if (!next.delete(id)) next.add(id);
    return next;
  });
  async function clear() {
    if (await ask({ text: T.clearListAsk(students.length, seats.filter(Boolean).length), yes: T.clearList })) {
      onClose();
      chart.remove(new Set(students.map((s) => s.id)));
    }
  }
  return (
    <Dialog id="delete-dialog" title="deleteStudents" onClose={onClose} onSubmit={() => { if (chosen.size) chart.remove(new Set(chosen)); }}>
      <p {...t('deleteHelp')} />
      <ul className="ticks">
        {students.slice().sort(Core.byNumber).map((s) => (
          <li key={s.id}><label><input type="checkbox" checked={chosen.has(s.id)} onChange={() => toggle(s.id)} /> {label(s)}</label></li>
        ))}
      </ul>
      <div className="dialog-actions">
        <button type="button" id="clear-list" onClick={clear} {...t('clearList')} />
        <span className="gap" />
        <button type="button" onClick={(e) => e.currentTarget.closest('dialog')?.close()} {...t('cancel')} />
        <button type="submit" id="delete-save" className="primary" disabled={!chosen.size}>{T.deleteChosen(chosen.size)}</button>
      </div>
    </Dialog>
  );
}
