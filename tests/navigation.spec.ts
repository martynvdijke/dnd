import { test, expect } from './fixtures.js';
import { clickBottomTabForce, login, NAV_TIMEOUT } from './helpers.js';

test.describe('Navigation: Bottom Tab Bar & Sidebar', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('desktop sidebar is visible at 1280x720', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 720 });
    const sidebar = page.locator('#appSidebar');
    await expect(sidebar).toBeVisible({ timeout: NAV_TIMEOUT });
  });

  test('bottom tab bar is visible on mobile at 390x844', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    const bottomBar = page.locator('.bottom-tab-bar');
    await expect(bottomBar).toBeVisible({ timeout: NAV_TIMEOUT });
  });

  test('bottom tabs change views', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });

    await clickBottomTabForce(page, 'dice');
    await expect(page.locator('#diceView')).toBeVisible({ timeout: NAV_TIMEOUT });

    await clickBottomTabForce(page, 'characters');
    await expect(page.locator('#charactersView')).toBeVisible({ timeout: NAV_TIMEOUT });

    await clickBottomTabForce(page, 'party');
    await expect(page.locator('#partyView')).toBeVisible({ timeout: NAV_TIMEOUT });

    await clickBottomTabForce(page, 'compendium');
    await expect(page.getByTestId('compendium-view')).toBeVisible({ timeout: NAV_TIMEOUT });
  });

  test('sidebar nav items change views on desktop', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 720 });

    await page.locator('.sidebar-nav-item[data-nav="dice"]').click();
    await expect(page.locator('#diceView')).toBeVisible({ timeout: NAV_TIMEOUT });

    await page.locator('.sidebar-nav-item[data-nav="characters"]').click();
    await expect(page.locator('#charactersView')).toBeVisible({ timeout: NAV_TIMEOUT });
  });

  test('More menu button exists on mobile', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await expect(page.locator('#moreTabBtn')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#moreTabBtn')).toContainText('More');
  });

  test('session mode topbar exists in DOM', async ({ page }) => {
    await expect(page.locator('#sessionModeTopbar')).toBeAttached({ timeout: NAV_TIMEOUT });
  });

  test('navigation test ids are unique across desktop and mobile surfaces', async ({ page }) => {
    const counts = await page.evaluate(() => {
      const result: Record<string, number> = {};
      document
        .querySelectorAll('[data-testid^="nav-"], [data-testid^="topnav-"], [data-testid^="mobilenav-"]')
        .forEach((el) => {
          const id = el.getAttribute('data-testid') || '';
          result[id] = (result[id] || 0) + 1;
        });
      return result;
    });
    expect(Object.keys(counts).length).toBeGreaterThan(0);
    for (const [id, count] of Object.entries(counts)) {
      expect(count, `duplicate navigation test id: ${id}`).toBeLessThanOrEqual(1);
    }
    const expected = [
      'topnav-recaps',
      'nav-recaps',
      'mobilenav-characters',
      'mobilenav-party',
      'mobilenav-dice',
      'mobilenav-compendium',
    ];
    for (const id of expected) {
      await expect(page.locator(`[data-testid="${id}"]`)).toHaveCount(1);
    }
  });
});
