import { test, expect } from './fixtures.js';
import { login, waitLoadingDone } from './helpers.js';
import type { Page, Request, Response } from '@playwright/test';

type NetworkLog = {
  requests: string[];
  external: string[];
  failed: { url: string; failure: string | null }[];
  responses: Map<string, number>;
  pageErrors: string[];
};

function track(page: Page, baseURL: string | undefined): NetworkLog {
  const origin = new URL(baseURL || 'http://localhost:6270').origin;
  const log: NetworkLog = {
    requests: [],
    external: [],
    failed: [],
    responses: new Map(),
    pageErrors: [],
  };
  const recordRequest = (req: Request) => {
    const url = req.url();
    if (url.startsWith('data:') || url.startsWith('blob:')) return;
    log.requests.push(url);
    try {
      const parsed = new URL(url);
      if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
        if (parsed.origin !== origin) log.external.push(url);
      }
    } catch {
      // ignore malformed URLs
    }
  };
  page.on('request', recordRequest);
  page.on('requestfailed', (req) => {
    // Navigation-triggered aborts (e.g. the login redirect aborting an
    // in-flight fetch) are expected browser behavior, not asset failures.
    const failure = req.failure()?.errorText ?? null;
    if (failure === 'net::ERR_ABORTED') return;
    log.failed.push({ url: req.url(), failure });
  });
  page.on('response', (res: Response) => {
    log.responses.set(res.url(), res.status());
  });
  page.on('pageerror', (err) => {
    log.pageErrors.push(String(err));
  });
  return log;
}

async function waitFonts(page: Page) {
  await page.evaluate(() => document.fonts.ready.then(() => undefined));
}

function expectNoExternalOrFailed(log: NetworkLog) {
  expect(log.external, `external requests: ${log.external.join(', ')}`).toEqual([]);
  expect(log.failed, `failed requests: ${JSON.stringify(log.failed)}`).toEqual([]);
}

test.describe('Self-hosted vendor assets', () => {
  test('login page loads no external resources and uses local vendor assets', async ({ page, baseURL }) => {
    const log = track(page, baseURL);
    const resp = await page.goto('/login', { waitUntil: 'load' });
    expect(resp?.status()).toBe(200);
    await waitFonts(page);

    expectNoExternalOrFailed(log);
    expect(log.pageErrors).toEqual([]);

    // Every external stylesheet/script must be served from /static/.
    const externalLinks = await page.locator('link[rel="stylesheet"][href], script[src]').evaluateAll((els) =>
      els.map((el) => el.getAttribute('href') || el.getAttribute('src') || ''),
    );
    for (const ref of externalLinks) {
      expect(ref, `unexpected asset reference ${ref}`).toMatch(/^\/static\//);
    }

    // Bootstrap CSS applied and local Font Awesome webfont available.
    const bootstrapApplied = await page.evaluate(() => {
      const card = document.querySelector('.card');
      if (!card) return false;
      return getComputedStyle(card).borderRadius !== '0px';
    });
    expect(bootstrapApplied).toBe(true);
    await expect(page.locator('.fa-key')).toBeVisible();
    const iconFont = await page.locator('.fa-key').evaluate((el) => getComputedStyle(el, '::before').fontFamily);
    expect(iconFont).toContain('Font Awesome');
  });

  test('authenticated app loads all vendor assets locally', async ({ page, baseURL }) => {
    const log = track(page, baseURL);
    await login(page);
    await waitLoadingDone(page);
    await waitFonts(page);

    expectNoExternalOrFailed(log);
    expect(log.pageErrors).toEqual([]);

    const required = [
      '/static/vendor/bootstrap/bootstrap.min.css',
      '/static/vendor/bootstrap/bootstrap.bundle.min.js',
      '/static/vendor/fontawesome/css/all.min.css',
      '/static/vendor/leaflet/leaflet.css',
      '/static/vendor/htmx.min.js',
      '/static/vendor/sortable.min.js',
    ];
    for (const path of required) {
      const match = [...log.responses.entries()].find(([url]) => new URL(url).pathname === path);
      expect(match, `no response recorded for ${path}`).toBeTruthy();
      expect(match![1], `status for ${path}`).toBe(200);
    }
    const woff2 = [...log.responses.entries()].filter(([url]) => /\/static\/vendor\/fontawesome\/webfonts\/.*\.woff2$/.test(new URL(url).pathname));
    expect(woff2.length, 'expected at least one Font Awesome woff2 response').toBeGreaterThan(0);
    expect(woff2.every(([, status]) => status === 200)).toBe(true);
  });

  test('admin page loads no external resources', async ({ page, baseURL }) => {
    await login(page);
    const log = track(page, baseURL);
    const resp = await page.goto('/admin', { waitUntil: 'load' });
    expect(resp?.status()).toBe(200);
    await waitFonts(page);

    expectNoExternalOrFailed(log);
    expect(log.pageErrors).toEqual([]);
    await expect(page.locator('body')).toBeVisible();
  });

  test('public events page loads no external resources', async ({ context, baseURL }) => {
    const page = await context.newPage();
    const log = track(page, baseURL);
    const resp = await page.goto('/events', { waitUntil: 'load' });
    expect(resp?.status()).toBe(200);
    await waitFonts(page);

    expectNoExternalOrFailed(log);
    expect(log.pageErrors).toEqual([]);
    await expect(page.locator('h2')).toContainText('Events');
    await page.close();
  });


  test('PDF viewer library is served locally and loads from the vendor path', async ({ page, baseURL }) => {
    await login(page);
    const log = track(page, baseURL);

    const pdfMinRequest = page.waitForResponse((res) => new URL(res.url()).pathname === '/static/vendor/pdfjs/pdf.min.mjs');
    await page.evaluate(() => {
      (window as any).openPdfViewer('/static/sample.pdf');
    });
    const pdfMin = await pdfMinRequest;
    expect(pdfMin.status()).toBe(200);

    const workerResp = await page.request.get('/static/vendor/pdfjs/pdf.worker.min.mjs');
    expect(workerResp.status()).toBe(200);
    expect((await workerResp.body()).length).toBeGreaterThan(0);

    expectNoExternalOrFailed(log);
    expect(log.external).toEqual([]);
  });

  test('combat icon class renders a glyph from the self-hosted FontAwesome font', async ({ page }) => {
    await login(page);
    await waitFonts(page);
    const glyph = await page.evaluate(() => {
      const probe = document.createElement('i');
      probe.className = 'fa-solid fa-burst';
      probe.style.position = 'fixed';
      probe.style.left = '-9999px';
      document.body.appendChild(probe);
      const before = getComputedStyle(probe, '::before');
      const style = getComputedStyle(probe);
      const result = { content: before.content, family: style.fontFamily };
      probe.remove();
      return result;
    });
    expect(glyph.content, 'fa-burst must define a ::before glyph').not.toBe('none');
    expect(glyph.content.replace(/["']/g, '').trim().length).toBeGreaterThan(0);
    expect(glyph.family).toMatch(/Font Awesome/i);
  });

  test('service worker shell caches vendor assets and has no CDN origins', async ({ request }) => {
    const resp = await request.get('/static/sw.js');
    expect(resp.status()).toBe(200);
    const body = await resp.text();
    for (const path of [
      '/static/vendor/bootstrap/bootstrap.min.css',
      '/static/vendor/bootstrap/bootstrap.bundle.min.js',
      '/static/vendor/fontawesome/css/all.min.css',
      '/static/vendor/leaflet/leaflet.css',
      '/static/vendor/htmx.min.js',
      '/static/vendor/sortable.min.js',
    ]) {
      expect(body).toContain(path);
    }
    expect(body).toContain('/static/vendor/fontawesome/webfonts/fa-solid-900.woff2');
    for (const cdn of ['cdn.jsdelivr', 'cdnjs', 'unpkg', 'fonts.googleapis']) {
      expect(body).not.toContain(cdn);
    }
  });
});
