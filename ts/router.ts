/**
 * Hash-based SPA router.
 *
 * Syncs location.hash with the current view so users get bookmarks,
 * back/forward navigation, and shareable deep links.
 *
 * Route format: #/view[/param]
 * Examples:     #/characters, #/sheet/42, #/compendium
 *
 * Integrates with the existing showView()/navigation.ts system:
 *  - showView() → calls Router.navigate() → updates hash
 *  - hashchange → calls showView() → shows the view
 *
 * Login redirect: if the user is not authenticated, the server
 * serves the login page regardless of hash. After login, the SPA
 * reads the hash and navigates to the intended view.
 */

import type { ViewState } from './types';

export interface Route {
  view: ViewState;
  params: Record<string, string>;
}

let currentRoute: Route = { view: 'characters', params: {} };
let routerInitialized = false;

// Hash aliases that don't match the internal ViewState name. Older links and
// sidebar data-nav values use the short forms (#/combat, #/encounters).
const VIEW_ALIASES: Record<string, ViewState> = {
  combat: 'combatTracker',
  encounters: 'encounter',
};

function canonicalView(raw: string): ViewState {
  return (VIEW_ALIASES[raw] ?? raw) as ViewState;
}

/**
 * Parse the current location.hash into a Route.
 */
export function parseHash(hash: string): Route {
  const h = hash.replace(/^#\/?/, '');
  if (!h) return { view: 'characters', params: {} };

  const parts = h.split('/');
  const view = canonicalView(parts[0]);
  const params: Record<string, string> = {};

  // View-specific param extraction
  if ((view === 'sheet' || view === 'singleEncounter' || view === 'adventures') && parts[1]) {
    params.id = parts[1];
    if (parts[2]) params.tab = parts[2];
  }
  // query-string tab for #/sheet/42?tab=journal
  const qIdx = hash.indexOf('?');
  if (qIdx !== -1) {
    const qs = new URLSearchParams(hash.slice(qIdx + 1));
    const t = qs.get('tab');
    if (t) params.tab = t;
  }

  return { view, params };
}

/**
 * Serialize a Route to a hash string.
 */
export function routeToHash(route: Route): string {
  const { view, params } = route;
  if (params.id && params.tab) return `#/${view}/${params.id}/${params.tab}`;
  if (params.id) return `#/${view}/${params.id}`;
  return `#/${view}`;
}

/**
 * Navigate to a view, updating the hash and returning the new Route.
 */
export function navigate(view: ViewState, params: Record<string, string> = {}): Route {
  const route: Route = { view, params };
  currentRoute = route;
  const hash = routeToHash(route);
  if (location.hash !== hash) {
    location.hash = hash;
  }
  return route;
}

/**
 * Get the current Route.
 */
export function getCurrentRoute(): Route {
  return currentRoute;
}

/**
 * Initialize the router: set up hashchange listener and process the
 * initial hash. Call once after the app's init() has completed.
 */
let routerHandler: ((e: HashChangeEvent) => void) | null = null;

export function initRouter(onNavigate: (route: Route) => void): void {
  if (routerInitialized) return;
  routerInitialized = true;

  // Handle hash changes (back/forward, bookmarks)
  routerHandler = () => {
    const route = parseHash(location.hash);
    currentRoute = route;
    onNavigate(route);
  };
  window.addEventListener('hashchange', routerHandler);
}

/**
 * Reset router state (for testing only).
 */
export function resetRouter(): void {
  routerInitialized = false;
  currentRoute = { view: 'characters', params: {} };
  if (routerHandler) {
    window.removeEventListener('hashchange', routerHandler);
    routerHandler = null;
  }
}

/**
 * Read the initial hash and navigate to it. Returns the parsed Route
 * or null if no hash was set.
 */
export function navigateToInitialHash(onNavigate: (route: Route) => void): Route | null {
  if (location.hash) {
    const route = parseHash(location.hash);
    currentRoute = route;
    onNavigate(route);
    return route;
  }
  return null;
}
