import fs from 'node:fs';
import path from 'node:path';
import { test, expect } from './fixtures.js';
import { clickNavItem, login, NAV_TIMEOUT, waitLoadingDone } from './helpers.js';
import type { Page, Request } from '@playwright/test';

const LEAFLET_CHUNK = /\/chunks\/leaflet-[^/]+\.js$/;
const D3_CHUNK = /\/chunks\/d3-[^/]+\.js$/;

function findChunk(prefix: string): string {
  const dir = path.resolve(process.cwd(), 'static/js/chunks');
  const file = fs.readdirSync(dir).find((f) => f.startsWith(`${prefix}-`) && f.endsWith('.js'));
  if (!file) throw new Error(`expected a ${prefix}-*.js chunk in ${dir}`);
  return file;
}

function track(page: Page, baseURL: string | undefined) {
  const origin = new URL(baseURL || 'http://localhost:6270').origin;
  const requests: string[] = [];
  const failed: Array<{ url: string; failure: string | null }> = [];
  page.on('request', (req: Request) => {
    const url = req.url();
    if (url.startsWith('data:') || url.startsWith('blob:')) return;
    requests.push(url);
  });
  page.on('requestfailed', (req) => {
    const failure = req.failure()?.errorText ?? null;
    // Navigation-triggered aborts (e.g. logout/login redirects) are not asset failures.
    if (failure === 'net::ERR_ABORTED') return;
    failed.push({ url: req.url(), failure });
  });
  return {
    requests,
    failed,
    external: () => requests.filter((u) => {
      try {
        const parsed = new URL(u);
        return (parsed.protocol === 'http:' || parsed.protocol === 'https:') && parsed.origin !== origin;
      } catch {
        return false;
      }
    }),
    hasChunk: (re: RegExp) => requests.some((u) => re.test(new URL(u).pathname)),
  };
}

test.describe('Lazy-loaded map and graph chunks', () => {
  test('initial app does not load Leaflet; World loads it on demand', async ({ page, baseURL }) => {
    const leafletChunk = findChunk('leaflet');
    const net = track(page, baseURL);

    const before = await page.request.get('/static/js/chunks/' + leafletChunk);
    expect(before.status()).toBe(200);

    await login(page);
    await waitLoadingDone(page);

    expect(net.hasChunk(LEAFLET_CHUNK), 'Leaflet chunk must not load before opening a map').toBe(false);
    expect(net.hasChunk(D3_CHUNK), 'D3 chunk must not load before opening a graph').toBe(false);

    const leafletResponse = page.waitForResponse((res) => LEAFLET_CHUNK.test(new URL(res.url()).pathname), { timeout: NAV_TIMEOUT });
    await page.locator('[data-testid="nav-world"]').click();
    const res = await leafletResponse;
    expect(res.status()).toBe(200);
    expect(new URL(res.url()).pathname).toBe('/static/js/chunks/' + leafletChunk);

    await expect(page.locator('#worldView')).toBeVisible({ timeout: NAV_TIMEOUT });
    const map = page.locator('#worldMapContainer.leaflet-container');
    await expect(map).toBeVisible({ timeout: NAV_TIMEOUT });

    expect(net.external(), `unexpected external requests: ${net.external().join(', ')}`).toEqual([]);
    expect(net.failed).toEqual([]);
  });

  test('party graph loads the D3 chunk on demand', async ({ page, baseURL }) => {
    const d3Chunk = findChunk('d3');
    const net = track(page, baseURL);

    const before = await page.request.get('/static/js/chunks/' + d3Chunk);
    expect(before.status()).toBe(200);

    await login(page);
    await waitLoadingDone(page);
    expect(net.hasChunk(D3_CHUNK), 'D3 chunk must not load before opening the graph').toBe(false);

    await page.evaluate(async () => {
      const suffix = Date.now();
      const camp = await (window as any).api('POST', '/api/campaigns', { name: `Lazy-${suffix}`, description: '' });
      const char = await (window as any).api('POST', '/api/characters', {
        name: `LazyChar-${suffix}`,
        campaign_ids: [camp.id],
        level: 1,
        hp_max: 10,
        hp_current: 10,
        ac: 12,
      });
      const loc = await (window as any).api('POST', '/api/locations', { name: `LazyLoc-${suffix}`, type: 'city' });
      await (window as any).api('POST', `/api/characters/${char.id}/locations`, {
        location_id: loc.id, relationship: 'home', notes: '',
      });
    });

    await clickNavItem(page, 'party', 'party');
    await page.locator('#partySubTabBar').waitFor({ state: 'visible', timeout: NAV_TIMEOUT });
    expect(net.hasChunk(D3_CHUNK), 'D3 chunk must still not load before clicking Graph').toBe(false);

    const d3Response = page.waitForResponse((res) => D3_CHUNK.test(new URL(res.url()).pathname), { timeout: NAV_TIMEOUT });
    await page.locator('#partySubTabBar button:has-text("Graph")').click();
    const res = await d3Response;
    expect(res.status()).toBe(200);
    expect(new URL(res.url()).pathname).toBe('/static/js/chunks/' + d3Chunk);

    await expect(page.locator('#partyGraphSvg svg')).toBeVisible({ timeout: NAV_TIMEOUT });

    expect(net.external(), `unexpected external requests: ${net.external().join(', ')}`).toEqual([]);
    expect(net.failed).toEqual([]);
  });
});
