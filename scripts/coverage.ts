/* How much of the code the tests run. Run: npm run test:coverage
 * It runs all the tests while recording, then writes a table to coverage/summary.md, and the code with colours to
 * coverage/index.html. Each part can run by itself, as CI does:
 *   node scripts/coverage.ts unit|browser|report */
import { spawnSync } from 'node:child_process';
import { mkdirSync, rmSync, writeFileSync } from 'node:fs';
import { extname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { MCR } from 'monocart-coverage-reports';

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

async function browser() {
  const outputDir = fresh('browser');
  run('npx', ['playwright', 'test'], { COVERAGE: outputDir });
  // Each test left a file of its own. Together they are much smaller.
  await MCR({ outputDir, logging: 'error', reports: [['raw', { merge: true }]] }).generate();
}

/** The website's files. Those no test loads are in it too, with nothing covered. */
async function website(): Promise<FileCoverage[]> {
  const { transformWithOxc } = await import('vite');
  const results = await MCR({
    name: 'Seating chart',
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
  if (!results?.files.length) throw new Error('No coverage was recorded');
  return results.files.map(({ sourcePath, summary: { lines, branches, functions } }) =>
    ({ path: sourcePath, counts: [lines, branches, functions].map(({ covered, total }) => [covered, total] as const) }));
}

/** Rounded down, so 100% means all of it. */
const percent = ([covered, total]: Count) => (total ? `${(Math.floor((covered / total) * 1000) / 10).toFixed(1)}%` : '–');

export function table(columns: string[], files: FileCoverage[]) {
  const total = columns.map((_, i) => files.reduce<Count>(([covered, all], { counts }) => {
    const [more = 0, of = 0] = counts[i] ?? [];
    return [covered + more, all + of];
  }, [0, 0]));
  const row = (name: string, counts: readonly Count[]) => `| ${[name, ...counts.map(percent)].join(' | ')} |`;
  return [
    `| ${['File', ...columns].join(' | ')} |`,
    `| --- |${' ---: |'.repeat(columns.length)}`,
    row('**Total**', total),
    ...files.toSorted((a, b) => (a.path < b.path ? -1 : 1)).map(({ path, counts }) => row(`\`${path}\``, counts)),
    '',
  ].join('\n');
}

async function report() {
  const summary = [
    '## Test coverage', '',
    'What the unit and browser tests run, taken together. A file that no test loads is listed at 0%.', '',
    table(['Lines', 'Branches', 'Functions'], await website()),
  ].join('\n');
  writeFileSync(`${folder}summary.md`, summary);
  console.log(`\n${summary}\nLine by line: ${folder}index.html`);
}

if (import.meta.main) {
  const parts: Record<string, () => void | Promise<void>> = { unit, browser, report };
  const chosen = process.argv.slice(2);
  for (const name of chosen.length ? chosen : Object.keys(parts)) {
    const part = parts[name];
    if (!part) throw new Error(`Choose from: ${Object.keys(parts).join(', ')}`);
    await part();
  }
}
