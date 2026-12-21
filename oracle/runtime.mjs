import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

export const root = fileURLToPath(new URL('../', import.meta.url));
const node = readFileSync(resolve(root, '.tool-versions'), 'utf8').trim().split(/\s+/)[1];
if (process.versions.node !== node) throw new Error(`Expected Node ${node}; use mise exec -- node`);

export const read = path => JSON.parse(readFileSync(resolve(root, path), 'utf8'));
export const write = (path, value) => writeFileSync(path, JSON.stringify(value, null, 2) + '\n');
export const current = read('oracle/pin.json');
const cache = resolve(root, '.oracle');
export const registry = 'https://registry.npmjs.org/marked';
export async function download(url) {
  const response = await fetch(url);
  if (!response.ok) throw new Error(`${url}: ${response.status}`);
  return Buffer.from(await response.arrayBuffer());
}

export async function runtime(pin = current, checkout = process.env.MARKED_CHECKOUT) {
  const { version, commit, integrity } = pin;
  const tag = `v${version}`;
  mkdirSync(cache, { recursive: true });
  if (!checkout) {
    checkout = resolve(cache, tag);
    if (!existsSync(checkout)) {
      execFileSync('git', ['init', '--quiet', checkout]);
      execFileSync('git', ['-C', checkout, 'fetch', '--quiet', '--depth=1', 'https://github.com/markedjs/marked',
        `refs/tags/${tag}:refs/tags/${tag}`]);
      execFileSync('git', ['-C', checkout, '-c', 'core.autocrlf=false', 'checkout', '--quiet', '--detach', tag]);
    }
  }
  const git = (...args) => execFileSync('git', ['-C', checkout, ...args], { encoding: 'utf8' }).trim();
  if (git('rev-parse', 'HEAD') !== commit || git('rev-parse', `refs/tags/${tag}^{commit}`) !== commit ||
      git('status', '--porcelain', '--untracked-files=all', '--', 'test/specs')) {
    throw new Error(`Expected clean ${tag} specs at ${commit}`);
  }
  const file = resolve(cache, `marked-${version}.tgz`);
  const tar = existsSync(file) ? readFileSync(file) : await download(`${registry}/-/marked-${version}.tgz`);
  if (`sha512-${createHash('sha512').update(tar).digest('base64')}` !== integrity) {
    throw new Error(`Integrity mismatch for marked ${version}`);
  }
  if (!existsSync(file)) writeFileSync(file, tar);
  const esm = execFileSync('tar', ['-xzOf', '-', 'package/lib/marked.esm.js'], { input: tar });
  // Lexer.js mangle() uses hex only when Math.random() > 0.5.
  Math.random = () => 0;
  const { marked } = await import(`data:text/javascript;base64,${esm.toString('base64')}`);
  function render(source, breaks) {
    const options = { gfm: true, pedantic: false, breaks };
    return { source, html: marked(source, options), options };
  }
  return { render, specs: resolve(checkout, 'test/specs') };
}
