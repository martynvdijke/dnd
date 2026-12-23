/**
 * Campaign & character selection flow.
 *
 * After login the user picks a campaign first, then a character within it.
 * The selection is persisted in localStorage and cleared on logout. Picker
 * views render into #campaignPickerView and #characterPickerView; the main
 * app (characters list, sheet, party) becomes usable once a campaign is
 * selected, and a character is required to open the sheet.
 */

import { api } from './lib/api';
import { esc, toast } from './lib/dom';
import { expose } from './lib/expose';
import { setCurrentCampaign, setCurrentChar, currentCampaign, currentChar, currentUser } from './lib/state';
import { getCurrentView, showView } from './navigation';
import type { ViewState } from './types';

const LS_CAMPAIGN = 'villum_campaign';
const LS_CHARACTER = 'villum_character';
// Locally opened/played campaign timestamps, keyed by campaign id. Used by the
// picker's "Recently played" sort ahead of the server's last_activity_at.
const LS_RECENCY = 'villum_campaign_recency';

export interface CampaignSelection {
  id: number;
  name: string;
  my_role?: string;
  party_name?: string;
  member_count?: number;
  character_count?: number;
  active_quest_count?: number;
  last_activity_at?: string;
  current_location?: unknown;
}

type PickerSort = 'recent' | 'name' | 'role';

let pickerCampaigns: any[] = [];
let pickerQuery = '';
let pickerSort: PickerSort = 'recent';
// View the user was on before opening the campaign picker while a campaign
// was already selected. Used by Back and by DM re-selection to resume there.
let pickerReturnView: ViewState | null = null;

function readRecency(): Record<string, number> {
  try {
    const raw = localStorage.getItem(LS_RECENCY);
    const parsed = raw ? JSON.parse(raw) : {};
    return parsed && typeof parsed === 'object' ? parsed as Record<string, number> : {};
  } catch {
    return {};
  }
}

function touchCampaign(id: number): void {
  try {
    const map = readRecency();
    map[String(id)] = Date.now();
    localStorage.setItem(LS_RECENCY, JSON.stringify(map));
  } catch { /* storage unavailable — sorting falls back to server timestamps */ }
}

function parseTime(value: unknown): number {
  if (!value) return 0;
  const t = new Date(String(value)).getTime();
  return Number.isFinite(t) ? t : 0;
}

function campaignActivityTimestamp(camp: any): number {
  const local = Number(readRecency()[String(camp?.id)]) || 0;
  return Math.max(local, parseTime(camp?.last_activity_at), parseTime(camp?.created_at));
}

function relativeTime(ts: number, now = Date.now()): string {
  if (!ts) return 'No activity yet';
  const diff = Math.max(0, now - ts);
  const mins = Math.floor(diff / 60000);
  if (mins < 1) return 'just now';
  if (mins < 60) return `${mins}m ago`;
  const hours = Math.floor(mins / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.floor(hours / 24);
  if (days < 7) return `${days}d ago`;
  try {
    return new Date(ts).toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' });
  } catch {
    return new Date(ts).toISOString().slice(0, 10);
  }
}

function campaignLocationLabel(camp: any): string {
  const loc = camp?.current_location;
  if (!loc) return '';
  if (typeof loc === 'string') return loc;
  if (typeof loc === 'object') return String(loc.location_name || loc.name || loc.title || '');
  return String(loc);
}

function plural(n: number, one: string, many: string): string {
  return `${n} ${n === 1 ? one : many}`;
}

function sortedFilteredCampaigns(): any[] {
  const q = pickerQuery.trim().toLowerCase();
  const list = pickerCampaigns.filter((ca) => {
    if (!q) return true;
    const hay = [
      ca?.name, ca?.party_name, ca?.my_role, campaignLocationLabel(ca), ca?.description,
    ].filter(Boolean).join(' ').toLowerCase();
    return hay.includes(q);
  });
  const copy = [...list];
  if (pickerSort === 'name') {
    copy.sort((a, b) => String(a.name || '').localeCompare(String(b.name || '')));
  } else if (pickerSort === 'role') {
    const rank = (c: any) => (isDmCampaign(c) ? 0 : 1);
    copy.sort((a, b) => rank(a) - rank(b) || String(a.name || '').localeCompare(String(b.name || '')));
  } else {
    copy.sort((a, b) => {
      const diff = campaignActivityTimestamp(b) - campaignActivityTimestamp(a);
      return diff !== 0 ? diff : String(a.name || '').localeCompare(String(b.name || ''));
    });
  }
  return copy;
}

function campaignPickerCard(ca: any): string {
  const role = ca.my_role || 'player';
  const dm = isDmCampaign(ca);
  const members = Number(ca.member_count) || 0;
  const characters = Number(ca.character_count) || 0;
  const quests = Number(ca.active_quest_count) || 0;
  const loc = campaignLocationLabel(ca);
  const activityTs = campaignActivityTimestamp(ca);
  const activityTitle = activityTs ? new Date(activityTs).toLocaleString() : 'No recorded activity';
  return `
    <div class="col-md-6 col-lg-4">
      <button type="button" class="character-card campaign-picker-card" data-testid="campaign-picker-card" onclick="selectCampaign(${ca.id})">
        <div class="d-flex align-items-start justify-content-between gap-2 mb-1">
          <div class="d-flex align-items-center gap-2 min-w-0">
            <i class="fa-solid fa-flag" aria-hidden="true"></i>
            <div class="char-name">${esc(ca.name)}</div>
          </div>
          <span class="badge campaign-role-badge ${dm ? 'badge-gold' : 'bg-secondary'}">${esc(dm ? 'DM' : role)}</span>
        </div>
        ${ca.party_name ? `<div class="char-detail mb-2"><i class="fa-solid fa-people-group me-1" aria-hidden="true"></i>${esc(ca.party_name)}</div>` : ''}
        <div class="campaign-picker-stats">
          <span title="Party members"><i class="fa-solid fa-users me-1" aria-hidden="true"></i>${plural(members, 'member', 'members')}</span>
          <span title="Characters"><i class="fa-solid fa-user me-1" aria-hidden="true"></i>${plural(characters, 'character', 'characters')}</span>
          <span title="Active quests"><i class="fa-solid fa-scroll me-1" aria-hidden="true"></i>${quests} active ${quests === 1 ? 'quest' : 'quests'}</span>
        </div>
        ${loc ? `<div class="campaign-picker-location"><i class="fa-solid fa-location-dot me-1" aria-hidden="true"></i>${esc(loc)}</div>` : ''}
        <div class="campaign-picker-activity" title="${esc(activityTitle)}"><i class="fa-regular fa-clock me-1" aria-hidden="true"></i>${esc(relativeTime(activityTs)) === 'just now' ? 'Active just now' : `Last active ${esc(relativeTime(activityTs))}`}</div>
      </button>
    </div>`;
}

function renderCampaignPickerList(): void {
  const container = document.getElementById('campaignPickerList');
  if (!container) return;
  if (!pickerCampaigns.length) {
    container.innerHTML = `
      <div class="empty-state text-center py-5">
        <i class="fa-solid fa-users fa-2x mb-3 d-block" aria-hidden="true"></i>
        <p class="text-muted mb-2">You are not part of any campaign yet.</p>
        <p class="text-muted small mb-3">Create a campaign or ask your Dungeon Master to add you.</p>
        <button class="btn btn-gold" data-testid="create-campaign-from-picker" onclick="showCreateCampaign()"><i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Create Campaign</button>
      </div>`;
    return;
  }
  const list = sortedFilteredCampaigns();
  if (!list.length) {
    container.innerHTML = `
      <div class="col-12">
        <div class="empty-state text-center py-5" data-testid="campaign-picker-no-match">
          <i class="fa-solid fa-magnifying-glass fa-2x mb-3 d-block" aria-hidden="true"></i>
          <p class="text-muted mb-2">No campaigns match “${esc(pickerQuery.trim())}”.</p>
          <button class="btn btn-outline-secondary btn-sm" onclick="clearCampaignPickerSearch()"><i class="fa-solid fa-xmark me-1" aria-hidden="true"></i>Clear search</button>
        </div>
      </div>`;
    return;
  }
  container.innerHTML = list.map(campaignPickerCard).join('');
}

function ensureCampaignPickerToolbar(container: HTMLElement): void {
  let toolbar = document.getElementById('campaignPickerToolbar') as HTMLElement | null;
  if (!toolbar) {
    toolbar = document.createElement('div');
    toolbar.id = 'campaignPickerToolbar';
    toolbar.className = 'campaign-picker-toolbar';
    toolbar.innerHTML = `
      <div class="campaign-picker-search-wrap">
        <i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i>
        <input type="search" id="campaignPickerSearch" class="form-control" placeholder="Search campaigns, parties, locations..." aria-label="Search campaigns" data-testid="campaign-picker-search">
      </div>
      <select id="campaignPickerSort" class="form-select campaign-picker-sort" aria-label="Sort campaigns" data-testid="campaign-picker-sort">
        <option value="recent">Recently played</option>
        <option value="name">Name (A–Z)</option>
        <option value="role">Role</option>
      </select>`;
    if (container.parentElement) container.parentElement.insertBefore(toolbar, container);
  }
  const search = document.getElementById('campaignPickerSearch') as HTMLInputElement | null;
  const sort = document.getElementById('campaignPickerSort') as HTMLSelectElement | null;
  if (search) {
    search.value = pickerQuery;
    search.oninput = () => {
      pickerQuery = search.value;
      renderCampaignPickerList();
    };
  }
  if (sort) {
    sort.value = pickerSort;
    sort.onchange = () => {
      const value = sort.value;
      pickerSort = value === 'name' || value === 'role' ? value : 'recent';
      renderCampaignPickerList();
    };
  }
}

export function clearCampaignPickerSearch(): void {
  pickerQuery = '';
  const input = document.getElementById('campaignPickerSearch') as HTMLInputElement | null;
  if (input) input.value = '';
  renderCampaignPickerList();
}

function isDmCampaign(camp: any): boolean {
  return camp?.my_role === 'dm';
}

function enterPartyView(): void {
  const w = window as unknown as Record<string, () => void> & { showParty?: () => void };
  if (typeof w.showParty === 'function') w.showParty();
  else showView('party');
}

/** Persist a campaign as the active selection without navigating. */
export function adoptCampaign(camp: any): void {
  localStorage.setItem(LS_CAMPAIGN, JSON.stringify({ id: camp.id, name: camp.name }));
  touchCampaign(camp.id);
  setCurrentCampaign(camp);
  setCurrentChar(null);
  localStorage.removeItem(LS_CHARACTER);
}

/** Role-aware default view for the active campaign. */
export function enterDefaultView(): void {
  if (isDmCampaign(currentCampaign)) enterPartyView();
  else showView('characters');
}

async function campaignIsDm(campaignId: number): Promise<boolean> {
  if (currentCampaign && currentCampaign.id === campaignId) return isDmCampaign(currentCampaign);
  try {
    const campaigns = await api('GET', '/api/campaigns/mine');
    return isDmCampaign(campaigns.find((c: any) => c.id === campaignId));
  } catch {
    return false;
  }
}

export function getStoredCampaign(): CampaignSelection | null {
  try {
    const raw = localStorage.getItem(LS_CAMPAIGN);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

export function getStoredCharacter(): { id: number; name: string } | null {
  try {
    const raw = localStorage.getItem(LS_CHARACTER);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

export function clearSelection(): void {
  localStorage.removeItem(LS_CAMPAIGN);
  localStorage.removeItem(LS_CHARACTER);
  setCurrentCampaign(null);
  setCurrentChar(null);
}

function updatePickerBackButton(): void {
  const back = document.getElementById('campaignPickerBackBtn');
  if (!back) return;
  back.style.display = (pickerReturnView || currentCampaign) ? '' : 'none';
}

export async function loadCampaignPicker(): Promise<void> {
  const view = document.getElementById('campaignPickerView');
  if (!view) return;
  const activeView = getCurrentView();
  const isPickerView = activeView === 'campaignPicker' || activeView === 'characterPicker';
  const hasCampaign = !!currentCampaign;
  if (!hasCampaign) {
    // First-run/no-campaign flow keeps the old behaviour: no selection to
    // preserve and nothing to go back to.
    pickerReturnView = null;
    setCurrentCampaign(null);
    setCurrentChar(null);
  } else if (!isPickerView) {
    // Keep the current campaign/character selection; remember where we were
    // so Back and re-picking a campaign can return there.
    pickerReturnView = activeView;
  } else {
    // Re-entering the picker from another picker view leaves nothing outside
    // the picker flow to resume.
    pickerReturnView = null;
  }
  showView('campaignPicker');
  updatePickerBackButton();
  const container = document.getElementById('campaignPickerList')!;
  ensureCampaignPickerToolbar(container);
  const toolbar = document.getElementById('campaignPickerToolbar') as HTMLElement | null;
  if (toolbar) toolbar.style.display = 'none';
  pickerQuery = '';
  pickerSort = 'recent';
  const searchInput = document.getElementById('campaignPickerSearch') as HTMLInputElement | null;
  if (searchInput) searchInput.value = '';
  const sortSelect = document.getElementById('campaignPickerSort') as HTMLSelectElement | null;
  if (sortSelect) sortSelect.value = 'recent';
  container.innerHTML = '<div class="text-center text-muted py-4"><i class="fa-solid fa-spinner fa-spin me-2"></i>Loading campaigns...</div>';
  try {
    const campaigns = await api('GET', '/api/campaigns/mine');
    pickerCampaigns = Array.isArray(campaigns) ? campaigns : [];
    if (!pickerCampaigns.length) {
      renderCampaignPickerList();
      return;
    }
    if (toolbar) toolbar.style.display = 'flex';
    renderCampaignPickerList();
  } catch (e: any) {
    pickerCampaigns = [];
    container.innerHTML = '';
    if (toolbar) toolbar.style.display = 'none';
    toast(e.message, true);
  }
}

export async function selectCampaign(id: number): Promise<void> {
  try {
    const campaigns = await api('GET', '/api/campaigns/mine');
    const camp = campaigns.find((c: any) => c.id === id);
    if (!camp) {
      toast('Campaign not found', true);
      return;
    }
    const resumeView = pickerReturnView;
    pickerReturnView = null;
    localStorage.setItem(LS_CAMPAIGN, JSON.stringify({ id: camp.id, name: camp.name }));
    touchCampaign(camp.id);
    setCurrentCampaign(camp);
    setCurrentChar(null);
    if (isDmCampaign(camp)) {
      const canResume = resumeView
        && resumeView !== 'campaignPicker'
        && resumeView !== 'characterPicker'
        && resumeView !== 'sheet';
      if (canResume) showView(resumeView);
      else enterPartyView();
      return;
    }
    await loadCharacterPicker(camp.id);
  } catch (e: any) {
    toast(e.message, true);
  }
}

export function backFromCampaignPicker(): void {
  const target = pickerReturnView;
  pickerReturnView = null;
  showView(target || 'characters');
}

export async function loadCharacterPicker(campaignId: number): Promise<void> {
  showView('characterPicker');
  const container = document.getElementById('characterPickerList')!;
  const dm = await campaignIsDm(campaignId);
  const dmBtn = document.getElementById('continueAsDmBtn');
  if (dmBtn) {
    dmBtn.style.display = dm ? '' : 'none';
    dmBtn.setAttribute('onclick', `continueAsDm(${campaignId})`);
  }
  container.innerHTML = '<div class="text-center text-muted py-4"><i class="fa-solid fa-spinner fa-spin me-2"></i>Loading characters...</div>';
  try {
    const [chars, mine] = await Promise.all([
      api('GET', `/api/campaigns/${campaignId}/characters`),
      api('GET', '/api/characters').catch(() => [] as any[]),
    ]);
    // Characters that belong to the current user but are not assigned to a
    // campaign are surfaced under an "Unassigned" group so they are not lost.
    const assignedIds = new Set((chars as any[]).map((c: any) => c.id));
    const unassigned = (mine as any[]).filter((c: any) => !(c.campaigns && c.campaigns.length) && !assignedIds.has(c.id));
    const card = (c: any) => `
      <div class="col-md-6 col-lg-4">
        <button type="button" class="character-card" data-testid="character-picker-card" onclick="selectCharacter(${c.id})">
          <div class="d-flex align-items-center gap-2 mb-1">
            ${c.portrait_url ? `<img src="${esc(c.portrait_url)}" class="character-portrait" style="width:32px;height:32px;object-fit:cover;border-radius:50%" alt="">` : ''}
            <div class="char-name">${esc(c.name)}</div>
            ${c.owned
              ? '<span class="badge bg-success" title="You can edit this character"><i class="fa-solid fa-pen me-1" aria-hidden="true"></i>Owned</span>'
              : '<span class="badge bg-secondary" title="Read-only — shared character"><i class="fa-solid fa-eye me-1" aria-hidden="true"></i>Shared</span>'}
          </div>
          <div class="char-detail">
            ${c.race_color ? `<span class="badge" style="background:${c.race_color};color:#fff">${esc(c.race)}</span>` : esc(c.race)}
            ${esc(c.class)} · Level ${c.level}
          </div>
          <div class="char-hp mt-1">HP: ${c.hp_current}/${c.hp_max}</div>
        </button>
      </div>
    `;
    const campaignCards = (chars as any[]).map(card).join('');
    const unassignedCards = unassigned.map(card).join('');
    if (!campaignCards && !unassignedCards) {
      container.innerHTML = `
        <div class="empty-state text-center py-5">
          <i class="fa-solid fa-user fa-2x mb-3 d-block" aria-hidden="true"></i>
          <p class="text-muted mb-2">No characters in this campaign yet.</p>
        </div>`;
      return;
    }
    container.innerHTML = `
      ${campaignCards}
      ${unassignedCards ? `
        <div class="col-12">
          <hr class="my-4">
          <h5 class="text-muted"><i class="fa-solid fa-folder-open me-2" aria-hidden="true"></i>Unassigned</h5>
          <p class="text-muted small">Your characters not assigned to a campaign.</p>
        </div>
        ${unassignedCards}` : ''}
    `;
  } catch (e: any) {
    container.innerHTML = '';
    toast(e.message, true);
  }
}

export function continueAsDm(campaignId?: number): void {
  const id = campaignId ?? currentCampaign?.id ?? getStoredCampaign()?.id;
  if (!id) {
    void loadCampaignPicker();
    return;
  }
  setCurrentChar(null);
  localStorage.removeItem(LS_CHARACTER);
  enterPartyView();
}

export async function selectCharacter(id: number): Promise<void> {
  const campaignId = currentCampaign?.id ?? getStoredCampaign()?.id;
  if (!campaignId) {
    await loadCampaignPicker();
    return;
  }
  try {
    const [chars, mine] = await Promise.all([
      api('GET', `/api/campaigns/${campaignId}/characters`),
      api('GET', '/api/characters').catch(() => [] as any[]),
    ]);
    let ch = chars.find((c: any) => c.id === id) || mine.find((c: any) => c.id === id);
    if (!ch) {
      toast('Character not found', true);
      return;
    }
    localStorage.setItem(LS_CHARACTER, JSON.stringify({ id: ch.id, name: ch.name }));
    setCurrentChar(ch);
    (window as any).openChar?.(ch.id);
  } catch (e: any) {
    toast(e.message, true);
  }
}

/**
 * Validate the persisted selection against the server. Returns true when a
 * valid campaign is selected; renders the campaign picker otherwise.
 *
 * Admins bypass the picker entirely — they manage every campaign and
 * character, so the campaign-first gate only applies to regular users.
 */
export async function validateSelection(): Promise<boolean> {
  if (currentUser?.role === 'admin') return true;
  const stored = getStoredCampaign();
  if (!stored) {
    await loadCampaignPicker();
    return false;
  }
  try {
    const campaigns = await api('GET', '/api/campaigns/mine');
    const camp = campaigns.find((c: any) => c.id === stored.id);
    if (!camp) {
      // Stored campaign no longer accessible — reset and re-pick.
      clearSelection();
      await loadCampaignPicker();
      return false;
    }
    setCurrentCampaign(camp);
    const storedChar = getStoredCharacter();
    if (storedChar) {
      const chars = await api('GET', `/api/campaigns/${camp.id}/characters`);
      const ch = chars.find((c: any) => c.id === storedChar.id);
      if (ch) setCurrentChar(ch);
      else localStorage.removeItem(LS_CHARACTER);
    }
    return true;
  } catch (e: any) {
    toast(e.message, true);
    await loadCampaignPicker();
    return false;
  }
}

expose('loadCampaignPicker', loadCampaignPicker);
expose('loadCharacterPicker', loadCharacterPicker);
expose('selectCampaign', selectCampaign);
expose('selectCharacter', selectCharacter);
expose('backFromCampaignPicker', backFromCampaignPicker);
expose('validateSelection', validateSelection);
expose('adoptCampaign', adoptCampaign);
expose('enterDefaultView', enterDefaultView);
expose('continueAsDm', continueAsDm);
expose('clearCampaignPickerSearch', clearCampaignPickerSearch);
