/**
 * Application initialization and startup orchestration.
 *
 * Manages the init() lifecycle: bootstrap lib modules, authenticate,
 * load initial data, and establish WebSocket connection.
 *
 * Shared state (currentUser, currentChar, allLocations, allNPCs) is
 * managed in app.ts and mutated via window-level references during
 * the transition from the monolithic init() to modular ownership.
 */
import { showView, showViewFromRouter, getCurrentView } from './navigation';
import { initRouter, navigateToInitialHash } from './router';
import { initBridge } from './lib/bridge';
import { initTheme } from './lib/theme';
import { initShortcuts } from './lib/shortcuts';
import { api, setCsrfToken, getCsrfToken, setApiToken, getApiToken, clearApiToken, setUnauthorizedHandler } from './lib/api';
import { showLoading, hideLoading, toast, confirmDialog } from './lib/dom';
import { initSearch } from './search';
import { initAIClickHandler, setAIEnabled } from './ai';
import { initPdfViewerCleanup } from './pdf-viewer';
import type { ViewState } from './types';
import { setCurrentUser, setAllLocations, setAllNPCs } from './lib/state';
import { initSpellCompendium } from './spell-compendium';
import { initI18n } from './lib/i18n';
import { playAmbience, stopAmbience } from './lib/ambience';

// ─── WebSocket ───

let ws: WebSocket | null = null;
let wsReconnectTimer: any = null;

function connectWS() {
  if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) return;
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  ws = new WebSocket(`${proto}//${window.location.host}/api/ws`);
  ws.onmessage = (ev) => {
    try {
      const msg = JSON.parse(ev.data);
      if (msg.type === 'character_update' && getCurrentView() === 'sheet') {
        (window as any).openChar(msg.payload.character_id);
      }
      if (msg.type === 'party_update' && getCurrentView() === 'party') {
        (window as any).showParty();
      }
      if (msg.type === 'dice_roll') (window as any).handleLiveRoll?.(msg.payload);
      if (msg.type === 'combat_update') { if (getCurrentView() === 'combatTracker') (window as any).showCombatTracker?.(); (window as any).refreshTableInitiative?.(); }
      if (msg.type === 'knowledge_reveal') (window as any).refreshTableHandouts?.();
      if (msg.type === 'scene_effect') (window as any).playSceneEffect?.(msg.payload.effect);
      if (msg.type === 'spell_cast') {
        (window as any).playSceneEffect?.(msg.payload.effect);
        (window as any).handleSpellCast?.(msg.payload);
      }
      if (msg.type === 'ambience') {
        const p = msg.payload || {};
        if (p.action === 'stop') stopAmbience();
        else playAmbience(p.track, p.volume);
      }
      if (msg.type === 'battlemap_update') {
        if (getCurrentView() === 'battlemap') (window as any).showBattlemap?.();
        (window as any).refreshTableInitiative?.();
      }
    } catch {}
  };
  ws.onopen = () => {
    (window as any).__wsReady = true;
    (window as any).refreshTableInitiative?.();
    (window as any).refreshTableHandouts?.();
  };
  ws.onclose = () => {
    (window as any).__wsReady = false;
    ws = null;
    wsReconnectTimer = setTimeout(connectWS, 5000);
  };
  ws.onerror = () => ws?.close();
}

// ─── API token bootstrap ───

const API_TOKEN_KEY = 'villum-api-token';

// ensureApiToken provisions a user API token for the web app and stores the
// one-time secret in localStorage. Token lifecycle endpoints are session +
// CSRF protected, so this works before any token exists. Failures are
// non-fatal: mutations will surface a 401 that the user can recover from.
// The token is scoped to the current user, so it is stored under a
// user-specific key and never reused across a user switch.
async function provisionApiToken(key: string): Promise<void> {
  // The bootstrap can transiently fail under load. Retry briefly: a missing
  // token would otherwise surface as a 401 on the user's first mutation.
  for (let attempt = 0; attempt < 3; attempt++) {
    try {
      // Always mint a fresh, per-device token. Rotating an existing token here
      // would invalidate the secret another device already stored, wedging that
      // device on every mutation until it reloads.
      const created = await api('POST', '/api/tokens', { name: 'web-app' });
      localStorage.setItem(key, created.token);
      setApiToken(created.token);
      return;
    } catch {
      // Token bootstrap must not break the app shell; retry before giving up.
    }
    await new Promise((resolve) => setTimeout(resolve, 250 * (attempt + 1)));
  }
}

async function ensureApiToken(username: string): Promise<void> {
  const key = `${API_TOKEN_KEY}-${username}`;
  const stored = localStorage.getItem(key);
  if (stored) {
    setApiToken(stored);
    return;
  }
  await provisionApiToken(key);
}

// ─── HTMX global error handling ───

// Turn a failed HTMX request into a visible error state with a retry button
// (for GET requests) instead of leaving any "Loading..." placeholder on screen.
function showHtmxError(e: Event, kind: 'response' | 'network' | 'timeout'): void {
  const detail = (e as CustomEvent).detail || {};
  const xhr = detail.xhr as XMLHttpRequest | undefined;
  const status = xhr?.status;
  const msg = kind === 'network'
    ? 'Could not reach the server. Check your connection.'
    : kind === 'timeout'
      ? 'The request timed out.'
      : status === 403
        ? 'You do not have permission to do that.'
        : status === 404
          ? 'That content was not found.'
          : `Request failed${status ? ` (HTTP ${status})` : ''}.`;
  toast(msg, true);
  const target = detail.target;
  if (!(target instanceof HTMLElement) || target === document.body || !target.isConnected) return;
  if ((detail.requestConfig?.swapStyle || detail.requestConfig?.swap) === 'none') return;
  const path = typeof detail.requestConfig?.path === 'string' ? detail.requestConfig.path : '';
  const verb = String(detail.requestConfig?.verb || 'get').toUpperCase();

  const box = document.createElement('div');
  box.className = 'htmx-error-state text-center py-3';
  box.setAttribute('role', 'alert');
  const text = document.createElement('div');
  text.textContent = msg;
  box.appendChild(text);
  if (verb === 'GET' && path) {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'btn btn-sm btn-outline-primary';
    btn.innerHTML = '<i class="fa-solid fa-rotate-right me-1" aria-hidden="true"></i>Retry';
    btn.addEventListener('click', () => {
      target.innerHTML = '<div class="text-center text-muted small py-3"><i class="fa-solid fa-spinner fa-spin me-1" aria-hidden="true"></i>Retrying...</div>';
      const htmx = (window as any).htmx;
      if (htmx && typeof htmx.ajax === 'function') {
        htmx.ajax('GET', path, { target, swap: 'innerHTML' });
      } else {
        target.innerHTML = '<div class="text-muted small">Reload the page to try again.</div>';
      }
    });
    box.appendChild(btn);
  }
  target.innerHTML = '';
  target.appendChild(box);
}

export function initHtmxErrorHandling(): void {
  document.body.addEventListener('htmx:responseError', (e) => showHtmxError(e, 'response'));
  document.body.addEventListener('htmx:sendError', (e) => showHtmxError(e, 'network'));
  document.body.addEventListener('htmx:timeout', (e) => showHtmxError(e, 'timeout'));
  // Intercept HTMX's native confirm (hx-confirm) and route it through the
  // styled confirm dialog. `question` is set only when hx-confirm is present;
  // issueRequest(true) skips HTMX's built-in window.confirm.
  document.body.addEventListener('htmx:confirm', async (e: any) => {
    const question = e.detail?.question;
    if (!question) return;
    e.preventDefault();
    const ok = await confirmDialog(String(question), { confirmLabel: 'Confirm' });
    if (ok) e.detail.issueRequest(true);
  });
}

// ─── Init — called from app.ts after imports ───

export async function init() {
  initHtmxErrorHandling();
  initI18n();
  initBridge();
  initTheme();
  initShortcuts();
  initSearch();
  initAIClickHandler();
  initPdfViewerCleanup();
  initSpellCompendium();
  // ponytail: sheet deep links (#/sheet/42/journal) must re-open the character,
  // not just toggle view visibility — otherwise currentChar stays null.
  // Ceiling: only the hash deep-link path; upgrade: route every sheet entry through openChar().
  const applyRoute = (route: { view: string; params: Record<string, string> }) => {
    if (route.view === 'sheet' && route.params.id) {
      const id = Number(route.params.id);
      const c = (window as any).currentChar;
      // Only (re)open when the character differs — otherwise openChar's own
      // hash write would loop through hashchange forever.
      if (!c || c.id !== id) (window as any).openChar?.(id, route.params.tab);
      else if (route.params.tab) (window as any).switchTab?.(route.params.tab);
    } else if (route.view === 'adventures' && route.params.id) {
      showViewFromRouter('oneshot');
      (window as any).openOneShot?.(Number(route.params.id));
    } else {
      showViewFromRouter(route.view as ViewState);
    }
  };
  // Initialize hash router — handles back/forward and bookmarks
  initRouter(applyRoute);
  try {
    // Hold the loading overlay open across the entire bootstrap (user/me,
    // csrf-token, and API-token provisioning) so the UI is not considered
    // "loaded" until the mutation token is ready. Otherwise a test or user
    // could fire a mutation before the token exists and get a 401.
    // __apiReady is the authoritative signal for tests: it flips to true only
    // after the API token is provisioned (the overlay alone is unreliable due
    // to its 200ms debounce).
    (window as any).__apiReady = false;
    showLoading();
    let user: any;
    try {
      user = await api('GET', '/api/user/me');
    } catch (firstErr) {
      const msg = String((firstErr as any)?.message || '');
      const is401 = msg.includes('401') || msg.toLowerCase().includes('unauthorized') || msg.includes('Request failed');
      if (is401) {
        await new Promise((r) => setTimeout(r, 300));
        try {
          user = await api('GET', '/api/user/me');
        } catch (retryErr) {
          throw retryErr;
        }
      } else {
        throw firstErr;
      }
    }
    setCurrentUser(user);
    const tokenRes = await api('GET', '/api/csrf-token');
    setCsrfToken(tokenRes.token);
    // Self-heal a stale API token: GETs bypass the API-token check, so a rotated
    // or revoked token only surfaces as a 401 on a mutation. Drop the stored
    // secret, provision a fresh one, and api() retries the request once.
    setUnauthorizedHandler(async () => {
      const key = `${API_TOKEN_KEY}-${user.username}`;
      localStorage.removeItem(key);
      clearApiToken();
      await provisionApiToken(key);
    });
    document.querySelector('meta[name="csrf-token"]')?.setAttribute('content', getCsrfToken());
    document.body.addEventListener('htmx:configRequest', (e: any) => {
      e.detail.headers['X-CSRF-Token'] = document.querySelector('meta[name="csrf-token"]')?.getAttribute('content') || getCsrfToken();
      const method = (e.detail.verb || 'get').toUpperCase();
      const token = getApiToken();
      if (token && method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS') {
        e.detail.headers['Authorization'] = `Bearer ${token}`;
      }
    });
    await ensureApiToken(user.username);
    // Pull the backend AI feature toggle so the UI can hide AI controls.
    try {
      const aiRes: any = await api('GET', '/api/ai/enabled');
      setAIEnabled(!!aiRes.enabled);
    } catch {
      // Non-fatal: default to enabled if the flag can't be read.
    }
    document.getElementById('userName')!.textContent = user.username;
    hideLoading();
    (window as any).__apiReady = true;

    // Top navbar visibility
    const show = (id: string) => { const el = document.getElementById(id); if (el) el.style.display = ''; };
    if (user.role === 'admin') {
      show('adminNavItem');
      show('sidebarAdminNav');
    }
    if (user.role === 'admin' || user.role === 'dm') {
      show('combatNavItem');
      show('sidebarCombatNav');
      show('oneshotNavItem');
      show('sidebarOneshotNav');
      show('factionsNavItem');
      show('sidebarFactionsNav');
      show('shopsNavItem');
      show('sidebarShopsNav');
    }
    // Knowledge is party-facing: everyone sees shared entries; DM-only
    // controls stay hidden for players (enforced in ts/knowledge.ts).
    show('knowledgeNavItem');
    show('sidebarKnowledgeNav');
    show('copilotNavItem');
    show('sidebarCopilotNav');
    // If URL has a hash (e.g. #/compendium), navigate to that view
    // instead of default characters view
    const selectionOk = await (window as any).validateSelection();
    if (!selectionOk) {
      // No valid campaign selected — the picker view is already shown.
      connectWS();
      api('GET', '/api/locations').then(setAllLocations).catch(() => {});
      api('GET', '/api/npcs').then(setAllNPCs).catch(() => {});
      return;
    }
    if (location.hash && location.hash.length > 1) {
      navigateToInitialHash(applyRoute);
    } else if (typeof (window as any).enterDefaultView === 'function') {
      (window as any).enterDefaultView();
    } else {
      showView('characters');
    }
    (window as any).loadCharacters();
    connectWS();
    api('GET', '/api/locations').then(setAllLocations).catch(() => {});
    api('GET', '/api/npcs').then(setAllNPCs).catch(() => {});
  } catch (err) {
    // Ensure the loading overlay is never left stuck if bootstrap fails.
    console.error('init failed', err);
    hideLoading();
    // Offline (service worker serving the cached shell): stay on the app
    // instead of redirecting to /login — cached assets keep the UI usable.
    if (navigator.onLine === false) {
      (window as any).__apiReady = true;
      showView('characters');
    } else {
      console.error('init failed - redirecting to /login', err);
      (window as any).__apiReady = true;
      window.location.href = '/login';
    }
  }
}
