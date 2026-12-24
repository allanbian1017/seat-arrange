import { relative } from 'node:path';
import type { TestEvent } from 'node:test/reporters';

function coverageRow(
  label: string,
  coverage: {
    coveredLinePercent: number;
    coveredBranchPercent: number;
    coveredFunctionPercent: number;
  },
): string {
  const { coveredLinePercent, coveredBranchPercent, coveredFunctionPercent } = coverage;
  return `| ${label} | ${coveredLinePercent.toFixed(2)}% | ${coveredBranchPercent.toFixed(2)}% | ${coveredFunctionPercent.toFixed(2)}% |`;
}

export default async function* coverageReporter(events: AsyncIterable<TestEvent>) {
  for await (const event of events) {
    if (event.type !== 'test:coverage') continue;

    const { files, totals, workingDirectory } = event.data.summary;
    const rows = files.map((file) => {
      const path = relative(workingDirectory, file.path).replace(/[\r\n`]/g, ' ').replaceAll('|', '\\|');
      return coverageRow(`\`${path}\``, file);
    });

    yield [
      '## Unit test coverage',
      '',
      'Coverage for TypeScript source files loaded by the Node unit tests.',
      '',
      '| File | Lines | Branches | Functions |',
      '| --- | ---: | ---: | ---: |',
      coverageRow('**Total**', totals),
      ...rows,
      '',
    ].join('\n');
  }
}
