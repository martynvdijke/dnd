import { defineConfig } from 'vite';
import { resolve } from 'path';

const dir = import.meta.dirname;

export default defineConfig({
  // Built files are served from /static/js (see static/*.html), so Vite's
  // preload helper must resolve chunk URLs under that prefix, not '/'.
  base: '/static/js/',
  build: {
    outDir: 'static/js',
    emptyOutDir: true,
    rollupOptions: {
      input: {
        app: resolve(dir, 'ts/app.ts'),
        admin: resolve(dir, 'ts/admin.ts'),
        pwa: resolve(dir, 'ts/pwa.ts'),
        setup: resolve(dir, 'ts/setup.ts'),
        login: resolve(dir, 'ts/login.ts'),
        reset: resolve(dir, 'ts/reset.ts'),
      },
      output: {
        entryFileNames: '[name].js',
        chunkFileNames: 'chunks/[name]-[hash].js',
        format: 'es',
        manualChunks(id) {
          if (id.includes('ts/lib/') || id.includes('dompurify')) return 'shared';
          if (id.includes('node_modules/leaflet')) return 'leaflet';
          if (
            id.includes('node_modules/d3') ||
            id.includes('node_modules/internmap') ||
            id.includes('node_modules/delaunator') ||
            id.includes('node_modules/robust-predicates')
          ) return 'd3';
          if (id.includes('node_modules/chart.js') || id.includes('node_modules/@kurkle')) return 'chart';
        },
      },
    },
    sourcemap: false,
    minify: true,
  },
});
