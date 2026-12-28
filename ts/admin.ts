import { expose } from './lib/expose';
import { initTheme as initSharedTheme, toggleTheme as toggleSharedTheme } from './lib/theme';
import { api, setCsrfToken, setApiToken, setCurrentUser, clearApiToken, setUnauthorizedHandler } from './admin/state';
import './admin/site-settings';
import './admin/api-tokens';
import './admin/compendium';
import './admin/entries';
import './admin/logs';
import './admin/audit';
import './admin/users';
import './admin/schemas';
import './admin/integrations';
import './admin/telegram';
import './admin/import-wizard';
import './admin/events';
import './admin/utils';
import './admin/pdf';

(() => {

function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1);
}

async function provisionApiToken(key: string): Promise<void> {
  try {
    // Mint a fresh, per-device token rather than rotating an existing one, which
    // would invalidate the secret another device already stored.
    const created = await api('POST', '/api/tokens', { name: 'admin-panel' });
    localStorage.setItem(key, created.token);
    setApiToken(created.token);
  } catch {
  }
}

async function ensureApiToken(username: string): Promise<void> {
  const key = `villum-api-token-${username}`;
  const stored = localStorage.getItem(key);
  if (stored) {
    setApiToken(stored);
    return;
  }
  await provisionApiToken(key);
}

expose('toggleTheme', toggleSharedTheme);

async function init() {
  initSharedTheme();
  try {
    const cu = await api('GET', '/api/user/me');
    setCurrentUser(cu);
    if (cu.role !== 'admin') {
      window.location.href = '/';
      return;
    }
    const tokenRes = await api('GET', '/api/csrf-token');
    setCsrfToken(tokenRes.token);
    // Self-heal a stale API token on a mutation 401: drop the stored secret,
    // provision a fresh per-device token, and let api() retry once.
    setUnauthorizedHandler(async () => {
      const key = `villum-api-token-${cu.username}`;
      localStorage.removeItem(key);
      clearApiToken();
      await provisionApiToken(key);
    });
    await ensureApiToken(cu.username);
    showAdminTab('users');
    (window as any).loadUsers?.();
  } catch {
    window.location.href = '/login';
  }
}

function panelIdForTab(tab: string): string {
  // users -> adminUsers, unified-compendium -> adminUnifiedCompendium,
  // e-ink -> adminEInk, ai-endpoints -> adminAiEndpoints (capitalize joins parts)
  const parts = tab.split('-').map(p => capitalize(p));
  return 'admin' + parts.join('');
}

function showAdminTab(tab: string) {
  document.querySelectorAll<HTMLElement>('#adminTabs [role="tab"], #adminTabs .nav-link').forEach(el => {
    el.classList.remove('active');
    el.setAttribute('aria-selected', 'false');
    el.setAttribute('tabindex', '-1');
  });
  const tabBtn = document.querySelector<HTMLElement>(`#adminTabs [data-admin-tab="${tab}"]`)
    || document.getElementById('tab' + capitalize(tab) + 'Btn');
  if (tabBtn) {
    tabBtn.classList.add('active');
    tabBtn.setAttribute('aria-selected', 'true');
    tabBtn.setAttribute('tabindex', '0');
  }
  const allTabs = ['users', 'unified-compendium', 'backup', 'email', 'push', 'telegram', 'wled', 'ai-endpoints', 'analytics', 'telemetry', 'events', 'import', 'e-ink', 'settings', 'trmnl', 'logs', 'audit'];
  allTabs.forEach(s => {
    const el = document.getElementById(panelIdForTab(s));
    if (el) el.style.display = s === tab ? 'block' : 'none';
  });
  const w = window as any;
  if (tab === 'users') w.loadUsers?.();
  if (tab === 'unified-compendium') w.loadUnifiedCompendium?.();
  if (tab === 'backup') { w.loadBackupSettings?.(); w.loadBackupList?.(); }
  if (tab === 'email') w.loadEmailSettings?.();
  if (tab === 'push') w.loadPushSettings?.();
  if (tab === 'telegram') w.loadTelegramSettings?.();
  if (tab === 'wled') w.loadWledSettings?.();
  if (tab === 'ai-endpoints') w.loadAIEndpoints?.();
  if (tab === 'analytics') w.loadUmamiSettings?.();
  if (tab === 'telemetry') w.loadOTelSettings?.();
  if (tab === 'events') { w.loadEventsSettings?.(); w.loadCampaignEventSettings?.(); w.loadEventsPublicLink?.(); }
  if (tab === 'import') { w.loadImportSchemas?.(); w.loadImportLogs?.(); }
  if (tab === 'e-ink') w.loadEinkSetting?.();
  if (tab === 'settings') { w.loadAutoSaveSetting?.(); w.loadApiTokens?.(); w.loadAISetting?.(); }
  if (tab === 'logs') { w.startLogAutoRefresh?.(); }
  else { w.stopLogAutoRefresh?.(); }
  if (tab === 'audit') { w.loadAuditLog?.(); }
}
expose('showAdminTab', showAdminTab);

init();

})();
