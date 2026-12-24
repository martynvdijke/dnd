import { test, expect } from './fixtures.js';
import type { Page } from '@playwright/test';
import { NAV_TIMEOUT, login, waitLoadingDone } from './helpers.js';

const uniqueSuffix = () => `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;

async function seedCampaign(page: Page, name: string): Promise<number> {
  return page.evaluate(async (campaignName) => {
    const camp = await (window as any).api('POST', '/api/campaigns', {
      name: campaignName,
      description: 'Wiki discoverability test',
      dm_notes: '',
    });
    return camp.id as number;
  }, name);
}

async function seedWikiPage(
  page: Page,
  campaignId: number,
  title: string,
  content = `# ${title}\n\nSeeded wiki content.`,
): Promise<number> {
  return page.evaluate(async (opts) => {
    const p = await (window as any).api('POST', `/api/campaigns/${opts.campaignId}/wiki`, {
      campaign_id: opts.campaignId,
      title: opts.title,
      content: opts.content,
      visibility: 'public',
      tags: '[]',
      sort_order: 0,
    });
    return p.id as number;
  }, { campaignId, title, content });
}

test.describe('Wiki discoverability', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('desktop sidebar nav opens the active campaign wiki with page header', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 720 });
    const suffix = uniqueSuffix();

    // Two campaigns; the active one is not the alphabetically-first campaign,
    // so showWiki() must prefer currentCampaign over campaigns[0].
    const otherCampaign = await seedCampaign(page, `AA-Wiki-Other-${suffix}`);
    await seedWikiPage(page, otherCampaign, `Other Page ${suffix}`);
    const activeCampaign = await seedCampaign(page, `ZZ-Wiki-Active-${suffix}`);
    await seedWikiPage(page, activeCampaign, `Active Page ${suffix}`);

    await page.evaluate((id) => (window as any).selectCampaign(id), activeCampaign);
    await expect(page.locator('#partyView')).toBeVisible({ timeout: NAV_TIMEOUT });

    const navWiki = page.locator('[data-testid="nav-wiki"]');
    await expect(navWiki).toHaveCount(1);
    await navWiki.click();

    await expect(page.locator('#wikiView')).toBeVisible({ timeout: NAV_TIMEOUT });
    const content = page.locator('#wikiContent');
    await expect(content.locator('.page-header-title')).toContainText(
      `ZZ-Wiki-Active-${suffix} Wiki`,
      { timeout: NAV_TIMEOUT },
    );
    await expect(content.locator('.page-header-subtitle')).toBeVisible();
    await expect(content.locator('.page-header-actions')).toContainText('New Page');
    await expect(content.locator('.page-header-actions')).toContainText('Graph');
    await expect(content.locator('.col-md-3 .list-group-item')).toContainText(`Active Page ${suffix}`, {
      timeout: NAV_TIMEOUT,
    });
    await expect(content).not.toContainText(`Other Page ${suffix}`);

    await expect(navWiki).toHaveClass(/active/, { timeout: NAV_TIMEOUT });
    await expect(navWiki).toHaveAttribute('aria-current', 'page');
  });

  test('mobile More sheet exposes Campaign Wiki and closes after opening wiki', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    const suffix = uniqueSuffix();
    const campName = `Mobile-Wiki-${suffix}`;
    const pageTitle = `Mobile Wiki Page ${suffix}`;

    const campaignId = await seedCampaign(page, campName);
    await seedWikiPage(page, campaignId, pageTitle);
    await page.evaluate((id) => (window as any).selectCampaign(id), campaignId);
    await expect(page.locator('#partyView')).toBeVisible({ timeout: NAV_TIMEOUT });

    await page.locator('[data-testid="nav-more"]').click();
    const sheet = page.locator('#bottom-sheet-more-nav');
    await expect(sheet).toBeVisible({ timeout: NAV_TIMEOUT });

    const wikiButton = sheet.locator('button').filter({ hasText: 'Campaign Wiki' });
    await expect(wikiButton).toBeVisible();
    await wikiButton.click();

    await expect(page.locator('#wikiView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#wikiContent .page-header-title')).toContainText(
      `${campName} Wiki`,
      { timeout: NAV_TIMEOUT },
    );
    await expect(page.locator('#wikiContent')).toContainText(pageTitle, { timeout: NAV_TIMEOUT });
    await expect(sheet).toBeHidden({ timeout: NAV_TIMEOUT });

    // Opening a page from the mobile Pages offcanvas must keep the wiki view
    // active (the sidebar page link is an <a href="#">).
    await page.locator('#wikiPageContent [onclick^="toggleWikiSidebar()"]').click();
    const offcanvas = page.locator('#wikiOffcanvas');
    await expect(offcanvas).toHaveClass(/show/, { timeout: NAV_TIMEOUT });
    await offcanvas.locator('.list-group-item').filter({ hasText: pageTitle }).click();
    await expect(page.locator('#wikiView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page).toHaveURL(/#\/wiki/, { timeout: NAV_TIMEOUT });
    await expect(page.locator('#wikiPageContent .wiki-content')).toContainText(
      pageTitle,
      { timeout: NAV_TIMEOUT },
    );
  });

  test('clicking a wiki page link keeps the wiki view active', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 720 });
    const suffix = uniqueSuffix();
    const campName = `WikiPageClick-${suffix}`;
    const pageTitle = `Linked Page ${suffix}`;
    const marker = `WikiPageMarker${Date.now()}`;

    const campaignId = await seedCampaign(page, campName);
    await seedWikiPage(page, campaignId, pageTitle, `# ${pageTitle}\n\n${marker} content.`);
    await page.evaluate((id) => (window as any).selectCampaign(id), campaignId);
    await expect(page.locator('#partyView')).toBeVisible({ timeout: NAV_TIMEOUT });

    await page.locator('[data-testid="nav-wiki"]').click();
    await expect(page.locator('#wikiView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await page.locator('.col-md-3 .list-group-item').filter({ hasText: pageTitle }).click();

    await expect(page.locator('#wikiView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page).toHaveURL(/#\/wiki/, { timeout: NAV_TIMEOUT });
    await expect(page.locator('#wikiPageContent .wiki-content')).toContainText(marker, {
      timeout: NAV_TIMEOUT,
    });
    await expect(page.locator('#wikiPageContent h3')).toContainText(pageTitle);
  });

  test('deep link #/wiki renders wiki content on cold load and reload', async ({ page }) => {
    const suffix = uniqueSuffix();
    const pageTitle = `Deep Link Page ${suffix}`;
    // Digits sort before letters in the campaign list, so this becomes
    // campaigns[0] and showWiki()'s default target after a cold load.
    const campName = `0000-Wiki-DeepLink-${suffix}`;
    const campId = await seedCampaign(page, campName);
    await seedWikiPage(page, campId, pageTitle, '# Deep\n\nDeep link content.');

    // Be robust to an earlier-alphabetical campaign created by another spec:
    // make sure whichever campaign showWiki picks has the seeded page.
    const displayName = await page.evaluate(async (opts) => {
      const camps = await (window as any).api('GET', '/api/campaigns');
      const first = camps[0];
      if (!first) return '';
      if (first.id !== opts.campId) {
        await (window as any).api('POST', `/api/campaigns/${first.id}/wiki`, {
          campaign_id: first.id,
          title: opts.pageTitle,
          content: '# Deep\n\nDeep link content.',
          visibility: 'public',
          tags: '[]',
          sort_order: 0,
        });
      }
      return first.name as string;
    }, { campId, pageTitle });

    await page.goto('/#/wiki', { waitUntil: 'domcontentloaded' });
    // Force a fresh document load at #/wiki (goto may be a same-document hash change).
    await page.reload({ waitUntil: 'domcontentloaded' });
    await waitLoadingDone(page);
    await expect(page.locator('#wikiView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#wikiContent .page-header-title')).toContainText(
      `${displayName} Wiki`,
      { timeout: NAV_TIMEOUT },
    );
    await expect(page.locator('#wikiContent')).toContainText(pageTitle, { timeout: NAV_TIMEOUT });
    await expect(page.locator('#wikiContent')).not.toContainText('Loading wiki...');
    await expect(page.locator('#wikiContent')).not.toContainText('No Campaigns');

    await page.reload({ waitUntil: 'domcontentloaded' });
    await waitLoadingDone(page);
    await expect(page.locator('#wikiView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#wikiContent')).toContainText(pageTitle, { timeout: NAV_TIMEOUT });
    await expect(page.locator('#wikiContent')).not.toContainText('Loading wiki...');
  });

  test('search result for a wiki page opens the wiki page content', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 720 });
    const suffix = uniqueSuffix();
    const token = `WikiSearch${Date.now()}${Math.random().toString(36).slice(2, 7)}`;
    const marker = `UniqueWikiMarker${Date.now()}`;

    const campaignId = await seedCampaign(page, `ZZ-Wiki-Search-${suffix}`);
    await seedWikiPage(page, campaignId, token, `# ${token}\n\n${marker} body text.`);
    await page.evaluate((id) => (window as any).selectCampaign(id), campaignId);
    await expect(page.locator('#partyView')).toBeVisible({ timeout: NAV_TIMEOUT });

    await page.evaluate(() => (window as any).showSearchOverlay());
    await page.evaluate((q) => (window as any).doSearch(q), token);
    const result = page.locator('#cpResults .cp-result-item').filter({ hasText: token }).first();
    await expect(result).toBeVisible({ timeout: NAV_TIMEOUT });
    await result.click();

    await expect(page.locator('#wikiView')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.locator('#wikiPageContent .wiki-content')).toContainText(marker, {
      timeout: NAV_TIMEOUT,
    });
  });
});
