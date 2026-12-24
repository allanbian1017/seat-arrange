/* The window for importing or editing a class list. */
import { type DragEvent, useEffect, useRef, useState } from 'react';
import * as Core from '../core.ts';
import type { ClassList, Entry, Issue } from '../core.ts';
import type { Words } from '../i18n.ts';
import { useWords } from '../language.tsx';
import { readFile } from './readFile.ts';

type Problem = 'unreadable' | 'noNames';

const issueText = (T: Words, issue: Issue) =>
  (issue[0] === 'shared' ? T.issues.shared(issue[1], issue[2]) : T.issues[issue[0]](issue[1]));

interface Props {
  students: Entry[];
  /** A file that was dropped on the page to open this window. */
  file?: File | undefined;
  onSave: (students: Entry[]) => void;
  onClose: () => void;
}

export function ListDialog({ students, file, onSave, onClose }: Props) {
  const { T, t } = useWords();
  const dialog = useRef<HTMLDialogElement>(null);
  const box = useRef<HTMLTextAreaElement>(null);
  const chooser = useRef<HTMLInputElement>(null);
  const turn = useRef(0); // goes up whenever something newer is chosen or typed
  const [text, setText] = useState(() => Core.studentsToText(students));
  const [parsed, setParsed] = useState<ClassList>(() => Core.parseText(text));
  const [problem, setProblem] = useState<Problem | null>(null);
  const [fileName, setFileName] = useState('');
  const [dropping, setDropping] = useState(false);

  function report(result: ClassList, wrong: Problem | null = null) {
    setParsed(result);
    setProblem(wrong);
  }
  function type(next: string) {
    turn.current++;
    setText(next);
    report(Core.parseText(next));
  }
  async function open(chosen: File) {
    const mine = ++turn.current;
    setFileName(chosen.name);
    try {
      const result = await readFile(chosen);
      if (mine !== turn.current) return;
      if (!result.students.length) return report(result, 'noNames');
      setText(Core.studentsToText(result.students));
      if (box.current) box.current.scrollTop = 0;
      report(result);
    } catch (err) {
      console.error(err);
      if (mine === turn.current) report({ students: [], issues: [] }, 'unreadable');
    }
  }

  // biome-ignore lint/correctness/useExhaustiveDependencies: only when the window opens
  useEffect(() => {
    dialog.current?.showModal();
    if (file) open(file);
  }, []);

  function drop(e: DragEvent) {
    e.preventDefault();
    setDropping(false);
    const dropped = e.dataTransfer.files[0];
    const words = e.dataTransfer.getData('text');
    if (dropped) open(dropped);
    else if (words) type(words);
  }

  const emptied = !parsed.students.length && !text.trim() && students.length > 0;
  // An empty box is only worth saving when it clears an existing list.
  const tooLong = parsed.students.some((s) => s.no.length > Core.MAX_TEXT || s.name.length > Core.MAX_TEXT);
  const tooMany = parsed.students.length > Core.MAX_STUDENTS;
  const canSave = !problem && !tooLong && !tooMany && (parsed.students.length > 0 || emptied);

  return (
    <dialog
      id="list-dialog" ref={dialog} aria-labelledby="list-title" className={dropping ? 'drop' : undefined} onClose={onClose}
      onDragOver={(e) => { e.preventDefault(); setDropping(true); }}
      onDragLeave={(e) => { if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setDropping(false); }}
      onDrop={drop}
    >
      <form
        method="dialog" className="dialog-form" id="list-form"
        onSubmit={(e) => { if (canSave) onSave(parsed.students); else e.preventDefault(); }}
      >
        <h2 id="list-title" {...t('classList')} />
        <p {...t('listHelp')} />
        <div className="file-row">
          <button type="button" id="choose-file" onClick={() => chooser.current?.click()} {...t('chooseFile')} />
          <span id="file-name">{fileName || T.dropHere}</span>
          <input
            type="file" id="file" ref={chooser} accept=".xlsx,.xls,.csv,.tsv,.txt" hidden
            onChange={(e) => {
              const chosen = e.target.files?.[0];
              if (chosen) open(chosen);
              e.target.value = '';
            }}
          />
        </div>
        <textarea
          id="list-text" ref={box} aria-label={T.listBox} rows={14} spellCheck={false} placeholder={T.listExample}
          value={text} onChange={(e) => type(e.target.value)}
        />
        <div id="list-report" role="status">
          {problem ? <div className="issue">{T[problem]}</div>
            : parsed.students.length > 0 && <div>{T.found(parsed.students.length)}</div>}
          {tooMany && <div className="issue">{T.listTooLong(parsed.students.length, Core.MAX_STUDENTS)}</div>}
          {tooLong && <div className="issue">{T.textTooLong(Core.MAX_TEXT)}</div>}
          {parsed.issues.map((issue) => <div className="issue" key={issue[0]}>{issueText(T, issue)}</div>)}
        </div>
        <div className="dialog-actions">
          <button type="button" id="list-cancel" onClick={() => dialog.current?.close()} {...t('cancel')} />
          <button type="submit" id="list-save" className="primary" disabled={!canSave}>{emptied ? T.removeAll : T.saveList}</button>
        </div>
      </form>
    </dialog>
  );
}
