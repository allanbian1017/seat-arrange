/* The top of the screens that are not a chart. */
import { useEffect } from 'react';
import { ask as request, type Me } from '../api.ts';
import type { Label } from '../i18n.ts';
import { LanguageButton, useWords } from '../language.tsx';

export function PageBar({ me, title }: { me: Me; title: Label }) {
  const { T, t } = useWords();
  useEffect(() => { document.title = T[title]; }, [T, title]);
  async function signOut() {
    await request('POST', '/auth/sign-out').catch(() => { /* the page that opens next shows whether it worked */ });
    location.assign('/'); // which goes on to the sign-in page if nobody is signed in
  }
  return (
    <header className="bar">
      <h1 {...t(title)} />
      <div className="bar-actions">
        <LanguageButton />
        {location.pathname === '/admin' ? <a className="button quiet" href="/" {...t('myCharts')} />
          : me.admin && <a className="button quiet" id="admin" href="/admin" {...t('admin')} />}
        <button type="button" id="sign-out" title={me.email} onClick={signOut} {...t('signOut')} />
      </div>
    </header>
  );
}

/** What to say when the server refused something on these screens. */
export function useTrouble() {
  const { T } = useWords();
  return (code: string) => {
    if (code === 'signed_out') location.assign('/');
    return code === 'not_found' ? T.chartGone : code === 'bad_email' ? T.badEmail : code === 'is_admin' ? T.isAdmin : T.unreachable;
  };
}
