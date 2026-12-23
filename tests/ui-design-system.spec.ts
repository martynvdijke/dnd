import { test, expect, type Page } from './fixtures.js';
import { login, waitLoadingDone, waitModalClosed, NAV_TIMEOUT } from './helpers.js';

async function openViaSidebar(page: Page, view: string) {
  await page.locator(`#appSidebar [data-testid="nav-${view}"]`).click();
}

async function visibleH1Texts(page: Page, selector: string): Promise<string[]> {
  return page.locator(selector).evaluateAll((els) =>
    els
      .filter((el) => {
        const r = el.getBoundingClientRect();
        const cs = getComputedStyle(el);
        return r.width > 0 && r.height > 0 && cs.display !== 'none' && cs.visibility !== 'hidden';
      })
      .map((el) => (el.textContent || '').trim()),
  );
}

test.describe('UI design system', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('page views share one page-header structure and one visible h1', async ({ page }) => {
    // Characters view
    await expect(page.locator('#charactersView h1.page-header-title')).toBeVisible({ timeout: NAV_TIMEOUT });
    expect((await visibleH1Texts(page, '#charactersView h1')).length).toBe(1);

    // Shops: static header only, no duplicate dynamic h1
    await openViaSidebar(page, 'shops');
    await expect(page.locator('#shopsView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#shopsView .page-header-title')).toBeVisible();
    await expect.poll(() => visibleH1Texts(page, '#shopsView h1')).toEqual(['Shops & Trading']);

    // Party view uses the same component for its dynamic header
    await openViaSidebar(page, 'party');
    await expect(page.locator('#partyView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#partyView h1.page-header-title')).toContainText('Party View');
    expect((await visibleH1Texts(page, '#partyView h1')).length).toBe(1);

    // Encounter builder
    await openViaSidebar(page, 'encounters');
    await expect(page.locator('#encounterView h1.page-header-title')).toBeVisible({ timeout: NAV_TIMEOUT });
    expect((await visibleH1Texts(page, '#encounterView h1')).length).toBe(1);
  });

  test('primary button treatment is unified across btn-gold and btn-primary', async ({ page }) => {
    const newChar = page.getByTestId('new-character');
    const goldStyle = await newChar.evaluate((el) => {
      const cs = getComputedStyle(el);
      return { background: cs.backgroundColor, color: cs.color };
    });

    await newChar.click();
    const createBtn = page.locator('#genericModal button:has-text("Create")');
    await expect(createBtn).toBeVisible({ timeout: NAV_TIMEOUT });
    const primaryStyle = await createBtn.evaluate((el) => {
      const cs = getComputedStyle(el);
      return { background: cs.backgroundColor, color: cs.color };
    });
    expect(goldStyle).toEqual(primaryStyle);
    await page.keyboard.press('Escape');
    await waitModalClosed(page);
  });

  test('combat toolbar uses the primary + neutral hierarchy with semantic HP tokens', async ({ page }) => {
    const name = `DS-Goblin-${Date.now()}`;
    await page.evaluate(async (n) => {
      await (window as any).api('POST', '/api/combat', {
        name: n, type: 'monster', hp_max: 20, hp_current: 20, ac: 12, is_active: true,
      });
    }, name);
    await page.evaluate(() => (window as any).showCombatTracker());
    await expect(page.locator('#combatTrackerView')).toBeVisible({ timeout: NAV_TIMEOUT });
    const row = page.locator('#combatTrackerBody tr', { hasText: name });
    await expect(row).toBeVisible({ timeout: NAV_TIMEOUT });

    // Active row uses the semantic combat-active class, not Bootstrap table-active
    await expect(row).toHaveClass(/combat-active/);
    await expect(row).not.toHaveClass(/table-active/);

    const toolbar = page.locator('#combatTrackerContent .d-flex.gap-2').first();
    await expect(toolbar.locator('button:has-text("Add")')).toHaveClass(/btn-gold/);
    for (const label of ['Roll Init', 'Next Turn', 'Cast', 'End Encounter']) {
      const btn = toolbar.locator(`button:has-text("${label}")`);
      await expect(btn).toHaveClass(/btn-outline-primary/);
      await expect(btn).not.toHaveClass(/btn-outline-(warning|success|secondary)/);
    }
    const hpFill = row.locator('.hp-bar-fill');
    await expect(hpFill).toHaveAttribute('style', /var\(--success\)/);
    await page.evaluate(async () => {
      const entries = await (window as any).api('GET', '/api/combat');
      for (const e of entries) await (window as any).api('DELETE', `/api/combat/${e.id}`);
    });
  });

  test('admin uses h1 -> h2 -> h3 heading hierarchy and page-header', async ({ page }) => {
    await page.goto('/admin', { waitUntil: 'domcontentloaded' });
    await expect(page.locator('h1.page-header-title')).toContainText('Admin', { timeout: NAV_TIMEOUT });
    await expect(page.locator('#adminUsers h2')).toBeVisible();
    await page.locator('[data-admin-tab="events"]').click();
    await expect(page.locator('#adminEvents h3').first()).toBeVisible();
    // No duplicate active tabs
    await expect(page.locator('#adminTabs .nav-link.active')).toHaveCount(1);
  });
});
