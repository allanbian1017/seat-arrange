/* Changing versions on the machine, tried in a temporary folder. `systemctl` and `curl` are made-up programs: the
 * "server" answers with the version it was started with, unless that version has a file named "broken". */
import test, { type TestContext } from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { chmodSync, copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const script = new URL('../../deploy/release.sh', import.meta.url).pathname;

function machine(t: TestContext) {
  const dir = mkdtempSync(join(tmpdir(), 'seats-'));
  t.after(() => rmSync(dir, { recursive: true }));
  const root = join(dir, 'opt');
  mkdirSync(join(root, 'versions'), { recursive: true });
  mkdirSync(join(dir, 'bin'));
  const program = (name: string, text: string) => {
    writeFileSync(join(dir, 'bin', name), `#!/bin/bash\n${text}\n`);
    chmodSync(join(dir, 'bin', name), 0o755);
  };
  program('systemctl', `rm -f "${dir}/up"; [ "$1" = stop ] || [ -e "$SEATS_ROOT/current/broken" ] || cat "$SEATS_ROOT/current/name" > "${dir}/up"`);
  program('curl', `printf '{"version":"%s"}' "$(cat "${dir}/up")"`);
  program('sleep', ':');
  program('journalctl', 'echo "log of the server"');
  const run = (from: string, ...args: string[]) => spawnSync('bash', [from, ...args], {
    encoding: 'utf8', env: { ...process.env, PATH: `${dir}/bin:${process.env.PATH}`, SEATS_ROOT: root, SEATS_TRIES: '1' },
  });
  return {
    install(version: string, broken = false) {
      const files = mkdtempSync(join(dir, 'new-'));
      copyFileSync(script, join(files, 'release.sh'));
      writeFileSync(join(files, 'name'), version);
      if (broken) writeFileSync(join(files, 'broken'), '');
      return run(join(files, 'release.sh'), 'install', version);
    },
    run: (command: string) => run(join(root, 'current/release.sh'), command),
    list: () => run(script, 'list').stdout.trim().split('\n'),
    up: () => readFileSync(join(dir, 'up'), 'utf8'),
  };
}

test('a new version runs, and the last three are kept', (t) => {
  const m = machine(t);
  for (const v of ['20270101-a', '20270102-b', '20270103-c', '20270104-d']) assert.equal(m.install(v).status, 0);
  assert.equal(m.up(), '20270104-d');
  assert.deepEqual(m.list(), ['20270104-d  (running)', '20270103-c', '20270102-b']);
});

test('a version that does not answer is removed, and the one before it runs again', (t) => {
  const m = machine(t);
  m.install('20270101-a');
  const failed = m.install('20270102-b', true);
  assert.equal(failed.status, 1);
  assert.match(failed.stderr, /log of the server[\s\S]*Went back to 20270101-a/);
  assert.equal(m.up(), '20270101-a');
  assert.deepEqual(m.list(), ['20270101-a  (running)']);
});

test('a first version that does not answer leaves nothing behind', (t) => {
  const m = machine(t);
  assert.equal(m.install('20270101-a', true).status, 1);
  assert.deepEqual(m.list(), ['']);
  assert.equal(m.install('20270102-b').status, 0);
});

test('going back, step by step, until there is nothing older', (t) => {
  const m = machine(t);
  for (const v of ['20270101-a', '20270102-b', '20270103-c']) m.install(v);
  assert.equal(m.run('back').status, 0);
  assert.equal(m.up(), '20270102-b');
  assert.equal(m.run('back').status, 0);
  assert.equal(m.up(), '20270101-a');
  const last = m.run('back');
  assert.equal(last.status, 1);
  assert.match(last.stderr, /no version before/);
  assert.equal(m.up(), '20270101-a');
});
