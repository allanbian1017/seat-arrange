/* The whole site on this computer: http://localhost:8080. Run: npm run dev
 * The database is empty at every start. Sign in as admin@school.example, or add teachers on the admin page. */
import { spawn, spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { startFirestore } from './firestore.ts';

const cwd = fileURLToPath(new URL('../', import.meta.url));
spawnSync('npm', ['run', 'build:web'], { cwd, stdio: 'inherit' });
const { host, stop } = await startFirestore();
const env = {
  ...process.env, FIRESTORE_EMULATOR_HOST: host, GOOGLE_CLOUD_PROJECT: 'dev', DEV_SIGN_IN: '1',
  ADMIN_EMAIL: 'admin@school.example', WEB_DIR: `${cwd}dist`, ADDRESS: process.env.ADDRESS ?? '127.0.0.1:8080',
};
const programs = [
  spawn('npx', ['vite', 'build', '--watch'], { cwd, stdio: 'inherit' }),
  spawn('npx', ['vite', 'build', '--watch', '--mode', 'student'], { cwd, stdio: 'inherit' }),
  spawn('go', ['-C', 'server', 'run', '.'], { cwd, env, stdio: 'inherit' }),
];
const end = () => { for (const p of programs) p.kill(); stop(); process.exit(); };
for (const p of programs) p.once('exit', end);
process.once('SIGINT', end).once('SIGTERM', end);
