/* The allowed list: which email addresses may sign in as a teacher. Only the admin sees it. */
import { type FormEvent, useEffect, useState } from 'react';
import { ask as request, codeOf, type Me, type Teacher } from '../api.ts';
import { useWords } from '../language.tsx';
import { toDate } from '../time.ts';
import { useAsk } from './Ask.tsx';
import { PageBar, useTrouble } from './PageBar.tsx';

export function Admin({ me }: { me: Me }) {
  const { T, t } = useWords();
  const ask = useAsk();
  const explain = useTrouble();
  const [teachers, setTeachers] = useState<Teacher[] | null>(null);
  const [email, setEmail] = useState('');
  const [trouble, setTrouble] = useState<string | null>(null);

  async function load(method: 'GET' | 'POST' | 'DELETE' = 'GET', address?: string) {
    try {
      const answer = await request<{ teachers: Teacher[] }>(method, '/api/teachers', address === undefined ? undefined : { email: address });
      setTeachers(answer.teachers);
      setTrouble(null);
      return true;
    } catch (err) {
      setTrouble(codeOf(err));
      return false;
    }
  }
  // biome-ignore lint/correctness/useExhaustiveDependencies: once, when the screen opens
  useEffect(() => { if (me.admin) load(); }, []);

  async function add(e: FormEvent) {
    e.preventDefault();
    if (await load('POST', email)) setEmail('');
  }
  async function remove(address: string) {
    if (await ask({ text: T.removeTeacherAsk(address), yes: T.removeTeacher })) load('DELETE', address);
  }

  const active = teachers?.filter((x) => !x.removedAt) ?? [];
  const removed = teachers?.filter((x) => x.removedAt) ?? [];
  return (
    <>
      <PageBar me={me} title="admin" />
      <main className="page">
        {!me.admin ? <p {...t('adminOnly')} /> : (
          <>
            <p className="note" {...t('adminHelp')} />
            <form className="line" onSubmit={add} noValidate>
              <label htmlFor="teacher-email" data-t="email">{T.email}</label>
              <input id="teacher-email" type="email" autoComplete="off" value={email} onChange={(e) => setEmail(e.target.value)} />
              <button type="submit" className="primary" disabled={!email.trim()} {...t('addTeacher')} />
            </form>
            {trouble && <p className="issue" role="alert">{explain(trouble)}</p>}
            {teachers && !active.length && <p {...t('noTeachers')} />}
            <ul className="cards" id="teachers">
              {active.map((x) => (
                <li key={x.email}>
                  <span>{x.email}</span>
                  <button type="button" className="quiet" aria-label={T.removeTeacherNamed(x.email)} onClick={() => remove(x.email)}>{T.removeTeacher}</button>
                </li>
              ))}
            </ul>
            {removed.length > 0 && (
              <>
                <h2 {...t('removedTeachers')} />
                <ul className="cards" id="removed-teachers">
                  {removed.map((x) => (
                    <li key={x.email}>
                      <span>{x.email}</span>
                      <span className="note">{T.deletedUntil(T.dateTime(toDate(x.deleteAt ?? 0)))}</span>
                      <button type="button" aria-label={T.addBackNamed(x.email)} onClick={() => load('POST', x.email)}>{T.addBack}</button>
                    </li>
                  ))}
                </ul>
              </>
            )}
          </>
        )}
      </main>
    </>
  );
}
