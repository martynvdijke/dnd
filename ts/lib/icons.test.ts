// @ts-ignore — node builtins for test-time filesystem walk
import { readFileSync, readdirSync } from 'node:fs';
// @ts-ignore — node builtins
import { join, relative } from 'node:path';
import { describe, it, expect } from 'vitest';

// Font Awesome style, sizing and animation utility classes. They are not
// glyph names, so the icon-name check below does not require them in the CSS.
const UTILITY_CLASSES = new Set([
  'fa-solid', 'fa-regular', 'fa-brands',
  'fa-fw', 'fa-xs', 'fa-sm', 'fa-lg', 'fa-xl', 'fa-2xl', 'fa-2xs',
  'fa-1x', 'fa-2x', 'fa-3x', 'fa-4x', 'fa-5x', 'fa-6x', 'fa-7x', 'fa-8x', 'fa-9x', 'fa-10x',
  'fa-spin', 'fa-spin-pulse', 'fa-spin-reverse', 'fa-pulse',
  'fa-beat', 'fa-beat-fade', 'fa-fade', 'fa-bounce', 'fa-shake', 'fa-flip',
  'fa-rotate-90', 'fa-rotate-180', 'fa-rotate-270', 'fa-rotate-by',
  'fa-stack', 'fa-stack-1x', 'fa-stack-2x', 'fa-inverse',
]);

const EXCLUDED_DIRS = new Set([
  '.slim', 'vendor', 'node_modules', 'dist', 'openspec', 'mobile', 'test-results',
]);

function walk(dir: string, exts: string[]): string[] {
  const out: string[] = [];
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    if (EXCLUDED_DIRS.has(e.name)) continue;
    const p = join(dir, e.name);
    if (e.isDirectory()) out.push(...walk(p, exts));
    else if (e.isFile() && exts.some((ext) => e.name.endsWith(ext))) out.push(p);
  }
  return out;
}

function topLevelFiles(dir: string, ext: string): string[] {
  const out: string[] = [];
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    if (e.isFile() && e.name.endsWith(ext)) out.push(join(dir, e.name));
  }
  return out;
}

describe('Font Awesome icon guard', () => {
  it('every icon class used in source is defined by the vendored Font Awesome CSS', () => {
    // @ts-ignore — node global (no @types/node)
    const root = process.cwd();

    const css = readFileSync(
      join(root, 'static/vendor/fontawesome/css/all.min.css'),
      'utf8',
    );
    const defined = new Set<string>();
    for (const m of css.matchAll(/\.fa-([a-z0-9-]+)/g)) {
      defined.add(`fa-${m[1]}`);
    }

    const files = [
      ...walk(join(root, 'ts'), ['.ts']),
      ...walk(join(root, 'handlers'), ['.go', '.html']),
      ...walk(join(root, 'registry'), ['.go']),
      ...topLevelFiles(join(root, 'static'), '.html'),
      ...topLevelFiles(root, '.go'),
    ];

    // Match whole class tokens (including hyphenated names like fa-dice-d20).
    const tokenRe = /\bfa-[a-z0-9]+(?:-[a-z0-9]+)*/g;
    const missing: string[] = [];
    let tokenCount = 0;

    for (const file of files) {
      const src = readFileSync(file, 'utf8');
      for (const m of src.matchAll(tokenRe)) {
        const token = m[0];
        // Skip font file names such as fa-solid-900.woff2.
        if (src.slice(m.index + token.length, m.index + token.length + 5) === '.woff') continue;
        tokenCount++;
        if (defined.has(token) || UTILITY_CLASSES.has(token)) continue;
        missing.push(`${relative(root, file)}: ${token}`);
      }
    }

    expect(tokenCount).toBeGreaterThan(100);
    expect(
      missing,
      `Undefined Font Awesome icon class(es):\n${missing.join('\n')}`,
    ).toEqual([]);
  });
});
