/* Serves the built website on this computer the way Cloudflare does: which page belongs to an address, and what a
 * browser may do there. Both come from src/_redirects and src/_headers, in Cloudflare's own format:
 * https://developers.cloudflare.com/workers/static-assets/headers/ and …/redirects/
 * This knows only the parts of the format that those two files use. */
import { readFileSync } from 'node:fs';
import { readFile } from 'node:fs/promises';
import { createServer, type Server } from 'node:http';
import { extname } from 'node:path';

const fits = (pattern: string, path: string) =>
  pattern.endsWith('*') ? path.startsWith(pattern.slice(0, -1)) : pattern === path;

const linesOf = (text: string) => text.split('\n').filter((line) => line.trim() && !line.startsWith('#'));

/** Which address to answer with. The browser does not notice, so these all have to be "200". */
export function pageOf(redirects: string, path: string) {
  for (const line of linesOf(redirects)) {
    const [from = '', to = '', status] = line.split(/\s+/);
    if (status !== '200') throw new Error(`Only 200 is known here: ${line}`);
    if (fits(from, path)) return to;
  }
  return path;
}

/** Rules add to each other: a second value for a header joins the first one, unless "! Name" removes that. */
export function headersOf(headers: string, path: string) {
  const found = new Headers();
  let applies = false;
  for (const line of linesOf(headers)) {
    if (!line.startsWith(' ')) applies = fits(line.trim(), path);
    else if (applies && line.trim().startsWith('! ')) found.delete(line.trim().slice(2));
    else if (applies) {
      const at = line.indexOf(':');
      found.append(line.slice(0, at).trim(), line.slice(at + 1).trim());
    }
  }
  return found;
}

const TYPES: Record<string, string> = {
  '.html': 'text/html; charset=utf-8', '.js': 'text/javascript; charset=utf-8', '.css': 'text/css; charset=utf-8', '.md': 'text/markdown; charset=utf-8',
};

/** Tests run several servers next to each other, but build the website once. So this puts the address of the server
 *  into the pages in place of the one they were built with. */
export function serveWebsite(folder: string, port: number, builtWith: string, api: string): Promise<Server> {
  const text = (name: string) => readFileSync(`${folder}/${name}`, 'utf8').replaceAll(builtWith, api);
  const [redirects, headers] = [text('_redirects'), text('_headers')];
  const server = createServer(async (request, answer) => {
    const path = new URL(request.url ?? '/', 'http://localhost').pathname;
    const page = pageOf(redirects, path);
    const name = page === '/' ? '/index.html' : extname(page) ? page : `${page}.html`;
    try {
      if (path.startsWith('/_') || path.includes('..') || path.endsWith('.html')) throw new Error('not a page');
      const content = await readFile(folder + name);
      answer.writeHead(200, { ...Object.fromEntries(headersOf(headers, path)), 'Content-Type': TYPES[extname(name)] });
      answer.end(name.endsWith('.html') ? content.toString().replaceAll(builtWith, api) : content);
    } catch { answer.writeHead(404).end(); }
  });
  return new Promise((resolve, reject) => {
    server.once('error', reject).listen(port, '127.0.0.1', () => resolve(server));
  });
}
