/* Builds the website from src/ into dist/. Run: npm run build
 * It runs twice: `--mode student` builds the student page on its own, so it holds no code of the teacher's. */
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig(({ mode }) => {
  const student = mode === 'student';
  return {
    root: 'src',
    plugins: [react()],
    build: {
      outDir: '../dist',
      emptyOutDir: false, // the other half is in there; package.json clears it first
      target: 'es2022',
      // The Excel reader is large, but teachers download it only when they open an Excel file.
      chunkSizeWarningLimit: 1000,
      // While scripts/coverage.ts records what the tests run, the code has to say which source file it came from.
      // Minified code cannot be matched with the source exactly.
      ...(process.env.COVERAGE ? { sourcemap: 'inline' as const, minify: false } : {}),
      rolldownOptions: { input: student ? ['src/student.html'] : ['src/index.html', 'src/signin.html'] },
      license: { fileName: `assets/licenses${student ? '-student' : ''}.md` },
    },
  };
});
