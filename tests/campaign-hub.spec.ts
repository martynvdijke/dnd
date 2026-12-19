import { test, expect } from './fixtures.js';
import type { Page } from './fixtures.js';
import { NAV_TIMEOUT, login, waitModalClosed } from './helpers.js';

// The app registers a service worker, which bypasses page.route for API
// fetches (see tests/rules-homebrew.spec.ts). Patch window.fetch instead so
// mocked responses are reliably used regardless of service-worker control.
async function mockFetch(page: Page, overrides: Record<string, unknown>): Promise<void> {
  await page.evaluate((routes) => {
    const w = window as any;
    const orig = w.__origFetch || window.fetch.bind(window);
    w.__origFetch = orig;
    window.fetch = (input: any, init?: any) => {
      const url = typeof input === 'string' ? input : (input && input.url) || '';
      for (const [part, payload] of Object.entries(routes)) {
        if (url.includes(part)) {
          return Promise.resolve(new Response(JSON.stringify(payload), {
            status: 200,
            headers: { 'Content-Type': 'application/json' },
          }));
        }
      }
      return orig(input, init);
    };
  }, overrides);
}

const hubPayload = {
  campaign: { id: 999, name: 'E2E Campaign', party_name: 'E2E Party', description: '', my_role: 'dm' },
  current_location: { location_name: 'Waterdeep', location_type: 'city', notes: 'Home base' },
  locations: [],
  shared_quests: [
    { id: 11, campaign_id: 999, name: 'Find the Giant Relic', description: 'North of the city', status: 'open', notes: 'Ask the innkeeper', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z' },
  ],
  notes: [
    { id: 21, campaign_id: 999, title: 'Strange Dreams', content: 'A storm giant haunts our sleep', visibility: 'party', status: 'open', linked_type: '', linked_id: null, created_by: 1, created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z' },
  ],
  recent_history: [
    { type: 'quest', id: 11, title: 'Quest added: Find the Giant Relic', detail: 'Posted to the board', date: '2026-02-01T12:00:00Z' },
  ],
  stats: { members: 4, characters: 4, open_quests: 1, visited_locations: 3, open_notes: 1 },
};

const campaignLocations = [
  { id: 31, campaign_id: 999, location_id: 101, relationship: 'current', notes: 'Party headquarters', visited_at: '2026-02-03T00:00:00Z', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-02-03T00:00:00Z', location_name: 'Waterdeep', location_type: 'city', latitude: null, longitude: null, description: 'City of Splendors' },
  { id: 32, campaign_id: 999, location_id: 102, relationship: 'visited', notes: 'Met the mayor', visited_at: '2026-01-15T00:00:00Z', created_at: '2026-01-10T00:00:00Z', updated_at: '2026-01-15T00:00:00Z', location_name: 'Neverwinter', location_type: 'city', latitude: null, longitude: null, description: '' },
];

const sharedQuests = [
  { id: 11, campaign_id: 999, name: 'Find the Giant Relic', description: 'North of the city', status: 'open', notes: 'Ask the innkeeper', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z' },
  { id: 12, campaign_id: 999, name: 'Escort the Caravan', description: '', status: 'in_progress', notes: '', created_at: '2026-01-02T00:00:00Z', updated_at: '2026-01-02T00:00:00Z' },
];

test.describe('Campaign hub frontend', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('campaign picker has search, sort and a no-match state', async ({ page }) => {
    await mockFetch(page, {
      '/api/campaigns/mine': [
        { id: 1, name: 'Alpha Chronicles', party_name: 'Bright Blades', my_role: 'player', member_count: 3, character_count: 2, active_quest_count: 1, current_location: 'Waterdeep', last_activity_at: '2026-01-01T10:00:00Z', created_at: '2025-12-01T10:00:00Z' },
        { id: 2, name: 'Zeta Depths', party_name: 'Deep Delvers', my_role: 'dm', member_count: 1, character_count: 1, active_quest_count: 0, last_activity_at: '2025-06-01T10:00:00Z', created_at: '2025-05-01T10:00:00Z' },
      ],
    });
    await page.evaluate(() => {
      localStorage.removeItem('villum_campaign');
      (window as any).showView('campaignPicker');
      (window as any).loadCampaignPicker();
    });
    await expect(page.getByTestId('campaign-picker-search')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('campaign-picker-sort')).toBeVisible();
    await expect(page.locator('[data-testid="campaign-picker-card"]')).toHaveCount(2);
    await page.getByTestId('campaign-picker-search').fill('Alpha');
    await expect(page.locator('[data-testid="campaign-picker-card"]')).toHaveCount(1);
    await page.getByTestId('campaign-picker-search').fill('nothing-matches-this');
    await expect(page.getByTestId('campaign-picker-no-match')).toBeVisible();
  });

  test('hub tab renders at-a-glance cards and opens quest/note editors', async ({ page }) => {
    await mockFetch(page, {
      '/api/party': [],
      '/api/campaigns/999/hub': hubPayload,
    });
    await page.evaluate(() => {
      localStorage.setItem('villum_campaign', JSON.stringify({ id: 999, name: 'E2E Campaign' }));
      (window as any).showView('party');
      (window as any).partySubTab('hub');
    });
    await expect(page.getByTestId('party-hub')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('hub-current-location')).toContainText('Waterdeep');
    await expect(page.getByTestId('hub-stats')).toContainText('Open Quests');
    await expect(page.getByTestId('hub-quests')).toContainText('Find the Giant Relic');
    await expect(page.getByTestId('hub-quest-item').first()).toBeVisible();
    await expect(page.getByTestId('hub-add-quest')).toBeVisible();
    await expect(page.getByTestId('hub-notes')).toContainText('Strange Dreams');
    await expect(page.getByTestId('hub-note-item').first()).toBeVisible();
    await expect(page.getByTestId('hub-add-note')).toBeVisible();
    await expect(page.getByTestId('hub-history')).toContainText('Quest added: Find the Giant Relic');

    await page.getByTestId('hub-quests').locator('button[title="Edit quest"]').first().click();
    await expect(page.getByTestId('hub-quest-save')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('#genericModal').getByTestId('modal-close').click();
    await waitModalClosed(page);

    await page.getByTestId('hub-notes').locator('button[title="Edit note"]').first().click();
    await expect(page.getByTestId('hub-note-save')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('#genericModal').getByTestId('modal-close').click();
    await waitModalClosed(page);
  });

  test('locations and quests tabs show campaign travel and shared quest boards', async ({ page }) => {
    await mockFetch(page, {
      '/api/party': [],
      '/api/campaigns/999/locations': campaignLocations,
      '/api/campaigns/999/maps': [],
      '/api/campaigns/999/quests': sharedQuests,
      '/api/locations': [
        { id: 101, name: 'Waterdeep', type: 'city' },
        { id: 103, name: 'Phandalin', type: 'town' },
      ],
    });
    await page.evaluate(() => {
      localStorage.setItem('villum_campaign', JSON.stringify({ id: 999, name: 'E2E Campaign' }));
      (window as any).showView('party');
      (window as any).partySubTab('locations');
    });
    await expect(page.getByTestId('campaign-travel-board')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('campaign-location-card').first()).toContainText('Waterdeep');
    await expect(page.locator('.campaign-location-card.is-current')).toContainText('Waterdeep');
    await page.getByTestId('campaign-location-add').click();
    await expect(page.getByTestId('campaign-location-save')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('#genericModal').getByTestId('modal-close').click();
    await waitModalClosed(page);

    await page.locator('#partySubTabBar button:has-text("Quests")').click();
    await expect(page.getByTestId('campaign-quest-board')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('shared-quest-item').first()).toContainText('Find the Giant Relic');
    await page.getByTestId('campaign-quest-add').click();
    await expect(page.getByTestId('shared-quest-save')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('#genericModal').getByTestId('modal-close').click();
    await waitModalClosed(page);
  });

  test('locations tab uploads a campaign map and previews it', async ({ page }) => {
    const camp = await page.evaluate(() =>
      (window as any).api('POST', '/api/campaigns', { name: 'Hub Map Upload E2E', description: '', dm_notes: '' }),
    );
    const cid = camp.id as number;
    await page.evaluate((c: number) => {
      localStorage.setItem('villum_campaign', JSON.stringify({ id: c, name: 'Hub Map Upload E2E' }));
      (window as any).showView('party');
      (window as any).partySubTab('locations');
    }, cid);
    await expect(page.getByTestId('campaign-map-panel')).toBeVisible({ timeout: NAV_TIMEOUT });
    const uploadBtn = page.getByTestId('campaign-map-upload');
    await expect(uploadBtn).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(uploadBtn).toHaveText(/Upload map/);
    await uploadBtn.click();

    const png = Buffer.from(
      'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAAC0lEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
      'base64',
    );
    await page.setInputFiles('#fpFileInput', { name: 'hub-map.png', mimeType: 'image/png', buffer: png });
    await expect(page.getByTestId('campaign-map-preview')).toBeVisible({ timeout: NAV_TIMEOUT });

    const maps = await page.evaluate(async (c: number) =>
      (window as any).api('GET', `/api/campaigns/${c}/maps`), cid);
    const worldMap = maps.find((m: any) => m.name === 'World Map');
    expect(worldMap, 'campaign map row was not persisted').toBeTruthy();
    expect(worldMap.image_url).toBeTruthy();
  });

  // Dynamic campaign overview testid pattern: data-testid="campaign-overview-open-${g.id}"
  test('party campaign card opens the campaign overview and a character row opens its sheet', async ({ page }) => {
    const seed = await page.evaluate(async () => {
      const suffix = Date.now();
      const camp = await (window as any).api('POST', '/api/campaigns', {
        name: `Overview-${suffix}`, party_name: 'Overview Party', description: '',
      });
      const char = await (window as any).api('POST', '/api/characters', {
        name: `Overview-Hero-${suffix}`, race: 'Human', class: 'Fighter', campaign_ids: [camp.id],
        level: 1, hp_max: 12, hp_current: 12, ac: 15,
      });
      return { camp, char };
    });

    await page.evaluate(() => (window as any).showParty());
    const overviewBtn = page.getByTestId(`campaign-overview-open-${seed.camp.id}`);
    await expect(overviewBtn).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(overviewBtn).toHaveAttribute('title', 'Campaign Overview');
    await overviewBtn.click();

    await expect(page.locator('#campaignOverviewView')).toBeVisible({ timeout: NAV_TIMEOUT });
    const overview = page.locator('#campaignOverviewSection');
    await expect(overview).toContainText(seed.camp.name, { timeout: NAV_TIMEOUT });
    const row = overview.getByTestId('campaign-overview-character').filter({ hasText: seed.char.name });
    await expect(row).toBeVisible({ timeout: NAV_TIMEOUT });
    await row.click();

    await expect(page.locator('#sheetView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#sheetName')).toContainText(seed.char.name, { timeout: NAV_TIMEOUT });
  });
});
