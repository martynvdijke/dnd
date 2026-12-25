// Copies the frontend's third-party runtime assets from node_modules into
// static/vendor so the app has no runtime CDN dependencies. The output is
// generated at build time and is gitignored; it is embedded into the Go
// binary via //go:embed in main.go.
import fs from 'node:fs';
import path from 'node:path';

const root = path.resolve(import.meta.dirname, '..');
const nodeModules = path.join(root, 'node_modules');
const outDir = path.join(root, 'static', 'vendor');

function copy(from, to) {
  fs.mkdirSync(path.dirname(to), { recursive: true });
  fs.copyFileSync(path.join(nodeModules, from), to);
}

function copyDir(from, to, filter) {
  const src = path.join(nodeModules, from);
  fs.mkdirSync(to, { recursive: true });
  let count = 0;
  for (const name of fs.readdirSync(src)) {
    if (filter && !filter(name)) continue;
    const stat = fs.statSync(path.join(src, name));
    if (!stat.isFile()) continue;
    fs.copyFileSync(path.join(src, name), path.join(to, name));
    count++;
  }
  return count;
}

function copyOptional(from, to) {
  const src = path.join(nodeModules, from);
  if (!fs.existsSync(src)) return false;
  fs.mkdirSync(path.dirname(to), { recursive: true });
  fs.copyFileSync(src, to);
  return true;
}

fs.rmSync(outDir, { recursive: true, force: true });
fs.mkdirSync(outDir, { recursive: true });

const generated = [];

// Bootstrap CSS + JS bundle
copy('bootstrap/dist/css/bootstrap.min.css', path.join(outDir, 'bootstrap', 'bootstrap.min.css'));
generated.push('bootstrap/bootstrap.min.css');
copy('bootstrap/dist/js/bootstrap.bundle.min.js', path.join(outDir, 'bootstrap', 'bootstrap.bundle.min.js'));
generated.push('bootstrap/bootstrap.bundle.min.js');

// Font Awesome CSS + woff2 webfonts (the 7.x CSS only references .woff2)
copy('@fortawesome/fontawesome-free/css/all.min.css', path.join(outDir, 'fontawesome', 'css', 'all.min.css'));
generated.push('fontawesome/css/all.min.css');
const webfonts = copyDir(
  '@fortawesome/fontawesome-free/webfonts',
  path.join(outDir, 'fontawesome', 'webfonts'),
  (name) => name.endsWith('.woff2'),
);
for (const name of fs.readdirSync(path.join(outDir, 'fontawesome', 'webfonts'))) {
  generated.push(`fontawesome/webfonts/${name}`);
}

// Leaflet CSS + images (the CSS references ./images relative to its location)
copy('leaflet/dist/leaflet.css', path.join(outDir, 'leaflet', 'leaflet.css'));
generated.push('leaflet/leaflet.css');
const leafletImages = copyDir('leaflet/dist/images', path.join(outDir, 'leaflet', 'images'));
for (const name of fs.readdirSync(path.join(outDir, 'leaflet', 'images'))) {
  generated.push(`leaflet/images/${name}`);
}

// HTMX + Sortable
copy('htmx.org/dist/htmx.min.js', path.join(outDir, 'htmx.min.js'));
generated.push('htmx.min.js');
copy('sortablejs/Sortable.min.js', path.join(outDir, 'sortable.min.js'));
generated.push('sortable.min.js');

// PDF.js (loaded on demand by the PDF viewer modal; v6 ships ES modules)
copy('pdfjs-dist/build/pdf.min.mjs', path.join(outDir, 'pdfjs', 'pdf.min.mjs'));
generated.push('pdfjs/pdf.min.mjs');
copy('pdfjs-dist/build/pdf.worker.min.mjs', path.join(outDir, 'pdfjs', 'pdf.worker.min.mjs'));
generated.push('pdfjs/pdf.worker.min.mjs');

// Third-party licenses (best effort)
const licenses = [
  ['bootstrap/LICENSE', 'bootstrap/LICENSE'],
  ['@fortawesome/fontawesome-free/LICENSE.txt', 'fontawesome/LICENSE.txt'],
  ['leaflet/LICENSE', 'leaflet/LICENSE'],
  ['htmx.org/LICENSE', 'htmx/LICENSE'],
  ['sortablejs/LICENSE', 'sortablejs/LICENSE'],
  ['pdfjs-dist/LICENSE', 'pdfjs/LICENSE'],
];
const copiedLicenses = [];
for (const [from, to] of licenses) {
  if (copyOptional(from, path.join(outDir, to))) copiedLicenses.push(to);
}

console.log(`build-vendor: generated ${generated.length} files in static/vendor`);
console.log(`  web fonts: ${webfonts}, leaflet images: ${leafletImages}, pdfjs modules: 2`);
console.log(`  licenses: ${copiedLicenses.join(', ') || 'none'}`);
for (const file of generated) console.log(`  - ${file}`);
