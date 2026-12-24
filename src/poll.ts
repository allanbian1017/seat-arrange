/* Pages ask the server for news, because the server cannot call them. */
import { useEffect, useEffectEvent } from 'react';

/** Runs `check` every so many seconds, and at once when the page comes back into view or online. */
export function usePolling(seconds: number, check: () => void) {
  const run = useEffectEvent(check);
  useEffect(() => {
    const timer = setInterval(() => run(), seconds * 1000);
    const seen = () => { if (document.visibilityState === 'visible') run(); };
    const online = () => run();
    document.addEventListener('visibilitychange', seen);
    window.addEventListener('focus', seen);
    window.addEventListener('online', online);
    return () => {
      clearInterval(timer);
      document.removeEventListener('visibilitychange', seen);
      window.removeEventListener('focus', seen);
      window.removeEventListener('online', online);
    };
  }, [seconds]);
}
