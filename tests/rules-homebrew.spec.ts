import { test, expect, type Page } from './fixtures.js';
import { login, waitModalClosed, NAV_TIMEOUT } from './helpers.js';

// Simulate one failed API GET by wrapping window.fetch (page.route does not
// reliably intercept fetches made by a service-worker-controlled page).
async function failNextFetch(page: Page, urlPart: string, status = 500, message = 'simulated failure') {
  await page.evaluate(({ part, code, error }) => {
    const w = window as any;
    if (!w.__origFetch) w.__origFetch = window.fetch.bind(window);
    let remaining = 1;
    window.fetch = (input: any, init?: any) => {
      const url = typeof input === 'string' ? input : (input && input.url) || '';
      if (remaining > 0 && url.includes(part)) {
        remaining--;
        return Promise.resolve(new Response(JSON.stringify({ error }), {
          status: code,
          headers: { 'Content-Type': 'application/json' },
        }));
      }
      return w.__origFetch(input, init);
    };
  }, { part: urlPart, code: status, error: message });
}

async function restoreFetch(page: Page) {
  await page.evaluate(() => {
    const w = window as any;
    if (w.__origFetch) {
      window.fetch = w.__origFetch;
      w.__origFetch = null;
    }
  });
}

async function openRules(page: Page) {
  await page.locator('#appSidebar [data-testid="nav-rules"]').click();
  await expect(page.getByTestId('rules-view')).toBeVisible({ timeout: NAV_TIMEOUT });
}

async function openHomebrew(page: Page) {
  await page.locator('#appSidebar [data-testid="nav-homebrew"]').click();
  await expect(page.getByTestId('homebrew-view')).toBeVisible({ timeout: NAV_TIMEOUT });
}

test.describe('Rules & Quick Reference', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('renders ordered sections and filters via search and chips', async ({ page }) => {
    await openRules(page);

    await expect(page.getByTestId('rules-list')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('rules-section').first()).toBeVisible({ timeout: NAV_TIMEOUT });
    // GET /api/quickref returns the 10 canonical sections.
    await expect.poll(() => page.getByTestId('rules-section').count(), { timeout: NAV_TIMEOUT }).toBeGreaterThanOrEqual(10);
    await expect(page.getByTestId('rules-list')).toContainText('Blinded');
    await expect(page.getByTestId('rules-status')).toContainText('entries across');

    // Section chips narrow the list and update the status line.
    await expect.poll(() => page.getByTestId('rules-chip').count(), { timeout: NAV_TIMEOUT }).toBeGreaterThanOrEqual(10);
    const conditionsChip = page.locator('[data-testid="rules-chip"][data-rules-chip="conditions"]');
    await conditionsChip.click();
    await expect(conditionsChip).toHaveAttribute('aria-pressed', 'true');
    await expect(page.getByTestId('rules-section')).toHaveCount(1);
    await expect(page.getByTestId('rules-status')).toContainText('entries in Conditions');

    // "All" restores every section.
    await page.locator('[data-testid="rules-chip"][data-rules-chip=""]').click();
    await expect.poll(() => page.getByTestId('rules-section').count(), { timeout: NAV_TIMEOUT }).toBeGreaterThanOrEqual(10);

    // Searching filters entries across sections.
    await page.getByTestId('rules-search').fill('grappled');
    await expect(page.getByTestId('rules-list')).toContainText('Grappled');
    await expect(page.getByTestId('rules-list')).not.toContainText('Blinded');
    await expect(page.getByTestId('rules-status')).toContainText('Showing');

    // A query with no matches shows the empty state; clearing restores content.
    await page.getByTestId('rules-search').fill('zzzz-no-such-rule-entry');
    await expect(page.getByTestId('rules-empty')).toBeVisible();
    await expect(page.getByTestId('rules-list')).toContainText('No rules match');
    await page.getByTestId('rules-empty').getByRole('button', { name: 'Clear search' }).click();
    await expect(page.getByTestId('rules-search')).toHaveValue('');
    await expect(page.getByTestId('rules-empty')).toBeHidden();
    await expect(page.getByTestId('rules-section').first()).toBeVisible();

    // The search clear button (x) is shown for non-empty queries.
    await page.getByTestId('rules-search').fill('dodge');
    await expect(page.locator('#rulesClear')).toBeVisible();
    await page.locator('#rulesClear').click();
    await expect(page.getByTestId('rules-search')).toHaveValue('');
  });

  test('shows an error state with a retry that recovers', async ({ page }) => {
    await openRules(page);
    await expect(page.getByTestId('rules-section').first()).toBeVisible({ timeout: NAV_TIMEOUT });

    // Leave the view, fail the next fetch, and reopen Rules.
    await page.locator('#appSidebar [data-testid="nav-characters"]').click();
    await failNextFetch(page, '/api/quickref', 500, 'quickref unavailable');
    await openRules(page);

    await expect(page.getByTestId('rules-error')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('rules-retry')).toBeVisible();

    await restoreFetch(page);
    await page.getByTestId('rules-retry').click();
    await expect(page.getByTestId('rules-error')).toBeHidden({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('rules-section').first()).toBeVisible({ timeout: NAV_TIMEOUT });
  });
});

test.describe('Homebrew Manager', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('lists type tabs, validates, creates, edits, searches and deletes a feat', async ({ page }) => {
    await openHomebrew(page);

    await expect(page.getByTestId('homebrew-type-tabs')).toBeVisible();
    await expect(page.getByTestId('homebrew-type-tab')).toHaveCount(7);
    await expect(page.getByTestId('homebrew-list')).toHaveAttribute('aria-busy', 'false', { timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('homebrew-status')).not.toBeEmpty();

    // Switch to the Feats tab.
    const featsTab = page.locator('[data-testid="homebrew-type-tab"][data-hb-type="feats"]');
    await featsTab.click();
    await expect(featsTab).toHaveAttribute('aria-selected', 'true');

    const stamp = Date.now();
    const name = `E2E Homebrew Feat ${stamp}`;
    const updatedName = `E2E Revised Feat ${stamp}`;

    // Open the create form and verify validation rejects an empty name.
    await page.getByTestId('homebrew-new-btn').click();
    const form = page.getByTestId('homebrew-form');
    await expect(form).toBeVisible();
    await expect(page.getByTestId('homebrew-form-name')).toBeVisible();
    await expect(page.getByTestId('homebrew-form-submit')).toBeVisible();
    await expect(page.getByTestId('homebrew-form-cancel')).toBeVisible();
    await expect(page.getByTestId('homebrew-form-error')).toBeHidden();

    await page.getByTestId('homebrew-form-submit').click();
    await expect(page.getByTestId('homebrew-form-error')).toBeVisible();
    await expect(page.getByTestId('homebrew-form-error')).toContainText('Name is required');
    await expect(form).toBeVisible();

    // Extra fields textarea rejects invalid JSON, then accepts the entry.
    await page.getByTestId('homebrew-form-name').fill(name);
    await page.locator('.hb-advanced summary').click();
    await expect(page.getByTestId('homebrew-form-extra')).toBeVisible();
    await page.getByTestId('homebrew-form-extra').fill('not json');
    await page.getByTestId('homebrew-form-submit').click();
    await expect(page.getByTestId('homebrew-form-error')).toContainText('More fields must be valid JSON');
    await page.getByTestId('homebrew-form-extra').fill('');
    await page.locator('[data-hb-field="description"]').fill('A feat drafted in the E2E suite.');
    await page.getByTestId('homebrew-form-submit').click();
    await waitModalClosed(page);

    const rowFor = (text: string) => page.getByTestId('homebrew-row').filter({ hasText: text });
    await expect(rowFor(name)).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('homebrew-list')).toContainText(name);

    // The API persisted it as homebrew (source forced server-side).
    const saved = await page.evaluate(async (featName) => {
      const rows = await (window as any).api('GET', '/api/homebrew/feats');
      return rows.find((r: any) => r.name === featName) || null;
    }, name);
    expect(saved).toBeTruthy();
    expect(saved.source).toBe('homebrew');
    expect(saved.is_homebrew).toBe(true);

    // Edit via the row action.
    await rowFor(name).getByTestId('homebrew-edit').click();
    await expect(form).toBeVisible();
    await expect(page.getByTestId('homebrew-form-name')).toHaveValue(name);
    await page.getByTestId('homebrew-form-name').fill(updatedName);
    await page.getByTestId('homebrew-form-submit').click();
    await waitModalClosed(page);
    await expect(rowFor(updatedName)).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(rowFor(name)).toHaveCount(0);

    // Search filters rows and shows the empty state for no matches.
    await page.getByTestId('homebrew-search').fill('zzzz-no-such-homebrew');
    await expect(page.getByTestId('homebrew-empty')).toBeVisible();
    await expect(page.getByTestId('homebrew-status')).toContainText('0 of');
    await page.locator('[data-testid="homebrew-empty"] [data-hb-clear]').click();
    await expect(page.getByTestId('homebrew-search')).toHaveValue('');
    await expect(rowFor(updatedName)).toBeVisible();

    // Delete (accept the confirm dialog) and verify removal.
    page.once('dialog', (dialog) => dialog.accept());
    await rowFor(updatedName).getByTestId('homebrew-delete').click();
    await expect(rowFor(updatedName)).toHaveCount(0, { timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('homebrew-list')).not.toContainText(updatedName);

    // Cancel closes a freshly opened form without creating anything.
    await page.getByTestId('homebrew-new-btn').click();
    await expect(form).toBeVisible();
    await page.getByTestId('homebrew-form-cancel').click();
    await waitModalClosed(page);
    await expect(form).toBeHidden();
  });

  test('shows an error state with a retry that recovers for a failed type', async ({ page }) => {
    await failNextFetch(page, '/api/homebrew/backgrounds', 500, 'backgrounds unavailable');

    await openHomebrew(page);
    const backgroundsTab = page.locator('[data-testid="homebrew-type-tab"][data-hb-type="backgrounds"]');
    await backgroundsTab.click();

    await expect(page.getByTestId('homebrew-error')).toBeVisible({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('homebrew-retry')).toBeVisible();

    await restoreFetch(page);
    await page.getByTestId('homebrew-retry').click();
    await expect(page.getByTestId('homebrew-error')).toBeHidden({ timeout: NAV_TIMEOUT });
    await expect(page.getByTestId('homebrew-list')).toHaveAttribute('aria-busy', 'false', { timeout: NAV_TIMEOUT });
  });
});
