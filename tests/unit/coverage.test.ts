/* The tables that say how much of the code the tests run. */
import test from 'node:test';
import assert from 'node:assert/strict';
import { goFiles, table, untested } from '../../scripts/coverage.ts';

test('statements of the server count once, however many programs recorded them', () => {
  const profile = [
    'mode: set',
    'seats/auth.go:12.3,14.5 3 0', // the server under the browser tests
    'seats/auth.go:20.1,21.2 1 0',
    'seats/turns/turns.go:5.1,6.2 4 0',
    'seats/auth.go:12.3,14.5 3 1', // the Go tests
    'seats/auth.go:20.1,21.2 1 0',
    'seats/auth.go:12.3,14.5 3 0',
    'seats/mocks/mocks.go:1.1,2.2 9 1', // generated, so it does not count
    '',
  ].join('\n');
  assert.deepEqual(goFiles(profile), [
    { path: 'server/auth.go', counts: [[3, 4]] },
    { path: 'server/turns/turns.go', counts: [[0, 4]] },
  ]);
  assert.deepEqual(goFiles('mode: set\n'), []);
});

test('the table adds up counts, not percentages, and lists files nobody tested', () => {
  assert.equal(table('Website', ['Lines', 'Branches'], [
    { path: 'src/b.ts', counts: [[0, 10], [0, 2]] },
    { path: 'src/a.ts', counts: [[90, 90], [0, 0]] },
  ]), [
    '### Website',
    '',
    '| File | Lines | Branches |',
    '| --- | ---: | ---: |',
    '| **Total** | 90.0% | 0.0% |',
    '| `src/a.ts` | 100.0% | – |',
    '| `src/b.ts` | 0.0% | 0.0% |',
    '',
  ].join('\n'));
});

test('100% means everything', () => {
  assert.match(table('Server', ['Statements'], [{ path: 'server/main.go', counts: [[9999, 10000]] }]), /`server\/main.go` \| 99\.9% \|/);
});

test('a file is untested only if it has code and none of it ran', () => {
  assert.deepEqual(untested([
    { path: 'src/new.ts', counts: [[0, 10], [0, 2], [0, 1]] },
    { path: 'src/a-little.ts', counts: [[1, 10], [0, 2], [0, 1]] },
    { path: 'src/types.ts', counts: [[0, 0], [0, 0], [0, 0]] },
    { path: 'server/new.go', counts: [[0, 3]] },
  ]), ['src/new.ts', 'server/new.go']);
});
