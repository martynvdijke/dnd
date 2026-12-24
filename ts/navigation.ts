import type { ViewState } from './types';
import { openBottomSheet } from './bottom-sheet';
import { updateFabForView } from './fab';
import { navigate as routerNavigate } from './router';
import { currentCampaign, currentChar, currentUser } from './lib/state';
import { expose } from './lib/expose';
import { applyTranslations, getLocale } from './lib/i18n';
import { esc } from './lib/dom';

export interface ViewItem {
  id: ViewState;
  divId: string;
}

const views: ViewItem[] = [
  { id: 'campaignPicker', divId: 'campaignPickerView' },
  { id: 'characterPicker', divId: 'characterPickerView' },
  { id: 'characters', divId: 'charactersView' },
  { id: 'sheet', divId: 'sheetView' },
  { id: 'dice', divId: 'diceView' },
  { id: 'compendium', divId: 'compendiumView' },
  { id: 'rules', divId: 'rulesView' },
  { id: 'homebrew', divId: 'homebrewView' },
  { id: 'party', divId: 'partyView' },
  { id: 'encounter', divId: 'encounterView' },
  { id: 'timeline', divId: 'timelineView' },
  { id: 'combatTracker', divId: 'combatTrackerView' },
  { id: 'wiki', divId: 'wikiView' },
  { id: 'oneshot', divId: 'oneshotView' },
  { id: 'factions', divId: 'factionsView' },
  { id: 'shops', divId: 'shopsView' },
  { id: 'knowledge', divId: 'knowledgeView' },
  { id: 'copilot', divId: 'copilotView' },
  { id: 'singleEncounter', divId: 'singleEncounterView' },
  { id: 'campaignOverview', divId: 'campaignOverviewView' },
  { id: 'world', divId: 'worldView' },
  { id: 'battlemap', divId: 'battlemapView' },
  { id: 'recaps', divId: 'recapsView' },
  { id: 'shared', divId: 'sharedView' },
];

export let currentView: ViewState = 'characters';
let navigatingFromRouter = false;
let initialLoad = true;
let routerViewRenderInFlight = false;

export function setCurrentView(view: ViewState): void {
  currentView = view;
}

export function getCurrentView(): ViewState {
  return currentView;
}

/**
 * Internal implementation of view switching.
 */
function switchView(view: ViewState): void {
  // One-shot deep links (#/adventures/:id) render the one-shot view; the
  // detail is loaded by the route handler via openOneShot().
  const canonical: ViewState = view === 'adventures' ? 'oneshot' : view;
  currentView = canonical;
  views.forEach(v => {
    const el = document.getElementById(v.divId);
    if (el) {
      const isVisible = v.id === canonical ||
        (canonical === 'sheet' && v.id === 'characters');
      el.style.display = isVisible ? 'block' : 'none';
    }
  });
  updateActiveTab(canonical);
  updateFabForView(canonical);
  if (navigatingFromRouter && !routerViewRenderInFlight) {
    // Arriving via the hash router (deep link, reload, back/forward) skips the
    // show* handlers that normally render view content. Kick the real loader
    // off when the content container is still empty so #/combat and
    // #/encounters (and the rules/homebrew views) are not blank shells.
    // A re-entrancy guard stops the show* call's own showView() from looping.
    const autoRender: Partial<Record<ViewState, { container: string; fn: string }>> = {
      combatTracker: { container: 'combatTrackerContent', fn: 'showCombatTracker' },
      encounter: { container: 'encounterContent', fn: 'showEncounterBuilder' },
      rules: { container: 'rulesView', fn: 'showRules' },
      homebrew: { container: 'homebrewView', fn: 'showHomebrew' },
      shared: { container: 'sharedLinksList', fn: 'showSharedLinks' },
      wiki: { container: 'wikiContent', fn: 'showWiki' },
    };
    const target = autoRender[canonical];
    if (target) {
      const container = document.getElementById(target.container);
      if (container && container.children.length === 0) {
        routerViewRenderInFlight = true;
        try {
          (window as any)[target.fn]?.();
        } finally {
          routerViewRenderInFlight = false;
        }
      }
    }
  }
  if (canonical === 'party') {
    (window as any).renderPartySubTabBar?.('overview');
  } else if (canonical === 'dice') {
    // The dice view has no static content (see #diceViewSection in
    // app.html); renderDiceTab() must run when arriving via router
    // navigation (deep links, reloads, back/forward) so the roller is
    // not an empty shell. Guard on emptiness: direct onclick handlers
    // (sidebar/FAB) call renderDiceTab() themselves, and switchView can
    // be re-entered by the async hashchange that showView triggers —
    // re-rendering an already-populated section would wipe the user's
    // typed expression.
    const section = document.getElementById('diceViewSection');
    if (section && section.children.length === 0) {
      (window as any).renderDiceTab?.();
    }
  }
}

/**
 * Show a view and update the URL hash.
 */
export function showView(view: ViewState): void {
  // Gate: most app views require a selected campaign. Redirect to the
  // campaign picker instead of rendering a useless page. Admins manage all
  // campaigns and bypass the gate.
  // If user not yet loaded, don't gate — let navigation succeed; campaign
  // check will be enforced once init completes. This prevents race where
  // early clicks (before /api/user/me resolves) are incorrectly redirected.
  const needsCampaign = currentUser != null && currentUser?.role !== 'admin';
  if (needsCampaign && view !== 'campaignPicker' && view !== 'characterPicker' && !currentCampaign) {
    (window as any).loadCampaignPicker?.();
    return;
  }
  // Character-only views: a DM may run a campaign with no active character.
  // Send them back to the Party View with guidance instead of a blank sheet.
  if (view === 'sheet' && currentUser != null && currentUser?.role !== 'admin' && !currentChar) {
    (window as any).toast?.('Choose a character from the Party View to open a sheet', true);
    if (typeof (window as any).showParty === 'function') (window as any).showParty();
    else {
      switchView('party');
      if (!navigatingFromRouter && !initialLoad) routerNavigate('party');
      initialLoad = false;
    }
    return;
  }
  switchView(view);
  if (!navigatingFromRouter && !initialLoad) {
    routerNavigate(view);
  }
  initialLoad = false;
}

/**
 * Called by the router on hashchange — updates the view without
 * touching the hash (to avoid loops).
 */
export function showViewFromRouter(view: ViewState): void {
  navigatingFromRouter = true;
  switchView(view);
  navigatingFromRouter = false;
}

export function updateActiveTab(view: ViewState): void {
  document.body.setAttribute('data-active-tab', view);
  // Re-apply translations so dynamically rendered views pick up the active locale.
  applyTranslations();
  const tabs = document.querySelectorAll<HTMLElement>('[data-nav]');
  tabs.forEach(tab => {
    const navView = tab.getAttribute('data-nav');
    const active = navView === view
      || (view === 'sheet' && navView === 'characters')
      || (view === 'combatTracker' && navView === 'combat')
      || (view === 'encounter' && navView === 'encounters')
      || (view === 'oneshot' && navView === 'oneshots');
    tab.classList.toggle('active', active);
    if (active) tab.setAttribute('aria-current', 'page');
    else tab.removeAttribute('aria-current');
  });
}

expose('showView', showView);
expose('getCurrentView', getCurrentView);
expose('setCurrentView', setCurrentView);

export function toggleSidebar(): void {
  const sidebar = document.getElementById('appSidebar');
  if (!sidebar) return;
  const collapsed = sidebar.classList.toggle('collapsed');
  document.body.classList.toggle('sidebar-collapsed', collapsed);
  document.body.classList.remove('sidebar-expanded');
  const toggle = document.getElementById('sidebarToggle');
  if (toggle) toggle.setAttribute('aria-expanded', String(!collapsed));
}
expose('toggleSidebar', toggleSidebar);

export function showMoreNav(): void {
  // Mirror visibility from corresponding top nav items (set by init based on role)
  const show = (id: string) => document.getElementById(id)?.style.display !== 'none' ? '' : 'display:none';
  const isDark = document.documentElement.getAttribute('data-theme') === 'dark';
  const locale = getLocale();
  const canInstall = !!(window as any)._deferredInstallPrompt;
  const username = currentUser?.username || '';
  const brand = `
    <div class="d-flex align-items-center gap-2 mb-3" data-testid="more-sheet-brand">
      <img src="/static/brand/logo-mark.svg" alt="" class="brand-mark" width="32" height="32">
      <div class="min-w-0">
        <div class="fw-bold">villum</div>
        ${username ? `<div class="small text-muted text-truncate">${esc(username)}</div>` : ''}
      </div>
    </div>`;
  const content = `
    ${brand}
    <div class="d-flex flex-column gap-1">
      <button class="btn btn-outline-primary w-100 text-start" onclick="showSearchOverlay();closeBottomSheet()"><i class="fa-solid fa-magnifying-glass me-2" aria-hidden="true"></i>Search everything</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showEncounterBuilder();closeBottomSheet()"><i class="fa-solid fa-crosshairs me-2" aria-hidden="true"></i>Encounters</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showSharedLinks();closeBottomSheet()"><i class="fa-solid fa-share-nodes me-2" aria-hidden="true"></i>Shared Links</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showCombatTracker();closeBottomSheet()" style="${show('combatNavItem')}"><i class="fa-solid fa-swords me-2" aria-hidden="true"></i>Combat</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showTimeline();closeBottomSheet()"><i class="fa-solid fa-timeline me-2" aria-hidden="true"></i>Timeline</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showWorld();closeBottomSheet()"><i class="fa-solid fa-map me-2" aria-hidden="true"></i>World</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showWiki();closeBottomSheet()"><i class="fa-solid fa-book-open me-2" aria-hidden="true"></i>Campaign Wiki</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showRecaps();closeBottomSheet()"><i class="fa-solid fa-book-open me-2" aria-hidden="true"></i>Sessions</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showOneShots();closeBottomSheet()" style="${show('oneshotNavItem')}"><i class="fa-solid fa-scroll me-2" aria-hidden="true"></i>One-Shots</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showFactions();closeBottomSheet()" style="${show('factionsNavItem')}"><i class="fa-solid fa-flag me-2" aria-hidden="true"></i>Factions</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showShops();closeBottomSheet()" style="${show('shopsNavItem')}"><i class="fa-solid fa-store me-2" aria-hidden="true"></i>Shops</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showKnowledge();closeBottomSheet()" style="${show('knowledgeNavItem')}"><i class="fa-solid fa-lightbulb me-2" aria-hidden="true"></i>Knowledge</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showCopilot();closeBottomSheet()" style="${show('copilotNavItem')}"><i class="fa-solid fa-robot me-2" aria-hidden="true"></i>Campaign Copilot</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showRules();closeBottomSheet()"><i class="fa-solid fa-scale-balanced me-2" aria-hidden="true"></i>Rules</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="showHomebrew();closeBottomSheet()"><i class="fa-solid fa-flask me-2" aria-hidden="true"></i>Homebrew</button>
      <hr class="my-2">
      <button class="btn btn-outline-secondary w-100 text-start" onclick="toggleTheme();closeBottomSheet()"><i class="fa-solid fa-${isDark ? 'sun' : 'moon'} me-2" aria-hidden="true"></i>${isDark ? 'Light mode' : 'Dark mode'}</button>
      <div class="input-group">
        <label class="input-group-text" for="moreLocaleSelect">Language</label>
        <select class="form-select" id="moreLocaleSelect" onchange="setLocale(this.value);closeBottomSheet()">
          <option value="en"${locale === 'en' ? ' selected' : ''}>English</option>
          <option value="nl"${locale === 'nl' ? ' selected' : ''}>Nederlands</option>
        </select>
      </div>
      <button class="btn btn-outline-primary w-100 text-start" onclick="installPwa();closeBottomSheet()"${canInstall ? '' : ' disabled'} title="${canInstall ? 'Install this app' : 'Install is available from supported browsers'}"><i class="fa-solid fa-download me-2" aria-hidden="true"></i>Install App</button>
      <button class="btn btn-outline-primary w-100 text-start" onclick="window.location.href='/admin'" style="${show('adminNavItem')}"><i class="fa-solid fa-shield-halved me-2" aria-hidden="true"></i>Admin</button>
      <hr class="my-2">
      <button type="button" class="btn btn-outline-danger w-100 text-start" data-testid="more-sheet-logout" onclick="logout();closeBottomSheet()" aria-label="Log out of your account"><i class="fa-solid fa-right-from-bracket me-2" aria-hidden="true"></i>Logout</button>
    </div>
  `;
  openBottomSheet({ id: 'more-nav', title: 'More', content });
}
expose('showMoreNav', showMoreNav);
