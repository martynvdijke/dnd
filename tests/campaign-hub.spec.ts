import { test, expect } from './fixtures.js';
import type { Page } from './fixtures.js';
import { NAV_TIMEOUT, login, waitModalClosed , confirmDialog} from './helpers.js';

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

// Record fetch calls after mockFetch so tests can assert request methods/bodies.
async function recordRequests(page: Page): Promise<void> {
  await page.evaluate(() => {
    const w = window as any;
    if (w.__reqLog) return;
    w.__reqLog = [];
    const prev = window.fetch.bind(window);
    window.fetch = (input: any, init?: any) => {
      try {
        const url = typeof input === 'string' ? input : (input && input.url) || '';
        w.__reqLog.push({ url, method: (init && init.method ? String(init.method) : 'GET').toUpperCase(), body: init && init.body ? String(init.body) : '' });
      } catch { /* ignore logging errors */ }
      return prev(input, init);
    };
  });
}

async function getRequests(page: Page): Promise<Array<{ url: string; method: string; body: string }>> {
  return page.evaluate(() => (window as any).__reqLog || []);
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
  todos: [
    { id: 31, campaign_id: 999, title: 'Prep session notes', notes: 'Recap the ambush', is_done: false, due_date: '2026-12-31', sort_order: 0, created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z' },
    { id: 32, campaign_id: 999, title: 'Buy torches', notes: '', is_done: true, due_date: '', sort_order: 1, created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z' },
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
      '/api/campaigns/999/todos': { id: 33, campaign_id: 999, title: 'New hub todo', notes: '', is_done: false, due_date: '', sort_order: 2 },
      '/api/campaign-todos/31': { ok: true },
      '/api/campaign-todos/32': { ok: true },
    });
    await recordRequests(page);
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
    await expect(page.getByTestId('hub-todos')).toBeVisible();
    await expect(page.getByTestId('hub-todos')).toContainText('Prep session notes');
    await expect(page.getByTestId('hub-todos')).toContainText('Recap the ambush');
    await expect(page.locator('[data-testid="hub-todo-item"]')).toHaveCount(2);
    const doneTodo = page.locator('[data-testid="hub-todo-item"]').filter({ hasText: 'Buy torches' });
    await expect(doneTodo.locator('[data-testid="hub-todo-toggle"]')).toBeChecked();
    await expect(doneTodo).toHaveClass(/hub-todo-done/);
    await expect(page.getByTestId('hub-add-todo')).toBeVisible();
    await expect(page.getByTestId('hub-history')).toContainText('Quest added: Find the Giant Relic');

    await page.locator('[data-testid="hub-todo-item"]').filter({ hasText: 'Prep session notes' })
      .getByTestId('hub-todo-toggle').click();
    await page.waitForFunction(() => ((window as any).__reqLog || []).some((r: any) =>
      r.method === 'PUT' && r.url.includes('/api/campaign-todos/31')));
    await page.waitForFunction(() => ((window as any).__reqLog || [])
      .filter((r: any) => r.method === 'GET' && r.url.includes('/api/campaigns/999/hub')).length >= 2);
    await expect(page.locator('[data-testid="hub-todo-item"]')).toHaveCount(2);

    await page.locator('#hubTodoQuickTitle').fill('New hub todo');
    await page.getByTestId('hub-add-todo').click();
    await page.waitForFunction(() => ((window as any).__reqLog || []).some((r: any) =>
      r.method === 'POST' && r.url.endsWith('/api/campaigns/999/todos')));
    await page.waitForFunction(() => ((window as any).__reqLog || [])
      .filter((r: any) => r.method === 'GET' && r.url.includes('/api/campaigns/999/hub')).length >= 3);
    await expect(page.locator('#hubTodoQuickTitle')).toHaveValue('');

    await page.locator('[data-testid="hub-todo-item"]').filter({ hasText: 'Buy torches' })
      .getByTestId('hub-todo-delete').click();
    await confirmDialog(page);
    await page.waitForFunction(() => ((window as any).__reqLog || []).some((r: any) =>
      r.method === 'DELETE' && r.url.includes('/api/campaign-todos/32')));
    await page.waitForFunction(() => ((window as any).__reqLog || [])
      .filter((r: any) => r.method === 'GET' && r.url.includes('/api/campaigns/999/hub')).length >= 4);

    const todoLog = await getRequests(page);
    const toggleReq = todoLog.find((r) => r.method === 'PUT' && r.url.includes('/api/campaign-todos/31'));
    expect(toggleReq, 'todo toggle request was not sent').toBeTruthy();
    expect(JSON.parse(toggleReq!.body)).toMatchObject({ is_done: true });
    const addTodoReq = todoLog.find((r) => r.method === 'POST' && r.url.endsWith('/api/campaigns/999/todos'));
    expect(addTodoReq, 'todo create request was not sent').toBeTruthy();
    expect(JSON.parse(addTodoReq!.body)).toMatchObject({ title: 'New hub todo' });
    const deleteTodoReq = todoLog.find((r) => r.method === 'DELETE' && r.url.includes('/api/campaign-todos/32'));
    expect(deleteTodoReq, 'todo delete request was not sent').toBeTruthy();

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
      '/api/campaigns/999/npcs': [],
      '/api/npcs': [],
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

  test('campaign NPC hub lists, filters, creates, links, edits and unlinks NPCs', async ({ page }) => {
    const campaignNpcs = [
      { id: 71, campaign_id: 999, npc_id: 101, npc_name: 'Mentor', npc_race: 'Elf', npc_race_color: '#7dd3fc', npc_class: 'Wizard', role: 'ally', notes: 'Knows the pass' },
      { id: 72, campaign_id: 999, npc_id: 102, npc_name: 'Rival', npc_race: 'Human', npc_class: 'Rogue', role: 'rival', notes: '' },
    ];
    const personalNpcs = [
      { id: 101, name: 'Mentor', race: 'Elf', class: 'Wizard', description: 'Old sage' },
      { id: 102, name: 'Rival', race: 'Human', class: 'Rogue', description: 'Sly thief' },
      { id: 103, name: 'Unlinked', race: 'Dwarf', class: 'Cleric', description: '' },
    ];
    await mockFetch(page, {
      '/api/campaigns/999/npcs/create-and-link': { id: 73, npc_id: 104 },
      '/api/campaigns/999/npcs': campaignNpcs,
      '/api/npcs': personalNpcs,
      '/api/party': [{ id: 999, members: [{ id: 3, name: 'Aria' }] }],
      '/api/characters/3/npcs': [{ id: 1, npc_id: 101, npc_name: 'Mentor', relationship: 'mentor', notes: 'Met in the tavern' }],
      '/api/campaign-npcs/71': { ok: true },
      '/api/campaign-npcs/72': { ok: true },
    });
    await recordRequests(page);
    await page.evaluate(() => {
      localStorage.setItem('villum_campaign', JSON.stringify({ id: 999, name: 'E2E Campaign' }));
      (window as any).showView('party');
      (window as any).partySubTab('npcs');
    });
    await expect(page.getByTestId('campaign-npc-hub')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('campaign-npc-hub')).toContainText('Old sage');
    await expect(page.getByTestId('campaign-npc-hub')).toContainText('Knows the pass');
    await expect(page.getByTestId('campaign-npc-hub')).toContainText('Elf');
    await expect(page.locator('[data-testid="campaign-npc-item"]')).toHaveCount(2);
    await expect(page.getByTestId('campaign-npc-edit').first()).toBeVisible();
    await expect(page.getByTestId('campaign-npc-unlink').first()).toBeVisible();

    const filter = page.getByTestId('campaign-npc-filter');
    await filter.fill('rival');
    await expect(page.locator('[data-testid="campaign-npc-item"]')).toHaveCount(1);
    await expect(page.getByTestId('campaign-npc-hub')).toContainText('Rival');
    await expect(page.getByTestId('campaign-npc-hub')).not.toContainText('Mentor');
    await filter.fill('');
    await expect(page.locator('[data-testid="campaign-npc-item"]')).toHaveCount(2);

    await page.getByTestId('campaign-npc-add').click();
    await expect(page.getByTestId('campaign-npc-save')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('#campaignNpcName').fill('Innkeeper');
    await page.locator('#campaignNpcRace').fill('Halfling');
    await page.locator('#campaignNpcClass').fill('Bard');
    await page.locator('#campaignNpcDescription').fill('Friendly owner');
    await page.locator('#campaignNpcRole').fill('ally');
    await page.locator('#campaignNpcNotes').fill('Owns the inn');
    await page.getByTestId('campaign-npc-save').click();
    await waitModalClosed(page);

    await page.getByTestId('campaign-npc-link').click();
    await expect(page.getByTestId('campaign-npc-save')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('#campaignNpcLinkSelect').selectOption('103');
    await page.locator('#campaignNpcLinkRole').fill('merchant');
    await page.locator('#campaignNpcLinkNotes').fill('Sells maps');
    await page.getByTestId('campaign-npc-save').click();
    await waitModalClosed(page);

    await page.locator('[data-testid="campaign-npc-edit"]').first().click();
    await expect(page.getByTestId('campaign-npc-save')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('#campaignNpcEditRole').fill('mentor');
    await page.locator('#campaignNpcEditNotes').fill('Updated notes');
    await page.getByTestId('campaign-npc-save').click();
    await waitModalClosed(page);

    await page.locator('[data-testid="campaign-npc-unlink"]').nth(1).click();
    await confirmDialog(page);
    await page.waitForFunction(() => ((window as any).__reqLog || []).some((r: any) => r.method === 'DELETE' && r.url.includes('/api/campaign-npcs/72')));

    const log = await getRequests(page);
    const createReq = log.find((r) => r.method === 'POST' && r.url.includes('/api/campaigns/999/npcs/create-and-link'));
    expect(createReq, 'create-and-link request was not sent').toBeTruthy();
    expect(JSON.parse(createReq!.body)).toMatchObject({
      name: 'Innkeeper', race: 'Halfling', class: 'Bard', description: 'Friendly owner', role: 'ally', notes: 'Owns the inn',
    });
    const linkReq = log.find((r) => r.method === 'POST' && r.url.endsWith('/api/campaigns/999/npcs'));
    expect(linkReq, 'link request was not sent').toBeTruthy();
    expect(JSON.parse(linkReq!.body)).toMatchObject({ npc_id: 103, role: 'merchant', notes: 'Sells maps' });
    const editReq = log.find((r) => r.method === 'PUT' && r.url.includes('/api/campaign-npcs/71'));
    expect(editReq, 'edit request was not sent').toBeTruthy();
    expect(JSON.parse(editReq!.body)).toMatchObject({ role: 'mentor', notes: 'Updated notes' });
    expect(log.some((r) => r.method === 'DELETE' && r.url.includes('/api/campaign-npcs/72'))).toBe(true);
  });

  test('locations tab map library manages maps, pins and fog of war', async ({ page }) => {
    const maps = [
      { id: 81, campaign_id: 999, name: 'World Map', image_url: '/media/world.png', width: 1000, height: 800, grid_size: 50, grid_units: 'ft', is_active: false, fog_of_war: '[]' },
      { id: 82, campaign_id: 999, name: 'Cave', image_url: '', width: 1000, height: 800, grid_size: 25, grid_units: 'ft', is_active: true, fog_of_war: '[[0,1],[1,0]]' },
    ];
    const mapPins = [
      { id: 55, map_id: 82, name: 'Entrance', type: 'dungeon', x: 250, y: 400, icon: 'fa-map-pin', color: '#b8963e', is_hidden: false, sort_order: 0, snap_to_grid: false },
    ];
    await mockFetch(page, {
      '/api/campaigns/999/maps/81/activate': { ok: true },
      '/api/campaigns/999/maps': maps,
      '/api/campaigns/999/locations': [],
      '/api/party': [],
      '/api/maps/82/pins': mapPins,
      '/api/maps/82/fog': { ok: true },
      '/api/maps/82': { ok: true },
      '/api/maps/81': { ok: true },
      '/api/map-pins/55': { ok: true },
      '/api/locations': [],
    });
    await recordRequests(page);
    await page.evaluate(() => {
      localStorage.setItem('villum_campaign', JSON.stringify({ id: 999, name: 'E2E Campaign' }));
      (window as any).showView('party');
      (window as any).partySubTab('locations');
    });
    await expect(page.getByTestId('campaign-map-library')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('[data-testid="campaign-map-card"]')).toHaveCount(2);
    await expect(page.getByTestId('campaign-map-create')).toBeVisible();

    await page.locator('[data-testid="campaign-map-card"]').filter({ hasText: 'World Map' }).getByTestId('campaign-map-activate').click();
    await page.waitForFunction(() => ((window as any).__reqLog || []).some((r: any) => r.method === 'POST' && r.url.includes('/api/campaigns/999/maps/81/activate')));
    await expect(page.getByTestId('campaign-map-edit').first()).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('campaign-map-delete').first()).toBeVisible();

    await page.getByTestId('campaign-map-create').click();
    await expect(page.getByTestId('campaign-map-save')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('#campaignMapName').fill('Ruins');
    await page.locator('#campaignMapGridSize').fill('25');
    await page.locator('#campaignMapGridUnits').fill('m');
    await page.getByTestId('campaign-map-save').click();
    await waitModalClosed(page);

    await page.locator('[data-testid="campaign-map-card"]').filter({ hasText: 'Cave' }).getByTestId('campaign-map-edit').click();
    await expect(page.getByTestId('campaign-map-save')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('#campaignMapName').fill('Cavern');
    await page.getByTestId('campaign-map-save').click();
    await waitModalClosed(page);

    await page.locator('[data-testid="campaign-map-card"]').filter({ hasText: 'World Map' }).getByTestId('campaign-map-delete').click();
    await confirmDialog(page);
    await page.waitForFunction(() => ((window as any).__reqLog || []).some((r: any) => r.method === 'DELETE' && r.url.includes('/api/maps/81')));

    await page.locator('[data-testid="campaign-map-card"]').filter({ hasText: 'Cave' }).getByTestId('campaign-map-manage').click();
    await expect(page.getByTestId('campaign-map-manager')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('campaign-map-manager-canvas')).toBeVisible();
    await expect(page.locator('[data-testid="campaign-map-fog-cell"]')).toHaveCount(8 * 12);
    await expect(page.locator('[data-testid="campaign-map-pin-item"]')).toHaveCount(1);
    await expect(page.getByTestId('campaign-map-pin-delete').first()).toBeVisible();

    await page.locator('#campaignMapPinName').fill('Secret Door');
    await page.locator('#campaignMapPinType').fill('dungeon');
    await page.locator('#campaignMapPinHidden').check();
    await page.getByTestId('campaign-map-pin-add').click();
    await page.waitForFunction(() => ((window as any).__reqLog || []).some((r: any) => r.method === 'POST' && r.url.includes('/api/maps/82/pins')));
    await page.getByTestId('campaign-map-pin-delete').first().click();
    await confirmDialog(page);
    await page.waitForFunction(() => ((window as any).__reqLog || []).some((r: any) => r.method === 'DELETE' && r.url.includes('/api/map-pins/55')));

    await page.locator('[data-testid="campaign-map-fog-cell"][data-fog-row="0"][data-fog-col="0"]').click();
    await page.getByTestId('campaign-map-fog-save').click();
    await page.waitForFunction(() => ((window as any).__reqLog || []).some((r: any) => r.method === 'PUT' && r.url.includes('/api/maps/82/fog')));

    const log = await getRequests(page);
    const createReq = log.find((r) => r.method === 'POST' && r.url.endsWith('/api/campaigns/999/maps'));
    expect(createReq, 'map create request was not sent').toBeTruthy();
    expect(JSON.parse(createReq!.body)).toMatchObject({ name: 'Ruins', grid_size: 25, grid_units: 'm', width: 1000, height: 800 });
    const editReq = log.find((r) => r.method === 'PUT' && r.url.endsWith('/api/maps/82'));
    expect(editReq, 'map edit request was not sent').toBeTruthy();
    expect(JSON.parse(editReq!.body)).toMatchObject({ name: 'Cavern', grid_size: 25, grid_units: 'ft' });
    const pinReq = log.find((r) => r.method === 'POST' && r.url.includes('/api/maps/82/pins'));
    expect(pinReq, 'pin create request was not sent').toBeTruthy();
    expect(JSON.parse(pinReq!.body)).toMatchObject({
      name: 'Secret Door', type: 'dungeon', x: 500, y: 400, icon: 'fa-map-pin', color: '#b8963e',
      is_hidden: true, sort_order: 0, snap_to_grid: false,
    });
    const deletePinReq = log.find((r) => r.method === 'DELETE' && r.url.includes('/api/map-pins/55'));
    expect(deletePinReq, 'pin delete request was not sent').toBeTruthy();
    const fogReq = log.find((r) => r.method === 'PUT' && r.url.includes('/api/maps/82/fog'));
    expect(fogReq, 'fog save request was not sent').toBeTruthy();
    const grid = JSON.parse(JSON.parse(fogReq!.body).fog_of_war);
    expect(grid.length).toBe(8);
    expect(grid[0].length).toBe(12);
    expect(grid[0][0]).toBe(1);
    expect(grid[0][1]).toBe(1);
    expect(grid[1][0]).toBe(1);

    await page.locator('#genericModal').getByTestId('modal-close').click();
    await waitModalClosed(page);
  });

  test('quests tab shows tracker metadata, filters, and edits objectives, links and rewards', async ({ page }) => {
    const trackedQuests = [
      {
        id: 41, campaign_id: 999, name: 'Find the Giant Relic', description: 'North of the city', status: 'open', notes: '',
        rewards: '500 gp', due_date: '2000-01-01',
        objectives: JSON.stringify([{ text: 'Ask the sage', done: true }, { text: 'Cross the river', done: false }]),
        linked_npc_ids: '[101]', linked_location_ids: '[201]',
      },
      {
        id: 42, campaign_id: 999, name: 'Escort the Caravan', description: 'South road', status: 'in_progress', notes: '',
        rewards: '', due_date: '', objectives: '[]', linked_npc_ids: '[]', linked_location_ids: '[]',
      },
    ];
    await mockFetch(page, {
      '/api/party': [],
      '/api/campaigns/999/quests': trackedQuests,
      '/api/campaigns/999/npcs': [{ id: 71, campaign_id: 999, npc_id: 101, npc_name: 'Sage', role: 'ally' }],
      '/api/locations': [{ id: 201, name: 'River Crossing', type: 'region' }],
    });
    await recordRequests(page);
    await page.evaluate(() => {
      localStorage.setItem('villum_campaign', JSON.stringify({ id: 999, name: 'E2E Campaign' }));
      (window as any).showView('party');
      (window as any).partySubTab('quests');
    });
    await expect(page.getByTestId('campaign-quest-board')).toBeVisible({ timeout: NAV_TIMEOUT });
    const board = page.getByTestId('campaign-quest-board');
    await expect(board).toContainText('1/2 objectives');
    await expect(board).toContainText('500 gp');
    await expect(board).toContainText('Overdue');
    await expect(board).toContainText('Sage');
    await expect(board).toContainText('River Crossing');

    const filter = page.getByTestId('campaign-quest-filter');
    await filter.fill('caravan');
    await expect(page.locator('[data-testid="shared-quest-item"]')).toHaveCount(1);
    await expect(board).toContainText('Escort the Caravan');
    await expect(board).not.toContainText('Find the Giant Relic');
    await filter.fill('river');
    await expect(page.locator('[data-testid="shared-quest-item"]')).toHaveCount(1);
    await expect(board).toContainText('Find the Giant Relic');
    await filter.fill('');

    await page.getByTestId('campaign-quest-add').click();
    await expect(page.getByTestId('shared-quest-save')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#sharedQuestRewards')).toBeVisible();
    await expect(page.locator('#sharedQuestDueDate')).toBeVisible();
    await expect(page.locator('#sharedQuestNpcLinks')).toBeVisible();
    await expect(page.locator('#sharedQuestLocationLinks')).toBeVisible();
    await page.locator('#sharedQuestName').fill('New Tracker Quest');
    await page.locator('#sharedQuestDescription').fill('Tracked');
    await page.locator('#sharedQuestRewards').fill('100 gp');
    await page.locator('#sharedQuestDueDate').fill('2026-12-31');
    await page.locator('#sharedQuestNewObjective').fill('Find the key');
    await page.locator('#sharedQuestObjectiveAdd').click();
    await page.locator('#sharedQuestNewObjective').fill('Open the vault');
    await page.locator('#sharedQuestObjectiveAdd').click();
    await page.locator('.shared-quest-objective-row').first().locator('input[type="checkbox"]').check();
    await page.locator('#sharedQuestNpcLinks').selectOption('101');
    await page.locator('#sharedQuestLocationLinks').selectOption('201');
    await page.getByTestId('shared-quest-save').click();
    await waitModalClosed(page);

    const log = await getRequests(page);
    const req = log.find((r) => r.method === 'POST' && r.url.endsWith('/api/campaigns/999/quests'));
    expect(req, 'quest create request was not sent').toBeTruthy();
    const body = JSON.parse(req!.body);
    expect(body).toMatchObject({
      name: 'New Tracker Quest', description: 'Tracked', status: 'open', notes: '',
      rewards: '100 gp', due_date: '2026-12-31', linked_npc_ids: '[101]', linked_location_ids: '[201]',
    });
    expect(JSON.parse(body.objectives)).toEqual([
      { text: 'Find the key', done: true },
      { text: 'Open the vault', done: false },
    ]);
  });
});
