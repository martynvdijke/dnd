import { test, expect } from './fixtures.js';
import { login, waitLoadingDone, NAV_TIMEOUT } from './helpers.js';

const uniqueName = () => `OpenChar-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;

test.describe('openChar global', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('opens the sheet on the requested tab and updates the hash', async ({ page }) => {
    const name = uniqueName();
    const ch = await page.evaluate(async (n) => {
      return window.api('POST', '/api/characters', { name: n, race: 'Human', class: 'Fighter' });
    }, name);

    await page.evaluate((id: number) => (window as any).openChar(id, 'journal'), ch.id);
    await waitLoadingDone(page);

    await expect(page.getByTestId('sheet-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page).toHaveURL(new RegExp(`#/sheet/${ch.id}/journal$`));
    await expect(page.locator('#journalSection')).toBeVisible({ timeout: NAV_TIMEOUT });
  });

  test('character card click opens the sheet and keeps the id in the hash', async ({ page }) => {
    const name = uniqueName();
    const ch = await page.evaluate(async (n) => {
      return window.api('POST', '/api/characters', { name: n, race: 'Elf', class: 'Wizard' });
    }, name);

    await page.evaluate(() => (window as any).loadCharacters());
    const card = page.locator('[data-testid="character-card"]').filter({ hasText: name });
    await expect(card).toBeVisible({ timeout: NAV_TIMEOUT });
    await card.click();
    await waitLoadingDone(page);

    await expect(page.getByTestId('sheet-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#sheetName')).toContainText(name);
    await expect(page).toHaveURL(new RegExp(`#/sheet/${ch.id}$`));
  });
});
