/* What the teacher's address shows to anyone who is not signed in. It is the only page that contacts Google.
 * The server decides who may in; see server/auth.go. */
import { type FormEvent, useEffect, useRef, useState } from 'react';
import { ask as request, codeOf } from '../api.ts';
import { LanguageButton, useWords } from '../language.tsx';

/** The parts of Google's sign-in script used here. */
interface GoogleSignIn {
  accounts: { id: {
    initialize(options: { client_id: string; ux_mode: 'redirect'; login_uri: string }): void;
    renderButton(place: HTMLElement, options: { theme: 'outline'; size: 'large'; text: 'signin_with'; locale: string }): void;
  } };
}
declare global {
  interface Window { google?: GoogleSignIn }
}

function GoogleButton({ clientId }: { clientId: string }) {
  const { T, language } = useWords();
  const place = useRef<HTMLDivElement>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    const draw = () => {
      if (!window.google || !place.current) return;
      window.google.accounts.id.initialize({ client_id: clientId, ux_mode: 'redirect', login_uri: `${location.origin}/auth/google` });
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
  }, [clientId, language]);
  return <>{failed && <p className="issue" role="alert">{T.noGoogle}</p>}<div ref={place} /></>;
}

/** Only on a developer's own computer, where the server allows it. */
function LocalSignIn({ onResult }: { onResult: (result: 'denied' | 'failed') => void }) {
  const { T, t } = useWords();
  const [email, setEmail] = useState('');
  async function submit(e: FormEvent) {
    e.preventDefault();
    try {
      await request('POST', '/dev/sign-in', { email });
      location.assign(location.pathname);
    } catch (err) { onResult(codeOf(err) === 'not_allowed' ? 'denied' : 'failed'); }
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
  const [result, setResult] = useState(() => new URLSearchParams(location.search).get('signin'));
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
        {config?.clientId && <GoogleButton clientId={config.clientId} />}
        {config?.dev && <LocalSignIn onResult={setResult} />}
      </main>
    </>
  );
}
