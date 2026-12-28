/* The local test database, for the browser tests from step 3 of the plan on. server/firestore.sh downloads the
 * emulator, and starts it for the server's own tests. */
import { type ChildProcess, execFileSync, spawn } from 'node:child_process';
import { createServer } from 'node:net';
import { fileURLToPath } from 'node:url';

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
  const script = fileURLToPath(new URL('../server/firestore.sh', import.meta.url));
  const jar = execFileSync(script, ['--file'], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] }).trim();
  const host = `127.0.0.1:${await freePort()}`;
  const [name, port] = host.split(':');
  const java = spawn('java', ['-jar', jar, `--host=${name}`, `--port=${port}`], { stdio: 'ignore' });
  java.once('error', () => console.error('Java did not start. The local test database needs Java 21 or later.'));
  const stop = () => { java.kill(); };
  process.once('exit', stop);
  await answers(`http://${host}/`, java, 'The Firestore emulator');
  return { host, stop };
}
