/* Which language the page is in. Traditional Chinese unless this browser chose English before. */
import { createContext, type ReactNode, useContext, useEffect, useState } from 'react';
import * as Text from './i18n.ts';
import type { Label, Language, Words } from './i18n.ts';

const STORE = 'seat-arrange/language';

function saved(): Language {
  try {
    const name = localStorage.getItem(STORE);
    if (name && Object.hasOwn(Text.languages, name)) return name as Language;
  } catch { /* storage is blocked; stay with the default */ }
  return Text.DEFAULT;
}

interface Wording {
  T: Words;
  /** Fixed wording for an element: <button {...t('undo')} />. The key stays on it for the tests. */
  t: (key: Label) => { 'data-t': Label; children: string };
  language: Language;
  switchLanguage: () => void;
}
const Context = createContext<Wording | null>(null);

export function LanguageProvider({ children }: { children: ReactNode }) {
  const [language, setLanguage] = useState(saved);
  const T = Text.languages[language];
  useEffect(() => { document.documentElement.lang = language; }, [language]);
  const switchLanguage = () => {
    const next = language === 'en' ? 'zh-Hant' : 'en';
    setLanguage(next);
    try { localStorage.setItem(STORE, next); } catch { /* lasts until the page closes */ }
  };
  const t = (key: Label) => ({ 'data-t': key, children: T[key] });
  return <Context value={{ T, t, language, switchLanguage }}>{children}</Context>;
}

export function useWords(): Wording {
  const wording = useContext(Context);
  if (!wording) throw new Error('useWords needs a LanguageProvider');
  return wording;
}

export function LanguageButton() {
  const { T, language, switchLanguage } = useWords();
  return (
    <button type="button" id="language" className="quiet" lang={language === 'en' ? 'zh-Hant' : 'en'} onClick={switchLanguage}>
      {T.otherLanguage}
    </button>
  );
}
