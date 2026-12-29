/* What stands in the way of saving, if anything. */
import { useWords } from '../language.tsx';
import type { Chart } from './useChart.ts';
import type { Trouble } from './useSaving.ts';

export function Banner({ chart, trouble }: { chart: Chart; trouble: Trouble | null }) {
  const { T, t } = useWords();
  const { newer } = chart;
  if (newer) {
    return (
      <div className="banner" id="banner" role="alert">
        <span>{chart.dirty ? T.newerCopy : T.changedMeanwhile}</span>
        <button type="button" id="show-newest" onClick={() => chart.news(newer, true)} {...t('showNewest')} />
      </div>
    );
  }
  if (!trouble) return null;
  const text = { unavailable: T.unreachable, signed_out: T.signedOut, not_found: T.chartGone, refused: T.notSaved }[trouble];
  return (
    <div className="banner" id="banner" role="alert">
      <span>{text}</span>
      {trouble === 'signed_out' && <a className="button" href="/sign-in" target="_blank" rel="noreferrer" {...t('signInNewTab')} />}
    </div>
  );
}
