/* Where the teacher's pages send anyone who is not signed in. It is the only page that contacts Google.
 * The server decides who may in; see server/usecase/access.go. */
import { type FormEvent, useEffect, useRef, useState } from 'react';
import { ask as request, codeOf } from '../api.ts';
import { LanguageButton, useWords } from '../language.tsx';

/** The parts of Google's sign-in script used here. */
interface GoogleSignIn {
  accounts: { id: {
    initialize(options: { client_id: string; callback(answer: { credential: string }): void }): void;
    renderButton(place: HTMLElement, options: { theme: 'outline'; size: 'large'; text: 'signin_with'; locale: string }): void;
  } };
}
declare global {
  interface Window { google?: GoogleSignIn }
}

type Result = 'denied' | 'failed';

/** Proves to the server who this is, and opens the charts. */
async function enter(path: string, proof: { credential: string } | { email: string }, onResult: (result: Result) => void) {
  try {
    await request('POST', path, proof);
    location.replace('/');
  } catch (err) { onResult(codeOf(err) === 'not_allowed' ? 'denied' : 'failed'); }
}

/** Google opens a window of its own, then gives this page a token. */
function GoogleButton({ clientId, onResult }: { clientId: string; onResult: (result: Result) => void }) {
  const { T, language } = useWords();
  const place = useRef<HTMLDivElement>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    const draw = () => {
      if (!window.google || !place.current) return;
      window.google.accounts.id.initialize({
        client_id: clientId, callback: ({ credential }) => { enter('/auth/google', { credential }, onResult); },
      });
      window.google.accounts.id.renderButton(place.current, {
        theme: 'outline', size: 'large', text: 'signin_with', locale: language === 'en' ? 'en' : 'zh_TW',
      });
    };
    if (window.google) return draw();
    const script = Object.assign(document.createElement('script'), { src: 'https://accounts.google.com/gsi/client', async: true });
    script.onload = draw;
    script.onerror = () => setFailed(true);
    document.head.append(script);
    return () => script.remove();
  }, [clientId, language, onResult]);
  return <>{failed && <p className="issue" role="alert">{T.noGoogle}</p>}<div ref={place} /></>;
}

/** Only on a developer's own computer, where the server allows it. */
function LocalSignIn({ onResult }: { onResult: (result: Result) => void }) {
  const { T, t } = useWords();
  const [email, setEmail] = useState('');
  function submit(e: FormEvent) {
    e.preventDefault();
    enter('/dev/sign-in', { email }, onResult);
  }
  return (
    <form className="line" onSubmit={submit}>
      <label htmlFor="email" data-t="email">{T.email}</label>
      <input id="email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
      <button type="submit" className="primary" {...t('signIn')} />
    </form>
  );
}

export function SignIn() {
  const { T, t } = useWords();
  const [config, setConfig] = useState<{ clientId: string; dev: boolean } | null>(null);
  const [offline, setOffline] = useState(false);
  const [result, setResult] = useState<Result | null>(null);
  useEffect(() => { document.title = T.signInTitle; }, [T]);
  useEffect(() => {
    request<{ clientId: string; dev: boolean }>('GET', '/auth/config').then(setConfig, () => setOffline(true));
  }, []);
  return (
    <>
      <header className="bar"><h1 {...t('signInTitle')} /><div className="bar-actions"><LanguageButton /></div></header>
      <main className="page">
        <p {...t('signInHelp')} />
        {result === 'denied' && <p className="issue" role="alert">{T.signInDenied}</p>}
        {result === 'failed' && <p className="issue" role="alert">{T.signInFailed}</p>}
        {offline && <p className="issue" role="alert">{T.unreachable}</p>}
        {config?.clientId && <GoogleButton clientId={config.clientId} onResult={setResult} />}
        {config?.dev && <LocalSignIn onResult={setResult} />}
      </main>
    </>
  );
}
