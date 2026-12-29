/* Dragging a student to a seat, or back to the list.
 * It uses pointer events so it works the same with mouse, pen and touch. While a drag is under way it
 * changes the page directly, not through React, so following the pointer never redraws the chart. */
import { useEffect, useEffectEvent } from 'react';
import { type Chart, label } from './useChart.ts';

interface Point { x: number; y: number }
interface Drag {
  id: string;
  source: HTMLElement | null;
  pointer: number;
  start: Point;
  at: Point;
  ghost: HTMLElement | null; // null until the pointer has moved far enough to count as a drag
  over: HTMLElement | null;
}

const closest = (e: Event, selector: string) =>
  (e.target instanceof Element ? e.target.closest<HTMLElement>(selector) : null);

export function useDrag(chart: Chart) {
  const person = useEffectEvent((id: string) => (chart.frozen ? undefined : chart.person(id)));
  const lifted = useEffectEvent(() => { if (chart.picked) chart.pick(null); });
  const dropped = useEffectEvent((id: string, over: HTMLElement) => {
    if (over.dataset.seat === undefined) return chart.takeOff(id);
    chart.focusOn(Number(over.dataset.seat));
    chart.seatStudent(id, Number(over.dataset.seat));
  });

  useEffect(() => {
    let drag: Drag | null = null;
    let ignoreClick = false;
    const stop = new AbortController();
    const { signal } = stop;

    function updateOver(drag: Drag) {
      const under = document.elementFromPoint(drag.at.x, drag.at.y);
      const over = under?.closest<HTMLElement>('[data-seat]') ?? under?.closest<HTMLElement>('#roster') ?? null;
      if (over === drag.over) return;
      drag.over?.classList.remove('over', 'drop');
      over?.classList.add(over.dataset.seat !== undefined ? 'over' : 'drop');
      drag.over = over;
    }

    // Large rooms scroll; holding a student near the edge brings the rest into view.
    function scrollNearEdge() {
      const floor = document.getElementById('floor');
      if (!drag?.ghost || !floor) return;
      const box = floor.getBoundingClientRect();
      const pull = (at: number, from: number, to: number) => (at < from + 40 ? -8 : at > to - 40 ? 8 : 0);
      const { x, y } = drag.at;
      if (x > box.left && x < box.right) {
        floor.scrollBy(pull(x, box.left, box.right), pull(y, box.top, box.bottom));
        updateOver(drag);
      }
      requestAnimationFrame(scrollNearEdge);
    }

    function endDrag() {
      const done = drag;
      drag = null;
      if (!done?.ghost) return null;
      done.ghost.remove();
      done.over?.classList.remove('over', 'drop');
      done.source?.classList.remove('lifted');
      document.body.classList.remove('dragging');
      return done;
    }

    document.addEventListener('click', (e) => {
      if (ignoreClick) { ignoreClick = false; e.preventDefault(); e.stopPropagation(); }
    }, { capture: true, signal });

    document.addEventListener('pointerdown', (e) => {
      ignoreClick = false;
      const source = closest(e, '[data-student]');
      if (!source?.dataset.student || e.button !== 0 || !e.isPrimary) return;
      const start = { x: e.clientX, y: e.clientY };
      drag = { id: source.dataset.student, source, pointer: e.pointerId, start, at: start, ghost: null, over: null };
    }, { signal });

    document.addEventListener('pointermove', (e) => {
      if (!drag || e.pointerId !== drag.pointer) return;
      drag.at = { x: e.clientX, y: e.clientY };
      if (!drag.ghost) {
        const who = person(drag.id);
        if (!who) return;
        if (Math.hypot(e.clientX - drag.start.x, e.clientY - drag.start.y) < 6) return;
        lifted();
        drag.ghost = Object.assign(document.createElement('div'), { className: 'ghost', textContent: label(who) });
        document.body.append(drag.ghost);
        document.body.classList.add('dragging');
        drag.source?.classList.add('lifted');
        requestAnimationFrame(scrollNearEdge);
      }
      e.preventDefault();
      drag.ghost.style.transform = `translate(${e.clientX}px, ${e.clientY}px) translate(-50%, -60%)`;
      updateOver(drag);
    }, { signal });

    document.addEventListener('pointerup', (e) => {
      if (!drag || e.pointerId !== drag.pointer) return;
      const done = endDrag();
      if (!done) return;
      ignoreClick = true;
      setTimeout(() => { ignoreClick = false; }, 0);
      if (done.over) dropped(done.id, done.over);
    }, { signal });

    document.addEventListener('pointercancel', endDrag, { signal });
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && drag) { endDrag(); e.stopPropagation(); }
    }, { capture: true, signal });
    return () => { stop.abort(); endDrag(); };
  }, []);
}
