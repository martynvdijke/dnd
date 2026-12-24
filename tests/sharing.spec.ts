import { test, expect } from './fixtures.js';
import { NAV_TIMEOUT, login, waitLoadingDone, waitModalClosed, clickSecondaryNavItem } from './helpers.js';

const uniqueName = () => `S-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;

async function createCharacter(page: import('@playwright/test').Page, name: string) {
  await page.click('text=New Character');
  await page.fill('#newName', name);
  await page.fill('#newRace', 'Human');
  await page.fill('#newClass', 'Fighter');
  await page.click('#genericModal button:has-text("Create")');
  await waitModalClosed(page);
}

test.describe('Public Sharing', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('shared links view lists and revokes a character link', async ({ page }) => {
    const name = uniqueName();
    await createCharacter(page, name);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);
    await expect(page.locator('#sheetName')).toBeVisible();

    // Share the character from the sheet (Details tab) — still uses the share modal.
    await page.click('#tabBar button:has-text("Details")');
    await page.click('text=Share Character');
    await expect(page.locator('#shareUrl')).toBeVisible();
    const url = await page.locator('#shareUrl').inputValue();
    expect(url).toContain('/api/share/');
    await page.locator('button:has-text("Close")').click();
    await waitModalClosed(page);

    // Shared Links is a routed view, not a modal.
    await clickSecondaryNavItem(page, 'shared', 'more-nav', 'Shared Links');
    await expect(page.getByTestId('shared-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByRole('heading', { name: 'Shared Links', level: 1 })).toBeVisible();
    await expect(page).toHaveURL(/#\/shared/);
    await expect(page.getByTestId('shared-links-list')).toBeVisible();
    await expect(page.locator('#genericModal')).not.toHaveClass(/show/);
    await expect(page.locator('.modal-backdrop')).toHaveCount(0);

    const row = page.locator('#sharedLinksList [data-testid="share-link-row"]').filter({ hasText: name });
    await expect(row).toHaveCount(1, { timeout: NAV_TIMEOUT });
    await expect(row).toContainText(url);
    await expect(row).toContainText('Created');
    await expect(row).toContainText('Character');
    await expect(row.getByTestId('share-link-meta')).toContainText('Created');
    await expect(row.getByTestId('share-link-actions')).toBeVisible();

    // Copy link uses the browser clipboard API and confirms with a toast.
    await page.evaluate(() => {
      (window as any).__copiedText = '';
      Object.defineProperty(navigator, 'clipboard', {
        configurable: true,
        value: {
          writeText: async (text: string) => { (window as any).__copiedText = text; },
        },
      });
    });
    const copyBtn = row.getByRole('button', { name: 'Copy link' });
    await expect(copyBtn).toBeVisible();
    await copyBtn.click();
    await expect(page.locator('#toastContainer')).toContainText('Link copied', { timeout: NAV_TIMEOUT });
    expect(await page.evaluate(() => (window as any).__copiedText)).toBe(url);

    // Revoking goes through the confirm dialog.
    await row.getByRole('button', { name: 'Revoke link' }).click();
    await expect(page.getByTestId('confirm-dialog')).toBeVisible();
    await expect(page.getByTestId('confirm-dialog')).toContainText('Revoke this link? It will stop working immediately.');
    await page.getByTestId('confirm-dialog-accept').click();
    await expect(page.getByTestId('confirm-dialog')).toBeHidden({ timeout: NAV_TIMEOUT });
    await expect(row).toHaveCount(0, { timeout: NAV_TIMEOUT });
    await expect(page.locator('.modal-backdrop')).toHaveCount(0);
  });

  test('shared view shows expiry metadata for a link with expires_in', async ({ page }) => {
    const name = uniqueName();
    const share = await page.evaluate(async (charName) => {
      const ch = await (window as any).api('POST', '/api/characters', {
        name: charName,
        race: 'Human',
        class: 'Fighter',
      });
      return await (window as any).api('POST', '/api/share', {
        entity_type: 'character',
        entity_id: ch.id,
        expires_in: 24,
      });
    }, name);
    expect(share.url).toContain('/api/share/');
    expect(share.expires_at).toBeTruthy();

    await clickSecondaryNavItem(page, 'shared', 'more-nav', 'Shared Links');
    await expect(page.getByTestId('shared-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    const row = page.locator('#sharedLinksList [data-testid="share-link-row"]').filter({ hasText: name });
    await expect(row).toHaveCount(1, { timeout: NAV_TIMEOUT });
    await expect(row).toContainText('Created');
    await expect(row).toContainText('Expires');
    await expect(row).toContainText(share.url);
    await expect(row).not.toContainText('Expired');
  });

  test('shared view shows an empty state when there are no links', async ({ page }) => {
    // Make the empty response deterministic regardless of links created by other tests.
    await page.evaluate(() => {
      const orig = window.fetch.bind(window);
      window.fetch = (input: RequestInfo | URL, init?: RequestInit) => {
        const raw: any = input;
        const url = typeof input === 'string' ? input : ((raw && raw.url) || String(input));
        if (url.includes('/api/share')) {
          return Promise.resolve(new Response('[]', {
            status: 200,
            headers: { 'Content-Type': 'application/json' },
          }));
        }
        return orig(input, init);
      };
    });
    await clickSecondaryNavItem(page, 'shared', 'more-nav', 'Shared Links');
    await expect(page.getByTestId('shared-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    const list = page.getByTestId('shared-links-list');
    await expect(list).toContainText('No Shared Links Yet');
    await expect(list).toContainText('Use the share button on a character, party, note, journal, map, or file to create one.');
    await expect(list.locator('.empty-state')).toBeVisible();
    await expect(list.locator('[data-testid="share-link-row"]')).toHaveCount(0);
  });

  test('direct deep link #/shared renders on load and first reload', async ({ page }) => {
    const shareUrl = await page.evaluate(async () => {
      const ch = await (window as any).api('POST', '/api/characters', {
        name: `Deep-${Date.now()}`,
        race: 'Human',
        class: 'Fighter',
      });
      const res = await (window as any).api('POST', '/api/share', {
        entity_type: 'character',
        entity_id: ch.id,
      });
      return res.url as string;
    });
    expect(shareUrl).toContain('/api/share/');

    await page.goto('/#/shared', { waitUntil: 'domcontentloaded' });
    // Force a fresh document load at #/shared (the goto above can be a
    // same-document hash change when the app is already on '/#/...').
    await page.reload({ waitUntil: 'domcontentloaded' });
    await waitLoadingDone(page);
    await expect(page.getByTestId('shared-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('shared-links-list')).toContainText(shareUrl, { timeout: NAV_TIMEOUT });
    await expect(page.locator('#sharedLinksList')).not.toContainText('Loading shared links');

    await page.reload({ waitUntil: 'domcontentloaded' });
    await waitLoadingDone(page);
    await expect(page.getByTestId('shared-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('shared-links-list')).toContainText(shareUrl, { timeout: NAV_TIMEOUT });
    await expect(page.locator('#sharedLinksList')).not.toContainText('Loading shared links');
  });

  test('shared view leaves the sidebar usable with no blocking backdrop', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 720 });
    const shared = page.locator('#appSidebar [data-testid="nav-shared"]');
    const characters = page.locator('#appSidebar [data-testid="nav-characters"]');

    await shared.click();
    await expect(page.getByTestId('shared-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('.modal-backdrop')).toHaveCount(0);
    await expect(page.locator('body')).not.toHaveClass(/modal-open/);

    await characters.click();
    await expect(page.locator('#charactersView')).toBeVisible({ timeout: NAV_TIMEOUT });

    await shared.click();
    await expect(page.getByTestId('shared-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('.modal-backdrop')).toHaveCount(0);
    await characters.click();
    await expect(page.locator('#charactersView')).toBeVisible({ timeout: NAV_TIMEOUT });
  });

  test('note share button creates a public link', async ({ page }) => {
    const name = uniqueName();
    await createCharacter(page, name);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);
    await expect(page.locator('#sheetName')).toBeVisible();
    await page.waitForFunction(() => (window as any).currentChar?.id > 0);
    const cid = await page.evaluate(() => (window as any).currentChar.id);

    // Seed a note via the API
    await page.evaluate(async (opts) => {
      await window.api('POST', '/api/notes', {
        character_id: opts.cid,
        title: 'Shared Note',
        content: 'note body',
        visibility: 'both',
        category: 'plot',
      });
    }, { cid });

    await page.click('#tabBar button:has-text("Notes")');
    await expect(page.locator('body')).toBeVisible({ timeout: 2000 });
    await expect(page.locator('#notesSection')).toContainText('Shared Note');

    // Share the note from its card (still the share modal)
    await page.locator('#notesSection button[title="Share note"]').click();
    await expect(page.locator('#shareUrl')).toBeVisible();
    const url = await page.locator('#shareUrl').inputValue();
    expect(url).toContain('/api/share/');

    // The shared note appears in the Shared Links view with a label
    await page.locator('button:has-text("Close")').click();
    await waitModalClosed(page);
    await clickSecondaryNavItem(page, 'shared', 'more-nav', 'Shared Links');
    await expect(page.getByTestId('shared-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#sharedLinksList [data-testid="share-link-row"]').filter({ hasText: 'Shared Note' }).first()).toBeVisible();
  });
});
