/* The site in Docker. It is only for this computer: there, anyone can sign in as anyone. See docs/adr/0040. */
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const root = new URL('../../', import.meta.url);
const read = (path: string) => readFileSync(new URL(path, root), 'utf8');
const compose = read('compose.yaml');

/** The parts of a compose file, and the lines of each. */
function partsOf(text: string) {
  const parts = new Map<string, string[]>();
  let name = '';
  for (const line of text.slice(text.indexOf('\nservices:')).split('\n').map((l) => l.replace(/(^|\s)#.*/, '').trimEnd())) {
    name = /^ {2}(\w+):$/.exec(line)?.[1] ?? name;
    if (name) parts.set(name, [...(parts.get(name) ?? []), line]);
  }
  return parts;
}

/** What is wrong with the ports of a compose file. This knows only the way compose.yaml writes them. */
function openPorts(text: string) {
  const found: string[] = [];
  for (const [name, lines] of partsOf(text)) {
    if (lines.some((line) => /network_mode/.test(line))) found.push(`${name}: no network_mode, because "host" opens every port`);
    const at = lines.findIndex((line) => /ports/.test(line));
    if (at < 0) continue;
    const end = lines.findIndex((line, i) => i > at && !/^ {5}/.test(line));
    const ports = lines.slice(at + 1, end < 0 ? undefined : end);
    if (name === 'database') found.push('database: no port, because it lets anyone read and change everything');
    else if (lines[at] !== '    ports:' || !ports.length || !ports.every((line) => /^ {6}- "127\.0\.0\.1:\d+:\d+"$/.test(line))) {
      found.push(`${name}: write each port as - "127.0.0.1:…:…"`);
    }
  }
  return found;
}

test('only this computer can open the site in Docker', () => {
  assert.deepEqual([...partsOf(compose).keys()], ['database', 'server', 'website']);
  assert.deepEqual(openPorts(compose), []);
  assert.equal(compose.match(/^ {4}ports:$/gm)?.length, 2, 'the website and the server');
});

test('every way to open a port to others is found', () => {
  const right = 'ports:\n      - "127.0.0.1:8080:8080"';
  assert.ok(compose.includes(right));
  for (const wrong of [
    'ports:\n      - "8080:8080"', 'ports:\n      - "0.0.0.0:8080:8080"', `${right}\n      - "81:81"`, 'ports:\n      - 8080', 'ports: ["8080:8080"]',
    'ports:\n      - target: 8080\n        published: 8080', 'network_mode: host',
  ]) assert.equal(openPorts(compose.replace(right, wrong)).length, 1, wrong);
  assert.equal(openPorts(compose.replace('    healthcheck:', `    ${right}\n    healthcheck:`)).length, 1, 'the database');
});

test('every part has a file named Dockerfile in its own folder, and does not run as root', () => {
  const folders = [...partsOf(compose)].map(([name, lines]) => {
    const folder = lines.map((line) => /^ {4}build: (\S+)$/.exec(line)?.[1]).find(Boolean);
    assert.ok(folder, `${name}: write only the folder, as build: ./${name}`);
    return folder;
  });
  const files = folders.map((folder) => `${folder}/Dockerfile`.replace(/^(\.\/)+/, '')).sort();
  const all = spawnSync('git', ['ls-files', '--cached', '--others', '--exclude-standard'], { cwd: fileURLToPath(root), encoding: 'utf8' }).stdout.split('\n');
  assert.deepEqual(all.filter((path) => /(^|[/.])Dockerfile/i.test(path)).sort(), files);
  for (const file of files) {
    const last = read(file).split(/^FROM /m).at(-1) as string;
    assert.match(last, /^USER (?!root|0\b)\w/m, `${file}: end with a USER that is not root`);
  }
});

test('Docker and the tests use the same database', () => {
  const [script, image] = [read('server/firestore.sh'), read('database/Dockerfile')];
  for (const setting of [/^name=(.+)$/m, /^sha256=(.+)$/m]) assert.ok(image.includes(setting.exec(script)?.[1] as string), `database/Dockerfile: ${setting}`);
});
