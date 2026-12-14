import { showView } from './navigation';
import { showHtmxModal } from './lib/dom';
import { expose } from './lib/expose';

export function showFactions(): void {
  showView('factions');
  const el = document.getElementById('factionsContent')!;
  el.setAttribute('hx-get', '/htmx/factions');
  el.setAttribute('hx-trigger', 'load');
  el.setAttribute('hx-swap', 'innerHTML');
  el.innerHTML = '<div class="ornament">✧ Loading factions... ✧</div>';
  window.htmx.process(el);
}

export function showNewFaction(): void {
  showFactions();
  showHtmxModal('New Faction', '/htmx/factions/new');
}

expose('showFactions', showFactions);
expose('showNewFaction', showNewFaction);
