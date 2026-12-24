/* The table that says how much of the code the tests run. */
import test from 'node:test';
import assert from 'node:assert/strict';
import { table } from '../../scripts/coverage.ts';

test('the table adds up counts, not percentages, and lists files nobody tested', () => {
  assert.equal(table(['Lines', 'Branches'], [
    { path: 'src/b.ts', counts: [[0, 10], [0, 2]] },
    { path: 'src/a.ts', counts: [[90, 90], [0, 0]] },
  ]), [
    '| File | Lines | Branches |',
    '| --- | ---: | ---: |',
    '| **Total** | 90.0% | 0.0% |',
    '| `src/a.ts` | 100.0% | – |',
    '| `src/b.ts` | 0.0% | 0.0% |',
    '',
  ].join('\n'));
});

test('100% means everything', () => {
  assert.match(table(['Lines'], [{ path: 'src/a.ts', counts: [[9999, 10000]] }]), /`src\/a.ts` \| 99\.9% \|/);
});
