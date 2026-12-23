import { test, expect, type Page } from './fixtures.js';
import { login, NAV_TIMEOUT } from './helpers.js';

type Box = { id: string; height: number };

/**
 * Measure the rendered height of every visible element matching a Playwright
 * locator, returning `id` (data-testid / id / text) and height in CSS pixels.
 */
async function measureHeights(page: Page, selector: string): Promise<Box[]> {
  return page.locator(selector).evaluateAll((els) =>
    els
      .filter((el) => {
        const r = el.getBoundingClientRect();
        const cs = getComputedStyle(el);
        return r.width > 0 && r.height > 0 && cs.visibility !== 'hidden' && cs.display !== 'none' && Number(cs.opacity) > 0;
      })
      .map((el) => {
        const r = el.getBoundingClientRect();
        const e = el as HTMLElement;
        return {
          id: e.getAttribute('data-testid') || e.id || (e.textContent || '').trim().slice(0, 30) || e.tagName,
          height: r.height,
        };
      }),
  );
}

/**
 * Compute WCAG 2.1 contrast ratio for the first visible match of each selector,
 * resolving transparent backgrounds by compositing ancestor background colors.
 * Elements sitting on gradients/images are reported as skipped (cannot compute
 * reliably), not failed.
 */
async function auditContrast(
  page: Page,
  selectors: string[],
): Promise<Array<{ selector: string; found: boolean; skipped?: string; contrast?: number; fg?: string; bg?: string }>> {
  return page.evaluate((sels) => {
    type RGBA = { r: number; g: number; b: number; a: number };

    function parseColor(color: string): RGBA | null {
      const m = color.match(/rgba?\(([^)]+)\)/);
      if (!m) return null;
      const parts = m[1].split(/[,\s/]+/).filter(Boolean).map(Number);
      if (parts.length < 3 || parts.some((n) => Number.isNaN(n))) return null;
      return { r: parts[0], g: parts[1], b: parts[2], a: parts.length > 3 ? parts[3] : 1 };
    }

    function composite(fg: RGBA, bg: RGBA): RGBA {
      const a = fg.a;
      return {
        r: fg.r * a + bg.r * (1 - a),
        g: fg.g * a + bg.g * (1 - a),
        b: fg.b * a + bg.b * (1 - a),
        a: 1,
      };
    }

    function luminance(c: RGBA): number {
      const f = (v: number) => {
        const s = v / 255;
        return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4);
      };
      return 0.2126 * f(c.r) + 0.7152 * f(c.g) + 0.0722 * f(c.b);
    }

    function ratio(a: RGBA, b: RGBA): number {
      const l1 = luminance(a);
      const l2 = luminance(b);
      return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
    }

    function effectiveBackground(el: Element): RGBA | null {
      const layers: RGBA[] = [];
      let node: Element | null = el;
      while (node) {
        const cs = getComputedStyle(node);
        if (cs.backgroundImage && cs.backgroundImage !== 'none') return null;
        const c = parseColor(cs.backgroundColor);
        if (c && c.a > 0) {
          layers.push(c);
          if (c.a >= 0.999) break;
        }
        node = node.parentElement;
      }
      let bg: RGBA = { r: 255, g: 255, b: 255, a: 1 };
      let start = layers.length - 1;
      if (layers.length > 0 && layers[layers.length - 1].a >= 0.999) {
        bg = { ...layers[layers.length - 1], a: 1 };
        start = layers.length - 2;
      }
      for (let i = start; i >= 0; i--) bg = composite(layers[i], bg);
      return bg;
    }

    function isVisible(el: Element): boolean {
      const r = el.getBoundingClientRect();
      const cs = getComputedStyle(el);
      return (
        r.width > 0 &&
        r.height > 0 &&
        cs.display !== 'none' &&
        cs.visibility !== 'hidden' &&
        Number(cs.opacity) > 0
      );
    }

    const rgb = (c: RGBA) => `rgb(${Math.round(c.r)}, ${Math.round(c.g)}, ${Math.round(c.b)})`;

    return sels.map((selector) => {
      const els = Array.from(document.querySelectorAll(selector)).filter(isVisible);
      const el = els[0];
      if (!el) return { selector, found: false };
      const cs = getComputedStyle(el);
      const fg = parseColor(cs.color);
      if (!fg) return { selector, found: true, skipped: `unparseable color: ${cs.color}` };
      const bg = effectiveBackground(el);
      if (!bg) return { selector, found: true, skipped: 'gradient/image background' };
      if (cs.webkitTextFillColor && cs.webkitTextFillColor !== cs.color) {
        // Fall back to color; only flag if it parses.
      }
      const visibleFg = fg.a < 1 ? composite(fg, bg) : fg;
      return {
        selector,
        found: true,
        contrast: Math.round(ratio(visibleFg, bg) * 100) / 100,
        fg: rgb(visibleFg),
        bg: rgb(bg),
      };
    });
  }, selectors);
}

test.describe('Button usability and accessibility', () => {
  test.beforeEach(async ({ page }) => {
    await page.context().clearCookies();
    await login(page);
    await expect(page.locator('#charactersView')).toBeVisible({ timeout: NAV_TIMEOUT });
  });

  test('desktop header and sidebar controls meet minimum target sizes', async ({ page }) => {
    const controls = [
      '[data-testid="new-character"]',
      '#charactersView button[onclick="showImport()"]',
      '#themeToggle',
      '[data-testid="locale-select"]',
      '#sidebarToggle',
      '#appSidebar .sidebar-nav-item',
    ];

    for (const selector of controls) {
      const boxes = await measureHeights(page, selector);
      expect(boxes.length, `expected visible controls for ${selector}`).toBeGreaterThan(0);
      for (const b of boxes) {
        expect(b.height, `${selector} (${b.id}) height`).toBeGreaterThanOrEqual(34);
      }
    }
  });

  test('desktop outline buttons meet WCAG AA contrast (>= 4.5:1)', async ({ page }) => {
    const selectors = [
      '#charactersView button[onclick="showImport()"]',
      '#themeToggle',
      '#appSidebar .sidebar-nav-item.active',
      '[data-testid="new-character"]',
    ];
    const results = await auditContrast(page, selectors);

    for (const r of results) {
      expect(r.found, `expected element for ${r.selector}`).toBe(true);
      if (r.skipped) continue; // e.g. background image/gradient: not reliably computable
      expect(r.contrast, `${r.selector} contrast (fg ${r.fg} on bg ${r.bg})`).toBeGreaterThanOrEqual(4.5);
    }
  });

  test('admin tabs and user row actions have adequate size and accessible names', async ({ page }) => {
    await page.goto('/admin', { waitUntil: 'domcontentloaded', timeout: NAV_TIMEOUT });
    const rows = page.locator('#userTable tbody tr');
    await expect(rows.first()).toBeVisible({ timeout: NAV_TIMEOUT });

    // Admin section tabs: generous height and horizontally scrollable on mobile.
    const tabBoxes = await measureHeights(page, '#adminTabs .nav-link');
    expect(tabBoxes.length).toBeGreaterThan(0);
    for (const b of tabBoxes) {
      expect(b.height, `admin tab ${b.id} height`).toBeGreaterThanOrEqual(40);
    }

    // Row action buttons: compact icon buttons with a >=32px target.
    const actionButtons = rows.first().locator('td:last-child button');
    const count = await actionButtons.count();
    expect(count).toBeGreaterThanOrEqual(3);
    const buttonInfo = await actionButtons.evaluateAll((els) =>
      els.map((el) => {
        const r = el.getBoundingClientRect();
        const e = el as HTMLElement;
        return {
          height: r.height,
          width: r.width,
          text: (e.textContent || '').trim(),
          ariaLabel: e.getAttribute('aria-label') || '',
          title: e.getAttribute('title') || '',
        };
      }),
    );
    for (const b of buttonInfo) {
      expect(b.height, 'row action height').toBeGreaterThanOrEqual(32);
      expect(b.width, 'row action width').toBeGreaterThanOrEqual(32);
      // Icon-only buttons must carry an accessible name.
      if (!b.text) {
        expect(b.ariaLabel.length || b.title.length, 'icon-only button accessible name').toBeGreaterThan(0);
      }
    }
  });

  test('combat tracker row controls have usable sizes and accessible names', async ({ page }) => {
    const name = `UX-Goblin-${Date.now()}`;
    await page.evaluate(async (n) => {
      await (window as any).api('POST', '/api/combat', {
        name: n,
        type: 'monster',
        hp_max: 20,
        hp_current: 20,
        ac: 12,
        is_active: true,
      });
    }, name);

    await page.evaluate(() => (window as any).showCombatTracker());
    await expect(page.locator('#combatTrackerView')).toBeVisible({ timeout: NAV_TIMEOUT });
    const row = page.locator('#combatTrackerBody tr', { hasText: name });
    await expect(row).toBeVisible({ timeout: NAV_TIMEOUT });

    const economy = await measureHeights(page, '#combatTrackerBody tr:has-text("' + name + '") .combat-economy-btn');
    expect(economy.length).toBeGreaterThanOrEqual(3);
    for (const b of economy) {
      expect(b.height, `combat economy button ${b.id} height`).toBeGreaterThanOrEqual(28);
    }

    const info = await row.locator('button').evaluateAll((els) =>
      els.map((el) => {
        const r = el.getBoundingClientRect();
        const e = el as HTMLElement;
        return {
          height: r.height,
          width: r.width,
          text: (e.textContent || '').trim(),
          ariaLabel: e.getAttribute('aria-label') || '',
          title: e.getAttribute('title') || '',
        };
      }),
    );
    expect(info.length).toBeGreaterThanOrEqual(6);
    for (const b of info) {
      expect(b.height, 'combat row button height').toBeGreaterThanOrEqual(28);
      expect(b.width, 'combat row button width').toBeGreaterThanOrEqual(28);
      const accessibleName = b.ariaLabel || b.title || b.text;
      expect(accessibleName.length, 'combat row button accessible name').toBeGreaterThan(0);
    }
  });

  test('mobile controls and More sheet meet 44px touch targets', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    // Re-assert layout after resize.
    await page.evaluate(() => window.dispatchEvent(new Event('resize')));
    await expect(page.locator('#charactersView')).toBeVisible({ timeout: NAV_TIMEOUT });

    const tabBoxes = await measureHeights(page, '.bottom-tab-item');
    expect(tabBoxes.length).toBeGreaterThanOrEqual(5);
    for (const b of tabBoxes) {
      expect(b.height, `bottom tab ${b.id} mobile height`).toBeGreaterThanOrEqual(44);
    }

    // The top navbar is hidden on mobile; primary actions live in the view
    // header and the theme/locale controls move into the More sheet.
    const controls = [
      '[data-testid="new-character"]',
      '#charactersView button[onclick="showImport()"]',
    ];
    for (const selector of controls) {
      const boxes = await measureHeights(page, selector);
      expect(boxes.length, `expected visible mobile controls for ${selector}`).toBeGreaterThan(0);
      for (const b of boxes) {
        expect(b.height, `${selector} (${b.id}) mobile height`).toBeGreaterThanOrEqual(44);
      }
    }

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

    const sheetButtons = await sheet.locator('.bottom-sheet-body .btn').evaluateAll((els) =>
      els
        .filter((el) => {
          const r = el.getBoundingClientRect();
          const cs = getComputedStyle(el);
          return r.width > 0 && r.height > 0 && cs.display !== 'none' && cs.visibility !== 'hidden';
        })
        .map((el) => {
          const r = el.getBoundingClientRect();
          const e = el as HTMLElement;
          return {
            height: r.height,
            label: (e.textContent || '').trim() || e.getAttribute('aria-label') || '',
          };
        }),
    );
    expect(sheetButtons.length).toBeGreaterThanOrEqual(5);
    for (const b of sheetButtons) {
      expect(b.height, `More sheet button "${b.label}" height`).toBeGreaterThanOrEqual(44);
      expect(b.label.length, 'More sheet button accessible name').toBeGreaterThan(0);
    }

    const sheetSelect = sheet.locator('.bottom-sheet-body .form-select');
    await expect(sheetSelect).toBeVisible();
    const selectHeight = await sheetSelect.evaluate((el) => el.getBoundingClientRect().height);
    expect(selectHeight, 'More sheet locale select height').toBeGreaterThanOrEqual(44);

    // World map zoom controls also meet the touch floor when the map renders.
    await sheet.locator('.bottom-sheet-body button').filter({ hasText: 'World' }).click();
    await expect(page.locator('#worldView')).toBeVisible({ timeout: NAV_TIMEOUT });
    const zoomLinks = page.locator('.leaflet-control-zoom a');
    await expect(zoomLinks.first()).toBeVisible({ timeout: NAV_TIMEOUT });
    const zoomBoxes = await measureHeights(page, '.leaflet-control-zoom a');
    expect(zoomBoxes.length).toBeGreaterThanOrEqual(2);
    for (const b of zoomBoxes) {
      expect(b.height, `leaflet zoom ${b.id} mobile height`).toBeGreaterThanOrEqual(44);
    }
  });

  test('mobile More sheet Logout signs out and returns to login', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await page.locator('[data-testid="nav-more"]').click();
    const sheet = page.locator('#bottom-sheet-more-nav');
    await expect(sheet).toBeVisible({ timeout: 5000 });
    await sheet.getByTestId('more-sheet-logout').click();
    await expect(page).toHaveURL(/\/login/, { timeout: NAV_TIMEOUT });
    await expect(page.locator('#username')).toBeVisible({ timeout: NAV_TIMEOUT });
  });
});
