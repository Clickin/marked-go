import { readFileSync, readdirSync } from 'node:fs';
import { resolve } from 'node:path';
import { read, write } from './runtime.mjs';

function specCases({ render, specs }, original) {
  const cases = {};
  function add(name, source) {
    for (const breaks of [false, true]) {
      const key = `${name}/${breaks ? 'breaks' : 'default'}`;
      if (cases[key]) throw new Error(`Duplicate example: ${key}`);
      cases[key] = render(source, breaks);
    }
  }
  if (!original) {
    for (const suite of ['commonmark', 'gfm']) {
      const dir = resolve(specs, suite);
      const files = readdirSync(dir).filter(f => f.startsWith(`${suite}.`) && f.endsWith('.json'));
      if (files.length !== 1) throw new Error(`Review ${suite} spec layout`);
      const examples = read(resolve(dir, files[0]));
      if (!examples.length) throw new Error(`Empty ${suite} suite`);
      for (const { example, markdown } of examples) add(`${suite}/${example}`, markdown);
    }
  }
  const suite = original ? 'original' : 'new';
  const dir = resolve(specs, suite);
  const files = readdirSync(dir).filter(f => f.endsWith('.md')).sort();
  if (!files.length) throw new Error(`Review ${suite} spec layout`);
  for (const file of files) {
    let source = readFileSync(resolve(dir, file), 'utf8');
    const header = /^---\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)/.exec(source);
    if (header) {
      if (/^pedantic: true\s*$/m.test(header[1])) continue;
      source = source.slice(header[0].length);
    }
    add(`${suite}/${file.slice(0, -3)}`, source);
  }
  return cases;
}

export const originalCases = oracle => specCases(oracle, true);
export const suites = ['specs', 'fuzz', 'plain'];
export function generate(oracle, target) {
  write(resolve(target, 'specs.json'), specCases(oracle, false));
  for (const suite of ['fuzz', 'plain']) {
    const cases = read(`testdata/${suite}.json`);
    for (const [name, tc] of Object.entries(cases)) {
      const result = oracle.render(tc.source, suite === 'plain' || tc.options.breaks);
      cases[name] = suite === 'plain' ? { source: tc.source, html: result.html } : result;
    }
    write(resolve(target, `${suite}.json`), cases);
  }
}
