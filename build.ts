/* Makes upload/seating-chart, the folder to put on a web server. Run: npm run build
 * The browser tests pass --test to build into .test-site, so they never touch the upload folder. */
import { createHash } from 'node:crypto';
import { cpSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { build } from 'esbuild';

const root = fileURLToPath(new URL('.', import.meta.url));
const testing = process.argv.includes('--test');
const out = `${root}${testing ? '.test-site' : 'upload/seating-chart'}/`;

rmSync(out, { recursive: true, force: true });
mkdirSync(out, { recursive: true });
// The page loads the Excel reader on its own, only when needed, so it stays a separate file.
const excel = `${root}node_modules/xlsx/`;
cpSync(`${excel}dist/xlsx.full.min.js`, `${out}vendor/xlsx.full.min.js`);
cpSync(`${excel}LICENSE`, `${out}vendor/LICENSE`);
cpSync(`${root}src/style.css`, `${out}style.css`);
// One plain script rather than a module, because browsers block modules on pages opened by double-click.
await build({
  entryPoints: [`${root}src/app.ts`],
  outfile: `${out}app.js`,
  bundle: true,
  format: 'iife',
  target: 'es2022',
  charset: 'utf8',
  logLevel: 'warning',
  // Tells which source file each part came from, so scripts/coverage.ts can record what the tests run.
  sourcemap: testing && process.env.COVERAGE ? 'inline' : false,
});

// A version on each link stops browsers from mixing cached files with new ones after an update.
let html = readFileSync(`${root}src/index.html`, 'utf8');
for (const file of ['style.css', 'app.js']) {
  const version = createHash('sha256').update(readFileSync(out + file)).digest('hex').slice(0, 8);
  if (!html.includes(`"${file}"`)) throw new Error(`index.html does not link to ${file}`);
  html = html.replace(`"${file}"`, `"${file}?v=${version}"`);
}
writeFileSync(`${out}index.html`, html);
console.log(`${testing ? 'Built for testing' : 'Ready to upload'}: ${out}`);
