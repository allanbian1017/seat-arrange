/* The site in Docker. It is only for this computer: there, anyone can sign in as anyone. See docs/adr/0040. */
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { test } from 'node:test';

const compose = readFileSync(new URL('../../compose.yaml', import.meta.url), 'utf8');

test('every part has a Dockerfile of its own', () => {
  const parts = [...compose.matchAll(/^ {2}(\w+):.*\n {4}build: \{ dockerfile: docker\/(\w+)\.Dockerfile \}$/gm)];
  assert.deepEqual(parts.map(([, service]) => service), [...compose.matchAll(/^ {2}(\w+):/gm)].map(([, service]) => service), 'write build: { dockerfile: docker/….Dockerfile } first');
  for (const [, service, file] of parts) assert.equal(file, service, 'the file is named after its part');
  assert.deepEqual(readdirSync(new URL('../../docker/', import.meta.url)).sort(), parts.map(([, name]) => `${name}.Dockerfile`).sort());
});

/** What is wrong with the ports of a compose file. This knows only the way compose.yaml writes them. */
function openPorts(text: string) {
  const found: string[] = [];
  let service = '';
  for (const line of text.split('\n').map((l) => l.replace(/(^|\s)#.*/, ''))) {
    service = /^ {2}(\w+):/.exec(line)?.[1] ?? service;
    if (/network_mode/.test(line)) found.push(`${service}: no network_mode, because "host" opens every port`);
    if (!/ports/.test(line)) continue;
    if (service === 'database') found.push('database: no port, because it lets anyone read and change everything');
    else if (!/^ {4}ports: \['127\.0\.0\.1:\d+:\d+'\]$/.test(line.trimEnd())) found.push(`${service}: write ports: ['127.0.0.1:…:…']`);
  }
  return found;
}

test('only this computer can open the site in Docker', () => {
  assert.deepEqual(openPorts(compose), []);
  assert.equal(compose.match(/^ {4}ports:/gm)?.length, 2, 'the website and the server');
});

test('every way to open a port to others is found', () => {
  const right = "ports: ['127.0.0.1:8080:8080']";
  assert.ok(compose.includes(right));
  for (const wrong of ["ports: ['8080:8080']", "ports: ['0.0.0.0:8080:8080']", "ports: ['127.0.0.1:8080:8080', '81:81']", 'ports: [8080]', "ports:\n      - '8080:8080'", 'network_mode: host']) {
    assert.equal(openPorts(compose.replace(right, wrong)).length, 1, wrong);
  }
  assert.equal(openPorts(compose.replace('    healthcheck:', `    ${right}\n    healthcheck:`)).length, 1, 'the database');
});
