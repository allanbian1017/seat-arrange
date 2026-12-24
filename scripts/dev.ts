/* The whole site on this computer. Run: npm run dev
 * The website is at http://localhost:5173 and shows changes at once. The server is at http://localhost:8080.
 * The database is empty at every start. Sign in as admin@school.example, or add teachers on the admin page. */
import { execFileSync, spawn } from 'node:child_process';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { startFirestore } from './firestore.ts';

const cwd = fileURLToPath(new URL('../', import.meta.url));
const [web, api] = [process.env.WEB_PORT ?? '5173', process.env.API_PORT ?? '8080'];
// Not "go run": stopping that leaves the server itself running.
const server = join(tmpdir(), `seats-dev-${api}`);
execFileSync('go', ['-C', 'server', 'build', '-tags', 'dev', '-o', server, '.'], { cwd, stdio: 'inherit' });
const { host, stop } = await startFirestore();
const env = {
  ...process.env, FIRESTORE_EMULATOR_HOST: host, GOOGLE_CLOUD_PROJECT: 'dev', DEV_SIGN_IN: '1',
  ADMIN_EMAIL: 'admin@school.example', ADDRESS: `127.0.0.1:${api}`,
  WEB_ORIGIN: `http://localhost:${web}`, VITE_API_ORIGIN: `http://localhost:${api}`,
};
const programs = [
  spawn('node_modules/.bin/vite', ['--port', web, '--strictPort'], { cwd, env, stdio: 'inherit' }),
  spawn(server, { cwd, env, stdio: 'inherit' }),
];
const end = () => { for (const p of programs) p.kill(); stop(); process.exit(); };
for (const p of programs) p.once('exit', end);
process.once('SIGINT', end).once('SIGTERM', end);
