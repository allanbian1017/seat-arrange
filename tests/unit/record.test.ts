/* The videos in the description of a pull request. */
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { search, section, withRecording } from '../../scripts/record.ts';

const videos = (commit: string) => section([{ test: 'a whole round', videos: [{ who: 'Teacher, computer', file: 'a.webm', shows: ['Turns start', 'A seat is taken'] }, { who: 'Student, phone', file: 'b.webm', shows: ['A seat is chosen'] }] }], commit);

test('each video stands alone in its paragraph, or GitHub shows a link instead of a player', () => {
  assert.deepEqual(videos('abc').split('\n\n').slice(1), ['### a whole round', '**Teacher, computer**', '1. Turns start\n2. A seat is taken', '![](a.webm)', '**Student, phone**', '1. A seat is chosen', '![](b.webm)']);
});

test('every video needs its own description, also the second one of a test', () => {
  const filmed = [{ test: 'a whole round', videos: [{ who: 'Teacher, computer', file: 'a.webm', shows: ['Turns start'] }, { who: 'Student, phone', file: 'b.webm', shows: [] }] }];
  assert.throws(() => section(filmed, 'abc'), /these videos show: "a whole round" \(Student, phone\)\. Say it in the test/);
});

test('new videos take the place of the earlier ones, and nothing else changes', () => {
  const template = readFileSync(new URL('../../.github/pull_request_template.md', import.meta.url), 'utf8');
  for (const before of ['## Tests\r\n\r\nAll pass', '', template]) {
    const once = withRecording(before, videos('commit-1'));
    assert.ok(once.includes('commit-1'));
    assert.ok(once.startsWith(before.split('<!-- recording:start')[0]!.trimEnd()));
    assert.equal(once.split('## User-flow recording').length, 2);
    const twice = withRecording(`${once}\nWritten below`, videos('commit-2'));
    assert.equal(twice, `${once.replace('commit-1', 'commit-2')}\nWritten below`);
  }
});

test('names of tests are searched as they are written', () => {
  assert.match('seats (R2) are kept', new RegExp(search(['a|b', 'seats (R2)'])));
  assert.doesNotMatch('a', new RegExp(search(['a|b'])));
});
