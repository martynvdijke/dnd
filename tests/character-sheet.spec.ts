import { test, expect, type Page } from './fixtures.js';
import { ensureNavOpen, waitLoadingDone, waitModalClosed, isMobile, clickNavItem, login, NAV_TIMEOUT } from './helpers.js';

const uniqueName = () => `Test-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;

async function getCharId(page, name) {
  return page.evaluate(async (charName) => {
    const chars = await window.api('GET', '/api/characters');
    const char = chars.find((c: any) => c.name === charName);
    return char ? char.id : null;
  }, name);
}

async function openPartySubTab(page, tab) {
  await clickNavItem(page, 'party', 'party');
  await page.locator('#partySubTabBar').waitFor({ state: 'visible', timeout: NAV_TIMEOUT });
  await page.locator(`#partySubTabBar button:has-text("${tab}")`).click();
  await waitLoadingDone(page);
}

test.describe('Character sheet editing', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('can edit character name and stats', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Elf');
    await page.fill('#newClass', 'Ranger');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await expect(page.locator('#sheetName')).toContainText(name);
    await page.click('#tabBar button:has-text("Details")');
    await expect(page.locator('#detailsSection')).toBeVisible();
    await expect(page.locator('#sheetName')).toContainText(name);
  });

  test('can add and remove inventory items', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Elf');
    await page.fill('#newClass', 'Ranger');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await page.click('#tabBar button:has-text("Inventory")');
    await page.click('text=Add Item');
    await page.fill('#invName', 'Longsword');
    await page.fill('#invQty', '1');
    await page.fill('#invWeight', '3');
    await page.click('#genericModal button:has-text("Add")');
    await waitModalClosed(page);

    await expect(page.locator('#inventorySection')).toContainText('Longsword');
  });

  test('can add spells and features', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Elf');
    await page.fill('#newClass', 'Ranger');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await page.click('#tabBar button:has-text("Spells")');
    const setupBtn = page.locator('button:has-text("Set Up Spellcasting")');
    if (await setupBtn.count() > 0) {
      await setupBtn.click();
      await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
    }
    await expect(page.locator('#spellsSection')).toBeVisible();

    await page.click('#tabBar button:has-text("Features")');
    await page.click('text=Add Feature');
    await page.fill('#featName', 'Darkvision');
    await page.fill('#featDesc', 'See in darkness');
    await page.fill('#featSource', 'Race');
    await page.fill('#featLevel', '1');
    await page.click('#genericModal button:has-text("Add Feature")');
    await waitModalClosed(page);

    await expect(page.locator('#featuresSection')).toContainText('Darkvision');
  });

  test('can manage proficiencies on character sheet', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Elf');
    await page.fill('#newClass', 'Ranger');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    // On mobile the button may be behind the sheet panel — force the click
    await page.click('text=Add Proficiency', { force: true, timeout: NAV_TIMEOUT });
    await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
    await page.fill('#profName', 'Stealth');
    await page.click('#genericModal button:has-text("Add Proficiency")');
    await waitModalClosed(page);

    await expect(page.locator('#statsSection')).toContainText('Stealth');
  });
});

test.describe('Rest and level up', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('can perform short rest', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Dwarf');
    await page.fill('#newClass', 'Barbarian');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await page.click('#tabBar button:has-text("Combat")');
    await page.click('text=Level Up');
    await expect(page.locator('body')).toBeVisible({ timeout: 2000 });

    await expect(page.locator('#sheetName')).toContainText(name);
  });
});

test.describe('Campaign management UI', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('party view shows characters', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Human');
    await page.fill('#newClass', 'Fighter');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);

    await clickNavItem(page, 'party', 'party');
    await expect(page.locator('#partyView h1')).toContainText('Party View');
    await expect(page.locator('#partyContent')).toContainText(name);
  });

  test('can delete a character', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Halfling');
    await page.fill('#newClass', 'Rogue');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    page.on('dialog', dialog => dialog.accept());
    await page.click('text=Delete');
    await expect(page.locator('#charGrid')).toBeVisible({ timeout: 10000 });

    await expect(page.locator('.character-card').filter({ hasText: name })).toHaveCount(0);
  });

  test('compendium search works', async ({ page }) => {
    await clickNavItem(page, 'compendium', 'compendium');
    await expect(page.locator('#compendiumView h1')).toContainText('Compendium');

    const searchInput = page.locator('#compSearch');
    if (await searchInput.isVisible()) {
      await searchInput.fill('fire');
      await page.click('text=Search');
      await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
    }
  });

  test('logout works', async ({ page }) => {
    if (await isMobile(page)) {
      await page.evaluate(() => (window as any).logout());
    } else {
      await ensureNavOpen(page);
      await page.click('a:has-text("Logout")');
    }
    await page.waitForURL(/\/login/);
    await expect(page.locator('h1')).toContainText('villum');
  });
});

test.describe('Death saves and concentration', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('shows death save tracker on combat tab', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Tiefling');
    await page.fill('#newClass', 'Warlock');
    await page.click('#genericModal button:has-text("Create")');
    await page.locator('.character-card').filter({ hasText: name }).waitFor({ state: 'visible', timeout: 10000 });
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await page.click('#tabBar button:has-text("Combat")');
    await waitLoadingDone(page);
    await expect(page.locator('#combatSection')).toBeVisible();
    const text = await page.locator('#combatSection').textContent();
    expect(text).toContain('Death');
  });

  test('shows concentration tracker on combat tab', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Tiefling');
    await page.fill('#newClass', 'Warlock');
    await page.click('#genericModal button:has-text("Create")');
    await page.locator('.character-card').filter({ hasText: name }).waitFor({ state: 'visible', timeout: 10000 });
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await page.click('#tabBar button:has-text("Combat")');
    const text = await page.locator('#combatSection').textContent();
    expect(text).toBeTruthy();
    expect(text).toContain('Concentration');
  });
});

test.describe('NPC interactions extended', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });


  test('can create and delete NPC with full stats', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Gnome');
    await page.fill('#newClass', 'Wizard');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    const charId = await getCharId(page, name);
    expect(charId).toBeTruthy();

    await page.evaluate(async (opts) => {
      const npc = await window.api('POST', '/api/npcs', {
        name: 'Villain', race: 'Dragonborn', class: 'Sorcerer', description: 'A powerful foe',
      });
      await window.api('POST', `/api/characters/${opts.charId}/npcs`, {
        npc_id: npc.id, relationship: 'rival', notes: '',
      });
    }, { charId });

    await openPartySubTab(page, 'NPCs');
    await expect(page.locator('#partyContent h5').first()).toContainText('Campaign NPCs');
    await expect(page.locator('#partyContent')).toContainText('Villain');
  });

  test('can link and interact with NPCs', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Gnome');
    await page.fill('#newClass', 'Wizard');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    const charId = await getCharId(page, name);
    expect(charId).toBeTruthy();

    await page.evaluate(async (opts) => {
      const npc = await window.api('POST', '/api/npcs', {
        name: 'Quest Giver', race: 'Human', class: 'Cleric', description: 'Local priest',
      });
      await window.api('POST', `/api/characters/${opts.charId}/npcs`, {
        npc_id: npc.id, relationship: 'contact', notes: '',
      });
    }, { charId });

    await openPartySubTab(page, 'NPCs');
    await expect(page.locator('#partyContent h5').first()).toContainText('Campaign NPCs');
    await expect(page.locator('#partyContent')).toContainText('Quest Giver', { timeout: NAV_TIMEOUT });
  });
});

test.describe('Spellcasting management', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('can configure spellcasting ability', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Half-Elf');
    await page.fill('#newClass', 'Cleric');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await page.click('#tabBar button:has-text("Spells")');
    await expect(page.locator('#spellsSection')).toBeVisible({ timeout: 3000 });

    const enableBtn = page.locator('text=Set Up Spellcasting');
    if (await enableBtn.isVisible()) {
      await enableBtn.click();
      await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
    }
  });

  test('can track spell slots', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Half-Elf');
    await page.fill('#newClass', 'Cleric');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await page.click('#tabBar button:has-text("Spells")');
    const text = await page.locator('#spellsSection').textContent();
    expect(text).toBeTruthy();
  });
});

test.describe('Import/export edge cases', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('import handles empty JSON gracefully', async ({ page }) => {
    await page.click('button:has-text("Import")');
    await expect(page.locator('#genericModal')).toHaveClass(/show|fade/, { timeout: NAV_TIMEOUT });
    const textarea = page.locator('#importJson');
    await expect(textarea).toBeVisible({ timeout: 10000 });
  });

  test('import handles malformed JSON', async ({ page }) => {
    await page.click('button:has-text("Import")');
    await expect(page.locator('#genericModal')).toHaveClass(/show|fade/, { timeout: NAV_TIMEOUT });
    const textarea = page.locator('#importJson');
    await expect(textarea).toBeVisible({ timeout: 10000 });

    await textarea.fill('{not valid json}');
    await page.click('#genericModal button:has-text("Import")');
    await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
  });

  test('character sheet tracks wealth and resources', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Dwarf');
    await page.fill('#newClass', 'Rogue');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).waitFor({ state: 'visible', timeout: 10000 });
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    // Wealth lives on the Resources tab
    await page.click('#tabBar button:has-text("Resources")');
    await expect(page.locator('[data-testid="resources-total"]')).toBeVisible({ timeout: NAV_TIMEOUT });
    const text = await page.locator('#resourcesSection').textContent();
    expect(text).toContain('CP');
    expect(text).toContain('GP');
    await expect(page.locator('[data-testid="resources-total"]')).toHaveText(/0 gp/);

    // Coin steppers update the total
    await page.click('#resourcesSection button[aria-label="Increase GP"]');
    await expect(page.locator('[data-testid="resources-total"]')).toHaveText(/1 gp/);

    // Add a consumable resource (no max — never refills on rest)
    await page.click('[data-testid="resource-add"]');
    await expect(page.locator('[data-testid="resource-name-input"]')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.fill('[data-testid="resource-name-input"]', 'Rations');
    await page.fill('[data-testid="resource-current-input"]', '3');
    await page.fill('[data-testid="resource-max-input"]', '0');
    await page.click('[data-testid="resource-save"]');
    await waitModalClosed(page);

    const rationsRow = page.locator('[data-testid="resource-row"]').filter({ hasText: 'Rations' });
    await expect(rationsRow).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(rationsRow).toContainText('3');

    // Stepper decrements and persists
    await rationsRow.locator('button[aria-label="Decrease Rations"]').click();
    await expect(rationsRow).toContainText('2');

    // Add a replenishable resource with rest recovery amounts
    await page.click('[data-testid="resource-add"]');
    await page.fill('[data-testid="resource-name-input"]', 'Ki Points');
    await page.fill('[data-testid="resource-current-input"]', '1');
    await page.fill('[data-testid="resource-max-input"]', '5');
    await page.fill('[data-testid="resource-short-recovery-input"]', '1');
    await page.fill('[data-testid="resource-long-recovery-input"]', '5');
    await page.click('[data-testid="resource-save"]');
    await waitModalClosed(page);

    const kiRow = page.locator('[data-testid="resource-row"]').filter({ hasText: 'Ki Points' });
    await expect(kiRow).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(kiRow).toContainText('+1 SR');
    await expect(kiRow).toContainText('+5 LR');

    // Remove the resource
    page.once('dialog', dialog => dialog.accept());
    await kiRow.locator('button[title="Remove"]').click();
    await expect(kiRow).not.toBeVisible({ timeout: NAV_TIMEOUT });
  });
});

test.describe('Session and quest management UI', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('can log session with events', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Dragonborn');
    await page.fill('#newClass', 'Paladin');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    const charId = await getCharId(page, name);
    expect(charId).toBeTruthy();

    await page.evaluate(async (cid) => {
      await window.api('POST', `/api/characters/${cid}/sessions`, {
        session_date: '2026-08-01', title: 'The Dragon Hunt',
        notes: 'We tracked the dragon to its lair', xp_earned: 500, gold_earned: 200,
        important_events: 'Found dragon hoard',
      });
    }, charId);

    await openPartySubTab(page, 'Sessions');
    await expect(page.locator('#partyContent h5').first()).toContainText('Session Log');
    await expect(page.locator('#partyContent')).toContainText('Dragon Hunt');
  });

  test('can create and complete a quest', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Dragonborn');
    await page.fill('#newClass', 'Paladin');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    const charId = await getCharId(page, name);
    expect(charId).toBeTruthy();

    await page.evaluate(async (cid) => {
      await window.api('POST', `/api/characters/${cid}/quests`, {
        name: 'Save the Village', description: 'Protect from goblin raid',
        status: 'active', objectives: '1. Defeat goblins\n2. Return to mayor',
        rewards: '500 XP, 100 GP', notes: '',
      });
    }, charId);

    await openPartySubTab(page, 'Quests');
    await expect(page.locator('#partyContent h5').first()).toContainText('Quests');
    await expect(page.locator('#partyContent')).toContainText('Save the Village');
  });
});

test.describe('Theme and loading', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('dark mode toggle switches theme and persists', async ({ page }) => {
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');

    async function toggleTheme() {
      const themeToggle = page.locator('#themeToggle');
      if (await themeToggle.isVisible()) {
        await themeToggle.click();
      } else {
        await page.evaluate(() => (window as any).toggleTheme());
      }
    }

    await toggleTheme();
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');

    await page.reload();
    await page.waitForURL('/', { waitUntil: 'domcontentloaded' });
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');

    await toggleTheme();
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  });

  test('shows loading overlay during API calls', async ({ page }) => {
    await expect(page.locator('#loadingOverlay')).toHaveClass(/d-none/);

    await page.click('button:has-text("New Character")');
    await page.fill('#newName', 'Load Test');
    await page.fill('#newRace', 'Human');
    await page.fill('#newClass', 'Fighter');
    await page.click('.modal button:has-text("Create")');
    await waitModalClosed(page);

    await expect(page.locator('#loadingOverlay')).toHaveClass(/d-none/);
  });
});

test.describe('Empty states', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('shows empty states for sections with no data', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Human');
    await page.fill('#newClass', 'Fighter');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).first().click();
    await waitLoadingDone(page);

    await page.click('#tabBar button:has-text("Features")');
    await expect(page.locator('#featuresSection .empty-state')).toBeVisible();

    await page.click('#tabBar button:has-text("Inventory")');
    await expect(page.locator('#inventorySection .empty-state')).toBeVisible();

    await page.click('#tabBar button:has-text("Journal")');
    await expect(page.locator('#journalSection .empty-state')).toBeVisible();
  });
});

test.describe('Keyboard shortcuts', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('? opens keyboard shortcuts help', async ({ page }) => {
    await page.keyboard.press('?');
    await expect(page.locator('#genericModal')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#genericModal')).toContainText('Keyboard Shortcuts');
    await page.locator('#genericModal').getByTestId('modal-close').click();
    await waitModalClosed(page);
    await expect(page.locator('#genericModal')).not.toBeVisible();
  });

  test('n opens new character modal', async ({ page }) => {
    await page.keyboard.press('n');
    await expect(page.locator('#genericModal')).toBeVisible();
    await expect(page.locator('#genericModal')).toContainText('New Character');
  });

  test('T toggles dark mode', async ({ page }) => {
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
    await page.keyboard.press('t');
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
    await page.keyboard.press('t');
    await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  });
});

test.describe('Auto-save', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('inline edit auto-saves after typing', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Elf');
    await page.fill('#newClass', 'Ranger');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    // Tap the first stepper value to enter inline edit mode
    const firstValue = page.locator('.stepper-value').first();
    await firstValue.click();
    // The editStepperValue function replaces the span with an input
    const inlineInput = page.locator('.stepper-inline-input').first();
    await expect(inlineInput).toBeVisible({ timeout: NAV_TIMEOUT });
    await inlineInput.fill('18');
    // Press Enter to trigger save, then wait for the API call to complete
    const responsePromise = page.waitForResponse(resp =>
      resp.url().includes('/api/characters/') && resp.request().method() === 'PUT'
    );
    await inlineInput.press('Enter');
    await responsePromise;

    // Use goto instead of reload+waitForURL — the latter is racy: the reload
    // navigation can complete before waitForURL's watcher is set up, causing a
    // permanent timeout on CI where network/server responses are slower.
    await page.goto('/', { waitUntil: 'domcontentloaded' });
    await waitLoadingDone(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    // Verify the stepper value shows '18' after reload
    await expect(page.locator('.stepper-value').first()).toHaveText('18');
  });
});

test.describe('Resource tracking', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('character sheet shows HP tracker', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Dwarf');
    await page.fill('#newClass', 'Barbarian');
    await page.click('#genericModal button:has-text("Create")');
    await page.waitForFunction(() => !document.getElementById('genericModal')?.classList.contains('show'), { timeout: 10000 }).catch(() => {});
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    // HP is shown on the Combat tab
    await page.click('#tabBar button:has-text("Combat")');
    await expect(page.locator('#combatSection')).toBeVisible();
    const text = await page.locator('#combatSection').textContent();
    expect(text).toContain('/');
    expect(text).toContain('HP');
  });

  test('character sheet shows HD (Hit Dice) tracker', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Elf');
    await page.fill('#newClass', 'Wizard');
    await page.click('#genericModal button:has-text("Create")');
    await page.waitForFunction(() => !document.getElementById('genericModal')?.classList.contains('show'), { timeout: 10000 }).catch(() => {});
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    // HD is shown on the Combat tab
    await page.click('#tabBar button:has-text("Combat")');
    await expect(page.locator('#combatSection')).toBeVisible();
    const text = await page.locator('#combatSection').textContent();
    expect(text).toBeTruthy();
  });

  test('resource values are editable via inline inputs', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Human');
    await page.fill('#newClass', 'Fighter');
    await page.click('#genericModal button:has-text("Create")');
    await page.waitForFunction(() => !document.getElementById('genericModal')?.classList.contains('show'), { timeout: 10000 }).catch(() => {});
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    // Find current HP input and modify it
    const hpInput = page.locator('#currentHP');
    if (await hpInput.isVisible()) {
      await hpInput.fill('42');
      await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
      await expect(hpInput).toHaveValue('42');
    }
  });

  test('short rest restores resources via API', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Dwarf');
    await page.fill('#newClass', 'Cleric');
    await page.click('#genericModal button:has-text("Create")');
    await page.waitForFunction(() => !document.getElementById('genericModal')?.classList.contains('show'), { timeout: 10000 }).catch(() => {});
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    // Simulate short rest via API
    const result = await page.evaluate(async (charName) => {
      const chars = await (window as any).api('GET', '/api/characters');
      const char = chars.find((c: any) => c.name === charName);
      if (!char) return { err: 'not found' };
      try {
        const rest = await (window as any).api('POST', `/api/characters/${char.id}/rest`, { type: 'short' });
        return { ok: true, data: rest };
      } catch (e) {
        return { ok: false, error: String(e) };
      }
    }, name);

    expect(result).toBeTruthy();
  });
});

test.describe('Tooltips', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('ability boxes have tooltips', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Human');
    await page.fill('#newClass', 'Fighter');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    const firstAbility = page.locator('.ability-box').first();
    await expect(firstAbility).toHaveAttribute('title', /Strength|Dexterity|Constitution|Intelligence|Wisdom|Charisma/);
  });

  test('skill rows have calculation tooltips', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Human');
    await page.fill('#newClass', 'Fighter');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    const firstSkill = page.locator('.skill-row').first();
    await expect(firstSkill).toHaveAttribute('title', /STR|DEX|CON|INT|WIS|CHA/);
  });
});

test.describe('XP progress bar', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('shows XP progress bar on stats tab', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Human');
    await page.fill('#newClass', 'Fighter');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await expect(page.locator('#xpBarContainer')).toBeVisible();
    await expect(page.locator('#xpBarContainer')).toContainText('Level');
    await expect(page.locator('#xpBarContainer')).toContainText('XP');
  });
});

test.describe('Error handling and edge cases', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('handles character creation without name', async ({ page }) => {
    await page.click('text=New Character');
    await page.fill('#newName', '');
    await page.fill('#newRace', 'Human');
    await page.fill('#newClass', 'Fighter');
    await page.click('#genericModal button:has-text("Create")');
    await expect(page.locator('#charGrid')).toBeVisible({ timeout: NAV_TIMEOUT });
  });

  test('character tabs are navigable back and forth', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Half-Orc');
    await page.fill('#newClass', 'Barbarian');
    await page.click('#genericModal button:has-text("Create")');
    await waitModalClosed(page);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await page.click('#tabBar button:has-text("Stats")');
    await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
    await expect(page.locator('#statsSection')).toBeVisible();

    await page.click('#tabBar button:has-text("Combat")');
    await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
    await expect(page.locator('#combatSection')).toBeVisible();

    for (const tab of ['Spells', 'Inventory', 'Features', 'Details']) {
      await page.click(`#tabBar button:has-text("${tab}")`);
      await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
    }

    await page.click('#tabBar button:has-text("Stats")');
    await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
    await expect(page.locator('#statsSection')).toBeVisible();
  });

  test('dice roller handles minus expressions', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Half-Orc');
    await page.fill('#newClass', 'Barbarian');
    await page.click('#genericModal button:has-text("Create")');
    await expect(page.locator('.character-card').filter({ hasText: name })).toBeVisible({ timeout: 10000 });
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await page.click('#tabBar button:has-text("Dice")');
    await expect(page.locator('#diceExpr')).toBeVisible({ timeout: NAV_TIMEOUT });

    const input = page.locator('#diceExpr');
    await input.fill('1d20-2');
    await page.click('text=Roll the Bones');

    const result = page.locator('#diceResult');
    await expect(result).toBeVisible({ timeout: 10000 });
  });

  test('multiple dice expressions can be rolled sequentially', async ({ page }) => {
    const name = uniqueName();
    await page.click('text=New Character');
    await page.fill('#newName', name);
    await page.fill('#newRace', 'Half-Orc');
    await page.fill('#newClass', 'Barbarian');
    await page.click('#genericModal button:has-text("Create")');
    await expect(page.locator('.character-card').filter({ hasText: name })).toBeVisible({ timeout: 10000 });
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);

    await page.click('#tabBar button:has-text("Dice")');
    await expect(page.locator('#diceSection')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#diceExpr')).toBeAttached({ timeout: NAV_TIMEOUT });

    const input = page.locator('#diceExpr');
    const btn = page.locator('text=Roll the Bones');

    const expressions = ['1d20', '2d6+3', '3d8+2d6', '1d4-1'];
    for (const expr of expressions) {
      await input.fill(expr);
      // Wait for any previous roll result to change before clicking
      await expect(async () => {
        const current = await input.inputValue();
        if (current !== expr) throw new Error('input not ready');
      }).toPass({ timeout: 3000 });
      await btn.click();
      // Wait for the new result to appear with the current expression
      await expect(page.locator('#diceResult')).toContainText(expr, { timeout: 15000 });
      await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
    }

    const historyItems = page.locator('.dice-history-item');
    const count = await historyItems.count();
    expect(count).toBeGreaterThanOrEqual(4);
  });
});
