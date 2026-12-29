/* Asks the teacher before something that is hard to take back. */
import { createContext, type ReactNode, useContext, useEffect, useRef, useState } from 'react';
import { useWords } from '../language.tsx';

export interface Question { text: string; yes: string }
type Ask = (question: Question) => Promise<boolean>;
const Context = createContext<Ask | null>(null);

function QuestionDialog({ text, yes, onAnswer }: Question & { onAnswer: (yes: boolean) => void }) {
  const { t } = useWords();
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => dialog.current?.showModal(), []);
  return (
    <dialog id="ask" ref={dialog} aria-labelledby="ask-text" onClose={(e) => onAnswer(e.currentTarget.returnValue === 'yes')}>
      <form method="dialog" className="dialog-form">
        <div id="ask-text" className="ask-text">{text}</div>
        <div className="dialog-actions">
          <button type="submit" value="no" id="ask-no" {...t('cancel')} />
          <button type="submit" value="yes" id="ask-yes" className="primary">{yes}</button>
        </div>
      </form>
    </dialog>
  );
}

export function AskProvider({ children }: { children: ReactNode }) {
  const [open, setOpen] = useState<(Question & { answer: (yes: boolean) => void }) | null>(null);
  const ask: Ask = (question) => new Promise((answer) => { setOpen({ ...question, answer }); });
  return (
    <Context value={ask}>
      {children}
      {open && <QuestionDialog text={open.text} yes={open.yes} onAnswer={(yes) => { setOpen(null); open.answer(yes); }} />}
    </Context>
  );
}

export function useAsk(): Ask {
  const ask = useContext(Context);
  if (!ask) throw new Error('useAsk needs an AskProvider');
  return ask;
}
