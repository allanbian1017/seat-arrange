/* How much of the code the tests run. Run: npm run test:coverage
 * It runs all the tests while recording, then writes tables to coverage/summary.md, and the website's code with
 * colours to coverage/index.html. Each part can run by itself, as CI does:
 *   node scripts/coverage.ts unit|server|browser|report
 * The server's part is `make coverage` in server/. The report fails if no test runs anything of a file. */
import { spawnSync } from 'node:child_process';
import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { extname } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../', import.meta.url));
const folder = `${root}coverage/`;

/** Covered and total. */
type Count = readonly [number, number];
export interface FileCoverage { path: string; counts: Count[] }

function run(command: string, args: string[], env: Record<string, string> = {}) {
  const { status, error } = spawnSync(command, args, { cwd: root, stdio: 'inherit', env: { ...process.env, ...env } });
  if (error) throw error;
  if (status !== 0) throw new Error(`${command} ${args.slice(0, 3).join(' ')} failed`);
}

/** An empty folder for what a run records, so nothing is left from an earlier one. */
function fresh(name: string) {
  rmSync(folder + name, { recursive: true, force: true });
  mkdirSync(folder + name, { recursive: true });
  return folder + name;
}

function unit() {
  run('npx', [
    'mcr', 'test', 'tests/unit/*.test.ts', '--reports', 'raw', '--logging', 'error', '--outputDir', fresh('unit'),
    '--entryFilter', '{"/node_modules/": false, "/src/": true}', // packages have files in src/ as well
    '--', '--test-reporter=spec',
  ]);
}

function server() {
  run('make', ['-C', 'server', 'coverage']);
}

async function browser() {
  const outputDir = fresh('browser');
  run('npx', ['playwright', 'test'], { COVERAGE: outputDir, GOCOVERDIR: fresh('server-browser') });
  // Each test left a file of its own. Together they are much smaller.
  const { MCR } = await import('monocart-coverage-reports');
  await MCR({ outputDir, logging: 'error', reports: [['raw', { merge: true }]] }).generate();
}

/** The website's files. Those no test loads are in it too, with nothing covered. */
async function website(): Promise<FileCoverage[]> {
  const [{ MCR }, { transformWithOxc }] = await Promise.all([import('monocart-coverage-reports'), import('vite')]);
  const results = await MCR({
    name: 'Seating chart: the website',
    inputDir: [`${folder}unit/raw`, `${folder}browser/raw`],
    outputDir: folder,
    clean: false, // what was recorded is in there
    logging: 'error',
    reports: ['v8'],
    sourceFilter: (path: string) => path.startsWith('src/'), // of what is in the build; spares reading React's code
    outputFilter: ({ sourcePath }: { sourcePath: string }) => sourcePath.startsWith('src/'),
    all: {
      dir: [`${root}src`],
      filter: (path: string) => ['.ts', '.tsx'].includes(extname(path)),
      transformer: async (entry: { url: string; source: string; sourceMap?: unknown }) => {
        const { code, map } = await transformWithOxc(entry.source, fileURLToPath(entry.url), { sourcemap: true });
        Object.assign(entry, { source: code, sourceMap: map });
      },
    },
  }).generate();
  if (!results?.files.length) throw new Error('No coverage of the website was recorded');
  return results.files.map(({ sourcePath, summary: { lines, branches, functions } }) =>
    ({ path: sourcePath, counts: [lines, branches, functions].map(({ covered, total }) => [covered, total] as const) }));
}

/** Go's own format: `seats/auth.go:12.3,14.5 2 1` is a block of 2 statements that ran once. */
export function goFiles(profile: string): FileCoverage[] {
  // A block is listed once for every program that recorded it.
  const blocks = new Map<string, { path: string; statements: number; ran: boolean }>();
  for (const line of profile.split('\n')) {
    const [, block, file, statements, times] = /^([^/]+\/(.+):\S+) (\d+) (\d+)$/.exec(line) ?? [];
    if (!block || file?.startsWith('mocks/')) continue; // mocks are generated, and only for tests
    const ran = times !== '0' || blocks.get(block)?.ran === true;
    blocks.set(block, { path: `server/${file}`, statements: Number(statements), ran });
  }
  const files = new Map<string, Count>();
  for (const { path, statements, ran } of blocks.values()) {
    const [covered, total] = files.get(path) ?? [0, 0];
    files.set(path, [covered + (ran ? statements : 0), total + statements]);
  }
  return [...files].map(([path, count]) => ({ path, counts: [count] }));
}

function goServer() {
  // The server's own tests write Go's text format. In the browser tests the running server records itself, in another.
  const profile = `${folder}server-browser.txt`;
  run('go', ['-C', 'server', 'tool', 'covdata', 'textfmt', `-i=${folder}server-browser`, `-o=${profile}`]);
  const files = goFiles([`${folder}server/real.txt`, `${folder}server/dev.txt`, profile].map((path) => readFileSync(path, 'utf8')).join(''));
  if (!files.length) throw new Error('No coverage of the server was recorded');
  return files;
}

/** Rounded down, so 100% means all of it. */
const percent = ([covered, total]: Count) => (total ? `${(Math.floor((covered / total) * 1000) / 10).toFixed(1)}%` : '–');

export function table(title: string, columns: string[], files: FileCoverage[]) {
  const total = columns.map((_, i) => files.reduce<Count>(([covered, all], { counts }) => {
    const [more = 0, of = 0] = counts[i] ?? [];
    return [covered + more, all + of];
  }, [0, 0]));
  const row = (name: string, counts: readonly Count[]) => `| ${[name, ...counts.map(percent)].join(' | ')} |`;
  return [
    `### ${title}`, '',
    `| ${['File', ...columns].join(' | ')} |`,
    `| --- |${' ---: |'.repeat(columns.length)}`,
    row('**Total**', total),
    ...files.toSorted((a, b) => (a.path < b.path ? -1 : 1)).map(({ path, counts }) => row(`\`${path}\``, counts)),
    '',
  ].join('\n');
}

/** Files with code of which nothing ran. */
export const untested = (files: FileCoverage[]) =>
  files.filter(({ counts: [[covered, total] = [0, 0]] }) => total > 0 && covered === 0).map(({ path }) => path);

async function report() {
  const [web, go] = [await website(), goServer()];
  const summary = [
    '## Test coverage', '',
    'What the unit, server and browser tests run, taken together. A file that no test loads is listed at 0%.', '',
    table('Website', ['Lines', 'Branches', 'Functions'], web),
    table('Server', ['Statements'], go),
  ].join('\n');
  writeFileSync(`${folder}summary.md`, summary);
  console.log(`\n${summary}\nThe website's code, line by line: ${folder}index.html`);
  const missed = untested([...web, ...go]);
  if (missed.length) throw new Error(`No test runs any of ${missed.join(', ')}. Add one, or remove the file.`);
}

if (import.meta.main) {
  const parts: Record<string, () => void | Promise<void>> = { unit, server, browser, report };
  const chosen = process.argv.slice(2);
  for (const name of chosen.length ? chosen : Object.keys(parts)) {
    const part = parts[name];
    if (!part) throw new Error(`Choose from: ${Object.keys(parts).join(', ')}`);
    await part();
  }
}
