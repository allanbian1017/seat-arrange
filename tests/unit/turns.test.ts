import test from 'node:test';
import assert from 'node:assert/strict';
import { grouped, readCode } from '../../src/code.ts';
import { languages } from '../../src/i18n.ts';
import { fromBox, momentText, nextRound, periodText, toBox, upToMinute } from '../../src/time.ts';

test('codes are shown in groups and read without spaces', () => {
  const code = 'D4vUSNSzE7f7bez238PSbs';
  assert.equal(grouped(code), 'D4vUS NSzE7 f7bez 238PSbs');
  for (const typed of [grouped(code), ` ${code}\n`, `D4vUS\u3000NSzE7\u00a0f7bez\t238PSbs`, `https://seats.example/c/k7m2q9x4w8np#${code}`]) {
    assert.equal(readCode(typed), code, typed);
  }
  assert.notEqual(readCode(code.toLowerCase()), code); // R63
});

test('date and time boxes keep the same moment', () => {
  const ten = 1799632800;
  assert.equal(fromBox(toBox(ten)), ten);
  assert.equal(fromBox(''), null);
  assert.equal(fromBox('2027-13-40T99:99'), null);
  assert.equal(nextRound(ten, 600), ten + 600);
  assert.equal(nextRound(ten + 1, 600), ten + 900);
  assert.equal(upToMinute(ten + 1), ten + 60);
});

test('a period names its date once, or twice if it passes midnight', () => {
  const noon = new Date(2027, 0, 11, 12).getTime() / 1000;
  assert.equal(periodText(languages['zh-Hant'], noon, noon + 600), '1月11日 12:00 – 12:10');
  assert.equal(periodText(languages.en, noon, noon + 13 * 3600), 'Jan 11, 12:00 – Jan 12, 01:00');
});

test('a period shows seconds only if there are any', () => { // after a cancelled pick, or with a limit of 1.5 minutes
  const noon = new Date(2027, 0, 11, 12).getTime() / 1000;
  assert.equal(periodText(languages['zh-Hant'], noon + 59, noon + 119), '1月11日 12:00:59 – 12:01:59');
  assert.equal(periodText(languages.en, noon, noon + 90), 'Jan 11, 12:00:00 – 12:01:30');
  assert.equal(momentText(languages['zh-Hant'], noon + 119), '1月11日 12:01:59');
  assert.equal(momentText(languages.en, noon), 'Jan 11, 12:00');
});
