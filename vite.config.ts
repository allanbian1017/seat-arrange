/* Builds the website from src/ into dist/. Run: npm run build */
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig({
  root: 'src',
  plugins: [react()],
  build: {
    outDir: '../dist',
    emptyOutDir: true,
    target: 'es2022',
    // The Excel reader is large, but teachers download it only when they open an Excel file.
    chunkSizeWarningLimit: 1000,
    // While scripts/coverage.ts records what the tests run, the code has to say which source file it came from.
    // Minified code cannot be matched with the source exactly.
    ...(process.env.COVERAGE ? { sourcemap: 'inline' as const, minify: false } : {}),
    rolldownOptions: { input: ['src/index.html', 'src/signin.html'] },
    license: { fileName: 'assets/licenses.md' },
  },
});
