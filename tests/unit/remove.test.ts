/* deploy/remove.sh, tried in temporary folders with made-up programs for everything outside it. What exists is a file for
 * each thing, in `there`; Terraform's record is the file it really uses. Every deletion is written down, in `log`. */
import test, { after, describe, type TestContext } from 'node:test';
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { chmodSync, copyFileSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const source = (path: string) => new URL(`../../deploy/${path}`, import.meta.url);
const database = 'google_firestore_database.charts';
const madeBySetup = [database, 'google_firestore_field.not_indexed["charts/seats"]', 'google_compute_instance.seats', 'cloudflare_zero_trust_tunnel_cloudflared.seats', 'cloudflare_dns_record.seats'];

const bin = mkdtempSync(join(tmpdir(), 'seats-bin-'));
after(() => rmSync(bin, { recursive: true }));
/** `does <step>` writes down a step, or fails once if the test wants it to. */
const does = `does() { if [ "$(cat "$HERE/fails" 2>/dev/null)" = "$1" ]; then rm "$HERE/fails"; echo "$1 failed" >&2; exit 1; fi; echo "$1" >> "$HERE/log"; }
  there() { [ -e "$HERE/there/$1" ]; }
  gone() { rm -f "$HERE/there/$1"; }`;
for (const [name, text] of Object.entries({
  sleep: '[ ! -e "$HERE/there/going" ] || { rm "$HERE/there/going" "$HERE/there/database"; echo "database is gone" >> "$HERE/log"; }',
  gcloud: `case "$*" in
      "auth login") does "google login"; rm -f "$HERE/google-signed-out" ;;
      *print-access-token) [ ! -e "$HERE/google-signed-out" ] || { echo "not signed in" >&2; exit 1; }; echo google-token ;;
      *"services list"*) printf '%s.googleapis.com\\n' compute iam firestore ;;
      *"instances list"*) [ "$(cat "$HERE/fails" 2>/dev/null)" != check ] || ! grep -q "terraform destroy" "$HERE/log" || does check
        there machine && echo seats ;;
      *"instances stop seats --zone=us-west1-b") does "stop machine" ;;
      *"databases list"*) there database && echo "projects/test/databases/(default)"; there other-database && echo "projects/test/databases/other" ;;
      *"databases update --database=(default) --no-delete-protection") does unprotect; touch "$HERE/unprotected" ;;
      *"databases delete --database=(default)") [ -e "$HERE/unprotected" ] || exit 1; does "delete database"; touch "$HERE/there/going" ;;
      *" list "*) ;;
      *) echo "unknown: $*" >&2; exit 1 ;;
    esac; exit 0`,
  // Wrangler must never see CLOUDFLARE_API_TOKEN (Terraform's token may not touch Workers).
  npx: `[ -z "\${CLOUDFLARE_API_TOKEN:-}" ] || { echo "CLOUDFLARE_API_TOKEN leaked to wrangler" >&2; exit 1; }
    case "$*" in
      *whoami*) [ ! -e "$HERE/cloudflare-signed-out" ] ;;
      *login*) does "cloudflare login"; rm -f "$HERE/cloudflare-signed-out" ;;
      *"auth token --json"*) [ ! -e "$HERE/cloudflare-signed-out" ] || exit 1; echo '{"type":"oauth","token":"worker-token"}' ;;
      *) echo "unknown npx: $*" >&2; exit 1 ;;
    esac`,
  curl: `echo "$*" >> "$HERE/commands"; token=$(sed 's/.*Bearer //; s/"//'); url=\${@: -1}; path=\${url#*/v4/}
    case "$path" in */workers/*) needs=worker-token ;; https://firestore*) needs=google-token ;; *) needs=cloudflare-token ;; esac
    [ "$token" = $needs ] || { echo "$path: wrong token" >&2; exit 1; }
    list() { printf '{"result":['; [ -z "$1" ] || printf '%s' "$1"; printf ']}'; }
    case "$5 $path" in
      "GET zones?name=example.com") list '{"id":"zone","account":{"id":"account"}}' ;;
      "GET accounts/account/workers/scripts") list "$(there worker && echo '{"id":"other"},{"id":"seats-website"}')" ;;
      "GET accounts/account/workers/domains") list "$(there address && cat "$HERE/there/address")" ;;
      "DELETE accounts/account/workers/scripts/seats-website") does "delete worker"; gone worker ;;
      "DELETE accounts/account/workers/domains/1") does "delete address"; gone address ;;
      "GET accounts/account/cfd_tunnel?name=seats&is_deleted=false") list "$(there tunnel && echo '{"name":"seats"}')" ;;
      "GET zones/zone/dns_records?name="*) list "" ;;
      *) case "$url" in *:listCollectionIds) cat "$HERE/collections" ;; *) echo "unknown: $*" >&2; exit 1 ;; esac ;;
    esac`,
  // Like the real one, it destroys nothing while the database is in its record, and state rm fails if a target is missing.
  terraform: `record="$PWD/deploy/terraform/terraform.tfstate"; shift
    case "$*" in
      init*) ;;
      "state list") cat "$record" ;;
      "show -json") cat "$HERE/resources" ;;
      "state rm "*)
        ! there database || { echo "too early" >&2; exit 1; }
        shift 2
        for target in "$@"; do grep -qF "$target" "$record" || { echo "No matching objects: $target" >&2; exit 1; }; done
        does "forget database"
        grep -v firestore "$record" > "$record.new" || true
        mv "$record.new" "$record"
        [ -s "$record" ] || echo > "$record" ;;
      "destroy -input=false -auto-approve") ! grep -q ${database} "$record" || { echo "Instance cannot be destroyed" >&2; exit 1; }
        [ "$TF_VAR_project $TF_VAR_host $GOOGLE_OAUTH_ACCESS_TOKEN $CLOUDFLARE_API_TOKEN" = "test api-seat.example.com google-token cloudflare-token" ] || exit 1
        does "terraform destroy"; ! grep -q instance "$record" || gone machine; ! grep -q tunnel "$record" || gone tunnel; echo > "$record" ;;
      apply|plan) does "terraform $*" ;;
      *) echo "unknown: $*" >&2; exit 1 ;;
    esac`,
})) {
  writeFileSync(join(bin, name), `#!/bin/bash\n${does}\n${text}\n`);
  chmodSync(join(bin, name), 0o755);
}

const address = (hostname: string, service: string) => JSON.stringify({ id: '1', hostname, service });
const everything = ['stop machine', 'delete worker', 'delete address', 'unprotect', 'delete database', 'database is gone', 'forget database', 'terraform destroy'];

function spawnAsync(program: string, args: string[], options: { env: NodeJS.ProcessEnv; input?: string }) {
  return new Promise<{ status: number | null; stdout: string; stderr: string }>((resolve, reject) => {
    const child = spawn(program, args, { env: options.env, stdio: ['pipe', 'pipe', 'pipe'] });
    const out: Buffer[] = [];
    const err: Buffer[] = [];
    child.stdout.on('data', (chunk: Buffer) => out.push(chunk));
    child.stderr.on('data', (chunk: Buffer) => err.push(chunk));
    const timer = setTimeout(() => { child.kill('SIGKILL'); reject(new Error(`timed out: ${program} ${args.join(' ')}`)); }, 20_000);
    child.on('error', (error) => { clearTimeout(timer); reject(error); });
    child.on('close', (status) => {
      clearTimeout(timer);
      resolve({ status, stdout: Buffer.concat(out).toString('utf8'), stderr: Buffer.concat(err).toString('utf8') });
    });
    if (options.input !== undefined) child.stdin.write(options.input);
    child.stdin.end();
  });
}

function site(t: TestContext, record: string[] | null = madeBySetup) {
  const dir = mkdtempSync(join(tmpdir(), 'seats-'));
  t.after(() => rmSync(dir, { recursive: true }));
  mkdirSync(join(dir, 'deploy/terraform'), { recursive: true });
  mkdirSync(join(dir, 'there'));
  for (const name of ['common.sh', 'setup.sh', 'remove.sh', 'wrangler.jsonc']) copyFileSync(source(name), join(dir, 'deploy', name));
  writeFileSync(join(dir, 'deploy/settings'), 'PROJECT=test DOMAIN=example.com DOMAIN_SETTINGS=no WEB_ORIGIN=https://seat.example.com API_ORIGIN=https://api-seat.example.com ADMIN_EMAIL=admin@example.com GOOGLE_CLIENT_ID=x\n');
  const put = (name: string, text = '') => writeFileSync(join(dir, name), text);
  const resources = (list: object[]) => put('resources', JSON.stringify({ values: { root_module: { resources: list } } }));
  if (record) put('deploy/terraform/terraform.tfstate', `${record.join('\n')}\n`);
  resources([
    { mode: 'managed', type: 'google_compute_instance', address: 'google_compute_instance.seats', values: { project: 'test' } },
    { mode: 'managed', type: 'google_service_account', address: 'google_service_account.server', values: { project: 'test', account_id: 'seats-server' } },
    { mode: 'managed', type: 'cloudflare_zero_trust_tunnel_cloudflared', address: 'cloudflare_zero_trust_tunnel_cloudflared.seats', values: { account_id: 'account' } },
    { mode: 'managed', type: 'cloudflare_dns_record', address: 'cloudflare_dns_record.seats', values: { name: 'api-seat.example.com', zone_id: 'zone' } },
    { mode: 'data', type: 'cloudflare_zone', address: 'data.cloudflare_zone.domain', values: { account_id: null } },
  ]);
  put('collections', '{"collectionIds":["charts","teachers"]}');
  for (const thing of ['machine', 'worker', 'database', 'tunnel']) put(`there/${thing}`);
  put('there/address', address('seat.example.com', 'seats-website'));
  const read = (name: string) => (existsSync(join(dir, name)) ? readFileSync(join(dir, name), 'utf8') : '');
  const env = { ...process.env, HERE: dir, PATH: `${bin}:${process.env.PATH}`, CLOUDFLARE_API_TOKEN: 'cloudflare-token' };
  return {
    put,
    resources,
    without: (...things: string[]) => { for (const thing of things) rmSync(join(dir, 'there', thing), { force: true }); },
    there: () => readdirSync(join(dir, 'there')).sort(),
    stateExists: () => existsSync(join(dir, 'deploy/terraform/terraform.tfstate')),
    state: () => read('deploy/terraform/terraform.tfstate').trim(),
    commands: () => read('commands'),
    /** In a made-up terminal, which gets `answer` typed in. `log` is what this run did. */
    async run(answer: string, command = 'remove.sh') {
      rmSync(join(dir, 'log'), { force: true });
      put('log');
      const { status, stdout } = await spawnAsync('python3', ['-c', 'import os, pty, sys; sys.exit(os.waitstatus_to_exitcode(pty.spawn(sys.argv[1:])))', 'bash', '-c', `cd "${dir}" && bash deploy/${command}`], { env, input: `${answer}\n` });
      return { status, shown: stdout.replaceAll('\r', ''), log: read('log').split('\n').filter(Boolean) };
    },
    withoutTerminal: () => spawnAsync('bash', [join(dir, 'deploy/remove.sh')], { env, input: 'test\n' }),
  };
}
const refuses = async (s: ReturnType<typeof site>, message: RegExp, answer = 'test', command = 'remove.sh') => {
  const before = s.there();
  const { status, shown, log } = await s.run(answer, command);
  assert.equal(status, 1, shown);
  assert.match(shown, message);
  assert.match(shown, /Nothing was deleted\./);
  assert.deepEqual(log, []);
  assert.deepEqual(s.there(), before);
};

describe('deploy/remove.sh', { concurrency: true }, () => {
test('it deletes everything in order, keeps an empty state file, leaks no token, and ends well when run again', async (t) => {
  const s = site(t);
  const { status, shown, log } = await s.run('test');
  assert.equal(status, 0, shown);
  assert.match(shown, /every chart, class list and teacher in the project test[\s\S]*type the project ID[\s\S]*Everything is gone;[\s\S]*stay and cost nothing, and you can run setup\.sh again in five minutes\./);
  assert.deepEqual(log, everything);
  assert.deepEqual(s.there(), []);
  assert.ok(s.stateExists());
  assert.equal(s.state(), '');
  assert.doesNotMatch(s.commands(), /-token/); // others on this computer can read what a program was started with
  assert.doesNotMatch(shown, /-token/);

  const again = await s.run('test');
  assert.equal(again.status, 0, again.shown);
  assert.match(again.shown, /Everything is gone;/);
  assert.ok(s.stateExists());
});

test('only the project ID in a terminal starts it', async (t) => {
  await Promise.all([
    ...['', 'yes', 'TEST', 'test2', 'te st'].map((answer) => refuses(site(t), /not the project ID/, answer)),
    refuses(site(t), /takes no options/, 'test', 'remove.sh --yes'),
    (async () => {
      const s = site(t);
      const before = s.there();
      const { status, stderr } = await s.withoutTerminal();
      assert.equal(status, 1);
      assert.match(stderr, /Run this in a terminal/);
      assert.deepEqual(s.there(), before);
    })(),
  ]);
});

test('after a stop at any step, a second run finishes it', async (t) => {
  const steps = [...everything.filter((name) => name !== 'database is gone'), 'check'];
  await Promise.all(steps.map(async (step, at) => {
    const s = site(t);
    s.put('fails', step);
    const first = await s.run('test');
    assert.equal(first.status, 1, step);
    assert.match(first.shown, /Stopped while .*Run bash deploy\/remove\.sh again/, step);
    assert.doesNotMatch(first.shown, /Everything is gone/, step);
    if (at < 5) assert.ok(!first.log.includes('terraform destroy'), step);
    const second = await s.run('test');
    assert.equal(second.status, 0, `${step}: ${second.shown}`);
    assert.deepEqual(s.there(), [], step);
    const third = await s.run('test');
    assert.equal(third.status, 0, `${step}, and once more: ${third.shown}`);
  }));
});

test('a setup that stopped halfway, or was never put online, can be removed', async (t) => {
  const onlyService = site(t, ['google_project_service.used["compute.googleapis.com"]']);
  onlyService.without('machine', 'worker', 'address', 'database', 'tunnel');
  const onlyDatabase = site(t, [database]); // stopped after database, before google_firestore_field.not_indexed
  onlyDatabase.without('machine', 'worker', 'address', 'tunnel');
  const [first, second] = await Promise.all([onlyService.run('test'), onlyDatabase.run('test')]);
  assert.equal(first.status, 0, first.shown);
  assert.deepEqual(first.log, ['terraform destroy']);
  assert.equal(second.status, 0, second.shown);
  assert.deepEqual(second.log, ['unprotect', 'delete database', 'database is gone', 'forget database', 'terraform destroy']);
});

test('without the record of Terraform, or with one that does not fit the settings, it deletes nothing', async (t) => {
  await Promise.all([
    refuses(site(t, null), /terraform\.tfstate is not here/),
    ...([
      ['google_compute_network', { project: 'other' }],
      ['cloudflare_dns_record', { name: 'api.example.com', zone_id: 'zone' }],
      ['cloudflare_dns_record', { name: 'api-seat.example.com', zone_id: 'other-zone' }],
      ['cloudflare_zero_trust_tunnel_cloudflared', { account_id: 'other' }],
    ] as const).map(([type, values]) => {
      const s = site(t);
      s.resources([{ mode: 'managed', type, address: `${type}.seats`, values }]);
      return refuses(s, new RegExp(`does not fit deploy/settings[\\s\\S]*${type}\\.seats`));
    }),
  ]);
});

test('a Worker or address that may be of another website stops it', async (t) => {
  const noAddress = site(t);
  noAddress.without('address');
  await Promise.all([
    refuses(noAddress, /seats-website at Cloudflare has no address/),
    ...[
      address('seat.example.com', 'other'),
      address('shop.example.com', 'seats-website'),
      `${address('seat.example.com', 'seats-website')},${address('shop.example.com', 'seats-website')}`,
    ].map((found) => {
      const s = site(t);
      s.put('there/address', found);
      return refuses(s, /One of them may be another website's/);
    }),
  ]);
});

test('a database that another app uses too stops it, and one that setup.sh did not make stays', async (t) => {
  const shared = site(t);
  shared.put('collections', '{"collectionIds":["charts","orders"]}');

  const other = site(t, madeBySetup.filter((name) => !name.includes('firestore')));
  const beside = site(t);
  beside.put('there/other-database');

  const [, otherRun, besideRun] = await Promise.all([
    refuses(shared, /holds something that is not this site's[\s\S]*orders/),
    other.run('test'),
    beside.run('test'),
  ]);
  assert.equal(otherRun.status, 1);
  assert.match(otherRun.shown, /Still left[\s\S]*Firestore database: \(default\)/);
  assert.doesNotMatch(otherRun.shown, /Stopped while/);
  assert.deepEqual(otherRun.log, everything.filter((step) => !/database|unprotect/.test(step)));
  assert.deepEqual(other.there(), ['database']);

  assert.equal(besideRun.status, 0, besideRun.shown);
  assert.deepEqual(beside.there(), ['other-database']);
});

test('missing Google or Cloudflare sign-ins are started by the script', async (t) => {
  const noGoogle = site(t);
  noGoogle.put('google-signed-out');
  const noCloudflare = site(t);
  noCloudflare.put('cloudflare-signed-out');
  const neither = site(t);
  neither.put('google-signed-out');
  neither.put('cloudflare-signed-out');
  const googleFailed = site(t);
  googleFailed.put('google-signed-out');
  googleFailed.put('fails', 'google login');
  const cloudflareFailed = site(t);
  cloudflareFailed.put('cloudflare-signed-out');
  cloudflareFailed.put('fails', 'cloudflare login');

  const [g, c, both] = await Promise.all([
    noGoogle.run('test'),
    noCloudflare.run('test'),
    neither.run('test'),
    refuses(googleFailed, /Google Cloud sign-in did not finish/),
    refuses(cloudflareFailed, /Cloudflare sign-in did not finish/),
  ]);
  assert.equal(g.status, 0, g.shown);
  assert.deepEqual(g.log, ['google login', ...everything]);
  assert.equal(c.status, 0, c.shown);
  assert.deepEqual(c.log, ['cloudflare login', ...everything]);
  assert.equal(both.status, 0, both.shown);
  assert.deepEqual(both.log, ['google login', 'cloudflare login', ...everything]);
});

test('nothing but remove.sh can delete the database', async (t) => {
  const text = (path: string) => readFileSync(source(path), 'utf8');
  const described = /resource "google_firestore_database" "charts" \{[\s\S]*?\n\}/.exec(text('terraform/main.tf'))?.[0] ?? '';
  assert.match(described, /delete_protection_state\s+= "DELETE_PROTECTION_ENABLED"/);
  assert.match(described, /lifecycle \{ prevent_destroy = true \}/);
  const scripts = readdirSync(source('')).filter((name) => name.endsWith('.sh'));
  const deletes = /no-delete-protection|databases delete|tf destroy|state rm|terraform destroy/;
  assert.deepEqual(scripts.filter((name) => deletes.test(text(name))), ['remove.sh']);
  assert.deepEqual((await site(t).run('', 'setup.sh plan')).log, ['terraform plan']);
});
});
