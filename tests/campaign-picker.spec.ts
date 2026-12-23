import { test, expect } from './fixtures.js';
import { NAV_TIMEOUT, login } from './helpers.js';

const uniqueName = () => `P-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;

test.describe('Campaign picker navigation', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('Back returns to the previous view and preserves the selected campaign', async ({ page }) => {
    const campName = `Picker Campaign ${uniqueName()}`;
    const camp = await page.evaluate(async (name: string) => {
      return (window as any).api('POST', '/api/campaigns', { name, party_name: 'Picker Party' });
    }, campName) as { id: number; name: string };

    // First run (no campaign selected): no Back affordance and no Sign Out.
    await page.evaluate(async () => {
      await (window as any).loadCampaignPicker();
    });
    await expect(page.getByTestId('campaign-picker-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('campaign-picker-back')).toBeHidden();
    await expect(page.locator('#campaignPickerView button:has-text("Sign Out")')).toHaveCount(0);

    // Pick the campaign (a DM lands in Party View).
    await page.locator('[data-testid="campaign-picker-card"]').filter({ hasText: campName }).click();
    await expect(page.locator('#partyView')).toBeVisible({ timeout: NAV_TIMEOUT });
    expect(await page.evaluate(() => (window as any).getCurrentCampaign?.()?.id)).toBe(camp.id);

    // Open the picker from another view: Back is visible and returns there.
    await page.evaluate(() => (window as any).showView('characters'));
    await expect(page.locator('#charactersView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.evaluate(async () => {
      await (window as any).loadCampaignPicker();
    });
    await expect(page.getByTestId('campaign-picker-view')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('campaign-picker-back')).toBeVisible();
    await expect(page.locator('#campaignPickerView button:has-text("Sign Out")')).toHaveCount(0);

    await page.getByTestId('campaign-picker-back').click();
    await expect(page.locator('#charactersView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('campaign-picker-view')).toBeHidden();
    expect(await page.evaluate(() => (window as any).getCurrentCampaign?.()?.id)).toBe(camp.id);
  });

  test('DM re-picking a campaign returns to the view they came from', async ({ page }) => {
    const suffix = uniqueName();
    const camps = await page.evaluate(async (s: string) => {
      const first = await (window as any).api('POST', '/api/campaigns', { name: `First ${s}`, party_name: 'P1' });
      const second = await (window as any).api('POST', '/api/campaigns', { name: `Second ${s}`, party_name: 'P2' });
      return [first, second];
    }, suffix) as Array<{ id: number; name: string }>;

    await page.evaluate(async (id: number) => {
      await (window as any).selectCampaign(id);
    }, camps[0].id);
    await expect(page.locator('#partyView')).toBeVisible({ timeout: NAV_TIMEOUT });

    // Move away from Party View, then re-open the picker and pick another campaign.
    await page.evaluate(() => (window as any).showView('encounter'));
    await expect(page.locator('#encounterView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.evaluate(async () => {
      await (window as any).loadCampaignPicker();
    });
    await expect(page.getByTestId('campaign-picker-view')).toBeVisible({ timeout: NAV_TIMEOUT });

    await page.locator('[data-testid="campaign-picker-card"]').filter({ hasText: `Second ${suffix}` }).click();
    await expect(page.locator('#encounterView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#partyView')).toBeHidden();
    expect(await page.evaluate(() => (window as any).getCurrentCampaign?.()?.id)).toBe(camps[1].id);
  });

  test('mobile More sheet exposes the brand and Logout', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await page.locator('[data-testid="nav-more"]').click();
    const sheet = page.locator('#bottom-sheet-more-nav');
    await expect(sheet).toBeVisible({ timeout: 5000 });

    const brand = sheet.getByTestId('more-sheet-brand');
    await expect(brand).toBeVisible();
    await expect(brand).toContainText('villum');
    await expect(brand.locator('img')).toBeVisible();

    const logout = sheet.getByTestId('more-sheet-logout');
    await expect(logout).toBeVisible();
    await expect(logout).toContainText('Logout');
  });
});
