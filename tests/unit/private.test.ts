/* Nothing private goes into Git: no settings, Terraform state, keys or tokens. This runs before each commit and
 * looks at the files as they are about to be committed. It covers what `git add --force` would let through. */
import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { chmodSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const git = (...args: string[]) => spawnSync('git', args, { cwd: new URL('../../', import.meta.url).pathname, encoding: 'utf8', maxBuffer: 1e8 }).stdout;

test('private files are ignored', () => {
  const files = [
    'deploy/settings', 'deploy/settings.old', 'deploy/terraform/terraform.tfstate', 'deploy/terraform/terraform.tfstate.backup',
    'deploy/terraform/terraform.tfstate.1799632800.backup', 'deploy/terraform/.terraform/x', 'deploy/terraform/my.tfvars',
    'deploy/terraform/my.tfplan', 'deploy/terraform/crash.log', '.env', '.env.local', 'jwt.key', 'tunnel.token', 'credentials.json',
  ];
  assert.deepEqual(git('check-ignore', '--no-index', ...files).trim().split('\n'), files);
  assert.equal(git('check-ignore', '--no-index', 'deploy/settings.example', 'deploy/terraform/.terraform.lock.hcl'), '');
});

test('no private file is in Git', () => {
  assert.equal(git('ls-files', '--cached', '--ignored', '--exclude-standard'), '');
});

test('no key or token is in any file in Git', () => {
  const secrets = [
    '-----BEGIN [A-Z ]*PRIVATE KEY-----',
    'GOCSPX-[A-Za-z0-9_-]{20}', // Google client secret
    'ya29\\.[A-Za-z0-9_-]{20}', // Google access token
    'AIza[A-Za-z0-9_-]{35}', // Google API key
    '"private_key_id"', // Google service account
    'eyJhIjoi[A-Za-z0-9+/=]{40}', // Cloudflare tunnel token
    'cf(ut|at|k)_[A-Za-z0-9]{30}', // Cloudflare API token
    'gh[pousr]_[A-Za-z0-9]{30}', // GitHub token
    '[0-9]{8,}-[a-z0-9]{32}\\.apps\\.googleusercontent\\.com', // a real client ID: not secret, but it belongs in deploy/settings
  ];
  const found = git('grep', '--cached', '-lE', '-e', secrets.join('|'), '--', ':!tests/unit/private.test.ts', ':!package-lock.json');
  assert.equal(found, '', 'these files seem to hold a key or token');
});

test('a commit that only touches documents is checked too', (t) => {
  const dir = mkdtempSync(join(tmpdir(), 'seats-'));
  t.after(() => rmSync(dir, { recursive: true }));
  // `node` is made up here: it stands for this file, and finds something or not.
  const commit = (found: boolean) => {
    writeFileSync(join(dir, 'git'), '#!/bin/sh\necho docs/google-cloud.md\n');
    writeFileSync(join(dir, 'node'), `#!/bin/sh\necho "$*"\nexit ${found ? 1 : 0}\n`);
    for (const name of ['git', 'node']) chmodSync(join(dir, name), 0o755);
    const hook = new URL('../../.husky/pre-commit', import.meta.url).pathname;
    return spawnSync('sh', ['-e', hook], { encoding: 'utf8', env: { ...process.env, PATH: `${dir}:/usr/bin:/bin` } });
  };
  assert.equal(commit(false).status, 0);
  const stopped = commit(true);
  assert.equal(stopped.status, 1);
  assert.match(stopped.stdout, /tests\/unit\/private\.test\.ts tests\/unit\/docs\.test\.ts/);
});
