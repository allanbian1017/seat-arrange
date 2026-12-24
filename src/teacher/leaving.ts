/* Unsaved changes are lost when the teacher leaves the chart, so moving to another page asks first. */
import { useEffect } from 'react';

let unsaved = false;
export const hasUnsaved = () => unsaved;

/** While `dirty`, closing or reloading the page brings the browser's own warning. App.tsx covers the rest. */
export function useUnsaved(dirty: boolean) {
  useEffect(() => {
    unsaved = dirty;
    if (!dirty) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener('beforeunload', warn);
    return () => { unsaved = false; window.removeEventListener('beforeunload', warn); };
  }, [dirty]);
}
