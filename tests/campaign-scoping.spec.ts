import { test, expect, type Page } from './fixtures.js';
import { login, waitModalClosed, NAV_TIMEOUT } from './helpers.js';

async function createAndSelectCampaign(page: Page, label: string): Promise<number> {
  return page.evaluate(async (name) => {
    const camp = await (window as any).api('POST', '/api/campaigns', {
      name,
      description: 'campaign scoping test',
    });
    await (window as any).selectCampaign(camp.id);
    return camp.id as number;
  }, `${label} ${Date.now()}`);
}

test.describe('campaign scoping', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('timeline event form uses the active campaign instead of a raw numeric id', async ({ page }) => {
    const campaignId = await createAndSelectCampaign(page, 'Timeline Scoping');
    const title = `Scoped Timeline Event ${Date.now()}`;
    let eventId: number | null = null;
    try {
      await page.evaluate(() => (window as any).showTimeline());
      await expect(page.locator('#timelineContent')).toContainText('Campaign Timeline', { timeout: NAV_TIMEOUT });

      await page.locator('#timelineContent button:has-text("New Event")').click();
      await expect(page.locator('#genericModal')).toBeVisible();
      const modalBody = page.locator('#genericModalBody');
      await expect(modalBody.locator('input[name="campaign_id"]')).toHaveValue(String(campaignId));
      await expect(modalBody.locator('input[name="campaign_id"][type="number"]')).toHaveCount(0);
      await expect(modalBody.locator('input[name="campaign_id"]')).toHaveAttribute('type', 'hidden');
      await expect(modalBody).not.toContainText('Campaign ID');

      await modalBody.locator('input[name="title"]').fill(title);
      await modalBody.locator('input[name="event_date"]').fill('2026-12-20');
      await modalBody.locator('select[name="event_type"]').selectOption('discovery');
      await modalBody.locator('button:has-text("Create Event")').click();
      await waitModalClosed(page);
      await expect(page.locator('#timelineContent')).toContainText(title, { timeout: NAV_TIMEOUT });

      const event = await page.evaluate(async ({ cid, name }) => {
        const events = await (window as any).api('GET', `/api/timeline?campaign_id=${cid}`);
        return events.find((e: any) => e.title === name) || null;
      }, { cid: campaignId, name: title });
      expect(event, 'created timeline event should be returned for the campaign').toBeTruthy();
      expect(event.campaign_id).toBe(campaignId);
      eventId = event.id;
    } finally {
      await page.evaluate(async ({ id, cid }) => {
        if (id) await (window as any).api('DELETE', `/api/timeline/${id}`).catch(() => {});
        await (window as any).api('DELETE', `/api/campaigns/${cid}`).catch(() => {});
      }, { id: eventId, cid: campaignId });
    }
  });

  test('new one-shot form uses the active campaign', async ({ page }) => {
    const campaignId = await createAndSelectCampaign(page, 'One-Shot Scoping');
    const title = `Scoped One-Shot ${Date.now()}`;
    let oneshotId: number | null = null;
    try {
      await page.evaluate(() => (window as any).showNewOneShot());
      await expect(page.locator('#genericModal')).toBeVisible();
      const modalBody = page.locator('#genericModalBody');
      await expect(modalBody.locator('input[name="title"]')).toBeVisible({ timeout: NAV_TIMEOUT });
      await expect(modalBody.locator('input[name="campaign_id"]')).toHaveValue(String(campaignId));

      await modalBody.locator('input[name="title"]').fill(title);
      await modalBody.locator('button.btn-primary').click();
      await waitModalClosed(page);

      const adventure = await page.evaluate(async ({ cid, name }) => {
        const shots = await (window as any).api('GET', `/api/oneshot-adventures?campaign_id=${cid}`);
        return shots.find((a: any) => a.title === name) || null;
      }, { cid: campaignId, name: title });
      expect(adventure, 'created one-shot should belong to the selected campaign').toBeTruthy();
      expect(adventure.campaign_id).toBe(campaignId);
      oneshotId = adventure.id;
    } finally {
      await page.evaluate(async ({ id, cid }) => {
        if (id) await (window as any).api('DELETE', `/api/oneshot-adventures/${id}`).catch(() => {});
        await (window as any).api('DELETE', `/api/campaigns/${cid}`).catch(() => {});
      }, { id: oneshotId, cid: campaignId });
    }
  });
});
