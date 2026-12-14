import { test, expect, type Page } from './fixtures.js';
import { login, waitLoadingDone, waitModalClosed, NAV_TIMEOUT } from './helpers.js';

async function selectCampaignForCombat(page: Page): Promise<number> {
  return page.evaluate(async () => {
    const camp = await (window as any).api('POST', '/api/campaigns', {
      name: `P0 Combat ${Date.now()}`,
      description: 'P0 regression campaign',
    });
    await (window as any).selectCampaign(camp.id);
    return camp.id as number;
  });
}

async function closeGenericModal(page: Page) {
  await page.evaluate(() => (window as any).hideModal?.());
  await waitModalClosed(page);
}

test.describe('P0 regressions', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('direct hash URLs #/combat and #/encounters render content on load and reload', async ({ page }) => {
    // Combat tracker
    await page.goto('/#/combat');
    await waitLoadingDone(page);
    await expect(page.locator('#combatTrackerView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect.poll(
      () => page.locator('#combatTrackerContent').evaluate((el) => el.children.length),
      { timeout: NAV_TIMEOUT },
    ).toBeGreaterThan(0);
    await expect(page.locator('#combatTrackerContent')).not.toContainText('Loading combat tracker');

    await page.reload({ waitUntil: 'domcontentloaded' });
    await waitLoadingDone(page);
    await expect(page.locator('#combatTrackerView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect.poll(
      () => page.locator('#combatTrackerContent').evaluate((el) => el.children.length),
      { timeout: NAV_TIMEOUT },
    ).toBeGreaterThan(0);

    // Encounter builder
    await page.goto('/#/encounters');
    await waitLoadingDone(page);
    await expect(page.locator('#encounterView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect.poll(
      () => page.locator('#encounterContent').evaluate((el) => el.children.length),
      { timeout: NAV_TIMEOUT },
    ).toBeGreaterThan(0);
    await expect(page.locator('#encounterContent')).not.toContainText('Loading encounters');

    await page.reload({ waitUntil: 'domcontentloaded' });
    await waitLoadingDone(page);
    await expect(page.locator('#encounterView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect.poll(
      () => page.locator('#encounterContent').evaluate((el) => el.children.length),
      { timeout: NAV_TIMEOUT },
    ).toBeGreaterThan(0);
  });

  test('hand-added combatant saves campaign_id and Roll Init fills initiative', async ({ page }) => {
    const campaignId = await selectCampaignForCombat(page);

    await page.locator('#appSidebar [data-testid="nav-combat"]').click();
    await expect(page.locator('#combatTrackerView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#combatTrackerContent')).not.toContainText('Loading combat tracker');

    const uniqueEnemy = `P0 Goblin ${Date.now()}`;
    await page.evaluate(() => {
      const fab = document.getElementById('fabBtn');
      if (fab) fab.style.display = 'none';
    });
    await page.locator('#combatTrackerContent button:has-text("Add")').first().click();
    await page.fill('#ceName', uniqueEnemy);
    await page.selectOption('#ceType', 'monster');
    await page.fill('#ceAC', '15');
    await page.fill('#ceHPMax', '27');
    await page.locator('#genericModal button:has-text("Add")').click();
    await waitModalClosed(page);
    await expect(page.locator('#combatTrackerContent')).toContainText(uniqueEnemy, { timeout: NAV_TIMEOUT });

    const entry = await page.evaluate(async (name) => {
      const entries = await (window as any).api('GET', '/api/combat');
      return entries.find((e: any) => e.name === name) || null;
    }, uniqueEnemy);
    expect(entry).toBeTruthy();
    expect(entry.campaign_id).toBe(campaignId);

    await page.evaluate(() => (window as any).rollAllInitiative());
    await expect.poll(async () => page.evaluate(async (name) => {
      const entries = await (window as any).api('GET', '/api/combat');
      const found = entries.find((e: any) => e.name === name);
      return Number(found?.initiative_roll ?? 0);
    }, uniqueEnemy), { timeout: NAV_TIMEOUT }).toBeGreaterThan(0);

    // Clean up the combatant so later specs see a stable tracker.
    await page.evaluate(async (id) => {
      await (window as any).api('DELETE', `/api/combat/${id}`);
    }, entry.id);
  });

  test('admin Import, E-ink, Settings, TRMNL and Logs tabs all render non-empty panels', async ({ page }) => {
    await page.goto('/admin', { waitUntil: 'domcontentloaded' });
    await expect(page.locator('#adminUsers .card-header')).toContainText('Users', { timeout: NAV_TIMEOUT });

    const tabs: Array<{ key: string; panel: string; heading: RegExp }> = [
      { key: 'import', panel: '#adminImport', heading: /Import Compendium Entries/ },
      { key: 'e-ink', panel: '#adminEInk', heading: /E-ink Mode/ },
      { key: 'settings', panel: '#adminSettings', heading: /Application Settings/ },
      { key: 'trmnl', panel: '#adminTrmnl', heading: /TRMNL/ },
      { key: 'logs', panel: '#adminLogs', heading: /Application Logs/ },
    ];

    for (const tab of tabs) {
      const button = page.locator(`#adminTabs [data-admin-tab="${tab.key}"]`);
      await button.click();
      await expect(button).toHaveAttribute('aria-selected', 'true');
      const panel = page.locator(tab.panel);
      await expect(panel).toBeVisible();
      await expect(panel).toContainText(tab.heading);
      const text = await panel.evaluate((el) => (el.textContent || '').trim());
      expect(text.length, `${tab.key} panel should not be blank`).toBeGreaterThan(0);
    }
  });

  test('FAB menu actions call real handlers without ReferenceError', async ({ page }) => {
    const pageErrors: string[] = [];
    page.on('pageerror', (err) => pageErrors.push(err.message));

    const exposed = await page.evaluate(() => ({
      advanceCombatTurn: typeof (window as any).advanceCombatTurn,
      showCreateEncounter: typeof (window as any).showCreateEncounter,
      showNewTimelineEvent: typeof (window as any).showNewTimelineEvent,
      showNewOneShot: typeof (window as any).showNewOneShot,
      showNewFaction: typeof (window as any).showNewFaction,
    }));
    expect(exposed.advanceCombatTurn).toBe('function');
    expect(exposed.showCreateEncounter).toBe('function');
    expect(exposed.showNewTimelineEvent).toBe('function');
    expect(exposed.showNewOneShot).toBe('function');
    expect(exposed.showNewFaction).toBe('function');

    // Encounter: FAB opens the New Encounter modal.
    await page.goto('/#/encounters');
    await waitLoadingDone(page);
    await page.locator('#fabBtn').click();
    await expect(page.locator('#fabMenu')).toHaveClass(/open/);
    const newEncounter = page.locator('#fabMenu .fab-menu-item').filter({ hasText: 'New Encounter' });
    await expect(newEncounter).toBeVisible();
    await newEncounter.click();
    await expect(page.locator('#genericModal')).toBeVisible();
    await expect(page.locator('#genericModalTitle')).toHaveText('New Encounter');
    await expect(page.locator('#encName')).toBeVisible();
    await closeGenericModal(page);

    // Timeline: FAB opens the New Event HTMX form.
    await page.goto('/#/timeline');
    await waitLoadingDone(page);
    await page.locator('#fabBtn').click();
    const newEvent = page.locator('#fabMenu .fab-menu-item').filter({ hasText: 'New Event' });
    await expect(newEvent).toBeVisible();
    await newEvent.click();
    await expect(page.locator('#genericModal')).toBeVisible();
    await expect(page.locator('#genericModalTitle')).toHaveText('New Event');
    await expect(page.locator('#genericModalBody input:not([type="hidden"]), #genericModalBody textarea').first()).toBeVisible({ timeout: NAV_TIMEOUT });
    await closeGenericModal(page);

    // One-shot: FAB opens the New One-Shot HTMX form.
    await page.goto('/#/oneshot');
    await waitLoadingDone(page);
    await page.locator('#fabBtn').click();
    const newOneShot = page.locator('#fabMenu .fab-menu-item').filter({ hasText: 'New Adventure' });
    await expect(newOneShot).toBeVisible();
    await newOneShot.click();
    await expect(page.locator('#genericModal')).toBeVisible();
    await expect(page.locator('#genericModalTitle')).toHaveText('New One-Shot');
    await expect(page.locator('#genericModalBody input:not([type="hidden"]), #genericModalBody textarea').first()).toBeVisible({ timeout: NAV_TIMEOUT });
    await closeGenericModal(page);

    // Factions: FAB opens the New Faction HTMX form.
    await page.goto('/#/factions');
    await waitLoadingDone(page);
    await page.locator('#fabBtn').click();
    const newFaction = page.locator('#fabMenu .fab-menu-item').filter({ hasText: 'New Faction' });
    await expect(newFaction).toBeVisible();
    await newFaction.click();
    await expect(page.locator('#genericModal')).toBeVisible();
    await expect(page.locator('#genericModalTitle')).toHaveText('New Faction');
    await expect(page.locator('#genericModalBody input:not([type="hidden"]), #genericModalBody textarea').first()).toBeVisible({ timeout: NAV_TIMEOUT });
    await closeGenericModal(page);

    // Combat: FAB actions exist and execute advanceCombatTurn/rollAllInitiative.
    await page.goto('/#/combat');
    await waitLoadingDone(page);
    await expect(page.locator('#combatTrackerView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('#fabBtn').click();
    const rollInit = page.locator('#fabMenu .fab-menu-item').filter({ hasText: 'Roll Initiative' });
    const endTurn = page.locator('#fabMenu .fab-menu-item').filter({ hasText: 'End Turn' });
    await expect(rollInit).toBeVisible();
    await expect(endTurn).toBeVisible();
    await rollInit.click();
    await expect(page.locator('#fabMenu')).not.toHaveClass(/open/);
    await page.locator('#fabBtn').click();
    await page.locator('#fabMenu .fab-menu-item').filter({ hasText: 'End Turn' }).click();
    await expect(page.locator('#fabMenu')).not.toHaveClass(/open/);
    // Give async handlers a chance to settle before checking for uncaught errors.
    await expect(page.locator('#combatTrackerView')).toBeVisible();

    expect(pageErrors, `uncaught page errors: ${pageErrors.join('; ')}`).toEqual([]);
  });

  test('character creation rejects an empty name and does not persist Unnamed', async ({ page }) => {
    let createPosts = 0;
    page.on('request', (req) => {
      if (req.method() === 'POST' && req.url().endsWith('/api/characters')) createPosts++;
    });

    await page.getByTestId('new-character').click();
    await expect(page.locator('#newName')).toBeVisible();
    await page.fill('#newName', '   ');
    await page.fill('#newRace', 'Human');
    await page.fill('#newClass', 'Fighter');
    await page.locator('.modal button:has-text("Create")').click();

    await expect(page.locator('#newCharError')).toBeVisible();
    await expect(page.locator('#newCharError')).toContainText('Character name is required');
    await expect(page.locator('#newName')).toBeVisible();
    expect(createPosts).toBe(0);

    const unnamed = await page.evaluate(async () => {
      const chars = await (window as any).api('GET', '/api/characters');
      return chars.filter((c: any) => c.name === 'Unnamed').length;
    });
    expect(unnamed).toBe(0);

    await closeGenericModal(page);
  });
});

test.describe('P0 mobile More sheet', () => {
  test.use({ viewport: { width: 390, height: 844 } });

  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('More sheet exposes search, Rules, Homebrew, theme, locale and Install App', async ({ page }) => {
    await page.getByTestId('nav-more').click();
    const sheet = page.locator('#bottom-sheet-more-nav');
    await expect(sheet).toBeVisible({ timeout: NAV_TIMEOUT });

    await expect(sheet).toContainText('Search everything');
    await expect(sheet).toContainText('Rules');
    await expect(sheet).toContainText('Homebrew');
    await expect(sheet).toContainText('Language');
    await expect(sheet).toContainText('Install App');
    await expect(sheet.locator('#moreLocaleSelect')).toBeVisible();

    // Rules entry opens the Rules view and closes the sheet.
    await sheet.getByRole('button', { name: 'Rules' }).click();
    await expect(page.getByTestId('rules-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(sheet).toBeHidden({ timeout: 3000 });

    // Homebrew entry opens the Homebrew view.
    await page.getByTestId('nav-more').click();
    const sheet2 = page.locator('#bottom-sheet-more-nav');
    await expect(sheet2).toBeVisible({ timeout: NAV_TIMEOUT });
    await sheet2.getByRole('button', { name: 'Homebrew' }).click();
    await expect(page.getByTestId('homebrew-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(sheet2).toBeHidden({ timeout: 3000 });

    // Theme toggle in the sheet flips the document theme.
    const before = await page.locator('html').getAttribute('data-theme');
    await page.getByTestId('nav-more').click();
    const sheet3 = page.locator('#bottom-sheet-more-nav');
    await expect(sheet3).toBeVisible({ timeout: NAV_TIMEOUT });
    await sheet3.getByRole('button', { name: /dark mode|light mode/i }).click();
    await expect(page.locator('html')).not.toHaveAttribute('data-theme', before ?? 'light');
  });
});
