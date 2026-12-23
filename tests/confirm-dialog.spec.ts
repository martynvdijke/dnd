import { test, expect, type Page } from './fixtures.js';
import { login, waitLoadingDone, waitModalClosed, confirmDialog, NAV_TIMEOUT } from './helpers.js';

const uniqueName = () => `CD-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;

async function createCharacterViaUi(page: Page, name: string) {
  await page.click('text=New Character');
  await page.fill('#newName', name);
  await page.fill('#newRace', 'Human');
  await page.fill('#newClass', 'Fighter');
  await page.click('#genericModal button:has-text("Create")');
  await waitModalClosed(page);
}

async function characterExists(page: Page, name: string): Promise<boolean> {
  return page.evaluate(async (n) => {
    const chars: any[] = await (window as any).api('GET', '/api/characters');
    return chars.some((c: any) => c.name === n);
  }, name);
}

test.describe('Confirm dialog', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('character delete: styled dialog, escape and cancel keep the character, accept deletes it, focus restores', async ({ page }) => {
    const name = uniqueName();
    await createCharacterViaUi(page, name);
    await page.locator('.character-card').filter({ hasText: name }).click();
    await waitLoadingDone(page);
    await expect(page.locator('#sheetName')).toBeVisible();

    const deleteBtn = page.locator('button[onclick="deleteChar()"]');
    await deleteBtn.click();

    const modal = page.locator('[data-testid="confirm-dialog"]');
    await expect(modal).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(modal).toHaveAttribute('role', 'dialog');
    await expect(modal).toHaveAttribute('aria-modal', 'true');
    // Message, title and action labels
    await expect(modal).toContainText('Delete this character?');
    await expect(modal.getByTestId('confirm-dialog-cancel')).toHaveText(/Cancel/);
    await expect(modal.getByTestId('confirm-dialog-accept')).toHaveText(/Delete/);
    // Initial focus is on Cancel
    await expect.poll(() => page.evaluate(() => document.activeElement?.getAttribute('data-testid')))
      .toBe('confirm-dialog-cancel');

    // Escape cancels; the character remains
    await page.keyboard.press('Escape');
    await expect(modal).toBeHidden({ timeout: NAV_TIMEOUT });
    expect(await characterExists(page, name)).toBe(true);

    // Cancel button cancels and focus returns to the opener
    await deleteBtn.click();
    await expect(modal).toBeVisible({ timeout: NAV_TIMEOUT });
    await modal.getByTestId('confirm-dialog-cancel').click();
    await expect(modal).toBeHidden({ timeout: NAV_TIMEOUT });
    expect(await characterExists(page, name)).toBe(true);
    await expect.poll(() => page.evaluate(() => (document.activeElement as HTMLElement | null)?.getAttribute('onclick')))
      .toBe('deleteChar()');

    // Accept deletes the character and returns to the list
    await deleteBtn.click();
    await expect(modal).toBeVisible({ timeout: NAV_TIMEOUT });
    await modal.getByTestId('confirm-dialog-accept').click();
    await expect(modal).toBeHidden({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#charactersView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('.character-card').filter({ hasText: name })).toHaveCount(0, { timeout: NAV_TIMEOUT });
    expect(await characterExists(page, name)).toBe(false);
  });

  test('htmx hx-confirm uses the styled dialog: cancel keeps the event, accept deletes it', async ({ page }) => {
    const campaign = await page.evaluate(async (name) => {
      const camp = await (window as any).api('POST', '/api/campaigns', { name, description: 'confirm e2e' });
      await (window as any).selectCampaign(camp.id);
      return camp;
    }, `CD campaign ${uniqueName()}`);
    const title = `CD event ${uniqueName()}`;
    try {
      await page.evaluate(async ({ cid, t }) => {
        await (window as any).api('POST', '/api/timeline', {
          campaign_id: cid, title: t, description: 'Delete me', event_date: '2026-12-01', event_type: 'plot',
        });
      }, { cid: campaign.id, t: title });

      await page.evaluate(() => (window as any).showTimeline());
      const row = page.locator('#timelineContent .list-group-item').filter({ hasText: title });
      await expect(row).toBeVisible({ timeout: NAV_TIMEOUT });

      // Cancel first: event survives
      await row.locator('button.btn-outline-danger').click();
      const modal = page.locator('[data-testid="confirm-dialog"]');
      await expect(modal).toBeVisible({ timeout: NAV_TIMEOUT });
      await expect(modal).toContainText('Delete this event?');
      await confirmDialog(page, false);
      await expect(row).toBeVisible({ timeout: NAV_TIMEOUT });

      // Accept: event is deleted
      await row.locator('button.btn-outline-danger').click();
      await expect(modal).toBeVisible({ timeout: NAV_TIMEOUT });
      await confirmDialog(page, true);
      await expect(page.locator('#timelineContent .list-group-item').filter({ hasText: title }))
        .toHaveCount(0, { timeout: NAV_TIMEOUT });
      const remaining = await page.evaluate(async ({ cid, t }) => {
        const events: any[] = await (window as any).api('GET', `/api/timeline?campaign_id=${cid}`);
        return events.filter((e: any) => e.title === t).length;
      }, { cid: campaign.id, t: title });
      expect(remaining).toBe(0);
    } finally {
      await page.evaluate(async (cid) => {
        await (window as any).api('DELETE', `/api/campaigns/${cid}`).catch(() => {});
      }, campaign.id);
    }
  });

  test('admin API token revoke uses the same styled dialog', async ({ page }) => {
    // Create a fresh token via the session + CSRF (no bearer needed for POST /api/tokens)
    const tokenName = `CD token ${uniqueName()}`;
    const csrfData = await (await page.request.get('/api/csrf-token')).json();
    const createResp = await page.request.post('/api/tokens', {
      data: { name: tokenName },
      headers: { 'X-CSRF-Token': csrfData.token },
    });
    expect(createResp.status()).toBe(201);

    await page.goto('/admin', { waitUntil: 'domcontentloaded' });
    await expect(page.locator('#adminTabs')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('[data-admin-tab="settings"]').click();
    const row = page.locator('#apiTokensTable tr').filter({ hasText: tokenName });
    await expect(row).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(row.locator('button:has-text("Revoke")')).toBeVisible();

    const modal = page.locator('[data-testid="confirm-dialog"]');
    // Cancel keeps the token active
    await row.locator('button:has-text("Revoke")').click();
    await expect(modal).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(modal).toContainText('Revoke this API token?');
    await expect(modal.getByTestId('confirm-dialog-accept')).toHaveText(/Revoke/);
    await modal.getByTestId('confirm-dialog-cancel').click();
    await expect(modal).toBeHidden({ timeout: NAV_TIMEOUT });
    await expect(row.locator('button:has-text("Revoke")')).toBeVisible({ timeout: NAV_TIMEOUT });

    // Accept revokes it
    await row.locator('button:has-text("Revoke")').click();
    await expect(modal).toBeVisible({ timeout: NAV_TIMEOUT });
    await confirmDialog(page, true);
    await expect(row.locator('button:has-text("Revoke")')).toHaveCount(0, { timeout: NAV_TIMEOUT });
    await expect(row).toContainText('Revoked');
  });
});
