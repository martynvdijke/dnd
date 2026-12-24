/**
 * Shared lazy loader for Leaflet, so the map library is fetched on demand
 * (in its own chunk) instead of being bundled into the initial app bundle.
 * Caches the in-flight/settled promise; a failed load is cleared so a later
 * call can retry.
 */
let leafletPromise: Promise<any> | null = null;

export function loadLeaflet(): Promise<any> {
  if (!leafletPromise) {
    leafletPromise = import('leaflet')
      .then((mod: any) => mod.default || mod)
      .catch((err) => {
        leafletPromise = null;
        throw err;
      });
  }
  return leafletPromise;
}
