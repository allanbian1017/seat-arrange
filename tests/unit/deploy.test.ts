/* Putting versions online, tried in temporary folders. First release.sh, which changes versions on the machine.
 * `systemctl` and `curl` are made-up programs: the "server" answers with the version it was started with, unless that
 * version has a file named "broken". */
import test, { type TestContext } from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { chmodSync, copyFileSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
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
    /** Its website is online too. */
    online: (version: string) => run(join(root, 'current/release.sh'), 'online', version),
    run: (command: string) => run(join(root, 'current/release.sh'), command),
    list: () => run(script, 'list').stdout.trim().split('\n'),
    up: () => readFileSync(join(dir, 'up'), 'utf8'),
  };
}

test('a new version runs, and the last three are kept', (t) => {
  const m = machine(t);
  for (const v of ['20270101-a', '20270102-b', '20270103-c', '20270104-d']) {
    assert.equal(m.install(v).status, 0);
    assert.equal(m.online(v).status, 0);
  }
  assert.equal(m.up(), '20270104-d');
  assert.deepEqual(m.list(), ['20270104-d  (running)', '20270103-c', '20270102-b']);
});

test('attempts without a website never push out a good version, and are skipped when going back', (t) => {
  const m = machine(t);
  m.install('20270101-a');
  m.online('20270101-a');
  for (const v of ['20270102-b', '20270103-c', '20270104-d', '20270105-e']) assert.equal(m.install(v).status, 0);
  assert.deepEqual(m.list(), ['20270105-e  (running)', '20270101-a']);
  assert.equal(m.online('20270104-d').status, 1); // not the one that runs
  assert.equal(m.online('20270105-e').status, 0);
  assert.equal(m.run('back').status, 0);
  assert.equal(m.up(), '20270101-a');
});

test('a version that does not answer is removed, and the one before it runs again', (t) => {
  const m = machine(t);
  m.install('20270101-a');
  m.online('20270101-a');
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
  for (const v of ['20270101-a', '20270102-b', '20270103-c']) { m.install(v); m.online(v); }
  assert.equal(m.run('back').status, 0);
  assert.equal(m.up(), '20270102-b');
  assert.equal(m.run('back').status, 0);
  assert.equal(m.up(), '20270101-a');
  const last = m.run('back');
  assert.equal(last.status, 1);
  assert.match(last.stderr, /no version before/);
  assert.equal(m.up(), '20270101-a');
});

/* deploy.sh on this computer, with made-up programs for everything outside it. They write
 * down what was asked of them, in `log`. */
function computer(t: TestContext, settings: Record<string, string> = {}) {
  const dir = mkdtempSync(join(tmpdir(), 'seats-'));
  t.after(() => rmSync(dir, { recursive: true }));
  mkdirSync(join(dir, 'deploy'));
  mkdirSync(join(dir, 'bin'));
  for (const name of ['common.sh', 'deploy.sh', 'release.sh']) copyFileSync(new URL(`../../deploy/${name}`, import.meta.url), join(dir, 'deploy', name));
  const all = {
    PROJECT: 'test', DOMAIN: 'example.com', DOMAIN_SETTINGS: 'no', WEB_ORIGIN: 'https://seat.example.com',
    API_ORIGIN: 'https://api-seat.example.com', ADMIN_EMAIL: 'admin@example.com', GOOGLE_CLIENT_ID: 'x', ...settings,
  };
  writeFileSync(join(dir, 'deploy/settings'), Object.entries(all).map(([name, value]) => `${name}=${value}\n`).join(''));
  const program = (name: string, text: string) => {
    writeFileSync(join(dir, 'bin', name), `#!/bin/bash\n${text}\n`);
    chmodSync(join(dir, 'bin', name), 0o755);
  };
  const log = (text: string) => `echo "${text}" >> "${dir}/log"`;
  program('git', '[ "$1" = status ] || echo abc1234');
  // Anyone can sign in as anyone in a program built with this tag; see docs/adr/0029.
  program('go', `case "$*" in *-tags*) ${log('server with a sign-in for tests')} ;; esac`);
  program('sleep', ':');
  program('npm', log('build for $VITE_API_ORIGIN'));
  program('curl', `echo "$*" | grep -q https://api-seat.example.com/healthz && printf '{"version":"%s"}' "$(cat "${dir}/up")"`);
  program('gcloud', `cat >/dev/null
    case "$*" in
      *" install "*) ${log('server install')}; echo "$*" | sed 's/.* install \\([^ ]*\\) .*/\\1/' > "${dir}/up" ;;
      *"release.sh list") printf '20270103-c\\n20270102-b  (running)\\n20270101-a\\n' ;;
      *"release.sh back") ${log('server back')} ;;
      *"release.sh online "*) ${log('noted')}; [ ! -e "${dir}/note-broken" ] ;;
    esac`);
  program('npx', `case "$3" in
      whoami) [ ! -e "${dir}/signed-out" ] ;;
      versions) cat "${dir}/websites" ;;
      rollback) ${log('website back to $4')} ;;
      deploy) ${log('website $5')}; [ ! -e "${dir}/website-broken" ] ;;
    esac`);
  const websites = (...versions: string[]) => writeFileSync(join(dir, 'websites'), JSON.stringify(versions.map((tag) => ({ id: `id-of-${tag}`, annotations: { 'workers/tag': tag } }))));
  websites('20270101-a', '20270102-b', '20270103-c');
  return {
    websites,
    set: (name: 'signed-out' | 'website-broken' | 'note-broken') => writeFileSync(join(dir, name), ''),
    noTunnel: () => program('curl', 'exit 1'),
    /** A test is no terminal, so it says that it has checked the address. */
    run: (...args: string[]) => run(args, { ADDRESS_CHECKED: 'yes' }),
    withoutTerminal: () => run([], {}),
  };
  function run(args: string[], extra: Record<string, string>) {
    const { status, stderr } = spawnSync('bash', [join(dir, 'deploy/deploy.sh'), ...args], { encoding: 'utf8', env: { ...process.env, ...extra, PATH: `${dir}/bin:${process.env.PATH}` } });
    return { status, stderr, log: existsSync(join(dir, 'log')) ? readFileSync(join(dir, 'log'), 'utf8').trim().split('\n') : [] };
  }
}

test('the server goes online first, then the website that belongs to it', (t) => {
  const { status, log } = computer(t).run();
  assert.equal(status, 0);
  assert.deepEqual(log, ['build for https://api-seat.example.com', 'server install', 'website seat.example.com', 'noted']);
});

test('the website stays as it is while the new server cannot be reached', (t) => {
  const c = computer(t);
  c.noTunnel();
  const { status, stderr, log } = c.run();
  assert.equal(status, 1);
  assert.match(stderr, /The website was not changed/);
  assert.equal(log.at(-1), 'server install');
});

test('a website that fails is said clearly', (t) => {
  const c = computer(t);
  c.set('website-broken');
  const { status, stderr, log } = c.run();
  assert.equal(status, 1);
  assert.match(stderr, /still the one before/);
  assert.equal(log.at(-1), 'website seat.example.com'); // not noted as complete
});

test('it says so if the machine could not note that everything is online', (t) => {
  const c = computer(t);
  c.set('note-broken');
  const { status, stderr } = c.run();
  assert.equal(status, 1);
  assert.match(stderr, /could not note that/);
});

test('without a terminal nothing starts, because Wrangler would not ask before taking over an address', (t) => {
  const { status, stderr, log } = computer(t).withoutTerminal();
  assert.equal(status, 1);
  assert.match(stderr, /Run this in a terminal/);
  assert.deepEqual(log, []);
});

test('nothing starts without a sign-in at Cloudflare', (t) => {
  const c = computer(t);
  c.set('signed-out');
  for (const args of [[], ['back']]) {
    const { status, stderr, log } = c.run(...args);
    assert.equal(status, 1);
    assert.match(stderr, /Sign in to Cloudflare/);
    assert.deepEqual(log, []);
  }
});

test('going back takes the website first, then the server, both to the same version', (t) => {
  const { status, log } = computer(t).run('back');
  assert.equal(status, 0);
  assert.deepEqual(log, ['website back to id-of-20270101-a', 'server back']);
});

test('without the older website, going back changes nothing', (t) => {
  const c = computer(t);
  c.websites('20270102-b', '20270103-c');
  const { status, stderr, log } = c.run('back');
  assert.equal(status, 1);
  assert.match(stderr, /nothing was changed/);
  assert.deepEqual(log, []);
});

test('addresses that cannot work are refused', (t) => {
  for (const [settings, message] of [
    [{ WEB_ORIGIN: 'http://seat.example.com' }, /must start with https/],
    [{ WEB_ORIGIN: 'https://seat.example.com/' }, /without a slash/],
    [{ API_ORIGIN: 'https://seat.other.com' }, /be on example\.com/],
    [{ API_ORIGIN: 'https://api.seat.example.com' }, /right under example\.com/],
    [{ API_ORIGIN: 'https://seat.example.com' }, /must be different/],
    [{ API_ORIGIN: '' }, /API_ORIGIN is empty/],
  ] as const) {
    const { status, stderr } = computer(t, settings).run('list');
    assert.equal(status, 1);
    assert.match(stderr, message);
  }
  assert.equal(computer(t, { WEB_ORIGIN: 'https://example.com' }).run('list').status, 0);
});

test('of the bot settings of the whole domain, only Bot Fight Mode changes', () => { // Terraform's own tests cannot see this before it runs
  const text = readFileSync(new URL('../../deploy/terraform/main.tf', import.meta.url), 'utf8');
  const block = text.match(/resource "cloudflare_bot_management" "off" \{\n([\s\S]*?)\n\}/)![1]!;
  assert.deepEqual(block.split('\n').map((line) => line.trim().split(/ +=/)[0]), ['count', 'zone_id', 'fight_mode']);
});
