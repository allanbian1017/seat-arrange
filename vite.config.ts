/* Builds the website from src/ into dist/. Run: npm run build
 * It runs twice: `--mode student` builds the student page on its own, so it holds no code of the teacher's.
 * VITE_API_ORIGIN is the address of the server. Without it, the website uses the one of npm run dev. */
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import react from '@vitejs/plugin-react';
import { defineConfig, type Plugin } from 'vite';
import { pageOf } from './scripts/hosting.ts';

process.env.VITE_API_ORIGIN ??= 'http://localhost:8080';
const api = process.env.VITE_API_ORIGIN;

const file = (name: string) => fileURLToPath(new URL(`src/${name}`, import.meta.url));
const rules = (name: string) => readFileSync(file(name), 'utf8').replaceAll('%VITE_API_ORIGIN%', api);

/** The rules for the pages: to Cloudflare with the build, and which page to show also in `npm run dev`. */
const hosting: Plugin = {
  name: 'hosting',
  generateBundle() {
    for (const fileName of ['_headers', '_redirects']) this.emitFile({ type: 'asset', fileName, source: rules(fileName) });
  },
  configureServer({ middlewares }) {
    middlewares.use((request, _, next) => { request.url = pageOf(rules('_redirects'), request.url ?? '/'); next(); });
  },
};

export default defineConfig(({ mode }) => {
  const student = mode === 'student';
  return {
    root: 'src',
    appType: 'mpa',
    plugins: student ? [react()] : [react(), hosting],
    build: {
      outDir: '../dist',
      emptyOutDir: false, // the other half is in there; package.json clears it first
      target: 'es2022',
      // The Excel reader is large, but teachers download it only when they open an Excel file.
      chunkSizeWarningLimit: 1000,
      // While scripts/coverage.ts records what the tests run, the code has to say which source file it came from.
      // Minified code cannot be matched with the source exactly.
      ...(process.env.COVERAGE ? { sourcemap: 'inline' as const, minify: false } : {}),
      rolldownOptions: { input: (student ? ['student.html'] : ['index.html', 'sign-in.html']).map(file) },
      license: { fileName: `assets/licenses${student ? '-student' : ''}.md` },
    },
  };
});
