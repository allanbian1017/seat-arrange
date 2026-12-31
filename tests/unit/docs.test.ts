/* What the guides tell people to type works. Whether their sentences are still true, no program can decide; see AGENTS.md. */
import assert from 'node:assert/strict';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { test } from 'node:test';

const root = new URL('../../', import.meta.url);
const read = (path: string) => readFileSync(new URL(path, root), 'utf8');
// Not docs/adr: a decision keeps the commands of its time.
const guides = ['README.md', 'AGENTS.md', ...readdirSync(new URL('docs/', root)).filter((name) => name.endsWith('.md')).map((name) => `docs/${name}`)];

test('every command in the guides exists', () => {
  const { scripts } = JSON.parse(read('package.json')) as { scripts: Record<string, string> };
  const targets = new Set([...read('server/Makefile').matchAll(/^([a-z][\w-]*):/gm)].map((found) => found[1]));
  let commands = 0;
  for (const guide of guides) {
    const text = read(guide);
    const named = (command: RegExp) => [...text.matchAll(command)].map((found) => { commands++; return found[1] as string; });
    for (const name of named(/npm run (?:-s )?([\w:-]+)/g)) assert.ok(name in scripts, `${guide}: package.json has no script "${name}"`);
    for (const file of named(/bash (deploy\/[\w./-]+)/g)) assert.ok(existsSync(new URL(file, root)), `${guide}: there is no ${file}`);
    for (const name of named(/make -C server ([a-z][\w-]*)/g)) assert.ok(targets.has(name), `${guide}: server/Makefile has no "${name}"`);
  }
  assert.ok(commands > 30, 'hardly any command was found, so this test looks for the wrong thing');
});

test('commands to copy work in a fresh copy of this folder', () => {
  let blocks = 0;
  for (const guide of guides) {
    for (const [, block = ''] of read(guide).matchAll(/```sh\n([\s\S]*?)```/g)) {
      const uses = block.search(/npm (run|test)/);
      if (uses < 0) continue;
      blocks++;
      assert.match(block.slice(0, uses), /^\s*npm ci\b/m, `${guide}: put "npm ci" before the first npm command of\n${block}`);
    }
  }
  assert.ok(blocks > 0, 'no commands were found, so this test looks for the wrong thing');
});
