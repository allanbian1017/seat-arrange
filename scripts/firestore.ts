/* The local test database: Google's own Firestore emulator, which needs Java.
 * As a command it runs another one with the database at hand:
 *   node scripts/firestore.ts go test ./...
 * The emulator is downloaded once, into the same place the Firebase tools use. */
import { type ChildProcess, spawn } from 'node:child_process';
import { createHash } from 'node:crypto';
import { createReadStream, existsSync, mkdirSync, renameSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:net';
import { homedir } from 'node:os';
import { join } from 'node:path';
import { pipeline } from 'node:stream/promises';

const NAME = 'cloud-firestore-emulator-v1.23.0.jar';
const SHA256 = '05fc86a1b77fd2c2cb145b54a23755a48fdd990699aff2916b8d560bff55867a';
const FROM = `https://storage.googleapis.com/firebase-preview-drop/emulator/${NAME}`;

async function emulator() {
  const folder = join(homedir(), '.cache/firebase/emulators');
  const file = join(folder, NAME);
  if (!existsSync(file)) {
    console.log(`Downloading ${FROM}`);
    const answer = await fetch(FROM);
    if (!answer.ok) throw new Error(`The emulator could not be downloaded: ${answer.status}`);
    mkdirSync(folder, { recursive: true });
    const part = `${file}.${process.pid}`;
    writeFileSync(part, new Uint8Array(await answer.arrayBuffer()));
    renameSync(part, file);
  }
  const hash = createHash('sha256');
  await pipeline(createReadStream(file), hash);
  if (hash.digest('hex') !== SHA256) throw new Error(`${file} is not the expected emulator. Delete it and try again.`);
  return file;
}

/** A port nothing is using right now. */
export function freePort(): Promise<number> {
  return new Promise((resolve, reject) => {
    const server = createServer().once('error', reject).listen(0, '127.0.0.1', () => {
      const address = server.address();
      server.close(() => (address && typeof address === 'object' ? resolve(address.port) : reject(new Error('no port'))));
    });
  });
}

/** Waits until an address answers, or its program has stopped. */
export async function answers(url: string, program: ChildProcess, name: string) {
  const end = Date.now() + 30_000;
  while (Date.now() < end) {
    if (program.exitCode !== null) throw new Error(`${name} stopped with code ${program.exitCode}`);
    try { if ((await fetch(url)).ok) return; } catch { /* not yet */ }
    await new Promise((r) => { setTimeout(r, 50); });
  }
  throw new Error(`${name} did not start`);
}

export async function startFirestore(): Promise<{ host: string; stop: () => void }> {
  const jar = await emulator();
  const host = `127.0.0.1:${await freePort()}`;
  const [name, port] = host.split(':');
  const java = spawn('java', ['-jar', jar, `--host=${name}`, `--port=${port}`], { stdio: 'ignore' });
  java.once('error', () => console.error('Java did not start. The local test database needs Java 21 or later.'));
  const stop = () => { java.kill(); };
  process.once('exit', stop);
  await answers(`http://${host}/`, java, 'The Firestore emulator');
  return { host, stop };
}

if (import.meta.main) {
  const [command, ...rest] = process.argv.slice(2);
  if (!command) throw new Error('Say which command to run with the database');
  const { host, stop } = await startFirestore();
  const child = spawn(command, rest, { stdio: 'inherit', env: { ...process.env, FIRESTORE_EMULATOR_HOST: host } });
  for (const signal of ['SIGINT', 'SIGTERM'] as const) process.on(signal, () => child.kill(signal));
  child.once('exit', (code) => { stop(); process.exit(code ?? 1); });
}
