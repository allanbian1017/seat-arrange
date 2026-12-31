/* Which page belongs to an address, and what a browser may do there. Cloudflare reads the same two files. */
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { headersOf, pageOf } from '../../scripts/hosting.ts';

const read = (name: string) => readFileSync(new URL(`../../src/${name}`, import.meta.url), 'utf8');
const [headers, redirects] = [read('_headers'), read('_redirects')];
const policy = (path: string) => headersOf(headers, path).get('Content-Security-Policy') ?? '';

test('addresses that share a page', () => {
  assert.equal(pageOf(redirects, '/c/q7bc26kwc7rd'), '/student');
  assert.equal(pageOf(redirects, '/admin'), '/');
  assert.equal(pageOf(redirects, '/sign-in'), '/sign-in');
});

test('a page finds its program at every address that shows it', () => {
  for (const page of ['index', 'sign-in', 'student']) {
    const [, src = ''] = /<script type="module" src="([^"]*)"/.exec(read(`${page}.html`)) ?? [];
    assert.match(src, /^\/\w/, `${page}.html: begin the address with "/", or npm run dev looks for it in /c/ on a class link`);
  }
});

test('only the sign-in page may contact Google', () => {
  assert.match(policy('/sign-in'), /script-src 'self' https:\/\/accounts\.google\.com/);
  assert.equal(headersOf(headers, '/sign-in').get('Cross-Origin-Opener-Policy'), 'same-origin-allow-popups');
  for (const path of ['/', '/admin', '/c/q7bc26kwc7rd']) assert.doesNotMatch(policy(path), /google/, path);
});

// Word for word, so that nobody loosens a policy without noticing. Only Google's button needs 'unsafe-inline': ADR 0048.
test('what each page may do is exactly this', () => {
  const ours = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; connect-src %VITE_API_ORIGIN%; "
    + "form-action 'self'; base-uri 'none'; frame-ancestors 'none'";
  for (const path of ['/', '/admin', '/student', '/c/q7bc26kwc7rd', '/assets/index-12345678.js']) assert.equal(policy(path), ours, path);
  assert.equal(policy('/sign-in'), "default-src 'none'; script-src 'self' https://accounts.google.com/gsi/client; "
    + "style-src 'self' 'unsafe-inline' https://accounts.google.com/gsi/style; img-src 'self' data:; "
    + "connect-src %VITE_API_ORIGIN% https://accounts.google.com/gsi/; frame-src https://accounts.google.com/gsi/; "
    + "form-action 'self'; base-uri 'none'; frame-ancestors 'none'");
});

test('every page gets exactly one policy, and may talk only to our server', () => {
  for (const path of ['/', '/admin', '/sign-in', '/c/q7bc26kwc7rd', '/assets/index-12345678.js']) {
    assert.match(policy(path), /^default-src 'none'; [^,]*connect-src %VITE_API_ORIGIN%[^,]*frame-ancestors 'none'$/, path);
    assert.equal(headersOf(headers, path).get('X-Content-Type-Options'), 'nosniff');
  }
});

test('browsers keep only files whose name changes with their content', () => {
  assert.equal(headersOf(headers, '/').get('Cache-Control'), 'no-cache, no-transform');
  assert.equal(headersOf(headers, '/assets/index-12345678.js').get('Cache-Control'), 'public, max-age=31536000, immutable');
});
