import { spawn } from 'node:child_process';
import { createHash } from 'node:crypto';
import { resolve } from 'node:path';
import { createInterface } from 'node:readline';
import { read, root, runtime, write } from './runtime.mjs';

const budget = Number(process.argv[2] ?? 200000);
if (!Number.isSafeInteger(budget) || budget < 1) throw new Error('Expected a positive input count');
const { render } = await runtime();
const seeds = Object.entries(read('testdata/specs.json')).filter(([k]) => k.endsWith('/default')).map(([, v]) => v.source);
const corpus = read('testdata/fuzz.json');
let state = 0x43ab19;
function int(n) {
  state ^= state << 13;
  state ^= state >>> 17;
  state ^= state << 5;
  return (state >>> 0) % n;
}
const pick = values => values[int(values.length)];
const run = () => pick(['*', '_', '`', '~']).repeat(1 + int(5));
const word = () => pick(['word', '42', 'é', '字', '“hi”', '—', '。', '🙂', '&amp;', 'a_b', 'a@b.test']);
const br = () => pick(['\n', '  \n', '\t\n', '\\\n', '\r\n']);
function inline(depth) {
  const a = word();
  if (!depth) return a;
  const b = inline(depth - 1);
  const d = run();
  return pick([`${d}${b}${d}`, `${a}${d}${b}${run()}`, `[${b}](/u(${a}) "title")`,
    `![${b}](<a b>)`, `[${b}][ref]`, `${a}${br()}${b}`, `<i>${b}</i>`, `\\${d}${b}`, `${a}\t${b}`]);
}
function input() {
  if (!int(8)) {
    const chars = Array.from(pick(seeds));
    chars.splice(int(chars.length + 1), int(3), pick([run(), br(), '\t', word(), '[ref]', '\\', '|', '> ']));
    return chars.join('');
  }
  const a = inline(1 + int(3)), b = inline(1 + int(2));
  const marker = pick(['-', '*', '+', '1.', '2)']);
  const pad = pick([' ', '  ', '\t']);
  return pick([`${a} ${b}`, `${a}${br()}${b}`, `> ${a}\n> > ${b}`, `${marker}${pad}${a}\n${marker} ${b}`,
    `- [x] ${a}\n  - ${b}`, `| ${a} | b |\n| :- | -: |\n| ${b} | c |`, `<div>\n${a}\n</div>\n\n${b}`,
    `<!-- ${a} -->\n${b}`, `${a}\n\n[ref]: /a(b) 't'\n\n${b}`, `# ${a}\n\n${b}`, `~~~ lang\n${a}\n~~~\n${b}`]);
}

const go = spawn('go', ['run', 'oracle/compare.go'], { cwd: root, stdio: ['pipe', 'pipe', 'inherit'] });
const lines = createInterface({ input: go.stdout })[Symbol.asyncIterator]();
async function compare(batch) {
  go.stdin.write(JSON.stringify(batch) + '\n');
  const line = await lines.next();
  if (line.done) throw new Error('Go comparator stopped');
  return JSON.parse(line.value);
}

// Delete progressively smaller chunks, never splitting a Unicode code point.
async function minimize({ source, options }) {
  let chars = Array.from(source);
  for (let size = Math.ceil(chars.length / 2); size; size = Math.floor(size / 2)) {
    for (let i = 0; i < chars.length;) {
      const candidate = chars.slice(0, i).concat(chars.slice(i + size));
      if ((await compare([render(candidate.join(''), options.breaks)])).length) {
        chars = candidate;
        i = 0;
      } else {
        i += size;
      }
    }
  }
  return render(chars.join(''), options.breaks);
}

let failures = 0, added = 0;
const seen = new Set();
try {
  while (seen.size < budget) {
    const batch = [];
    while (batch.length < 512 && seen.size < budget) {
      const source = input();
      if (seen.has(source)) continue;
      seen.add(source);
      batch.push(render(source, false), render(source, true));
    }
    const failed = await compare(batch);
    failures += failed.length;
    for (const index of failed) {
      const tc = await minimize(batch[index]);
      const key = createHash('sha256').update(tc.source).digest('hex').slice(0, 16) + (tc.options.breaks ? '/breaks' : '/default');
      if (!corpus[key]) {
        corpus[key] = tc;
        added++;
      }
    }
    if (failed.length) write(resolve(root, 'testdata/fuzz.json'), corpus);
  }
} finally {
  go.stdin.end();
}
console.log(`${seen.size} sources, ${seen.size * 2} comparisons, ${failures} mismatches, ${added} new regressions`);
if (failures) process.exitCode = 1;
