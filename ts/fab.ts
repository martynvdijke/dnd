import type { FABAction, ViewState } from './types';
import { expose } from './lib/expose';

const actionMap: Record<string, FABAction[]> = {
  campaignPicker: [],
  characterPicker: [],
  characters: [
    { id: 'new-char', label: 'New Character', icon: 'fa-plus', onclick: 'newChar()' },
    { id: 'import-char', label: 'Import Character', icon: 'fa-file-import', onclick: 'showImport()' },
    { id: 'export-data', label: 'Export Data', icon: 'fa-download', onclick: 'showTransferExport()' },
    { id: 'import-data', label: 'Import Data', icon: 'fa-right-left', onclick: 'showTransferImport()' },
  ],
  sheet: [
    { id: 'roll-dice', label: 'Roll Dice', icon: 'fa-dice', onclick: "showView('dice');renderDiceTab()" },
    { id: 'short-rest', label: 'Short Rest', icon: 'fa-campground', onclick: "doRest('short')" },
    { id: 'long-rest', label: 'Long Rest', icon: 'fa-moon', onclick: "doRest('long')" },
  ],
  dice: [
    { id: 'roll-dice', label: 'Roll Dice', icon: 'fa-dice-d20', onclick: "document.getElementById('diceExpr')?.focus()" },
  ],
  party: [
    { id: 'refresh', label: 'Refresh', icon: 'fa-rotate', onclick: 'showParty()' },
  ],
  compendium: [
    { id: 'search', label: 'Search', icon: 'fa-search', onclick: "document.getElementById('searchInput')?.focus()" },
    { id: 'browse', label: 'Browse All', icon: 'fa-list', onclick: "loadCompendiumTab('races')" },
  ],
  combatTracker: [
    { id: 'roll-init', label: 'Roll Initiative', icon: 'fa-gauge-high', onclick: 'rollAllInitiative()' },
    { id: 'end-turn', label: 'End Turn', icon: 'fa-forward', onclick: 'advanceCombatTurn()' },
  ],
  encounter: [
    { id: 'new-encounter', label: 'New Encounter', icon: 'fa-plus', onclick: 'showCreateEncounter()' },
  ],
  timeline: [
    { id: 'new-event', label: 'New Event', icon: 'fa-plus', onclick: 'showNewTimelineEvent()' },
  ],
  oneshot: [
    { id: 'new-oneshot', label: 'New Adventure', icon: 'fa-plus', onclick: 'showNewOneShot()' },
  ],
  factions: [
    { id: 'new-faction', label: 'New Faction', icon: 'fa-plus', onclick: 'showNewFaction()' },
  ],
  shops: [
    { id: 'new-shop', label: 'New Shop', icon: 'fa-plus', onclick: 'showNewShop()' },
  ],
};

const sessionModeActions: FABAction[] = [
  { id: 'roll-dice', label: 'Roll Dice', icon: 'fa-dice', onclick: "showView('dice');renderDiceTab()" },
  { id: 'end-turn', label: 'End Turn', icon: 'fa-forward', onclick: 'advanceCombatTurn()' },
];

export function getActionsForView(view: ViewState, isSessionMode: boolean = false): FABAction[] {
  if (isSessionMode) return sessionModeActions;
  return actionMap[view] || actionMap.characters;
}

export function toggleFabMenu(): void {
  const menu = document.getElementById('fabMenu');
  if (!menu) return;
  const open = menu.classList.toggle('open');
  document.getElementById('fabBtn')?.setAttribute('aria-expanded', String(open));
}

expose('toggleFabMenu', toggleFabMenu);

export function updateFabForView(view: ViewState, isSessionMode: boolean = false): void {
  const menu = document.getElementById('fabMenu');
  if (!menu) return;
  const actions = getActionsForView(view, isSessionMode);
  menu.innerHTML = actions.map(a =>
    `<button class="fab-menu-item" onclick="${a.onclick};toggleFabMenu()">
      <i class="fa-solid ${a.icon} me-2" aria-hidden="true"></i>${a.label}
    </button>`
  ).join('');
  menu.classList.remove('open');
  document.getElementById('fabBtn')?.setAttribute('aria-expanded', 'false');
}
