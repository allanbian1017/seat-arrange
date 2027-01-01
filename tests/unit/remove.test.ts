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
const tunnel = 'cloudflare_zero_trust_tunnel_cloudflared.seats';
const tunnelConfig = 'cloudflare_zero_trust_tunnel_cloudflared_config.seats';
const madeBySetup = [
  database,
  'google_firestore_field.not_indexed["charts/seats"]',
  'google_service_account.server',
  'google_project_iam_member.server_uses_database',
  'google_compute_network.seats',
  'google_compute_subnetwork.seats',
  'google_compute_firewall.maintenance',
  'google_compute_instance.seats',
  tunnel,
  tunnelConfig,
  'cloudflare_dns_record.seats',
];

const bin = mkdtempSync(join(tmpdir(), 'seats-bin-'));
after(() => rmSync(bin, { recursive: true }));
/** `does <step>` writes down a step, or fails once if the test wants it to. */
const does = `does() { if [ "$(cat "$HERE/fails" 2>/dev/null)" = "$1" ]; then rm "$HERE/fails"; echo "$1 failed" >&2; exit 1; fi; echo "$1" >> "$HERE/log"; }
  there() { [ -e "$HERE/there/$1" ]; }
  gone() { rm -f "$HERE/there/$1"; }`;
for (const [name, text] of Object.entries({
  sleep: `[ ! -e "$HERE/there/going" ] || { rm "$HERE/there/going" "$HERE/there/database"; echo "database is gone" >> "$HERE/log"; }
    [ ! -e "$HERE/there/slow" ] || ! grep -q "terraform destroy" "$HERE/log" || { rm "$HERE/there/slow" "$HERE/there/dns-web"; echo "waited at end" >> "$HERE/log"; }`,
  gcloud: `case "$*" in
      "auth login") does "google login"; rm -f "$HERE/google-signed-out" ;;
      *print-access-token) [ ! -e "$HERE/google-signed-out" ] || { echo "not signed in" >&2; exit 1; }; echo google-token ;;
      *"services list"*) printf '%s.googleapis.com\\n' compute iam firestore ;;
      *"instances list"*)
        case "$*" in *"--filter=name=seats"*"--zones=us-west1-b"*) ;; *) echo "instances list bad args: $*" >&2; exit 1 ;; esac
        [ "$(cat "$HERE/fails" 2>/dev/null)" != check ] || ! grep -q "terraform destroy" "$HERE/log" || does check
        there machine && echo seats ;;
      *"disks list"*)
        case "$*" in *"--filter=name=seats"*"--zones=us-west1-b"*) ;; *) echo "disks list bad args: $*" >&2; exit 1 ;; esac
        there disk && echo seats ;;
      *"networks list"*)
        case "$*" in *"--filter=name=seats"*) ;; *) echo "networks list missing filter: $*" >&2; exit 1 ;; esac
        case "$*" in *--zones=*) echo "networks list must not pass --zones" >&2; exit 1 ;; esac
        there network && echo seats ;;
      *"service-accounts list"*)
        case "$*" in *"--filter=email=seats-server@test.iam.gserviceaccount.com"*) ;; *) echo "service-accounts list missing filter: $*" >&2; exit 1 ;; esac
        there service-account && echo "seats-server@test.iam.gserviceaccount.com" ;;
      *"instances stop seats --zone=us-west1-b") does "stop machine" ;;
      *"databases update --database=(default) --no-delete-protection") does unprotect; touch "$HERE/unprotected" ;;
      *"databases delete --database=(default)") [ -e "$HERE/unprotected" ] || exit 1; does "delete database"; touch "$HERE/there/going" ;;
      *) echo "unknown gcloud: $*" >&2; exit 1 ;;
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
    case "$url" in
      *"/databases/(default)"|*:listCollectionIds)
        case "$*" in *"x-goog-user-project: test"*) ;; *) echo "$url: missing x-goog-user-project" >&2; exit 1 ;; esac ;;
    esac
    case "$url" in
      *"/databases/(default)")
        if [ -e "$HERE/db-http" ]; then cat "$HERE/db-http"
        elif there database; then printf '{"name":"projects/test/databases/(default)","uid":"1001"}\\n200'
        else printf '{"error":{"code":404}}\\n404'
        fi
        exit 0 ;;
      *:listCollectionIds) cat "$HERE/collections"; exit 0 ;;
      *"/cfd_tunnel/"*"/configurations")
        if [ -e "$HERE/tunnel-cfg-http" ]; then cat "$HERE/tunnel-cfg-http"
        else printf '{"success":true,"errors":[],"messages":[],"result":{"tunnel_id":"t1","config":null}}\\n200'
        fi
        exit 0 ;;
      *"/zones/zone/dns_records?"*)
        q=\${url#*?}
        name=\${q#*name=}; name=\${name%%&*}
        dtype=""; case "&$q&" in *"&type="*) dtype=\${q#*type=}; dtype=\${dtype%%&*} ;; esac
        per=20; case "&$q&" in *"&per_page="*) per=\${q#*per_page=}; per=\${per%%&*} ;; esac
        items=()
        if [ -e "$HERE/many-txt" ]; then
          for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25; do
            [ -n "$dtype" ] && [ "$dtype" != TXT ] || items+=("{\\"name\\":\\"$name\\",\\"type\\":\\"TXT\\"}")
          done
        elif [ -e "$HERE/other-dns" ]; then
          for t in TXT MX CAA; do
            [ -n "$dtype" ] && [ "$dtype" != "$t" ] || items+=("{\\"name\\":\\"$name\\",\\"type\\":\\"$t\\"}")
          done
        fi
        if [ "$name" = seat.example.com ] && there dns-web && { [ -z "$dtype" ] || [ "$dtype" = AAAA ]; }; then
          items+=('{"name":"seat.example.com","type":"AAAA"}')
        fi
        if [ "$name" = api-seat.example.com ] && there dns-api && { [ -z "$dtype" ] || [ "$dtype" = CNAME ]; }; then
          items+=('{"name":"api-seat.example.com","type":"CNAME"}')
        fi
        total=\${#items[@]}; pages=1
        [ "$total" -le "$per" ] || pages=$(( (total + per - 1) / per ))
        [ ! -e "$HERE/dns-overflow" ] || [ "$dtype" != A ] || pages=2
        out=""; count=0
        for item in "\${items[@]}"; do
          [ "$count" -lt "$per" ] || break
          out="\${out:+$out,}$item"; count=$((count + 1))
        done
        printf '{"success":true,"result":[%s],"result_info":{"page":1,"per_page":%d,"count":%d,"total_count":%d,"total_pages":%d}}\\n' "$out" "$per" "$count" "$total" "$pages"
        exit 0 ;;
    esac
    case "$5 $path" in
      "GET zones?name=example.com") list '{"id":"zone","account":{"id":"account"}}' ;;
      "GET accounts/account/workers/scripts") list "$(there worker && echo '{"id":"other"},{"id":"seats-website"}')" ;;
      "GET accounts/account/workers/domains") list "$(there address && cat "$HERE/there/address")" ;;
      "DELETE accounts/account/workers/scripts/seats-website") does "delete worker"; gone worker ;;
      "DELETE accounts/account/workers/domains/1") does "delete address"; gone address ;;
      "GET accounts/account/cfd_tunnel?name=seats&is_deleted=false") list "$(there tunnel && echo '{"name":"seats"}')" ;;
      *) echo "unknown curl: $*" >&2; exit 1 ;;
    esac`,
  // Like the real one: state list reads the saved file; plan -refresh-only drops refreshed-gone items from prior_state.
  terraform: `record="$PWD/deploy/terraform/terraform.tfstate"; shift
    case "$*" in
      init*) ;;
      "state list") cat "$record" ;;
      "plan -refresh-only -input=false -out="*)
        out=\${4#-out=}
        echo "$out" > "$HERE/plan-path"
        if [ "$(cat "$HERE/fails" 2>/dev/null)" = plan ]; then rm "$HERE/fails"; echo "plan failed" >&2; exit 1; fi
        node -e '
          const fs = require("fs");
          const [here, recFile, outFile] = process.argv.slice(1);
          const inState = new Set(fs.readFileSync(recFile, "utf8").split("\\n").filter(Boolean));
          const gone = new Set(fs.existsSync(here + "/refreshed-gone") ? fs.readFileSync(here + "/refreshed-gone", "utf8").split("\\n").filter(Boolean) : []);
          const all = JSON.parse(fs.readFileSync(here + "/resources", "utf8"));
          const resources = all.filter((r) => r.mode !== "managed" || (inState.has(r.address) && !gone.has(r.address)));
          const child_modules = fs.existsSync(here + "/modules") ? JSON.parse(fs.readFileSync(here + "/modules", "utf8")) : [];
          const resource_drift = fs.existsSync(here + "/drift") ? JSON.parse(fs.readFileSync(here + "/drift", "utf8")) : [];
          const root_module = { resources, ...(child_modules.length ? { child_modules } : {}) };
          fs.writeFileSync(outFile, JSON.stringify({ prior_state: { values: { root_module } }, resource_drift }));
        ' -- "$HERE" "$record" "$out" ;;
      "show -json "*)
        plan=$3
        [ -f "$plan" ] || { echo "missing plan: $plan" >&2; exit 1; }
        cat "$plan" ;;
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
        does "terraform destroy"
        ! grep -q instance "$record" || { gone machine; gone disk; }
        ! grep -q network "$record" || gone network
        ! grep -q service_account "$record" || gone service-account
        ! grep -q tunnel "$record" || gone tunnel
        ! grep -q dns_record "$record" || gone dns-api
        if [ -e "$HERE/partial-destroy" ]; then cat "$HERE/partial-destroy" > "$record"
        else echo > "$record"
        fi ;;
      apply|plan) does "terraform $*" ;;
      *) echo "unknown terraform: $*" >&2; exit 1 ;;
    esac`,
})) {
  writeFileSync(join(bin, name), `#!/bin/bash\n${does}\n${text}\n`);
  chmodSync(join(bin, name), 0o755);
}

const address = (hostname: string, service: string) => JSON.stringify({ id: '1', hostname, service });
const everything = ['stop machine', 'delete worker', 'delete address', 'unprotect', 'delete database', 'database is gone', 'forget database', 'terraform destroy'];

let running = 0;
const queue: Array<() => void> = [];
function spawnAsync(program: string, args: string[], options: { env: NodeJS.ProcessEnv; input?: string }) {
  return new Promise<{ status: number | null; stdout: string; stderr: string }>((resolve, reject) => {
    const start = () => {
      running++;
      const child = spawn(program, args, { env: options.env, stdio: ['pipe', 'pipe', 'pipe'] });
      const out: Buffer[] = [];
      const err: Buffer[] = [];
      child.stdout.on('data', (chunk: Buffer) => out.push(chunk));
      child.stderr.on('data', (chunk: Buffer) => err.push(chunk));
      const done = () => { running--; queue.shift()?.(); };
      const timer = setTimeout(() => { child.kill('SIGKILL'); done(); reject(new Error(`timed out: ${program} ${args.join(' ')}`)); }, 20_000);
      child.on('error', (error) => { clearTimeout(timer); done(); reject(error); });
      child.on('close', (status) => {
        clearTimeout(timer);
        done();
        resolve({ status, stdout: Buffer.concat(out).toString('utf8'), stderr: Buffer.concat(err).toString('utf8') });
      });
      if (options.input !== undefined) child.stdin.write(options.input);
      child.stdin.end();
    };
    if (running < 8) start(); else queue.push(start);
  });
}

const defaultResources = [
  { mode: 'managed', type: 'google_firestore_database', address: database, values: { project: 'test', name: '(default)', uid: '1001' } },
  { mode: 'managed', type: 'google_firestore_field', address: 'google_firestore_field.not_indexed["charts/seats"]', values: { project: 'test', database: '(default)' } },
  {
    mode: 'managed',
    type: 'google_compute_instance',
    address: 'google_compute_instance.seats',
    values: {
      project: 'test',
      name: 'seats',
      zone: 'us-west1-b',
      instance_id: '2001',
      attached_disk: [],
      network_interface: [{ subnetwork: 'projects/test/regions/us-west1/subnetworks/seats' }],
      service_account: [{ email: 'seats-server@test.iam.gserviceaccount.com' }],
    },
  },
  { mode: 'managed', type: 'google_compute_network', address: 'google_compute_network.seats', values: { project: 'test', name: 'seats', network_id: '3001' } },
  { mode: 'managed', type: 'google_compute_subnetwork', address: 'google_compute_subnetwork.seats', values: { project: 'test', name: 'seats', region: 'us-west1', network: 'projects/test/global/networks/seats', subnetwork_id: '5001' } },
  { mode: 'managed', type: 'google_compute_firewall', address: 'google_compute_firewall.maintenance', values: { project: 'test', name: 'seats-maintenance', network: 'projects/test/global/networks/seats', firewall_id: '6001' } },
  { mode: 'managed', type: 'google_service_account', address: 'google_service_account.server', values: { project: 'test', account_id: 'seats-server', email: 'seats-server@test.iam.gserviceaccount.com', unique_id: '4001' } },
  { mode: 'managed', type: 'google_project_iam_member', address: 'google_project_iam_member.server_uses_database', values: { project: 'test', role: 'roles/datastore.user', member: 'serviceAccount:seats-server@test.iam.gserviceaccount.com' } },
  { mode: 'managed', type: 'cloudflare_zero_trust_tunnel_cloudflared', address: tunnel, values: { account_id: 'account', id: 't1', name: 'seats', config_src: 'cloudflare' } },
  { mode: 'managed', type: 'cloudflare_zero_trust_tunnel_cloudflared_config', address: tunnelConfig, values: { account_id: 'account', tunnel_id: 't1', config: { ingress: [{ hostname: 'api-seat.example.com', service: 'http://127.0.0.1:8080' }, { service: 'http_status:404' }] } } },
  { mode: 'managed', type: 'cloudflare_dns_record', address: 'cloudflare_dns_record.seats', values: { name: 'api-seat.example.com', type: 'CNAME', content: 't1.cfargotunnel.com', zone_id: 'zone' } },
  { mode: 'data', type: 'cloudflare_zone', address: 'data.cloudflare_zone.domain', values: { account_id: null } },
];

const replaceResource = (addr: string, values: object) =>
  defaultResources.map((r) => (r.address === addr ? { ...r, values: { ...r.values, ...values } } : r));

function site(t: TestContext, record: string[] | null = madeBySetup) {
  const dir = mkdtempSync(join(tmpdir(), 'seats-'));
  t.after(() => rmSync(dir, { recursive: true }));
  mkdirSync(join(dir, 'deploy/terraform'), { recursive: true });
  mkdirSync(join(dir, 'there'));
  for (const name of ['common.sh', 'setup.sh', 'remove.sh', 'wrangler.jsonc']) copyFileSync(source(name), join(dir, 'deploy', name));
  copyFileSync(source('terraform/main.tf'), join(dir, 'deploy/terraform/main.tf'));
  writeFileSync(join(dir, 'deploy/settings'), 'PROJECT=test DOMAIN=example.com DOMAIN_SETTINGS=no WEB_ORIGIN=https://seat.example.com API_ORIGIN=https://api-seat.example.com ADMIN_EMAIL=admin@example.com GOOGLE_CLIENT_ID=x\n');
  const put = (name: string, text = '') => writeFileSync(join(dir, name), text);
  const resources = (list: object[]) => put('resources', JSON.stringify(list));
  const drift = (list: object[]) => put('drift', JSON.stringify(list));
  const modules = (list: object[]) => put('modules', JSON.stringify(list));
  if (record !== null) put('deploy/terraform/terraform.tfstate', record.length ? `${record.join('\n')}\n` : '\n');
  resources(defaultResources);
  put('collections', '{"collectionIds":["charts","teachers"]}');
  for (const thing of ['machine', 'disk', 'network', 'service-account', 'worker', 'database', 'tunnel', 'dns-api']) put(`there/${thing}`);
  put('there/address', address('seat.example.com', 'seats-website'));
  const read = (name: string) => (existsSync(join(dir, name)) ? readFileSync(join(dir, name), 'utf8') : '');
  const baseEnv: NodeJS.ProcessEnv = { ...process.env, HERE: dir, PATH: `${bin}:${process.env.PATH}`, CLOUDFLARE_API_TOKEN: 'cloudflare-token' };
  for (const key of ['TF_CLI_ARGS', 'TF_CLI_ARGS_plan', 'TF_CLI_ARGS_destroy', 'TF_CLI_ARGS_show', 'TF_CLI_ARGS_state', 'TF_WORKSPACE']) delete baseEnv[key];
  return {
    put,
    resources,
    drift,
    modules,
    without: (...things: string[]) => { for (const thing of things) rmSync(join(dir, 'there', thing), { force: true }); },
    clearThere: () => { for (const thing of readdirSync(join(dir, 'there'))) rmSync(join(dir, 'there', thing), { force: true }); },
    there: () => readdirSync(join(dir, 'there')).sort(),
    stateExists: () => existsSync(join(dir, 'deploy/terraform/terraform.tfstate')),
    state: () => read('deploy/terraform/terraform.tfstate').trim(),
    planPath: () => read('plan-path').trim(),
    commands: () => read('commands'),
    /** In a made-up terminal, which gets `answer` typed in. `log` is what this run did. */
    async run(answer: string, command = 'remove.sh', extraEnv: Record<string, string> = {}) {
      rmSync(join(dir, 'log'), { force: true });
      put('log');
      const { status, stdout } = await spawnAsync('python3', ['-c', 'import os, pty, sys; sys.exit(os.waitstatus_to_exitcode(pty.spawn(sys.argv[1:])))', 'bash', '-c', `cd "${dir}" && bash deploy/${command}`], { env: { ...baseEnv, ...extraEnv }, input: answer ? `${answer}\n` : '\n' });
      return { status, shown: stdout.replaceAll('\r', ''), log: read('log').split('\n').filter(Boolean) };
    },
    withoutTerminal: () => spawnAsync('bash', [join(dir, 'deploy/remove.sh')], { env: baseEnv, input: 'test\n' }),
  };
}
const refuses = async (s: ReturnType<typeof site>, message: RegExp, answer = 'test', command = 'remove.sh', extraEnv: Record<string, string> = {}) => {
  const before = s.there();
  const { status, shown, log } = await s.run(answer, command, extraEnv);
  assert.equal(status, 1, shown);
  assert.match(shown, message);
  assert.match(shown, /Nothing was deleted\./);
  assert.deepEqual(log, []);
  assert.deepEqual(s.there(), before);
  if (s.planPath()) assert.ok(!existsSync(s.planPath()), 'temporary plan file was left behind');
};

describe('deploy/remove.sh', { concurrency: true }, () => {
  test('it deletes everything in order, keeps an empty state file, leaks no token, and ends well when run again', async (t) => {
    const s = site(t);
    const { status, shown, log } = await s.run('test', 'remove.sh', { TF_CLI_ARGS_init: '-plugin-dir=/tmp/safe' });
    assert.equal(status, 0, shown);
    assert.match(shown, /project test[\s\S]*type the project ID[\s\S]*Everything is gone[\s\S]*switched-on services[\s\S]*SSH key[\s\S]*certificate for seat\.example\.com[\s\S]*about five minutes/);
    assert.doesNotMatch(shown, /cost nothing/);
    assert.deepEqual(log, everything);
    assert.deepEqual(s.there(), []);
    assert.ok(s.stateExists());
    assert.equal(s.state(), '');
    assert.ok(s.planPath() && !existsSync(s.planPath()));
    assert.doesNotMatch(s.commands(), /-token/);
    assert.doesNotMatch(shown, /-token/);

    // Second run with empty record asks no question and prints the final sentence.
    const again = await s.run('');
    assert.equal(again.status, 0, again.shown);
    assert.doesNotMatch(again.shown, /type the project ID/);
    assert.match(again.shown, /Everything is gone/);
    assert.deepEqual(again.log, []);
    assert.ok(s.stateExists());
  });

  test('only the project ID in a terminal starts it, and conflicting TF env overrides are refused', async (t) => {
    await Promise.all([
      ...['', 'yes', 'TEST', 'test2', 'te st'].map((answer) => refuses(site(t), /not the project ID/, answer)),
      refuses(site(t), /takes no options/, 'test', 'remove.sh --yes'),
      ...['TF_CLI_ARGS', 'TF_CLI_ARGS_plan', 'TF_CLI_ARGS_destroy', 'TF_CLI_ARGS_show', 'TF_CLI_ARGS_state', 'TF_WORKSPACE'].map((v) =>
        refuses(site(t), new RegExp(`Unset ${v}`), 'test', 'remove.sh', { [v]: '-target=x' })),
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

  test('it stops for replaced resources, repurposed DNS, extra disk, shared/catch-all tunnel, unknown resources, modules, or a failed plan', async (t) => {
    const cases: Array<() => Promise<void>> = [
      // Replaced identity fields (including subnet and firewall)
      ...([
        ['google_firestore_database', database, { project: 'test', name: '(default)', uid: '1001' }, { project: 'test', name: '(default)', uid: '2002' }],
        ['google_service_account', 'google_service_account.server', { project: 'test', account_id: 'seats-server', email: 'seats-server@test.iam.gserviceaccount.com', unique_id: '4001' }, { unique_id: '9999' }],
        ['google_compute_instance', 'google_compute_instance.seats', { project: 'test', name: 'seats', zone: 'us-west1-b', instance_id: '2001' }, { instance_id: '8888' }],
        ['google_compute_network', 'google_compute_network.seats', { project: 'test', name: 'seats', network_id: '3001' }, { network_id: '7777' }],
        ['google_compute_subnetwork', 'google_compute_subnetwork.seats', { project: 'test', name: 'seats', region: 'us-west1', network: 'projects/test/global/networks/seats', subnetwork_id: '5001' }, { subnetwork_id: '5002' }],
        ['google_compute_firewall', 'google_compute_firewall.maintenance', { project: 'test', name: 'seats-maintenance', network: 'projects/test/global/networks/seats', firewall_id: '6001' }, { firewall_id: '6002' }],
        ['cloudflare_dns_record', 'cloudflare_dns_record.seats', { name: 'api-seat.example.com', type: 'CNAME', content: 't1.cfargotunnel.com', zone_id: 'zone' }, { name: 'api-seat.example.com', type: 'CNAME', content: 'other.example.com' }],
        ['cloudflare_dns_record', 'cloudflare_dns_record.seats', { name: 'api-seat.example.com', type: 'CNAME', content: 't1.cfargotunnel.com', zone_id: 'zone' }, { name: 'renamed.example.com', type: 'CNAME', content: 't1.cfargotunnel.com' }],
      ] as const).map(([type, addr, before, after]) => () => {
        const s = site(t);
        s.drift([{ mode: 'managed', type, address: addr, change: { before, after } }]);
        return refuses(s, new RegExp(`replaced or changed[\\s\\S]*${addr.replaceAll('.', '\\.')}`));
      }),
      // Extra disk attached to the machine
      () => {
        const s = site(t);
        s.resources(replaceResource('google_compute_instance.seats', { attached_disk: [{ source: 'extra-data' }] }));
        return refuses(s, /another disk attached[\s\S]*google_compute_instance\.seats/);
      },
      // Another hostname in tunnel ingress
      () => {
        const s = site(t);
        s.resources(replaceResource(tunnelConfig, { config: { ingress: [{ hostname: 'api-seat.example.com', service: 'http://127.0.0.1:8080' }, { hostname: 'other.example.com', service: 'http://127.0.0.1:3000' }, { service: 'http_status:404' }] } }));
        return refuses(s, /serves traffic other than[\s\S]*other\.example\.com/);
      },
      // Hostname-free catch-all forwarding to another origin
      () => {
        const s = site(t);
        s.resources(replaceResource(tunnelConfig, { config: { ingress: [{ hostname: 'api-seat.example.com', service: 'http://127.0.0.1:8080' }, { service: 'http://10.0.0.5:8000' }] } }));
        return refuses(s, /serves traffic other than[\s\S]*http:\/\/10\.0\.0\.5:8000/);
      },
      // Live shared tunnel when tunnel config is missing from state (other host, catch-all forward, API 403, invalid 200)
      ...([
        ['{"success":true,"result":{"config":{"ingress":[{"hostname":"other.example.com","service":"http://127.0.0.1:3000"},{"service":"http_status:404"}]}}}\n200', /serves traffic other than[\s\S]*other\.example\.com/],
        ['{"success":true,"result":{"config":{"ingress":[{"service":"http://10.0.0.5:8000"}]}}}\n200', /serves traffic other than[\s\S]*http:\/\/10\.0\.0\.5:8000/],
        ['{"success":false,"errors":[{"code":9109,"message":"forbidden"}]}\n403', /Could not check the Cloudflare tunnel configuration \(HTTP 403\)/],
        ['{"success":false}\n200', /Could not read the Cloudflare tunnel configuration/],
      ] as const).map(([resp, expected]) => () => {
        const s = site(t, madeBySetup.filter((r) => r !== tunnelConfig));
        s.put('tunnel-cfg-http', resp);
        return refuses(s, expected);
      }),
      // Unknown managed resource not in main.tf
      () => {
        const s = site(t, [...madeBySetup, 'google_storage_bucket.extra']);
        s.resources([...defaultResources, { mode: 'managed', type: 'google_storage_bucket', address: 'google_storage_bucket.extra', values: { project: 'test' } }]);
        return refuses(s, /main\.tf does not describe[\s\S]*google_storage_bucket\.extra/);
      },
      // Child module in state
      () => {
        const s = site(t);
        s.modules([{ address: 'module.extra', resources: [] }]);
        return refuses(s, /holds modules[\s\S]*module\.extra/);
      },
      // Plan fails
      () => {
        const s = site(t);
        s.put('fails', 'plan');
        return refuses(s, /Could not compare Terraform's record/);
      },
    ];
    await Promise.all(cases.map((run) => run()));
  });

  test('it goes on when parts are already gone (even tunnel or everything), with partial unconfigured tunnel, harmless drift, or non-web DNS records', async (t) => {
    // Tunnel already gone from live refresh, Worker still there -> still removes everything
    const tunnelGone = site(t);
    tunnelGone.without('tunnel');
    tunnelGone.put('refreshed-gone', `${tunnel}\n${tunnelConfig}\n`);
    tunnelGone.drift([{ mode: 'managed', type: 'cloudflare_zero_trust_tunnel_cloudflared', address: tunnel, change: { before: { account_id: 'account', id: 't1', name: 'seats', config_src: 'cloudflare' }, after: null } }]);

    // Everything deleted by hand except stale state file -> still clears state and ends well
    const allGoneStale = site(t);
    allGoneStale.clearThere();
    allGoneStale.put('refreshed-gone', `${madeBySetup.join('\n')}\n`);
    allGoneStale.drift([
      { mode: 'managed', type: 'google_firestore_database', address: database, change: { before: { project: 'test', name: '(default)', uid: '1001' }, after: null } },
      { mode: 'managed', type: 'google_compute_network', address: 'google_compute_network.seats', change: { before: { project: 'test', name: 'seats', network_id: '3001' }, after: null } },
      { mode: 'managed', type: 'cloudflare_zero_trust_tunnel_cloudflared', address: tunnel, change: { before: { account_id: 'account', id: 't1', name: 'seats', config_src: 'cloudflare' }, after: null } },
      { mode: 'managed', type: 'cloudflare_dns_record', address: 'cloudflare_dns_record.seats', change: { before: { name: 'api-seat.example.com', type: 'CNAME', content: 't1.cfargotunnel.com', zone_id: 'zone' }, after: null } },
    ]);

    // Partial apply: tunnel created, genuinely unconfigured (200 config:null, and 404 JSON)
    const partialNull = site(t, [tunnel]);
    partialNull.clearThere();
    partialNull.put('there/tunnel');
    const partial404 = site(t, [tunnel]);
    partial404.clearThere();
    partial404.put('there/tunnel');
    partial404.put('tunnel-cfg-http', '{"success":false,"errors":[{"code":1003}]}\n404');

    // Harmless drift + changed tunnel service + 25 TXT records at both hosts
    const harmless = site(t);
    harmless.put('many-txt');
    harmless.resources(replaceResource(tunnelConfig, { config: { ingress: [{ hostname: 'api-seat.example.com', service: 'http://127.0.0.1:9090' }, { service: 'http_status:404' }] } }));
    harmless.drift([
      {
        mode: 'managed',
        type: 'google_compute_instance',
        address: 'google_compute_instance.seats',
        change: {
          before: { project: 'test', name: 'seats', zone: 'us-west1-b', instance_id: '2001', current_status: 'RUNNING', tags: null, network_interface: [{ subnetwork: 'projects/test/regions/us-west1/subnetworks/seats', access_config: [{ nat_ip: '192.0.2.1' }] }], service_account: [{ email: 'seats-server@test.iam.gserviceaccount.com' }] },
          after: { project: 'test', name: 'seats', zone: 'us-west1-b', instance_id: '2001', current_status: 'TERMINATED', tags: [], network_interface: [{ subnetwork: 'projects/test/regions/us-west1/subnetworks/seats', access_config: [{ nat_ip: '198.51.100.9' }] }], service_account: [{ email: 'seats-server@test.iam.gserviceaccount.com' }] },
        },
      },
      {
        mode: 'managed',
        type: 'google_firestore_database',
        address: database,
        change: { before: { project: 'test', name: '(default)', uid: '1001', delete_protection_state: 'DELETE_PROTECTION_ENABLED' }, after: { project: 'test', name: '(default)', uid: '1001', delete_protection_state: 'DELETE_PROTECTION_DISABLED' } },
      },
      {
        mode: 'managed',
        type: 'cloudflare_dns_record',
        address: 'cloudflare_dns_record.seats',
        change: { before: { name: 'api-seat.example.com', type: 'CNAME', content: 't1.cfargotunnel.com', zone_id: 'zone', comment: 'old' }, after: { name: 'api-seat.example.com', type: 'CNAME', content: 't1.cfargotunnel.com', zone_id: 'zone', comment: 'edited by hand' } },
      },
      {
        mode: 'managed',
        type: 'cloudflare_zone_setting',
        address: 'cloudflare_zone_setting.domain["rocket_loader"]',
        change: { before: { zone_id: 'zone', value: 'off' }, after: { zone_id: 'zone', value: 'on' } },
      },
    ]);

    const nullTunnelConfig = site(t);
    nullTunnelConfig.resources(replaceResource(tunnelConfig, { config: null }));

    const [tgRun, staleRun, pNullRun, p404Run, harmlessRun, nullRun] = await Promise.all([
      tunnelGone.run('test'),
      allGoneStale.run('test'),
      partialNull.run('test'),
      partial404.run('test'),
      harmless.run('test'),
      nullTunnelConfig.run('test'),
    ]);
    assert.equal(tgRun.status, 0, tgRun.shown);
    assert.deepEqual(tunnelGone.there(), []);
    assert.equal(staleRun.status, 0, staleRun.shown);
    assert.equal(allGoneStale.state(), '');
    assert.deepEqual(staleRun.log, ['forget database', 'terraform destroy']);
    assert.equal(pNullRun.status, 0, pNullRun.shown);
    assert.equal(p404Run.status, 0, p404Run.shown);
    assert.equal(harmlessRun.status, 0, harmlessRun.shown);
    assert.deepEqual(harmlessRun.log, everything);
    assert.deepEqual(harmless.there(), []);
    assert.equal(nullRun.status, 0, nullRun.shown);
  });

  test('an empty record (or only data sources) asks and deletes nothing, and a Worker requires the tunnel in the record', async (t) => {
    const empty = site(t, ['data.cloudflare_zone.domain']);
    const before = empty.there();
    const emptyRun = await empty.run('');
    assert.equal(emptyRun.status, 1, emptyRun.shown);
    assert.doesNotMatch(emptyRun.shown, /type the project ID/);
    assert.match(emptyRun.shown, /record is empty, so nothing was deleted[\s\S]*newer setup[\s\S]*Cloudflare, Worker: seats-website/);
    assert.doesNotMatch(emptyRun.shown, /delete.*by hand/i);
    assert.deepEqual(emptyRun.log, []);
    assert.deepEqual(empty.there(), before);

    // Non-empty record without tunnel (nor config/DNS), but Worker exists at WEB_HOST
    const noTunnel = site(t, madeBySetup.filter((r) => !r.startsWith('cloudflare_')));
    await refuses(noTunnel, /record has no tunnel/);
  });

  test('database_exists accepts 404 or deleteTime as gone, stops on HTTP errors or incomplete JSON, and collections stop on nextPageToken', async (t) => {
    const notFound = site(t);
    notFound.without('database');

    const deleteTime = site(t);
    deleteTime.without('database');
    deleteTime.put('db-http', '{"name":"projects/test/databases/(default)","deleteTime":"2026-12-31T01:00:00Z"}\n200');

    const httpError = site(t);
    httpError.put('db-http', '{"error":{"code":500}}\n500');

    const incomplete = site(t);
    incomplete.put('db-http', '{"uid":"1001"}\n200');

    const truncated = site(t);
    truncated.put('db-http', '{"name":\n200');

    const paged = site(t);
    paged.put('collections', '{"collectionIds":["charts"],"nextPageToken":"page2"}');

    const [nfRun, delRun, errRun, incRun, truncRun] = await Promise.all([
      notFound.run('test'),
      deleteTime.run('test'),
      httpError.run('test'),
      incomplete.run('test'),
      truncated.run('test'),
      refuses(paged, /not this site's[\s\S]*more collections not listed/),
    ]);
    assert.equal(nfRun.status, 0, nfRun.shown);
    assert.ok(!nfRun.log.includes('delete database'));
    assert.equal(delRun.status, 0, delRun.shown);
    assert.ok(!delRun.log.includes('delete database'));

    for (const [label, res, s] of [['500', errRun, httpError], ['incomplete', incRun, incomplete], ['truncated', truncRun, truncated]] as const) {
      assert.equal(res.status, 1, `${label}: ${res.shown}`);
      assert.deepEqual(res.log, [], label);
      assert.ok(s.there().includes('database'), label);
    }
    assert.match(errRun.shown, /HTTP 500/);
  });

  test('after a stop at any step, a second run finishes it, database stops warn about delete protection, and partial destroy refuses success', async (t) => {
    const dbSteps = new Set(['unprotect', 'delete database', 'forget database']);
    const steps = [...everything.filter((name) => name !== 'database is gone'), 'check'];
    const partial = site(t);
    partial.put('partial-destroy', 'google_compute_network.seats\n');

    const [partialRun] = await Promise.all([
      partial.run('test'),
      ...steps.map(async (step, at) => {
        const s = site(t);
        s.put('fails', step);
        const first = await s.run('test');
        assert.equal(first.status, 1, step);
        assert.match(first.shown, /Stopped while .*Run bash deploy\/remove\.sh again/, step);
        assert.doesNotMatch(first.shown, /Everything is gone/, step);
        if (dbSteps.has(step)) {
          assert.match(first.shown, /delete protection may be off[\s\S]*setup\.sh/, step);
        } else {
          assert.doesNotMatch(first.shown, /delete protection may be off/, step);
        }
        if (at < 5) assert.ok(!first.log.includes('terraform destroy'), step);
        const second = await s.run('test');
        assert.equal(second.status, 0, `${step}: ${second.shown}`);
        assert.deepEqual(s.there(), [], step);
        const third = await s.run('');
        assert.equal(third.status, 0, `${step}, and once more: ${third.shown}`);
        assert.match(third.shown, /Everything is gone/, step);
      }),
    ]);
    assert.equal(partialRun.status, 1, partialRun.shown);
    assert.match(partialRun.shown, /still holds managed resources[\s\S]*Run bash deploy\/remove\.sh again[\s\S]*google_compute_network\.seats/);
    assert.doesNotMatch(partialRun.shown, /Everything is gone/);
    assert.ok(partial.stateExists());
    assert.equal(partial.state(), 'google_compute_network.seats');
  });

  test('final check reports every single kind of leftover resource, retries slow removals, and is not hidden by paginated TXT records', async (t) => {
    const items: Array<[string, RegExp, () => string]> = [
      ['machine', /Compute Engine, instances: seats/, () => ''],
      ['disk', /Compute Engine, disks: seats/, () => ''],
      ['network', /Compute Engine, networks: seats/, () => ''],
      ['service-account', /service account: seats-server@test\.iam\.gserviceaccount\.com/, () => ''],
      ['database', /Firestore database: \(default\)/, () => ''],
      ['tunnel', /Cloudflare, tunnel: seats/, () => ''],
      ['dns-web', /Cloudflare, DNS record: seat\.example\.com/, () => ''],
      ['dns-api', /Cloudflare, DNS record: api-seat\.example\.com/, () => ''],
      ['worker', /Cloudflare, Worker: seats-website/, () => ''],
      ['address', /address of a Worker: seat\.example\.com seats-website/, () => address('seat.example.com', 'seats-website')],
    ];
    const slow = site(t);
    slow.put('there/dns-web');
    slow.put('there/slow');
    const paginatedWeb = site(t, []);
    paginatedWeb.clearThere();
    paginatedWeb.put('many-txt');
    paginatedWeb.put('there/dns-web');
    const overflow = site(t, []);
    overflow.clearThere();
    overflow.put('dns-overflow');

    const [slowRun, pagedRun, overflowRun] = await Promise.all([
      slow.run('test'),
      paginatedWeb.run(''),
      overflow.run(''),
      ...items.map(async ([thing, expected, content]) => {
        const s = site(t, []);
        s.clearThere();
        s.put(`there/${thing}`, content());
        const { status, shown, log } = await s.run('');
        assert.equal(status, 1, `${thing}: ${shown}`);
        assert.match(shown, expected, thing);
        assert.doesNotMatch(shown, /Everything is gone/, thing);
        assert.deepEqual(log, [], thing);
      }),
    ]);
    assert.equal(slowRun.status, 0, slowRun.shown);
    assert.ok(slowRun.log.includes('waited at end'));
    assert.match(slowRun.shown, /Everything is gone/);
    assert.equal(pagedRun.status, 1, pagedRun.shown);
    assert.match(pagedRun.shown, /Cloudflare, DNS record: seat\.example\.com/);
    assert.doesNotMatch(pagedRun.shown, /Everything is gone/);
    assert.equal(overflowRun.status, 1, overflowRun.shown);
    assert.match(overflowRun.shown, /more than one page/);
  });

  test('a setup that stopped halfway, or was never put online, can be removed', async (t) => {
    const onlyService = site(t, ['google_project_service.used["compute"]']);
    onlyService.resources([{ mode: 'managed', type: 'google_project_service', address: 'google_project_service.used["compute"]', values: { project: 'test' } }]);
    onlyService.clearThere();
    const onlyDatabase = site(t, [database]); // stopped after database, before google_firestore_field.not_indexed
    onlyDatabase.clearThere();
    onlyDatabase.put('there/database');
    const [first, second] = await Promise.all([onlyService.run('test'), onlyDatabase.run('test')]);
    assert.equal(first.status, 0, first.shown);
    assert.deepEqual(first.log, ['terraform destroy']);
    assert.equal(second.status, 0, second.shown);
    assert.deepEqual(second.log, ['unprotect', 'delete database', 'database is gone', 'forget database', 'terraform destroy']);
  });

  test('without the record of Terraform, or with saved/live identities that do not fit settings and main.tf, it deletes nothing', async (t) => {
    const mismatches = [
      ['google_compute_network', 'google_compute_network.seats', { project: 'other', name: 'seats' }],
      ['google_compute_network', 'google_compute_network.seats', { project: 'test', name: 'default' }],
      ['google_compute_subnetwork', 'google_compute_subnetwork.seats', { project: 'test', name: 'seats', region: 'us-east1', network: 'projects/test/global/networks/seats' }],
      ['google_compute_subnetwork', 'google_compute_subnetwork.seats', { project: 'test', name: 'seats', region: 'us-west1', network: 'projects/test/global/networks/other' }],
      ['google_compute_firewall', 'google_compute_firewall.maintenance', { project: 'test', name: 'other-fw', network: 'projects/test/global/networks/seats' }],
      ['google_compute_firewall', 'google_compute_firewall.maintenance', { project: 'test', name: 'seats-maintenance', network: 'projects/test/global/networks/other' }],
      ['google_compute_instance', 'google_compute_instance.seats', { project: 'test', name: 'other-vm', zone: 'us-west1-b' }],
      ['google_compute_instance', 'google_compute_instance.seats', { project: 'test', name: 'seats', zone: 'us-east1-b' }],
      ['google_compute_instance', 'google_compute_instance.seats', { project: 'test', name: 'seats', zone: 'us-west1-b', network_interface: [{ subnetwork: 'projects/test/regions/us-west1/subnetworks/other' }], service_account: [{ email: 'seats-server@test.iam.gserviceaccount.com' }] }],
      ['google_compute_instance', 'google_compute_instance.seats', { project: 'test', name: 'seats', zone: 'us-west1-b', network_interface: [{ subnetwork: 'projects/test/regions/us-west1/subnetworks/seats' }], service_account: [{ email: 'other@test.iam.gserviceaccount.com' }] }],
      ['google_service_account', 'google_service_account.server', { project: 'test', account_id: 'other-sa', email: 'other-sa@test.iam.gserviceaccount.com' }],
      ['google_project_iam_member', 'google_project_iam_member.server_uses_database', { project: 'test', role: 'roles/owner', member: 'serviceAccount:seats-server@test.iam.gserviceaccount.com' }],
      ['google_project_iam_member', 'google_project_iam_member.server_uses_database', { project: 'test', role: 'roles/datastore.user', member: 'serviceAccount:other@test.iam.gserviceaccount.com' }],
      ['google_firestore_database', database, { project: 'test', name: 'other' }],
      ['google_firestore_field', 'google_firestore_field.not_indexed["charts/seats"]', { project: 'test', database: 'other' }],
      ['cloudflare_zero_trust_tunnel_cloudflared', tunnel, { account_id: 'other', id: 't1', name: 'seats', config_src: 'cloudflare' }],
      ['cloudflare_zero_trust_tunnel_cloudflared', tunnel, { account_id: 'account', id: 't1', name: 'other-tunnel', config_src: 'cloudflare' }],
      ['cloudflare_zero_trust_tunnel_cloudflared', tunnel, { account_id: 'account', id: 't1', name: 'seats', config_src: 'local' }],
      ['cloudflare_zero_trust_tunnel_cloudflared_config', tunnelConfig, { account_id: 'account', tunnel_id: 'other-tunnel-id', config: null }],
      ['cloudflare_dns_record', 'cloudflare_dns_record.seats', { name: 'api.example.com', type: 'CNAME', content: 't1.cfargotunnel.com', zone_id: 'zone' }],
      ['cloudflare_dns_record', 'cloudflare_dns_record.seats', { name: 'api-seat.example.com', type: 'CNAME', content: 't1.cfargotunnel.com', zone_id: 'other-zone' }],
      ['cloudflare_dns_record', 'cloudflare_dns_record.seats', { name: 'api-seat.example.com', type: 'TXT', content: 'v=spf1 -all', zone_id: 'zone' }],
      ['cloudflare_dns_record', 'cloudflare_dns_record.seats', { name: 'api-seat.example.com', type: 'TXT', content: 't1.cfargotunnel.com', zone_id: 'zone' }],
      ['cloudflare_dns_record', 'cloudflare_dns_record.seats', { name: 'api-seat.example.com', type: 'CNAME', content: 'other.example.com', zone_id: 'zone' }],
    ] as const;
    const savedGoneMismatches = [
      ['google_firestore_database', database, { project: 'test', name: 'other' }],
      ['google_compute_instance', 'google_compute_instance.seats', { project: 'test', name: 'other-vm', zone: 'us-west1-b' }],
      ['google_compute_network', 'google_compute_network.seats', { project: 'other', name: 'seats' }],
      ['cloudflare_zero_trust_tunnel_cloudflared', tunnel, { account_id: 'other', id: 't1', name: 'seats', config_src: 'cloudflare' }],
      ['cloudflare_dns_record', 'cloudflare_dns_record.seats', { name: 'api-seat.example.com', type: 'TXT', content: 'v=spf1 -all', zone_id: 'zone' }],
      ['cloudflare_dns_record', 'cloudflare_dns_record.seats', { name: 'api-seat.example.com', type: 'TXT', content: 't1.cfargotunnel.com', zone_id: 'zone' }],
    ] as const;
    await Promise.all([
      refuses(site(t, null), /terraform\.tfstate is not here/),
      ...mismatches.map(([_type, addr, values]) => {
        const s = site(t);
        s.resources(replaceResource(addr, values));
        return refuses(s, new RegExp(`does not fit deploy/settings[\\s\\S]*${addr.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}`));
      }),
      ...savedGoneMismatches.map(async ([type, addr, values]) => {
        const s = site(t);
        s.put('refreshed-gone', `${addr}\n`);
        s.drift([{ mode: 'managed', type, address: addr, change: { before: values, after: null } }]);
        const before = s.there();
        const { status, shown, log } = await s.run('test');
        assert.equal(status, 1, `${addr}: ${shown}`);
        assert.match(shown, new RegExp(`Nothing was deleted\\.[\\s\\S]*does not fit deploy/settings[\\s\\S]*${addr.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}`), addr);
        assert.doesNotMatch(shown, /type the project ID/, addr);
        assert.deepEqual(log, [], addr);
        assert.deepEqual(s.there(), before, addr);
        assert.ok(s.there().includes('database'), addr);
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
        return refuses(s, /pairs seat\.example\.com or seats-website differently/);
      }),
    ]);
  });

  test('a database that another app uses too stops it, and one that setup.sh did not make stays', async (t) => {
    const shared = site(t);
    shared.put('collections', '{"collectionIds":["charts","orders"]}');

    const other = site(t, madeBySetup.filter((name) => !name.includes('firestore')));
    const [_, otherRun] = await Promise.all([
      refuses(shared, /not this site's[\s\S]*orders/),
      other.run('test'),
    ]);
    assert.equal(otherRun.status, 1);
    assert.match(otherRun.shown, /Still left[\s\S]*run bash deploy\/remove\.sh again[\s\S]*what is not from this site can stay[\s\S]*Firestore database: \(default\)/);
    assert.doesNotMatch(otherRun.shown, /Stopped while|delete.*by hand/i);
    assert.deepEqual(otherRun.log, everything.filter((step) => !/database|unprotect/.test(step)));
    assert.deepEqual(other.there(), ['database']);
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
