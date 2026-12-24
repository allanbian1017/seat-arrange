/* Which of the teacher's screens is open. "/" lists the charts, "/#id" is one chart, "/admin" the allowed list. */
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { ask as request, codeOf, type Me } from '../api.ts';
import { useWords } from '../language.tsx';
import { Admin } from './Admin.tsx';
import { useAsk } from './Ask.tsx';
import { Charts } from './Charts.tsx';
import { ChartPage } from './ChartScreen.tsx';
import { hasUnsaved } from './leaving.ts';

export function App() {
  const { T, t } = useWords();
  const ask = useAsk();
  const [me, setMe] = useState<Me | null>(null);
  const [failed, setFailed] = useState(false);
  const [id, setId] = useState(location.hash.slice(1));
  const shown = useRef(id);

  async function signIn() {
    setFailed(false);
    try {
      setMe(await request<Me>('GET', '/api/me'));
    } catch (err) {
      if (codeOf(err) === 'signed_out') location.reload(); // the server then shows the sign-in page
      else setFailed(true);
    }
  }
  // biome-ignore lint/correctness/useExhaustiveDependencies: once, when the page opens
  useEffect(() => { signIn(); }, []);

  const moved = useEffectEvent(async () => {
    const next = location.hash.slice(1);
    if (next === shown.current) return;
    if (hasUnsaved()) {
      history.replaceState(null, '', `/#${shown.current}`); // stay until the teacher has answered
      if (!await ask({ text: T.leaveAsk, yes: T.leave })) return;
      history.replaceState(null, '', next ? `/#${next}` : '/');
    }
    shown.current = next;
    setId(next);
  });
  useEffect(() => {
    const listen = () => { moved(); };
    window.addEventListener('hashchange', listen);
    return () => window.removeEventListener('hashchange', listen);
  }, []);

  if (failed) {
    return (
      <main className="page">
        <p role="alert">{T.unreachable}</p>
        <button type="button" onClick={signIn} {...t('tryAgain')} />
      </main>
    );
  }
  if (!me) return <main className="page"><p {...t('loading')} /></main>;
  if (location.pathname === '/admin') return <Admin me={me} />;
  return id ? <ChartPage key={id} id={id} /> : <Charts me={me} />;
}
