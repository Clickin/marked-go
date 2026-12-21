import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { resolve } from 'node:path';
import { generate, originalCases, suites } from './fixtures.mjs';
import { current, root, runtime } from './runtime.mjs';

const args = process.argv.slice(2);
const checkout = args.find(arg => !arg.startsWith('--'));
const mode = args.find(arg => arg.startsWith('--'));
if (args.length !== Number(!!checkout) + Number(!!mode) || ![undefined, '--original', '--check'].includes(mode)) {
  throw new Error('Usage: node oracle/generate.mjs [checkout] [--check|--original]');
}
const oracle = await runtime(current, checkout);
const target = resolve(root, 'testdata');
if (mode === '--original') {
  process.stdout.write(JSON.stringify(originalCases(oracle)));
} else if (mode === '--check') {
  const tmp = mkdtempSync(resolve(root, '.oracle/check-'));
  try {
    generate(oracle, tmp);
    for (const suite of suites) {
      const file = `${suite}.json`;
      const diff = spawnSync('diff', ['-u', resolve(target, file), resolve(tmp, file)], { stdio: 'inherit' });
      if (diff.error) throw diff.error;
      if (diff.status !== 0) process.exitCode = 1;
    }
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
} else {
  generate(oracle, target);
}
