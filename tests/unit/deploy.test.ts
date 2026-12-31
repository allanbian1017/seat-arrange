/* Putting versions online, tried in temporary folders. First release.sh, which changes versions on the machine.
 * `systemctl` and `curl` are made-up programs: the "server" answers with the version it was started with, unless that
 * version has a file named "broken". While a file named "hold" names a version, starting that version takes as long. */
import test, { after, type TestContext } from 'node:test';
import assert from 'node:assert/strict';
import { spawn, spawnSync } from 'node:child_process';
import { once } from 'node:events';
import { chmodSync, copyFileSync, existsSync, linkSync, mkdirSync, mkdtempSync, readFileSync, readlinkSync, renameSync, rmSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { setTimeout as sleep } from 'node:timers/promises';
import { fileURLToPath } from 'node:url';

const script = fileURLToPath(new URL('../../deploy/release.sh', import.meta.url));

/** Writes made-up programs once for all tests, because macOS checks every new program for a while. $HERE is the folder of the test. */
function programs(texts: Record<string, string>) {
  const dir = mkdtempSync(join(tmpdir(), 'seats-bin-'));
  after(() => rmSync(dir, { recursive: true }));
  for (const [name, text] of Object.entries(texts)) {
    writeFileSync(join(dir, name), `#!/bin/bash\n${text}\n`);
    chmodSync(join(dir, name), 0o755);
  }
  return dir;
}
// macOS has no flock. This one asks the system for the same lock, on the file that the script has open.
const flock = `exec /usr/bin/perl -e 'use Fcntl ":flock"; open(my $file, ">&=", $ARGV[1]) or die; exit(flock($file, LOCK_EX | LOCK_NB) ? 0 : 1)' -- "$@"`;
const onMachine = programs({
  ...(spawnSync('flock', ['--version']).error ? { flock } : {}),
  systemctl: `name=$(cat "$SEATS_ROOT/current/name")
    if [ -e "$HERE/hold" ]; then echo "$name" > "$HERE/starting"; while [ "$(cat "$HERE/hold" 2>/dev/null)" = "$name" ]; do /bin/sleep 0.02; done; fi
    rm -f "$HERE/up"; [ "$1" = stop ] || [ -e "$SEATS_ROOT/current/broken" ] || echo -n "$name" > "$HERE/up"`,
  curl: 'printf \'{"version":"%s"}\' "$(cat "$HERE/up")"',
  sleep: ':',
  journalctl: 'echo "log of the server"',
});

function machine(t: TestContext) {
  const dir = mkdtempSync(join(tmpdir(), 'seats-'));
  const others: Promise<unknown>[] = [];
  t.after(async () => { // also after a failure: whatever is held goes on, and ends
    rmSync(join(dir, 'hold'), { force: true });
    await Promise.all(others);
    rmSync(dir, { recursive: true });
  });
  const root = join(dir, 'opt');
  mkdirSync(join(root, 'versions'), { recursive: true });
  const env = { ...process.env, HERE: dir, PATH: `${onMachine}:${process.env.PATH}`, SEATS_ROOT: root, SEATS_TRIES: '1' };
  const run = (from: string, ...args: string[]) => spawnSync('bash', [from, ...args], { encoding: 'utf8', env, timeout: 10_000 });
  const arrive = (version: string, broken: boolean) => {
    const files = mkdtempSync(join(dir, 'new-'));
    copyFileSync(script, join(files, 'release.sh'));
    writeFileSync(join(files, 'name'), version);
    if (broken) writeFileSync(join(files, 'broken'), '');
    return join(files, 'release.sh');
  };
  /** Someone else's command, which goes on beside the test. `ended` comes when none of its programs run any more. */
  const meanwhile = (from: string, ...args: string[]) => {
    const other = spawn('bash', [from, ...args], { env, stdio: ['ignore', 'pipe', 'pipe'] });
    other.stdout.resume();
    other.stderr.resume();
    const ended = once(other, 'close');
    others.push(ended);
    /** Only the script itself, not what it has started. */
    const kill = async () => { other.kill('SIGKILL'); await once(other, 'exit'); };
    return { ended, kill };
  };
  return {
    install: (version: string, broken = false) => run(arrive(version, broken), 'install', version),
    installing: (version: string, broken = false) => meanwhile(arrive(version, broken), 'install', version),
    goingBack: (version: string) => meanwhile(join(root, 'current/release.sh'), 'back', version),
    /** Starting this version takes until the next call. */
    hold(version = '') { writeFileSync(join(dir, 'hold.new'), version); renameSync(join(dir, 'hold.new'), join(dir, 'hold')); },
    async starting(version: string) {
      while (!existsSync(join(dir, 'starting')) || readFileSync(join(dir, 'starting'), 'utf8').trim() !== version) await sleep(20, undefined, { signal: t.signal });
    },
    /** Its website is online too. */
    online: (version: string) => run(join(root, 'current/release.sh'), 'online', version, `id-of-${version}`, 'https://api-seat.example.com'),
    run: (...command: string[]) => run(join(root, 'current/release.sh'), ...command),
    back() {
      const old = this.run('before').stdout.split(' ')[0] || 'none';
      return this.run('back', old);
    },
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

test('a version that arrives after a newer one changes nothing', (t) => { // it would be the first to be removed, while it runs
  const m = machine(t);
  for (const v of ['20270102-a', '20270103-b', '20270104-c']) { m.install(v); m.online(v); }
  const { status, stderr } = m.install('20270101-d');
  assert.equal(status, 1);
  assert.match(stderr, /not newer than 20270104-c/);
  assert.equal(m.up(), '20270104-c');
  assert.deepEqual(m.list(), ['20270104-c  (running)', '20270103-b', '20270102-a']);
});

test('after going back, the next version follows the one that ran, not the ones left behind', (t) => {
  const m = machine(t);
  for (const v of ['20270101-a', '20270102-b', '20270103-c']) { m.install(v); m.online(v); }
  m.back();
  m.back();
  assert.equal(m.install('20270104-d', true).status, 1);
  assert.deepEqual(m.list(), ['20270103-c', '20270102-b', '20270101-a  (running)']); // a failed attempt removes nothing
  assert.equal(m.install('20270105-e').status, 0);
  assert.equal(m.online('20270105-e').status, 0);
  assert.equal(m.run('before').stdout, '20270101-a id-of-20270101-a https://api-seat.example.com\n');
  assert.equal(m.back().status, 0);
  assert.equal(m.up(), '20270101-a');
});

test('attempts without a website never push out a good version, and are skipped when going back', (t) => {
  const m = machine(t);
  m.install('20270101-a');
  m.online('20270101-a');
  for (const v of ['20270102-b', '20270103-c', '20270104-d', '20270105-e']) assert.equal(m.install(v).status, 0);
  assert.deepEqual(m.list(), ['20270105-e  (running)', '20270101-a']);
  assert.equal(m.online('20270104-d').status, 1); // not the one that runs
  assert.equal(m.online('20270105-e').status, 0);
  assert.equal(m.back().status, 0);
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
  assert.equal(m.back().status, 0);
  assert.equal(m.up(), '20270102-b');
  assert.equal(m.back().status, 0);
  assert.equal(m.up(), '20270101-a');
  const last = m.back();
  assert.equal(last.status, 1);
  assert.match(last.stderr, /no version before/);
  assert.equal(m.up(), '20270101-a');
});

test('two people who go back at once get the same version', (t) => { // otherwise the server would be older than the website
  const m = machine(t);
  for (const v of ['20270101-a', '20270102-b', '20270103-c']) { m.install(v); m.online(v); }
  assert.equal(m.run('back', '20270102-b').status, 0);
  assert.equal(m.run('back', '20270102-b').status, 0);
  assert.equal(m.up(), '20270102-b');
  assert.match(m.run('back', '20270103-c').stderr, /no longer the version before 20270102-b/);
  assert.equal(m.up(), '20270102-b');
});

test('while one version is installed or taken back, nobody else can change anything', { timeout: 20_000 }, async (t) => {
  const m = machine(t);
  for (const v of ['20270101-a', '20270102-b']) { m.install(v); m.online(v); }
  const refused = (when: string) => {
    const before = m.list();
    for (const { status, stderr } of [m.install('20270104-d'), m.run('before'), m.run('back', '20270101-a'), m.online('20270102-b')]) {
      assert.equal(status, 1, when);
      assert.match(stderr, /right now, so this changed nothing here\. .*deploy:list before you try again/, when);
    }
    assert.deepEqual(m.list(), before, when);
  };
  m.hold('20270103-c');
  const install = m.installing('20270103-c', true);
  await m.starting('20270103-c');
  refused('while the new version starts');
  m.hold('20270102-b');
  await m.starting('20270102-b');
  refused('while the version before it comes back');
  m.hold('20270101-a');
  assert.equal((await install.ended)[0], 1);
  assert.equal(m.up(), '20270102-b');

  const back = m.goingBack('20270101-a');
  await m.starting('20270101-a');
  refused('while someone goes back');
  m.hold();
  assert.equal((await back.ended)[0], 0);
  assert.equal(m.up(), '20270101-a');
  assert.equal(m.install('20270104-d').status, 0);
  assert.equal(m.up(), '20270104-d');
});

test('an installation that was killed blocks others only until what it started has ended', { timeout: 20_000 }, async (t) => {
  const m = machine(t);
  m.hold('20270101-a');
  const other = m.installing('20270101-a');
  await m.starting('20270101-a');
  await other.kill();
  assert.match(m.install('20270102-b').stderr, /right now/); // the restart of the server still goes on
  m.hold();
  await other.ended;
  assert.equal(m.install('20270102-b').status, 0);
  assert.equal(m.up(), '20270102-b');
});

const log = (text: string) => `echo "${text}" >> "$HERE/log"`;
/* deploy.sh on this computer, with made-up programs for everything outside it. They write
 * down what was asked of them, in `log`. */
const onComputer = programs({
  git: '[ "$1" = status ] || echo abc1234',
  // Anyone can sign in as anyone in a program built with this tag; see docs/adr/0029.
  // -tags= is needed as well, because GOFLAGS can add tags too.
  go: `case "$*" in *" -tags= "*) ;; *) ${log('server with a sign-in for tests')} ;; esac`,
  sleep: ':',
  npm: log('build for $VITE_API_ORIGIN'),
  curl: `echo "$*" | grep -q https://api-seat.example.com/healthz && printf '{"version":"%s"}' "$(cat "$HERE/up")"`,
  // On a new computer it makes a key first, and says so where the answer comes.
  gcloud: `echo "Generating public/private rsa key pair."
    case "$*" in *release.sh*) [ ! -e "$HERE/busy" ] || { echo "Try again in a minute." >&2; exit 1; } ;; esac
    case "$*" in
      *"date -u"*) [ -e "$HERE/no-time" ] || echo 20270102-030405 ;;
      *" install "*) cat >/dev/null; echo "$*" | sed 's/.* install \\([^ ]*\\) .*/\\1/' > "$HERE/up"; ${log('server install $(cat "$HERE/up")')} ;;
      *"release.sh before") [ ! -e "$HERE/nothing-before" ] || { echo "There is no version before 20270102-b." >&2; exit 1; }
        echo "20270101-a id-of-20270101-a https://api-seat.example.com" ;;
      *"release.sh list") ;;
      *"release.sh back "*) [ ! -e "$HERE/busy-later" ] || exit 1; ${log('server back to $(echo "$*" | sed "s/.*back //")')} ;;
      *"release.sh online "*) ${log('noted $(echo "$*" | sed "s/.*online [^ ]* //")')}; [ ! -e "$HERE/note-broken" ] ;;
    esac`,
  npx: `case "$3" in
      whoami) [ ! -e "$HERE/signed-out" ] ;;
      # Like the real one: it asks if there is someone to ask, and a "no" is no failure.
      rollback) [ ! -t 0 ] || { echo "Aborting rollback..."; exit 0; }; ${log('website back to $4')} ;;
      deploy) if [ -t 0 ] && [ -t 1 ] && [ "$CI" = false ]; then ${log('can ask')}; fi; ${log('website $5')}
        [ ! -e "$HERE/website-broken" ] || exit 1
        echo '{"type":"wrangler-session"}' > "$WRANGLER_OUTPUT_FILE_PATH"
        [ -e "$HERE/website-declined" ] || echo '{"type":"deploy","version_id":"id-of-new"}' >> "$WRANGLER_OUTPUT_FILE_PATH" ;;
    esac`,
});
const withoutTunnel = programs({ curl: 'exit 1' });
function computer(t: TestContext, settings: Record<string, string> = {}) {
  const dir = mkdtempSync(join(tmpdir(), 'seats-'));
  t.after(() => rmSync(dir, { recursive: true }));
  mkdirSync(join(dir, 'deploy'));
  let bin = onComputer;
  for (const name of ['common.sh', 'deploy.sh', 'release.sh']) copyFileSync(new URL(`../../deploy/${name}`, import.meta.url), join(dir, 'deploy', name));
  const all = {
    PROJECT: 'test', DOMAIN: 'example.com', DOMAIN_SETTINGS: 'no', WEB_ORIGIN: 'https://seat.example.com',
    API_ORIGIN: 'https://api-seat.example.com', ADMIN_EMAIL: 'admin@example.com', GOOGLE_CLIENT_ID: 'x', ...settings,
  };
  writeFileSync(join(dir, 'deploy/settings'), Object.entries(all).map(([name, value]) => `${name}=${value}\n`).join(''));
  return {
    set: (name: 'signed-out' | 'website-broken' | 'website-declined' | 'note-broken' | 'nothing-before' | 'no-time' | 'busy' | 'busy-later') => writeFileSync(join(dir, name), ''),
    noTunnel: () => { bin = `${withoutTunnel}:${onComputer}`; },
    /** A test is no terminal, so it says that it has checked the address. */
    run: (...args: string[]) => run(['bash', join(dir, 'deploy/deploy.sh'), ...args], { ADDRESS_CHECKED: 'yes' }),
    withoutTerminal: () => run(['bash', join(dir, 'deploy/deploy.sh')], {}),
    /** In a made-up terminal. Everything it shows is in `shown`. */
    inTerminal: (command = '', extra = {}) => run(['python3', '-c', 'import pty, sys; sys.exit(pty.spawn(sys.argv[1:]) >> 8)', 'bash', '-c', `bash "${dir}/deploy/deploy.sh" ${command}`], extra),
  };
  function run([program, ...args]: string[], extra: Record<string, string>) {
    const { status, stdout, stderr } = spawnSync(program!, args, { encoding: 'utf8', timeout: 20_000, env: { ...process.env, ...extra, HERE: dir, PATH: `${bin}:${process.env.PATH}` } });
    return { status, stderr, shown: stdout, log: existsSync(join(dir, 'log')) ? readFileSync(join(dir, 'log'), 'utf8').trim().split('\n') : [] };
  }
}

test('the server goes online first, then the website that belongs to it, named by the time of the machine', (t) => {
  const { status, log } = computer(t).run();
  assert.equal(status, 0);
  assert.deepEqual(log, ['build for https://api-seat.example.com', 'server install 20270102-030405-abc1234', 'website seat.example.com', 'noted id-of-new https://api-seat.example.com']);
});

test('nothing is built if the machine does not say what time it is', (t) => {
  const c = computer(t);
  c.set('no-time');
  const { status, stderr, log } = c.run();
  assert.equal(status, 1);
  assert.match(stderr, /did not say what time it is/);
  assert.deepEqual(log, []);
});

test('the website stays as it is while the new server cannot be reached', (t) => {
  const c = computer(t);
  c.noTunnel();
  const { status, stderr, log } = c.run();
  assert.equal(status, 1);
  assert.match(stderr, /The website was not changed/);
  assert.equal(log.at(-1), 'server install 20270102-030405-abc1234');
});

test('the website stays as it is while someone else changes the server', (t) => {
  const c = computer(t);
  c.set('busy');
  for (const args of [[], ['back']]) {
    const { status, stderr, log } = c.run(...args);
    assert.equal(status, 1);
    assert.match(stderr, /Try again in a minute/);
    assert.deepEqual(log, ['build for https://api-seat.example.com']); // nothing more from going back
  }
});

test('a website that fails is said clearly', (t) => {
  for (const how of ['website-broken', 'website-declined'] as const) {
    const c = computer(t);
    c.set(how);
    const { status, stderr, log } = c.run();
    assert.equal(status, 1, how);
    assert.match(stderr, /not certain/); // Wrangler can fail after it has changed the website
    assert.equal(log.at(-1), 'website seat.example.com'); // not noted as complete
  }
});

test('it says so if the machine could not note that everything is online', (t) => {
  const c = computer(t);
  c.set('note-broken');
  const { status, stderr } = c.run();
  assert.equal(status, 1);
  assert.match(stderr, /did not confirm that it noted this/);
});

test('without a terminal nothing starts, because Wrangler would not ask before taking over an address', (t) => {
  const { status, stderr, log } = computer(t).withoutTerminal();
  assert.equal(status, 1);
  assert.match(stderr, /Run this in a terminal/);
  assert.deepEqual(log, []);

  const c = computer(t);
  for (const command of ['</dev/null', '> /dev/null']) {
    const half = c.inTerminal(command);
    assert.equal(half.status, 1, command);
    assert.deepEqual(half.log, []);
  }
  const whole = c.inTerminal('', { CI: 'true' }); // some programs set this, and Wrangler would then not ask either
  assert.equal(whole.status, 0, whole.shown);
  assert.ok(whole.log.includes('can ask'));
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
  const c = computer(t);
  const { status, log } = c.run('back');
  assert.equal(status, 0);
  assert.deepEqual(log, ['website back to id-of-20270101-a', 'server back to 20270101-a']);
  assert.deepEqual(c.inTerminal('back').log.slice(2), log); // Wrangler must not ask: after a "no", only the server would go back
});

test('it says to look before going back again, if the server could not go back', (t) => { // someone else may have done it already
  const c = computer(t);
  c.set('busy-later');
  const { status, stderr, log } = c.run('back');
  assert.equal(status, 1);
  assert.match(stderr, /website was taken back to 20270101-a, but the server may not run it\. .*deploy:list, and run it again only if that leads to 20270101-a\. .*agree with them first/);
  assert.deepEqual(log, ['website back to id-of-20270101-a']);
});

test('going back to a website that asks another address changes nothing', (t) => {
  const { status, stderr, log } = computer(t, { API_ORIGIN: 'https://api2.example.com' }).run('back');
  assert.equal(status, 1);
  assert.match(stderr, /asks https:\/\/api-seat\.example\.com, but the server is now at https:\/\/api2\.example\.com[\s\S]*git checkout a && npm ci && npm run deploy/);
  assert.deepEqual(log, []);
});

test('without an older version, going back changes nothing', (t) => {
  const c = computer(t);
  c.set('nothing-before');
  const { status, stderr, log } = c.run('back');
  assert.equal(status, 1);
  assert.match(stderr, /There is no version before/);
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

test('the database keeps an index for every field the server searches by', () => { // ADR 0036; the local database needs none
  const read = (path: string) => readFileSync(new URL(`../../${path}`, import.meta.url), 'utf8');
  const searched = ['firestore.go', 'firestore_transaction.go'].flatMap((name) =>
    [...read(`server/repo/${name}`).matchAll(/Where\("(\w+)"/g)].map((found) => found[1]));
  assert.ok(searched.includes('revision') && searched.includes('owner'));
  const list = /not_indexed" \{\s+for_each\s+= toset\(\[(.*?)\]\)/s.exec(read('deploy/terraform/main.tf'))?.[1] ?? '';
  const left = [...list.matchAll(/"\w+\/(\w+)"/g)].map((found) => found[1]);
  assert.ok(left.includes('seats'));
  assert.deepEqual(left.filter((field) => searched.includes(field)), []);
});

test('of the bot settings of the whole domain, only Bot Fight Mode changes', () => { // Terraform's own tests cannot see this before it runs
  const text = readFileSync(new URL('../../deploy/terraform/main.tf', import.meta.url), 'utf8');
  const block = text.match(/resource "cloudflare_bot_management" "off" \{\n([\s\S]*?)\n\}/)![1]!;
  assert.deepEqual(block.split('\n').map((line) => line.trim().split(/ +=/)[0]), ['count', 'zone_id', 'fight_mode', 'is_robots_txt_managed', 'ai_bots_migration_opt_out']);
});

test('an update of cloudflared restarts the tunnel, and other updates do not', async (t) => {
  const dir = mkdtempSync(join(tmpdir(), 'seats-'));
  t.after(() => rmSync(dir, { recursive: true }));
  const text = readFileSync(new URL('../../deploy/machine.sh', import.meta.url), 'utf8');
  const command = text.match(/DPkg::Post-Invoke \{ "(.*)"; \};/)![1]!;
  writeFileSync(join(dir, 'systemctl'), `#!/bin/bash\ncase "$1" in show) cat "${dir}/pid" ;; *) echo "$*" ;; esac\n`);
  chmodSync(join(dir, 'systemctl'), 0o755);
  /** What systemd is asked to do after an update, if the tunnel is this process. */
  const update = (pid: number | undefined, processes = '/proc') => {
    writeFileSync(join(dir, 'pid'), `${pid}\n`);
    const { status, stdout } = spawnSync('sh', ['-c', command.replace('/proc', processes)], { encoding: 'utf8', env: { ...process.env, PATH: `${dir}:${process.env.PATH}` } });
    assert.equal(status, 0); // anything else would make the update fail
    return stdout.trim();
  };
  mkdirSync(join(dir, '1'));
  mkdirSync(join(dir, '2'));
  symlinkSync('/usr/bin/cloudflared', join(dir, '1/exe'));
  symlinkSync('/usr/bin/cloudflared (deleted)', join(dir, '2/exe'));
  assert.equal(update(0, dir), ''); // it does not run
  assert.equal(update(1, dir), '');
  assert.equal(update(2, dir), 'try-restart cloudflared');

  if (process.platform !== 'linux') return;
  // The same with a real program, replaced the way dpkg does it
  const program = join(dir, 'program');
  copyFileSync('/bin/bash', program); // not /bin/sleep: on Ubuntu that only works under its own name
  const running = spawn(program, ['-c', 'echo ready; read -r']);
  t.after(() => running.kill());
  await once(running.stdout, 'data');
  assert.equal(readlinkSync(`/proc/${running.pid}/exe`), program);
  assert.equal(update(running.pid), '');
  copyFileSync('/bin/bash', `${program}.dpkg-new`);
  linkSync(program, `${program}.dpkg-tmp`);
  renameSync(`${program}.dpkg-new`, program);
  rmSync(`${program}.dpkg-tmp`);
  assert.equal(update(running.pid), 'try-restart cloudflared');
});
