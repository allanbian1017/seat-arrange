/* Before the browser tests: a fresh build of the website and the server, and a local database.
 * The server is the one with a sign-in and a clock for tests; see docs/adr/0029.
 * With COVERAGE set, both are built so that what runs can be recorded; see scripts/coverage.ts. */
import { spawn } from 'node:child_process';
import { rm } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { startFirestore } from '../scripts/firestore.ts';
import { BUILT_WITH } from './site.ts';

const root = fileURLToPath(new URL('../', import.meta.url));

function run(command: string, args: string[], env: Record<string, string> = {}) {
  return new Promise<void>((resolve, reject) => {
    spawn(command, args, { cwd: root, env: { ...process.env, ...env }, stdio: ['ignore', 'inherit', 'inherit'] })
      .once('error', reject)
      .once('exit', (code) => (code ? reject(new Error(`${command} ${args.join(' ')} failed`)) : resolve()));
  });
}

export default async function setup() {
  // Vite allows one build at a time. This one has a folder of its own, so `npm run dev` may go on meanwhile.
  const web = ['vite', 'build', '--bypass-lock', '--outDir', '../.test-site/web', '--logLevel', 'warn'];
  await rm(`${root}.test-site/web`, { recursive: true, force: true });
  const [{ host, stop }] = await Promise.all([
    startFirestore(),
    run('npx', web, { VITE_API_ORIGIN: BUILT_WITH }),
    run('npx', [...web, '--mode', 'student'], { VITE_API_ORIGIN: BUILT_WITH }),
    run('go', ['-C', 'server', 'build', '-tags', 'dev', ...(process.env.COVERAGE ? ['-cover', '-coverpkg=./...'] : []), '-o', '../.test-site/server', '.']),
  ]);
  process.env.FIRESTORE_EMULATOR_HOST = host; // the workers inherit it
  return stop;
}
