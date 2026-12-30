/* Shows a changed journey in the pull request. Run after pushing: npm run record -- "a whole round" ["another test"]
 * It replays the browser tests with these words in their names, and films everyone in them. The videos then take
 * the place of the earlier ones in the description of this branch's pull request; see docs/adr/0044.
 * Needs the GitHub CLI 2.99 or newer (https://cli.github.com), signed in. */
import { spawnSync } from 'node:child_process';
import { mkdirSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import type { BrowserContextOptions } from '@playwright/test';

const root = fileURLToPath(new URL('../', import.meta.url));
const folder = join(root, 'recordings');
const [start, end] = ['<!-- recording:start -->', '<!-- recording:end -->'];
const MAX_MB = 10; // GitHub takes no larger video

/** Films a browser in the size of its screen, if RECORD says where to. It stops at each click for half a second to show it. */
export const filming = (size: BrowserContextOptions['viewport']): BrowserContextOptions =>
  (process.env.RECORD && size ? { recordVideo: { dir: process.env.RECORD, size, showActions: { style: { title: 'display: none', highlight: 'outline: 3px solid #e8590c' } } } } : {});

/** What one test left; tests/site.ts writes it. `shows` is what the test says about that person's video, in the order it happens. */
export interface Filmed { test: string; videos: { who: string; file: string; shows: string[] }[] }

/** The part of the description with the videos, each below what to look for in it. gh puts the uploaded video in place of each `![](file)`. */
export function section(filmed: Filmed[], commit: string) {
  const silent = filmed.flatMap(({ test, videos }) => videos.filter(({ shows }) => !shows.length).map(({ who }) => `"${test}" (${who})`));
  if (silent.length) throw new Error(`A reviewer cannot tell what these videos show: ${silent.join(', ')}. Say it in the test, before each part: shows(page, 'Student 1 confirms a seat')`);
  return [
    `Recorded at ${commit}, with made-up data.`,
    ...filmed.flatMap(({ test, videos }) => [
      `### ${test}`,
      ...videos.flatMap(({ who, file, shows }) => [`**${who}**`, shows.map((what, i) => `${i + 1}. ${what}`).join('\n'), `![](${file})`]),
    ]),
  ].join('\n\n');
}

/** The description with only the newest videos in it. The rest stays as it is. */
export function withRecording(body: string, videos: string) {
  const [from, to] = [body.indexOf(start), body.indexOf(end)];
  const part = `${start}\n\n${videos}\n\n${end}`;
  if (from >= 0 && to > from) return body.slice(0, from) + part + body.slice(to + end.length);
  return `${body.trimEnd()}\n\n## User-flow recording\n\n${part}\n`.trimStart();
}

/** Playwright searches with a regular expression, but names are given as they are written. */
export const search = (names: string[]) => names.map((name) => name.replace(/[\\^$.*+?()[\]{}|]/g, '\\$&')).join('|');

function run(command: string, args: string[], show = false, env: Record<string, string> = {}) {
  const { status, error, stdout } = spawnSync(command, args, {
    cwd: root, encoding: 'utf8', env: { ...process.env, ...env }, stdio: ['ignore', show ? 'inherit' : 'pipe', 'inherit'],
  });
  if (error) throw error;
  if (status !== 0) throw new Error(`${command} ${args.slice(0, 2).join(' ')} failed`);
  return stdout?.trim() ?? '';
}

function record(names: string[]) {
  if (!names.length) throw new Error('Say which browser test shows the change: npm run record -- "a whole round"');
  if (!run('gh', ['pr', 'edit', '--help']).includes('--attach')) throw new Error('This GitHub CLI cannot upload videos. Update it, for example with: brew upgrade gh');
  const pr = JSON.parse(run('gh', ['pr', 'view', '--json', 'number,headRefOid,url'])) as { number: number; headRefOid: string; url: string };
  if (run('git', ['status', '--porcelain']) || run('git', ['rev-parse', 'HEAD']) !== pr.headRefOid) {
    throw new Error('Commit and push first, so the videos show what is in the pull request');
  }

  rmSync(folder, { recursive: true, force: true });
  mkdirSync(folder);
  // Students on one device: the other projects repeat the same tests on other screens.
  const projects = ['page', 'e2e', 'student-phone-chromium'].map((name) => `--project=${name}`);
  run('npx', ['playwright', 'test', ...projects, '--grep', search(names)], true, { RECORD: folder });

  const filmed = readdirSync(folder).filter((file) => file.endsWith('.json')).sort()
    .map((file) => JSON.parse(readFileSync(join(folder, file), 'utf8')) as Filmed);
  const files = filmed.flatMap(({ videos }) => videos.map(({ file }) => file));
  if (!files.length) throw new Error('These tests opened no page of the site');
  const large = files.filter((file) => statSync(join(folder, file)).size > MAX_MB * 1e6);
  if (large.length) throw new Error(`Over ${MAX_MB} MB: ${large.join(', ')}. Choose a shorter test.`);

  // Read only now, so that nothing written meanwhile is lost.
  const { body } = JSON.parse(run('gh', ['pr', 'view', String(pr.number), '--json', 'body'])) as { body: string };
  writeFileSync(join(folder, 'description.md'), withRecording(body, section(filmed, pr.headRefOid)));
  run('gh', ['pr', 'edit', String(pr.number), '--body-file', join(folder, 'description.md'), ...files.flatMap((file) => ['--attach', join(folder, file)])]);
  console.log(`\n${files.length} videos are in ${pr.url}\nThey are also in ${folder}`);
}

if (import.meta.main) record(process.argv.slice(2));
