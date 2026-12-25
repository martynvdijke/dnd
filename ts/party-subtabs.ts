// party-subtabs.ts — campaign tabs (hub/locations/npcs/sessions/quests/graph/analytics)
// moved from the character sheet into the party view (reorganize-sheet-tabs change).
import { expose } from './lib/expose';
import { esc, showModal, hideModal, toast , confirmDialog} from './lib/dom';
import { api } from './lib/api';
import { currentCampaign } from './lib/state';
import { FilePicker } from './file-picker';
import { findWorldMap, WORLD_MAP_NAME } from './lib/fantasy-map';
import { loadLeaflet } from './lib/leaflet';

const PARTY_TABS = ['overview', 'hub', 'locations', 'npcs', 'sessions', 'quests', 'graph', 'analytics'];
const TAB_LABELS: Record<string, string> = {
  overview: 'Overview', hub: 'Hub', locations: 'Locations', npcs: 'NPCs', sessions: 'Sessions',
  quests: 'Quests', graph: 'Graph', analytics: 'Analytics',
};
const TAB_ICONS: Record<string, string> = {
  overview: 'fa-house', hub: 'fa-compass', locations: 'fa-map-location-dot', npcs: 'fa-user',
  sessions: 'fa-book', quests: 'fa-scroll', graph: 'fa-diagram-project', analytics: 'fa-chart-line',
};

const SHARED_QUEST_STATUSES = [
  { value: 'open', label: 'Open' },
  { value: 'in_progress', label: 'In Progress' },
  { value: 'done', label: 'Done' },
  { value: 'failed', label: 'Failed' },
] as const;

const LOCATION_RELATIONSHIPS = [
  { value: 'current', label: 'Current Location' },
  { value: 'visited', label: 'Visited' },
  { value: 'plan', label: 'Planned' },
  { value: 'quest', label: 'Quest Location' },
  { value: 'other', label: 'Other' },
] as const;

const HISTORY_ICONS: Record<string, string> = {
  quest: 'fa-scroll', note: 'fa-note-sticky', location: 'fa-location-dot',
  session: 'fa-book', character: 'fa-user', npc: 'fa-user-group',
  journal: 'fa-book-open', encounter: 'fa-crosshairs',
};

let hubCache: any = null;
let sharedQuestCache: any[] = [];
let campaignLocationsCache: any[] = [];
let campaignNpcCache: any[] = [];
let personalNpcCache: any[] = [];
let worldLocationsCache: any[] = [];
let campaignMapsCache: any[] = [];
let mapModalImageUrl = '';
const MAP_DEFAULT_WIDTH = 1000;
const MAP_DEFAULT_HEIGHT = 800;
const MAP_DEFAULT_GRID_SIZE = 50;
const MAP_DEFAULT_GRID_UNITS = 'ft';
const FOG_ROWS = 8;
const FOG_COLS = 12;
let mapManagerState: { map: any; pins: any[]; fog: number[][]; pick: { x: number; y: number } | null } | null = null;
let sharedQuestObjectivesDraft: Array<{ text: string; done: boolean }> = [];

function parseJsonArray(raw: any): any[] {
  if (Array.isArray(raw)) return raw;
  if (typeof raw === 'string' && raw.trim()) {
    try {
      const parsed = JSON.parse(raw);
      return Array.isArray(parsed) ? parsed : [];
    } catch {
      return [];
    }
  }
  return [];
}

function parseObjectives(raw: any): Array<{ text: string; done: boolean }> {
  return parseJsonArray(raw).map((o: any) => {
    if (typeof o === 'string') return { text: o, done: false };
    if (o && typeof o === 'object') return { text: String(o.text ?? ''), done: !!o.done };
    return { text: String(o ?? ''), done: false };
  });
}

function parseIdList(raw: any): number[] {
  return parseJsonArray(raw)
    .map((v: any) => Number(v))
    .filter((n: number) => Number.isFinite(n));
}

function todayIso(): string {
  return new Date().toISOString().slice(0, 10);
}

function normalizeFog(raw: any, rows = FOG_ROWS, cols = FOG_COLS): number[][] {
  let parsed: any = raw;
  if (typeof raw === 'string') {
    try { parsed = JSON.parse(raw); } catch { parsed = null; }
  }
  const grid: number[][] = Array.from({ length: rows }, () => Array(cols).fill(0));
  if (Array.isArray(parsed)) {
    for (let r = 0; r < Math.min(rows, parsed.length); r++) {
      const row = parsed[r];
      if (!Array.isArray(row)) continue;
      for (let c = 0; c < Math.min(cols, row.length); c++) {
        grid[r][c] = Number(row[c]) === 1 || row[c] === true ? 1 : 0;
      }
    }
  }
  return grid;
}

function linkedNpcNames(q: any): string[] {
  return parseIdList(q?.linked_npc_ids).map((id) => {
    const link = campaignNpcCache.find((n: any) => Number(n?.npc_id) === Number(id))
      || campaignNpcCache.find((n: any) => Number(n?.id) === Number(id));
    const name = link?.npc_name || link?.name;
    return name ? String(name) : `NPC #${id}`;
  });
}

function linkedLocationNames(q: any): string[] {
  return parseIdList(q?.linked_location_ids).map((id) => {
    const loc = worldLocationsCache.find((l: any) => Number(l?.id) === Number(id));
    return loc?.name ? String(loc.name) : `Location #${id}`;
  });
}

function questStatusLabel(value: string): string {
  return SHARED_QUEST_STATUSES.find((s) => s.value === value)?.label || value || 'Open';
}

function questBadgeClass(value: string): string {
  if (value === 'done') return 'bg-success';
  if (value === 'failed') return 'bg-danger';
  if (value === 'in_progress') return 'bg-info text-dark';
  return 'badge-gold';
}

function relationshipLabel(value: string): string {
  return LOCATION_RELATIONSHIPS.find((r) => r.value === value)?.label || value || 'Other';
}

function formatDay(value: unknown): string {
  if (!value) return '';
  return String(value).slice(0, 10);
}

function locationName(loc: any): string {
  if (!loc) return '';
  if (typeof loc === 'string') return loc;
  return String(loc.location_name || loc.name || loc.title || '');
}

async function activeCampaignId(): Promise<number | null> {
  if (currentCampaign?.id) return Number(currentCampaign.id);
  try {
    const raw = localStorage.getItem('villum_campaign');
    if (raw) {
      const parsed = JSON.parse(raw);
      if (parsed && parsed.id) return Number(parsed.id);
    }
  } catch { /* no stored campaign */ }
  return null;
}

async function campaignMembers(): Promise<any[]> {
  const cid = await activeCampaignId();
  let campaigns: any = null;
  try { campaigns = await api('GET', '/api/party'); } catch { campaigns = null; }
  const groups = Array.isArray(campaigns) ? campaigns : (campaigns && campaigns.groups) || [];
  const selected = cid != null
    ? groups.filter((g: any) => Number(g?.id) === Number(cid))
    : groups;
  const seen = new Set<number>();
  const members: any[] = [];
  for (const g of selected || []) {
    for (const m of (g.members || [])) {
      if (m && m.id && !seen.has(m.id)) { seen.add(m.id); members.push(m); }
    }
  }
  return members;
}

async function fetchForMembers(resource: string): Promise<Array<{ member: any; items: any[] }>> {
  const members = await campaignMembers();
  const out: Array<{ member: any; items: any[] }> = [];
  for (const m of members) {
    let items: any = [];
    try { items = await api('GET', `/api/characters/${m.id}/${resource}`); } catch { items = []; }
    out.push({ member: m, items: Array.isArray(items) ? items : [] });
  }
  return out;
}

export function renderPartySubTabBar(active: string): void {
  const view = document.getElementById('partyView');
  if (!view) return;
  let bar = document.getElementById('partySubTabBar') as HTMLElement | null;
  if (!bar) {
    bar = document.createElement('div');
    bar.id = 'partySubTabBar';
    bar.className = 'd-flex flex-wrap gap-1 mb-3';
    view.insertBefore(bar, view.querySelector('#partyContent') || view.firstChild);
  }
  bar.innerHTML = PARTY_TABS.map((t) =>
    `<button class="btn btn-sm ${active === t ? 'btn-gold' : 'btn-outline-gold'}" onclick="partySubTab('${t}')"><i class="fa-solid ${TAB_ICONS[t] || 'fa-circle'} me-1" aria-hidden="true"></i>${TAB_LABELS[t]}</button>`,
  ).join('');
}

export async function partySubTab(tab: string): Promise<void> {
  const content = document.getElementById('partyContent') as HTMLElement | null;
  if (!content) return;
  renderPartySubTabBar(tab);
  if (tab === 'overview') { (window as any).showParty?.(); return; }
  content.innerHTML = '<div class="text-center py-4"><i class="fa-solid fa-spinner fa-spin me-1"></i>Loading...</div>';
  try {
    if (tab === 'hub') await renderPartyHub();
    else if (tab === 'locations') await renderPartyLocations();
    else if (tab === 'npcs') await renderPartyNPCs();
    else if (tab === 'sessions') await renderPartySessions();
    else if (tab === 'quests') await renderPartyQuests();
    else if (tab === 'graph') await renderPartyGraph();
    else if (tab === 'analytics') await renderPartyAnalytics();
  } catch (e: any) {
    toast(e.message || 'Failed to load', true);
  }
}

// ─── Campaign Hub ───

function hubQuestRow(q: any): string {
  const status = String(q.status || 'open');
  const options = SHARED_QUEST_STATUSES.map((s) =>
    `<option value="${s.value}" ${s.value === status ? 'selected' : ''}>${s.label}</option>`).join('');
  return `<div class="hub-list-item border rounded p-2 mb-2" data-testid="hub-quest-item">
    <div class="d-flex justify-content-between align-items-start gap-2">
      <div>
        <div class="fw-bold">${esc(q.name || 'Quest')}</div>
        ${q.description ? `<div class="small text-muted">${esc(q.description)}</div>` : ''}
        ${q.notes ? `<div class="small text-muted fst-italic">${esc(q.notes)}</div>` : ''}
      </div>
      <span class="badge ${questBadgeClass(status)}">${esc(questStatusLabel(status))}</span>
    </div>
    <div class="d-flex flex-wrap align-items-center gap-1 mt-2">
      <select class="form-select form-select-sm hub-status-select" aria-label="Quest status" onchange="hubUpdateQuestStatus(${q.id}, this.value)">${options}</select>
      <button class="btn btn-sm btn-outline-primary" onclick="showHubQuestModal(${q.id})" aria-label="Edit quest ${esc(q.name || '')}" title="Edit quest"><i class="fa-solid fa-pen" aria-hidden="true"></i></button>
      <button class="btn btn-sm btn-outline-danger" onclick="hubDeleteQuest(${q.id})" aria-label="Delete quest ${esc(q.name || '')}" title="Delete quest"><i class="fa-solid fa-trash" aria-hidden="true"></i></button>
    </div>
  </div>`;
}

function hubNoteRow(n: any): string {
  const status = String(n.status || 'open');
  const resolved = status === 'resolved';
  const visibility = String(n.visibility || 'party');
  return `<div class="hub-list-item border rounded p-2 mb-2 ${resolved ? 'hub-note-resolved' : ''}" data-testid="hub-note-item">
    <div class="d-flex justify-content-between align-items-start gap-2">
      <div class="fw-bold">${esc(n.title || 'Untitled note')}</div>
      <span class="badge ${resolved ? 'bg-success' : 'badge-gold'}">${esc(resolved ? 'Resolved' : 'Open')}</span>
    </div>
    ${n.content ? `<div class="small text-muted mt-1">${esc(n.content)}</div>` : ''}
    <div class="d-flex flex-wrap align-items-center gap-1 mt-2">
      <select class="form-select form-select-sm hub-visibility-select" aria-label="Note visibility" onchange="hubUpdateNoteVisibility(${n.id}, this.value)">
        <option value="party" ${visibility === 'party' ? 'selected' : ''}>Party</option>
        <option value="dm" ${visibility === 'dm' ? 'selected' : ''}>DM only</option>
      </select>
      <button class="btn btn-sm btn-outline-gold" onclick="hubSetNoteStatus(${n.id}, '${resolved ? 'open' : 'resolved'}')">
        <i class="fa-solid ${resolved ? 'fa-rotate-left' : 'fa-check'} me-1" aria-hidden="true"></i>${resolved ? 'Reopen' : 'Resolve'}
      </button>
      <button class="btn btn-sm btn-outline-primary" onclick="showHubNoteModal(${n.id})" aria-label="Edit note ${esc(n.title || '')}" title="Edit note"><i class="fa-solid fa-pen" aria-hidden="true"></i></button>
      <button class="btn btn-sm btn-outline-danger" onclick="hubDeleteNote(${n.id})" aria-label="Delete note ${esc(n.title || '')}" title="Delete note"><i class="fa-solid fa-trash" aria-hidden="true"></i></button>
    </div>
  </div>`;
}

function hubTodoRow(t: any): string {
  const id = Number(t?.id);
  const done = !!t?.is_done;
  const title = String(t?.title || 'Untitled todo');
  const due = formatDay(t?.due_date);
  return `<div class="hub-list-item border rounded p-2 mb-2 d-flex align-items-start gap-2 ${done ? 'hub-todo-done opacity-75' : ''}" data-testid="hub-todo-item">
    <input class="form-check-input mt-1" type="checkbox" data-testid="hub-todo-toggle" ${done ? 'checked' : ''} aria-label="Mark ${esc(title)} ${done ? 'not done' : 'done'}" onchange="hubToggleTodo(${id}, this.checked)">
    <div class="flex-grow-1 min-w-0">
      <div class="fw-bold ${done ? 'text-muted text-decoration-line-through' : ''}">${esc(title)}</div>
      ${t?.notes ? `<div class="small text-muted">${esc(t.notes)}</div>` : ''}
      ${due ? `<div class="small text-muted"><i class="fa-solid fa-calendar-day me-1" aria-hidden="true"></i>${esc(due)}</div>` : ''}
    </div>
    <button class="btn btn-sm btn-outline-danger" data-testid="hub-todo-delete" onclick="hubDeleteTodo(${id})" aria-label="Delete todo ${esc(title)}" title="Delete todo"><i class="fa-solid fa-trash" aria-hidden="true"></i></button>
  </div>`;
}

export async function renderPartyHub(): Promise<void> {
  const content = document.getElementById('partyContent');
  if (!content) return;
  const cid = await activeCampaignId();
  if (!cid) {
    content.innerHTML = `<div class="empty-state text-center py-5" data-testid="party-hub">
      <i class="fa-solid fa-compass fa-2x mb-3 d-block" aria-hidden="true"></i>
      <p class="text-muted mb-0">Select a campaign to open its hub.</p>
    </div>`;
    return;
  }
  let hub: any;
  try {
    hub = await api('GET', `/api/campaigns/${cid}/hub`);
  } catch (e: any) {
    hubCache = null;
    content.innerHTML = `<h5>Campaign Hub</h5><p class="text-muted">Could not load the campaign hub.</p>`;
    toast(e?.message || 'Failed to load hub', true);
    return;
  }
  hubCache = hub || {};
  let todos: any[] | null = Array.isArray(hub?.todos) ? [...hub.todos] : null;
  if (!todos) {
    try {
      const fetched = await api('GET', `/api/campaigns/${cid}/todos`);
      todos = Array.isArray(fetched) ? fetched : [];
    } catch {
      todos = [];
    }
  }
  todos.sort((a, b) =>
    (Number(a?.sort_order) || 0) - (Number(b?.sort_order) || 0)
    || (Number(a?.id) || 0) - (Number(b?.id) || 0));
  const campaign = hub?.campaign || { id: cid, name: 'Campaign' };
  const stats = hub?.stats || {};
  const sharedQuests: any[] = Array.isArray(hub?.shared_quests) ? hub.shared_quests : [];
  const notes: any[] = Array.isArray(hub?.notes) ? [...hub.notes] : [];
  const history: any[] = Array.isArray(hub?.recent_history) ? hub.recent_history : [];
  notes.sort((a, b) => {
    const ar = a?.status === 'resolved' ? 1 : 0;
    const br = b?.status === 'resolved' ? 1 : 0;
    return ar - br || String(b?.updated_at || '').localeCompare(String(a?.updated_at || ''));
  });
  const currentLoc = hub?.current_location;
  const currentLocName = locationName(currentLoc);

  const statCard = (label: string, value: number) =>
    `<div class="col-6 col-sm-4 col-xl"><div class="hub-stat border rounded p-2 text-center h-100">
      <div class="fs-4 fw-bold text-gold">${value}</div>
      <div class="small text-muted">${label}</div>
    </div></div>`;

  const questsHtml = sharedQuests.length
    ? sharedQuests.map(hubQuestRow).join('')
    : '<p class="text-muted small mb-0">No shared quests yet. Add the first one above.</p>';
  const notesHtml = notes.length
    ? notes.map(hubNoteRow).join('')
    : '<p class="text-muted small mb-0">No campaign notes yet. Capture a lead or party reminder above.</p>';
  const todosHtml = todos.length
    ? todos.map(hubTodoRow).join('')
    : '<p class="text-muted small mb-0">No todos yet. Add a party reminder above.</p>';
  const historyHtml = history.length
    ? `<ul class="list-unstyled hub-timeline mb-0">${history.map((h: any) => {
        const icon = HISTORY_ICONS[String(h?.type || '')] || 'fa-clock-rotate-left';
        return `<li class="hub-timeline-item">
          <span class="hub-timeline-icon"><i class="fa-solid ${icon}" aria-hidden="true"></i></span>
          <div>
            <div class="fw-bold small">${esc(h?.title || h?.type || 'Update')}</div>
            ${h?.detail ? `<div class="small text-muted">${esc(h.detail)}</div>` : ''}
            <div class="small text-muted">${esc(formatDay(h?.date))}</div>
          </div>
        </li>`;
      }).join('')}</ul>`
    : '<p class="text-muted small mb-0">No recent activity yet.</p>';

  content.innerHTML = `
    <div class="party-hub" data-testid="party-hub">
      <div class="d-flex justify-content-between align-items-start flex-wrap gap-2 mb-3">
        <div>
          <h5 class="mb-0"><i class="fa-solid fa-compass me-2 text-gold" aria-hidden="true"></i>${esc(campaign.name || 'Campaign')} Hub</h5>
          ${campaign.party_name ? `<div class="small text-muted">${esc(campaign.party_name)}</div>` : ''}
          ${campaign.description ? `<div class="small text-muted">${esc(campaign.description)}</div>` : ''}
        </div>
        <div class="d-flex gap-1">
          <button class="btn btn-sm btn-outline-gold" onclick="partySubTab('locations')"><i class="fa-solid fa-map-location-dot me-1" aria-hidden="true"></i>Travel</button>
          <button class="btn btn-sm btn-outline-gold" onclick="partySubTab('quests')"><i class="fa-solid fa-scroll me-1" aria-hidden="true"></i>Quests</button>
        </div>
      </div>

      <div class="row g-3 mb-3">
        <div class="col-lg-4">
          <div class="card hub-card h-100" data-testid="hub-current-location">
            <div class="card-body">
              <div class="small text-uppercase text-muted mb-1">Current Party Location</div>
              ${currentLocName
                ? `<div class="fs-5 fw-bold"><i class="fa-solid fa-location-dot me-1 text-gold" aria-hidden="true"></i>${esc(currentLocName)}</div>
                   ${currentLoc?.location_type ? `<div class="small text-muted">${esc(currentLoc.location_type)}</div>` : ''}
                   ${currentLoc?.notes ? `<div class="small text-muted mt-1">${esc(currentLoc.notes)}</div>` : ''}`
                : '<div class="text-muted">No current location set yet.</div>'}
            </div>
          </div>
        </div>
        <div class="col-lg-8">
          <div class="row g-2 h-100" data-testid="hub-stats">
            ${statCard('Members', Number(stats.members) || 0)}
            ${statCard('Characters', Number(stats.characters) || 0)}
            ${statCard('Open Quests', Number(stats.open_quests) || 0)}
            ${statCard('Visited Locations', Number(stats.visited_locations) || 0)}
            ${statCard('Open Notes', Number(stats.open_notes) || 0)}
          </div>
        </div>
      </div>

      <div class="row g-3">
        <div class="col-lg-6">
          <div class="card hub-card h-100" data-testid="hub-quests">
            <div class="card-body">
              <h6 class="text-gold mb-2"><i class="fa-solid fa-scroll me-1" aria-hidden="true"></i>Shared Quests</h6>
              <div class="input-group input-group-sm mb-2">
                <input id="hubQuestQuickName" class="form-control" placeholder="Quick add a shared quest..." aria-label="New shared quest name">
                <button class="btn btn-outline-gold" data-testid="hub-add-quest" onclick="hubQuickAddQuest()"><i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Add</button>
              </div>
              ${questsHtml}
            </div>
          </div>
        </div>
        <div class="col-lg-6">
          <div class="card hub-card h-100" data-testid="hub-notes">
            <div class="card-body">
              <h6 class="text-gold mb-2"><i class="fa-solid fa-note-sticky me-1" aria-hidden="true"></i>Campaign Notes</h6>
              <div class="d-flex gap-1 mb-2">
                <input id="hubNoteQuickTitle" class="form-control form-control-sm" placeholder="Quick add a note..." aria-label="New campaign note title">
                <select id="hubNoteQuickVisibility" class="form-select form-select-sm hub-visibility-select" aria-label="New note visibility">
                  <option value="party">Party</option>
                  <option value="dm">DM only</option>
                </select>
                <button class="btn btn-sm btn-outline-gold" data-testid="hub-add-note" onclick="hubQuickAddNote()"><i class="fa-solid fa-plus" aria-hidden="true"></i></button>
              </div>
              ${notesHtml}
            </div>
          </div>
        </div>
      </div>

      <div class="card hub-card mt-3" data-testid="hub-todos">
        <div class="card-body">
          <h6 class="text-gold mb-2"><i class="fa-solid fa-list-check me-1" aria-hidden="true"></i>Todos</h6>
          <div class="d-flex gap-1 mb-2">
            <input id="hubTodoQuickTitle" class="form-control form-control-sm" placeholder="Quick add a todo..." aria-label="New todo title" onkeydown="if(event.key==='Enter')hubQuickAddTodo()">
            <button class="btn btn-sm btn-outline-gold" data-testid="hub-add-todo" onclick="hubQuickAddTodo()" aria-label="Add todo" title="Add todo"><i class="fa-solid fa-plus" aria-hidden="true"></i></button>
          </div>
          ${todosHtml}
        </div>
      </div>

      <div class="card hub-card mt-3" data-testid="hub-history">
        <div class="card-body">
          <h6 class="text-gold mb-2"><i class="fa-solid fa-clock-rotate-left me-1" aria-hidden="true"></i>Recent History</h6>
          ${historyHtml}
        </div>
      </div>
    </div>`;
}

export async function hubQuickAddQuest(): Promise<void> {
  const input = document.getElementById('hubQuestQuickName') as HTMLInputElement | null;
  const name = input?.value.trim() || '';
  if (!name) { toast('Quest name is required', true); return; }
  const cid = await activeCampaignId();
  if (!cid) { toast('Select a campaign first', true); return; }
  try {
    await api('POST', `/api/campaigns/${cid}/quests`, { name, status: 'open' });
    toast('Quest added');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to add quest', true); }
}

export async function hubUpdateQuestStatus(id: number, status: string): Promise<void> {
  try {
    await api('PUT', `/api/campaign-quests/${id}`, { status });
    toast('Quest updated');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to update quest', true); }
}

export function showHubQuestModal(id?: number): void {
  const existing = id != null && hubCache?.shared_quests
    ? (hubCache.shared_quests as any[]).find((q: any) => Number(q.id) === Number(id))
    : null;
  const status = String(existing?.status || 'open');
  showModal(id != null ? 'Edit Shared Quest' : 'New Shared Quest', `
    <div class="mb-3"><label class="form-label" for="hubQuestName">Name</label>
      <input id="hubQuestName" class="form-control" value="${esc(existing?.name || '')}"></div>
    <div class="mb-3"><label class="form-label" for="hubQuestDescription">Description</label>
      <textarea id="hubQuestDescription" class="form-control" rows="2">${esc(existing?.description || '')}</textarea></div>
    <div class="mb-3"><label class="form-label" for="hubQuestStatus">Status</label>
      <select id="hubQuestStatus" class="form-select">${SHARED_QUEST_STATUSES.map((s) =>
        `<option value="${s.value}" ${s.value === status ? 'selected' : ''}>${s.label}</option>`).join('')}</select></div>
    <div class="mb-3"><label class="form-label" for="hubQuestNotes">Notes</label>
      <textarea id="hubQuestNotes" class="form-control" rows="2">${esc(existing?.notes || '')}</textarea></div>
    <button class="btn btn-gold w-100" data-testid="hub-quest-save" onclick="saveHubQuest(${id ?? ''})"><i class="fa-solid fa-floppy-disk me-1" aria-hidden="true"></i>${id != null ? 'Save' : 'Add Quest'}</button>
  `);
}

export async function saveHubQuest(id?: number): Promise<void> {
  const name = ((document.getElementById('hubQuestName') as HTMLInputElement | null)?.value || '').trim();
  if (!name) { toast('Quest name is required', true); return; }
  const description = (document.getElementById('hubQuestDescription') as HTMLTextAreaElement | null)?.value || '';
  const status = (document.getElementById('hubQuestStatus') as HTMLSelectElement | null)?.value || 'open';
  const notes = (document.getElementById('hubQuestNotes') as HTMLTextAreaElement | null)?.value || '';
  try {
    if (id != null) {
      await api('PUT', `/api/campaign-quests/${id}`, { name, description, status, notes });
    } else {
      const cid = await activeCampaignId();
      if (!cid) { toast('Select a campaign first', true); return; }
      await api('POST', `/api/campaigns/${cid}/quests`, { name, description, status, notes });
    }
    hideModal();
    toast(id != null ? 'Quest updated' : 'Quest added');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to save quest', true); }
}

export async function hubDeleteQuest(id: number): Promise<void> {
  if (!(await confirmDialog('Delete this shared quest?', { confirmLabel: 'Delete' }))) return;
  try {
    await api('DELETE', `/api/campaign-quests/${id}`);
    toast('Quest deleted');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to delete quest', true); }
}

export async function hubQuickAddNote(): Promise<void> {
  const input = document.getElementById('hubNoteQuickTitle') as HTMLInputElement | null;
  const title = input?.value.trim() || '';
  if (!title) { toast('Note title is required', true); return; }
  const visibility = (document.getElementById('hubNoteQuickVisibility') as HTMLSelectElement | null)?.value || 'party';
  const cid = await activeCampaignId();
  if (!cid) { toast('Select a campaign first', true); return; }
  try {
    await api('POST', `/api/campaigns/${cid}/notes`, { title, content: '', visibility, status: 'open' });
    toast('Note added');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to add note', true); }
}

export async function hubSetNoteStatus(id: number, status: string): Promise<void> {
  try {
    await api('PUT', `/api/campaign-notes/${id}`, { status });
    toast(status === 'resolved' ? 'Note resolved' : 'Note reopened');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to update note', true); }
}

export async function hubUpdateNoteVisibility(id: number, visibility: string): Promise<void> {
  try {
    await api('PUT', `/api/campaign-notes/${id}`, { visibility });
    toast('Note visibility updated');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to update note', true); }
}

export function showHubNoteModal(id?: number): void {
  const existing = id != null && hubCache?.notes
    ? (hubCache.notes as any[]).find((n: any) => Number(n.id) === Number(id))
    : null;
  const visibility = String(existing?.visibility || 'party');
  const status = String(existing?.status || 'open');
  showModal(id != null ? 'Edit Campaign Note' : 'New Campaign Note', `
    <div class="mb-3"><label class="form-label" for="hubNoteTitle">Title</label>
      <input id="hubNoteTitle" class="form-control" value="${esc(existing?.title || '')}"></div>
    <div class="mb-3"><label class="form-label" for="hubNoteContent">Content</label>
      <textarea id="hubNoteContent" class="form-control" rows="4">${esc(existing?.content || '')}</textarea></div>
    <div class="row g-2 mb-3">
      <div class="col-6"><label class="form-label" for="hubNoteVisibility">Visibility</label>
        <select id="hubNoteVisibility" class="form-select">
          <option value="party" ${visibility === 'party' ? 'selected' : ''}>Party</option>
          <option value="dm" ${visibility === 'dm' ? 'selected' : ''}>DM only</option>
        </select></div>
      <div class="col-6"><label class="form-label" for="hubNoteStatus">Status</label>
        <select id="hubNoteStatus" class="form-select">
          <option value="open" ${status === 'open' ? 'selected' : ''}>Open</option>
          <option value="resolved" ${status === 'resolved' ? 'selected' : ''}>Resolved</option>
        </select></div>
    </div>
    <button class="btn btn-gold w-100" data-testid="hub-note-save" onclick="saveHubNote(${id ?? ''})"><i class="fa-solid fa-floppy-disk me-1" aria-hidden="true"></i>${id != null ? 'Save' : 'Add Note'}</button>
  `);
}

export async function saveHubNote(id?: number): Promise<void> {
  const title = ((document.getElementById('hubNoteTitle') as HTMLInputElement | null)?.value || '').trim();
  if (!title) { toast('Note title is required', true); return; }
  const content = (document.getElementById('hubNoteContent') as HTMLTextAreaElement | null)?.value || '';
  const visibility = (document.getElementById('hubNoteVisibility') as HTMLSelectElement | null)?.value || 'party';
  const status = (document.getElementById('hubNoteStatus') as HTMLSelectElement | null)?.value || 'open';
  try {
    if (id != null) {
      await api('PUT', `/api/campaign-notes/${id}`, { title, content, visibility, status });
    } else {
      const cid = await activeCampaignId();
      if (!cid) { toast('Select a campaign first', true); return; }
      await api('POST', `/api/campaigns/${cid}/notes`, { title, content, visibility, status });
    }
    hideModal();
    toast(id != null ? 'Note updated' : 'Note added');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to save note', true); }
}

export async function hubDeleteNote(id: number): Promise<void> {
  if (!(await confirmDialog('Delete this campaign note?', { confirmLabel: 'Delete' }))) return;
  try {
    await api('DELETE', `/api/campaign-notes/${id}`);
    toast('Note deleted');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to delete note', true); }
}

export async function hubQuickAddTodo(): Promise<void> {
  const input = document.getElementById('hubTodoQuickTitle') as HTMLInputElement | null;
  const title = input?.value.trim() || '';
  if (!title) { toast('Todo title is required', true); return; }
  const cid = await activeCampaignId();
  if (!cid) { toast('Select a campaign first', true); return; }
  try {
    await api('POST', `/api/campaigns/${cid}/todos`, { title });
    toast('Todo added');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to add todo', true); }
}

export async function hubToggleTodo(id: number, isDone: boolean): Promise<void> {
  try {
    await api('PUT', `/api/campaign-todos/${id}`, { is_done: !!isDone });
    toast(isDone ? 'Todo completed' : 'Todo reopened');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to update todo', true); }
}

export async function hubDeleteTodo(id: number): Promise<void> {
  if (!(await confirmDialog('Delete this todo?', { confirmLabel: 'Delete' }))) return;
  try {
    await api('DELETE', `/api/campaign-todos/${id}`);
    toast('Todo deleted');
    await renderPartyHub();
  } catch (e: any) { toast(e?.message || 'Failed to delete todo', true); }
}

// ─── Campaign Locations / Travel Board ───

function campaignLocationCard(l: any): string {
  const isCurrent = l.relationship === 'current';
  const name = locationName(l) || 'Unnamed';
  const type = l.location_type || l.type || '';
  const dates: string[] = [];
  if (l.visited_at) dates.push(`Visited ${formatDay(l.visited_at)}`);
  if (l.updated_at || l.created_at) dates.push(`Updated ${formatDay(l.updated_at || l.created_at)}`);
  return `<div class="col-md-6">
    <div class="card campaign-location-card h-100 ${isCurrent ? 'is-current' : ''}" data-testid="campaign-location-card">
      <div class="card-body p-3">
        <div class="d-flex justify-content-between align-items-start gap-2">
          <div>
            <div class="fw-bold"><i class="fa-solid fa-location-dot me-1 text-muted" aria-hidden="true"></i>${esc(name)}</div>
            <div class="mt-1 d-flex flex-wrap gap-1">
              ${type ? `<span class="badge bg-secondary">${esc(type)}</span>` : ''}
              <span class="badge ${isCurrent ? 'bg-success' : 'badge-gold'}">${esc(relationshipLabel(l.relationship))}</span>
            </div>
          </div>
          ${isCurrent ? '<span class="badge bg-success"><i class="fa-solid fa-flag me-1" aria-hidden="true"></i>Current</span>' : ''}
        </div>
        ${l.description ? `<div class="small text-muted mt-2">${esc(String(l.description).slice(0, 160))}</div>` : ''}
        ${l.notes ? `<div class="small mt-1">${esc(l.notes)}</div>` : ''}
        ${dates.length ? `<div class="small text-muted mt-1">${esc(dates.join(' · '))}</div>` : ''}
        <div class="d-flex flex-wrap gap-1 mt-2">
          ${!isCurrent ? `<button class="btn btn-sm btn-outline-gold" onclick="setCampaignLocationCurrent(${l.id})"><i class="fa-solid fa-flag me-1" aria-hidden="true"></i>Set Current</button>` : ''}
          <button class="btn btn-sm btn-outline-primary" onclick="showCampaignLocationModal(${l.id})"><i class="fa-solid fa-pen me-1" aria-hidden="true"></i>Edit</button>
          <button class="btn btn-sm btn-outline-danger" onclick="deleteCampaignLocation(${l.id})" aria-label="Delete location ${esc(name)}" title="Delete location"><i class="fa-solid fa-trash" aria-hidden="true"></i></button>
        </div>
      </div>
    </div>
  </div>`;
}

function renderCampaignMapCard(map: any): string {
  const id = Number(map.id);
  const active = !!map.is_active;
  const width = Number(map.width) || MAP_DEFAULT_WIDTH;
  const height = Number(map.height) || MAP_DEFAULT_HEIGHT;
  const gridUnits = map.grid_units || MAP_DEFAULT_GRID_UNITS;
  const gridSize = map.grid_size != null ? map.grid_size : MAP_DEFAULT_GRID_SIZE;
  return `<div class="campaign-map-card border rounded p-2 h-100" data-testid="campaign-map-card">
    <div class="d-flex justify-content-between align-items-start gap-2">
      <div class="fw-bold small">${esc(map.name || 'Untitled map')}</div>
      ${active ? '<span class="badge bg-success">Active</span>' : ''}
    </div>
    ${map.image_url
      ? `<img src="${esc(map.image_url)}" alt="${esc(map.name || 'Map')}" class="img-fluid rounded border my-2" style="max-height:120px;object-fit:cover;width:100%">`
      : '<div class="border rounded text-muted small text-center py-3 my-2">No image</div>'}
    <div class="small text-muted mb-2">${width}×${height} · grid ${esc(String(gridSize))}${esc(String(gridUnits))}</div>
    <div class="d-flex flex-wrap gap-1">
      <button class="btn btn-sm ${active ? 'btn-outline-secondary' : 'btn-gold'}" data-testid="campaign-map-activate" onclick="activateCampaignMap(${id})" ${active ? 'disabled title="Active map"' : ''}><i class="fa-solid fa-flag me-1" aria-hidden="true"></i>${active ? 'Active' : 'Activate'}</button>
      <button class="btn btn-sm btn-outline-primary" data-testid="campaign-map-manage" onclick="openCampaignMapManager(${id})"><i class="fa-solid fa-map-pin me-1" aria-hidden="true"></i>Manage</button>
      <button class="btn btn-sm btn-outline-primary" data-testid="campaign-map-edit" onclick="showCampaignMapModal(${id})" aria-label="Edit map ${esc(map.name || '')}" title="Edit map"><i class="fa-solid fa-pen" aria-hidden="true"></i></button>
      <button class="btn btn-sm btn-outline-danger" data-testid="campaign-map-delete" onclick="deleteCampaignMap(${id})" aria-label="Delete map ${esc(map.name || '')}" title="Delete map"><i class="fa-solid fa-trash" aria-hidden="true"></i></button>
    </div>
  </div>`;
}

function renderCampaignMapLibrary(cid: number | null, maps: any[]): string {
  if (!cid) return '';
  const list = Array.isArray(maps) ? maps : [];
  return `<div class="campaign-map-library mt-3" data-testid="campaign-map-library">
    <h6 class="text-gold small mb-2"><i class="fa-solid fa-images me-1" aria-hidden="true"></i>Map Library</h6>
    ${list.length
      ? `<div class="row g-2">${list.map((m) => `<div class="col-md-4">${renderCampaignMapCard(m)}</div>`).join('')}</div>`
      : '<p class="text-muted small mb-0">No campaign maps yet. Create one to get started.</p>'}
  </div>`;
}

export function showCampaignMapModal(id?: number): void {
  const existing = id != null ? campaignMapsCache.find((m: any) => Number(m.id) === Number(id)) : null;
  mapModalImageUrl = existing?.image_url || '';
  const gridSize = existing?.grid_size != null ? existing.grid_size : MAP_DEFAULT_GRID_SIZE;
  const gridUnits = existing?.grid_units || MAP_DEFAULT_GRID_UNITS;
  showModal(id != null ? 'Edit Map' : 'New Map', `
    <div class="mb-3"><label class="form-label" for="campaignMapName">Name</label>
      <input id="campaignMapName" class="form-control" value="${esc(existing?.name || '')}"></div>
    <div class="row g-2 mb-3">
      <div class="col-6"><label class="form-label" for="campaignMapGridSize">Grid size</label>
        <input id="campaignMapGridSize" type="number" min="1" class="form-control" value="${esc(String(gridSize))}"></div>
      <div class="col-6"><label class="form-label" for="campaignMapGridUnits">Grid units</label>
        <input id="campaignMapGridUnits" class="form-control" value="${esc(String(gridUnits))}"></div>
    </div>
    <div class="mb-3"><label class="form-label">Map image</label>
      <div class="d-flex align-items-center gap-2 mb-2">
        <button type="button" class="btn btn-sm btn-outline-primary" id="campaignMapChooseImage" onclick="chooseCampaignMapImage()"><i class="fa-solid fa-image me-1" aria-hidden="true"></i>Choose image</button>
        <span id="campaignMapImageLabel" class="small text-muted">${mapModalImageUrl ? esc(mapModalImageUrl) : 'No image selected'}</span>
      </div>
      <div id="campaignMapImagePreview">${mapModalImageUrl ? `<img src="${esc(mapModalImageUrl)}" alt="Selected map image" class="img-fluid rounded border" style="max-height:140px">` : ''}</div>
    </div>
    <button class="btn btn-gold w-100" data-testid="campaign-map-save" onclick="saveCampaignMap(${id ?? ''})"><i class="fa-solid fa-floppy-disk me-1" aria-hidden="true"></i>${id != null ? 'Save Map' : 'Create Map'}</button>
  `);
}

export async function chooseCampaignMapImage(): Promise<void> {
  let url: string;
  try { url = await FilePicker.pick(); } catch { return; }
  if (!url) return;
  mapModalImageUrl = url;
  const label = document.getElementById('campaignMapImageLabel');
  if (label) label.textContent = url;
  const preview = document.getElementById('campaignMapImagePreview');
  if (preview) preview.innerHTML = `<img src="${esc(url)}" alt="Selected map image" class="img-fluid rounded border" style="max-height:140px">`;
}

export async function saveCampaignMap(id?: number): Promise<void> {
  const name = ((document.getElementById('campaignMapName') as HTMLInputElement | null)?.value || '').trim();
  if (!name) { toast('Map name is required', true); return; }
  const gridSize = Number((document.getElementById('campaignMapGridSize') as HTMLInputElement | null)?.value || MAP_DEFAULT_GRID_SIZE) || MAP_DEFAULT_GRID_SIZE;
  const gridUnits = ((document.getElementById('campaignMapGridUnits') as HTMLInputElement | null)?.value || '').trim() || MAP_DEFAULT_GRID_UNITS;
  try {
    if (id != null) {
      const existing = campaignMapsCache.find((m: any) => Number(m.id) === Number(id)) || {};
      await api('PUT', `/api/maps/${id}`, {
        ...existing,
        name,
        image_url: mapModalImageUrl,
        grid_size: gridSize,
        grid_units: gridUnits,
        width: Number(existing.width) || MAP_DEFAULT_WIDTH,
        height: Number(existing.height) || MAP_DEFAULT_HEIGHT,
        is_active: !!existing.is_active,
        fog_of_war: existing.fog_of_war ?? '[]',
      });
    } else {
      const cid = await activeCampaignId();
      if (!cid) { toast('Select a campaign first', true); return; }
      await api('POST', `/api/campaigns/${cid}/maps`, {
        name,
        image_url: mapModalImageUrl,
        grid_size: gridSize,
        grid_units: gridUnits,
        width: MAP_DEFAULT_WIDTH,
        height: MAP_DEFAULT_HEIGHT,
      });
    }
    hideModal();
    toast(id != null ? 'Map updated' : 'Map created');
    await renderPartyLocations();
  } catch (e: any) { toast(e?.message || 'Failed to save map', true); }
}

export async function activateCampaignMap(mapId: number): Promise<void> {
  const cid = await activeCampaignId();
  if (!cid) { toast('Select a campaign first', true); return; }
  try {
    await api('POST', `/api/campaigns/${cid}/maps/${mapId}/activate`);
    toast('Map activated');
    await renderPartyLocations();
  } catch (e: any) { toast(e?.message || 'Failed to activate map', true); }
}

export async function deleteCampaignMap(id: number): Promise<void> {
  if (!(await confirmDialog('Delete this map?', { confirmLabel: 'Delete' }))) return;
  try {
    await api('DELETE', `/api/maps/${id}`);
    toast('Map deleted');
    await renderPartyLocations();
  } catch (e: any) { toast(e?.message || 'Failed to delete map', true); }
}

function mapManagerBody(): string {
  const st = mapManagerState;
  if (!st) return '';
  const map = st.map;
  const width = Number(map.width) || MAP_DEFAULT_WIDTH;
  const height = Number(map.height) || MAP_DEFAULT_HEIGHT;
  const img = map.image_url
    ? `<img src="${esc(map.image_url)}" alt="${esc(map.name || 'Map')}" style="position:absolute;inset:0;width:100%;height:100%;object-fit:cover;pointer-events:none">`
    : '';
  const pinsMarkers = st.pins.map((p: any) => {
    const left = width ? (Number(p.x) / width) * 100 : 0;
    const top = height ? (Number(p.y) / height) * 100 : 0;
    return `<div class="campaign-map-pin-marker" data-pin-id="${Number(p.id)}" style="position:absolute;left:${left}%;top:${top}%;transform:translate(-50%,-50%);z-index:4;pointer-events:none;background:${esc(p.color || '#b8963e')};color:#111;border:1px solid #000;border-radius:10px;padding:1px 5px;font-size:11px;white-space:nowrap"><i class="fa-solid ${esc(p.icon || 'fa-map-pin')}" aria-hidden="true"></i> ${esc(p.name || 'Pin')}${p.is_hidden ? ' (hidden)' : ''}</div>`;
  }).join('');
  const rows = st.fog.length || FOG_ROWS;
  const cols = (st.fog[0] && st.fog[0].length) || FOG_COLS;
  let fogCells = '';
  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < cols; c++) {
      const fogged = st.fog[r]?.[c] === 1;
      fogCells += `<div class="campaign-map-fog-cell" data-testid="campaign-map-fog-cell" data-fog-row="${r}" data-fog-col="${c}" style="background:${fogged ? 'rgba(15,12,8,0.85)' : 'transparent'};border:1px solid rgba(255,255,255,0.12)"></div>`;
    }
  }
  const pickLeft = st.pick ? (st.pick.x / width) * 100 : 0;
  const pickTop = st.pick ? (st.pick.y / height) * 100 : 0;
  const pinList = st.pins.length
    ? st.pins.map((p: any) => `<div class="d-flex justify-content-between align-items-center border rounded p-2 mb-1" data-testid="campaign-map-pin-item">
        <div>
          <div class="small fw-bold"><i class="fa-solid ${esc(p.icon || 'fa-map-pin')} me-1" aria-hidden="true"></i>${esc(p.name || 'Pin')}${p.type ? ` <span class="badge bg-secondary">${esc(p.type)}</span>` : ''}${p.is_hidden ? ' <span class="badge bg-warning text-dark">Hidden</span>' : ''}</div>
          <div class="small text-muted">(${Math.round(Number(p.x) || 0)}, ${Math.round(Number(p.y) || 0)})</div>
        </div>
        <button class="btn btn-sm btn-outline-danger" data-testid="campaign-map-pin-delete" onclick="deleteCampaignMapPin(${Number(p.id)})" aria-label="Delete pin ${esc(p.name || '')}" title="Delete pin"><i class="fa-solid fa-trash" aria-hidden="true"></i></button>
      </div>`).join('')
    : '<p class="text-muted small mb-0">No pins on this map yet.</p>';
  return `<div class="campaign-map-manager" data-testid="campaign-map-manager">
    <div class="small text-muted mb-2">${esc(map.name || 'Map')} · ${width}×${height}</div>
    <div id="campaignMapManagerCanvas" data-testid="campaign-map-manager-canvas"
         onclick="campaignMapManagerCanvasClick(event)"
         style="position:relative;width:100%;aspect-ratio:${width}/${height};background:#1b1712;border:1px solid var(--border-light);border-radius:8px;overflow:hidden;cursor:crosshair;margin-bottom:1rem">
      ${img}
      <div class="campaign-map-fog-grid" style="position:absolute;inset:0;display:grid;grid-template-columns:repeat(${cols},1fr);grid-template-rows:repeat(${rows},1fr);z-index:3">
        ${fogCells}
      </div>
      ${pinsMarkers}
      <div id="campaignMapPickMarker" style="position:absolute;left:${pickLeft}%;top:${pickTop}%;transform:translate(-50%,-50%);width:12px;height:12px;border-radius:50%;background:#e0b84a;border:2px solid #000;z-index:5;pointer-events:none;display:${st.pick ? 'block' : 'none'}"></div>
    </div>
    <div class="d-flex justify-content-between align-items-center gap-2 flex-wrap mb-3">
      <div class="small text-muted" id="campaignMapPickCoords">${st.pick ? `Selected: (${st.pick.x}, ${st.pick.y})` : 'Click the map to choose a pin position (defaults to centre).'}</div>
      <button class="btn btn-sm btn-gold" data-testid="campaign-map-fog-save" onclick="saveCampaignMapFog()"><i class="fa-solid fa-floppy-disk me-1" aria-hidden="true"></i>Save Fog</button>
    </div>
    <h6 class="text-gold small">Pins</h6>
    <div class="campaign-map-pin-list mb-3">${pinList}</div>
    <div class="card"><div class="card-body">
      <h6 class="text-gold small">Add Pin</h6>
      <div class="row g-2 mb-2">
        <div class="col-md-6"><label class="form-label" for="campaignMapPinName">Name</label>
          <input id="campaignMapPinName" class="form-control form-control-sm"></div>
        <div class="col-md-6"><label class="form-label" for="campaignMapPinType">Type</label>
          <input id="campaignMapPinType" class="form-control form-control-sm" placeholder="city, dungeon..."></div>
      </div>
      <div class="form-check mb-2">
        <input id="campaignMapPinHidden" class="form-check-input" type="checkbox">
        <label class="form-check-label small" for="campaignMapPinHidden">Hidden from players</label>
      </div>
      <button class="btn btn-sm btn-gold" data-testid="campaign-map-pin-add" onclick="addCampaignMapPin()"><i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Add Pin</button>
    </div></div>
  </div>`;
}

function refreshMapManagerModal(): void {
  const root = document.getElementById('campaignMapManagerRoot');
  if (root) root.innerHTML = mapManagerBody();
  else if (mapManagerState) showModal(`Map Manager — ${mapManagerState.map.name || 'Map'}`, `<div id="campaignMapManagerRoot">${mapManagerBody()}</div>`);
}

export async function openCampaignMapManager(mapId: number): Promise<void> {
  const id = Number(mapId);
  let map = campaignMapsCache.find((m: any) => Number(m.id) === id);
  if (!map) {
    const cid = await activeCampaignId();
    if (cid) {
      try {
        const maps = await api('GET', `/api/campaigns/${cid}/maps`);
        if (Array.isArray(maps)) { campaignMapsCache = maps; map = maps.find((m: any) => Number(m.id) === id); }
      } catch { /* fall through */ }
    }
  }
  if (!map) { toast('Map not found', true); return; }
  let pins: any[] = [];
  try {
    const res = await api('GET', `/api/maps/${id}/pins`);
    pins = Array.isArray(res) ? res : [];
  } catch { pins = []; }
  mapManagerState = { map, pins, fog: normalizeFog(map.fog_of_war), pick: null };
  showModal(`Map Manager — ${map.name || 'Map'}`, `<div id="campaignMapManagerRoot">${mapManagerBody()}</div>`);
}

export function campaignMapManagerCanvasClick(ev: MouseEvent): void {
  if (!mapManagerState) return;
  const canvas = document.getElementById('campaignMapManagerCanvas');
  if (!canvas) return;
  const rect = canvas.getBoundingClientRect();
  const width = Number(mapManagerState.map.width) || MAP_DEFAULT_WIDTH;
  const height = Number(mapManagerState.map.height) || MAP_DEFAULT_HEIGHT;
  const fracX = rect.width ? Math.min(1, Math.max(0, (ev.clientX - rect.left) / rect.width)) : 0.5;
  const fracY = rect.height ? Math.min(1, Math.max(0, (ev.clientY - rect.top) / rect.height)) : 0.5;
  mapManagerState.pick = { x: Math.round(fracX * width), y: Math.round(fracY * height) };
  const target = ev.target as HTMLElement | null;
  const cell = target?.closest?.('[data-fog-row][data-fog-col]') as HTMLElement | null;
  if (cell) {
    const r = Number(cell.dataset.fogRow);
    const c = Number(cell.dataset.fogCol);
    if (mapManagerState.fog[r] && typeof mapManagerState.fog[r][c] === 'number') {
      mapManagerState.fog[r][c] = mapManagerState.fog[r][c] ? 0 : 1;
      cell.style.background = mapManagerState.fog[r][c] === 1 ? 'rgba(15,12,8,0.85)' : 'transparent';
    }
  }
  const marker = document.getElementById('campaignMapPickMarker');
  if (marker) {
    marker.style.left = `${fracX * 100}%`;
    marker.style.top = `${fracY * 100}%`;
    marker.style.display = 'block';
  }
  const coords = document.getElementById('campaignMapPickCoords');
  if (coords) coords.textContent = `Selected: (${mapManagerState.pick.x}, ${mapManagerState.pick.y})`;
}

export async function addCampaignMapPin(): Promise<void> {
  if (!mapManagerState) return;
  const map = mapManagerState.map;
  const name = ((document.getElementById('campaignMapPinName') as HTMLInputElement | null)?.value || '').trim();
  if (!name) { toast('Pin name is required', true); return; }
  const type = ((document.getElementById('campaignMapPinType') as HTMLInputElement | null)?.value || '').trim();
  const isHidden = !!((document.getElementById('campaignMapPinHidden') as HTMLInputElement | null)?.checked);
  const width = Number(map.width) || MAP_DEFAULT_WIDTH;
  const height = Number(map.height) || MAP_DEFAULT_HEIGHT;
  const pos = mapManagerState.pick || { x: Math.round(width / 2), y: Math.round(height / 2) };
  try {
    await api('POST', `/api/maps/${map.id}/pins`, {
      name, type, x: pos.x, y: pos.y, icon: 'fa-map-pin', color: '#b8963e',
      is_hidden: isHidden, sort_order: 0, snap_to_grid: false,
    });
    try {
      const res = await api('GET', `/api/maps/${map.id}/pins`);
      if (Array.isArray(res)) mapManagerState.pins = res;
    } catch { /* keep existing pins */ }
    mapManagerState.pick = null;
    toast('Pin added');
    refreshMapManagerModal();
  } catch (e: any) { toast(e?.message || 'Failed to add pin', true); }
}

export async function deleteCampaignMapPin(pinId: number): Promise<void> {
  if (!mapManagerState) return;
  if (!(await confirmDialog('Delete this pin?', { confirmLabel: 'Delete' }))) return;
  const map = mapManagerState.map;
  try {
    await api('DELETE', `/api/map-pins/${pinId}`);
    try {
      const res = await api('GET', `/api/maps/${map.id}/pins`);
      if (Array.isArray(res)) mapManagerState.pins = res;
    } catch {
      mapManagerState.pins = mapManagerState.pins.filter((p: any) => Number(p.id) !== Number(pinId));
    }
    toast('Pin deleted');
    refreshMapManagerModal();
  } catch (e: any) { toast(e?.message || 'Failed to delete pin', true); }
}

export async function saveCampaignMapFog(): Promise<void> {
  if (!mapManagerState) return;
  const map = mapManagerState.map;
  const json = JSON.stringify(mapManagerState.fog);
  try {
    await api('PUT', `/api/maps/${map.id}/fog`, { fog_of_war: json });
    map.fog_of_war = json;
    const cached = campaignMapsCache.find((m: any) => Number(m.id) === Number(map.id));
    if (cached) cached.fog_of_war = json;
    toast('Fog of war saved');
    await renderPartyLocations();
  } catch (e: any) { toast(e?.message || 'Failed to save fog', true); }
}

export async function renderPartyLocations(): Promise<void> {
  const content = document.getElementById('partyContent');
  if (!content) return;
  const cid = await activeCampaignId();
  let campaignLocations: any[] = [];
  let campaignMaps: any[] = [];
  if (cid) {
    try {
      const res = await api('GET', `/api/campaigns/${cid}/locations`);
      campaignLocations = Array.isArray(res) ? res : [];
    } catch { campaignLocations = []; }
    try {
      const maps = await api('GET', `/api/campaigns/${cid}/maps`);
      campaignMaps = Array.isArray(maps) ? maps : [];
    } catch { campaignMaps = []; }
  }
  campaignLocationsCache = campaignLocations;
  campaignMapsCache = campaignMaps;
  const campaignMap = cid ? findWorldMap(campaignMaps) : null;
  const campaignMapImage = campaignMap?.image_url || '';
  const rows = await fetchForMembers('locations');
  const withCoords: any[] = [];
  for (const l of campaignLocations) {
    const lat = Number(l.latitude || 0);
    const lng = Number(l.longitude || 0);
    if (lat !== 0 && lng !== 0) {
      withCoords.push({ name: locationName(l) || 'Unknown', lat, lng, char: 'Campaign', relationship: l.relationship });
    }
  }
  const blocks = rows
    .filter((r) => r.items.length)
    .map((r) => {
      for (const loc of r.items) {
        const lat = Number(loc.latitude || 0);
        const lng = Number(loc.longitude || 0);
        if (lat !== 0 && lng !== 0) withCoords.push({ name: loc.location_name || loc.name || 'Unknown', lat, lng, char: r.member.name });
      }
      return `<div class="mb-3"><h6 class="text-gold">${esc(r.member.name)}</h6><ul class="list-unstyled">${r.items
        .map((l: any) => {
          const locName = l.location_name || l.name;
          const locType = l.location_type || l.type;
          return `<li class="mb-1"><i class="fa-solid fa-location-dot me-1 text-muted"></i><strong>${esc(locName || 'Unnamed')}</strong>${locType ? ` <span class="badge bg-secondary">${esc(locType)}</span>` : ''}${l.description ? `<div class="small text-muted">${esc(String(l.description).slice(0, 120))}</div>` : ''}</li>`;
        })
        .join('')}</ul></div>`;
    })
    .join('');
  const relRank: Record<string, number> = { current: 0, visited: 1, plan: 2, quest: 3, other: 4 };
  const sortedCampaignLocations = [...campaignLocations].sort((a, b) => {
    const ra = relRank[String(a.relationship || 'other')] ?? 9;
    const rb = relRank[String(b.relationship || 'other')] ?? 9;
    if (ra !== rb) return ra - rb;
    return String(b.visited_at || b.updated_at || b.created_at || '').localeCompare(String(a.visited_at || a.updated_at || a.created_at || ''));
  });
  const mapPanel = `<section class="campaign-map-panel mb-4" data-testid="campaign-map-panel">
    <div class="d-flex justify-content-between align-items-center flex-wrap gap-2 mb-2">
      <h6 class="text-gold mb-0"><i class="fa-solid fa-map me-1" aria-hidden="true"></i>Campaign Map</h6>
      ${cid ? `<div class="d-flex flex-wrap gap-1">
        <button class="btn btn-sm btn-outline-gold" data-testid="campaign-map-create" onclick="showCampaignMapModal()"><i class="fa-solid fa-plus me-1" aria-hidden="true"></i>New Map</button>
        <button class="btn btn-sm btn-gold" data-testid="campaign-map-upload" onclick="uploadCampaignMap()"><i class="fa-solid fa-upload me-1" aria-hidden="true"></i>${campaignMapImage ? 'Change map' : 'Upload map'}</button>
      </div>` : ''}
    </div>
    ${!cid
      ? '<p class="text-muted small mb-0">Select a campaign to upload a map.</p>'
      : campaignMapImage
        ? `<div class="small text-muted mb-2">${esc(campaignMap?.name || WORLD_MAP_NAME)}</div>
           <img data-testid="campaign-map-preview" src="${esc(campaignMapImage)}" alt="Campaign map" class="img-fluid rounded border" style="max-height:300px;object-fit:contain">`
        : '<p class="text-muted small mb-0">No map uploaded yet.</p>'}
    ${renderCampaignMapLibrary(cid, campaignMaps)}
  </section>`;
  const travelBoard = `<section class="campaign-travel-board mb-4" data-testid="campaign-travel-board">
    <div class="d-flex justify-content-between align-items-center flex-wrap gap-2 mb-2">
      <h6 class="text-gold mb-0"><i class="fa-solid fa-route me-1" aria-hidden="true"></i>Campaign Travel</h6>
      ${cid ? `<button class="btn btn-sm btn-gold" data-testid="campaign-location-add" onclick="showCampaignLocationModal()"><i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Add Location</button>` : ''}
    </div>
    ${!cid
      ? '<p class="text-muted small mb-0">Select a campaign to track its travel board.</p>'
      : sortedCampaignLocations.length
        ? `<div class="row g-2">${sortedCampaignLocations.map(campaignLocationCard).join('')}</div>`
        : '<div class="border rounded p-3 text-center text-muted small">No campaign locations yet. Add one to start the travel board.</div>'}
  </section>`;
  const charHistory = blocks
    ? `<section class="campaign-character-locations"><h6 class="text-gold mt-3"><i class="fa-solid fa-users me-1" aria-hidden="true"></i>Character Location History</h6>${blocks}</section>`
    : '';
  content.innerHTML =
    `<div class="d-flex justify-content-between align-items-center"><h5 class="mb-2">Campaign Locations</h5></div>` +
    mapPanel +
    travelBoard +
    (withCoords.length
      ? `<div id="partyLocationMap" style="height:300px" class="rounded border mb-3"></div>`
      : '') +
    (charHistory || '<p class="text-muted">No locations recorded.</p>');
  if (withCoords.length) {
    try {
      const L: any = await loadLeaflet();
      if (L && typeof L.map === 'function') {
        const map = L.map('partyLocationMap').setView([withCoords[0].lat, withCoords[0].lng], 5);
        L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', { maxZoom: 18 }).addTo(map);
        for (const p of withCoords) {
          L.marker([p.lat, p.lng]).addTo(map).bindPopup(`<strong>${esc(p.name)}</strong><br>${esc(p.char)}${p.relationship ? ` · ${esc(relationshipLabel(p.relationship))}` : ''}`);
        }
      }
    } catch { /* tiles unavailable — list is the fallback */ }
  }
}

export async function uploadCampaignMap(): Promise<void> {
  const cid = await activeCampaignId();
  if (!cid) { toast('Select a campaign first', true); return; }
  let url: string;
  try {
    url = await FilePicker.pick();
  } catch { return; }
  if (!url) return;
  try {
    const maps = await api('GET', `/api/campaigns/${cid}/maps`).catch(() => []);
    const existing = findWorldMap(maps as any[]);
    if (existing && existing.id != null) {
      await api('PUT', `/api/maps/${existing.id}`, { ...existing, image_url: url });
    } else {
      await api('POST', `/api/campaigns/${cid}/maps`, { name: WORLD_MAP_NAME, image_url: url });
    }
    toast('Campaign map updated');
    await renderPartyLocations();
  } catch (e: any) {
    toast(e?.message || 'Failed to upload campaign map', true);
  }
}

export async function showCampaignLocationModal(entryId?: number): Promise<void> {
  const cid = await activeCampaignId();
  if (!cid) { toast('Select a campaign first', true); return; }
  let locations: any[] = [];
  try {
    const res = await api('GET', '/api/locations');
    locations = Array.isArray(res) ? res : [];
  } catch { locations = []; }
  const existing = entryId != null
    ? campaignLocationsCache.find((l: any) => Number(l.id) === Number(entryId))
    : null;
  const selectedId = existing ? Number(existing.location_id) : (locations[0]?.id != null ? Number(locations[0].id) : 0);
  const options = locations.map((l: any) =>
    `<option value="${l.id}" ${Number(l.id) === selectedId ? 'selected' : ''}>${esc(l.name)}${l.type ? ` (${esc(l.type)})` : ''}</option>`).join('');
  const fallbackOption = existing && !locations.some((l: any) => Number(l.id) === Number(existing.location_id))
    ? `<option value="${existing.location_id}" selected>${esc(existing.location_name || `Location #${existing.location_id}`)}</option>`
    : '';
  const relationship = String(existing?.relationship || 'visited');
  showModal(entryId != null ? 'Edit Campaign Location' : 'Add Campaign Location', `
    <div class="mb-3"><label class="form-label" for="campaignLocationSelect">Location</label>
      <select class="form-select" id="campaignLocationSelect" ${locations.length || fallbackOption ? '' : 'disabled'}>
        ${options || ''}${fallbackOption}${options || fallbackOption ? '' : '<option value="">No locations available</option>'}
      </select>
      ${locations.length || fallbackOption ? '' : '<div class="form-text">Create a location in the World view first.</div>'}
    </div>
    <div class="mb-3"><label class="form-label" for="campaignLocationRelationship">Relationship</label>
      <select class="form-select" id="campaignLocationRelationship">${LOCATION_RELATIONSHIPS.map((r) =>
        `<option value="${r.value}" ${r.value === relationship ? 'selected' : ''}>${r.label}</option>`).join('')}</select>
    </div>
    <div class="mb-3"><label class="form-label" for="campaignLocationNotes">Notes</label>
      <textarea class="form-control" id="campaignLocationNotes" rows="2">${esc(existing?.notes || '')}</textarea>
    </div>
    <button class="btn btn-gold w-100" data-testid="campaign-location-save" onclick="saveCampaignLocation(${entryId ?? ''})"><i class="fa-solid fa-floppy-disk me-1" aria-hidden="true"></i>${entryId != null ? 'Save' : 'Add Location'}</button>
  `);
}

export async function saveCampaignLocation(entryId?: number): Promise<void> {
  const select = document.getElementById('campaignLocationSelect') as HTMLSelectElement | null;
  const locationId = Number(select?.value || 0);
  if (!locationId) { toast('Choose a location', true); return; }
  const relationship = (document.getElementById('campaignLocationRelationship') as HTMLSelectElement | null)?.value || 'visited';
  const notes = (document.getElementById('campaignLocationNotes') as HTMLTextAreaElement | null)?.value || '';
  try {
    if (entryId != null) {
      await api('PUT', `/api/campaign-locations/${entryId}`, { location_id: locationId, relationship, notes });
    } else {
      const cid = await activeCampaignId();
      if (!cid) { toast('Select a campaign first', true); return; }
      await api('POST', `/api/campaigns/${cid}/locations`, { location_id: locationId, relationship, notes });
    }
    hideModal();
    toast(entryId != null ? 'Campaign location updated' : 'Campaign location added');
    await renderPartyLocations();
  } catch (e: any) { toast(e?.message || 'Failed to save location', true); }
}

export async function deleteCampaignLocation(id: number): Promise<void> {
  if (!(await confirmDialog('Remove this location from the campaign travel board?', { confirmLabel: 'Remove' }))) return;
  try {
    await api('DELETE', `/api/campaign-locations/${id}`);
    toast('Campaign location removed');
    await renderPartyLocations();
  } catch (e: any) { toast(e?.message || 'Failed to delete location', true); }
}

export async function setCampaignLocationCurrent(id: number): Promise<void> {
  try {
    await api('PUT', `/api/campaign-locations/${id}`, { relationship: 'current' });
    toast('Current location updated');
    await renderPartyLocations();
  } catch (e: any) { toast(e?.message || 'Failed to set current location', true); }
}

// ─── NPCs / Sessions ───

function campaignNpcDisplay(n: any): any {
  const personal = personalNpcCache.find((p: any) => Number(p.id) === Number(n.npc_id));
  return {
    ...n,
    npc_name: n.npc_name || personal?.name || n.name || 'Unnamed',
    npc_race: n.npc_race || personal?.race || '',
    npc_class: n.npc_class || personal?.class || '',
    npc_race_color: n.npc_race_color || personal?.race_color || '',
    description: personal?.description || n.description || '',
  };
}

function renderCampaignNpcHubList(cid: number | null, npcs: any[], q: string): string {
  if (!cid) return '<p class="text-muted small mb-0">Select a campaign to manage campaign NPCs.</p>';
  const items = (npcs || []).map(campaignNpcDisplay);
  const filtered = q
    ? items.filter((n) => [n.npc_name, n.npc_race, n.npc_class, n.role, n.notes, n.description]
        .some((v) => String(v || '').toLowerCase().includes(q)))
    : items;
  if (!items.length) return '<p class="text-muted small mb-0">No campaign NPCs yet. Create or link one to get started.</p>';
  if (!filtered.length) return '<p class="text-muted small mb-0">No campaign NPCs match your search.</p>';
  return filtered.map((n) => {
    const raceClass = n.npc_race_color ? '' : ' bg-secondary';
    const raceStyle = n.npc_race_color ? ` style="background:${esc(String(n.npc_race_color))};color:#111"` : '';
    return `<div class="campaign-npc-card border rounded p-2 mb-2" data-testid="campaign-npc-item">
      <div class="d-flex justify-content-between align-items-start gap-2">
        <div>
          <div class="fw-bold"><i class="fa-solid fa-user me-1 text-muted" aria-hidden="true"></i>${esc(n.npc_name)}</div>
          <div class="mt-1 d-flex flex-wrap gap-1">
            ${n.npc_race ? `<span class="badge${raceClass}"${raceStyle}>${esc(n.npc_race)}</span>` : ''}
            ${n.npc_class ? `<span class="badge bg-secondary">${esc(n.npc_class)}</span>` : ''}
            ${n.role ? `<span class="badge badge-gold">${esc(n.role)}</span>` : ''}
          </div>
        </div>
        <div class="d-flex gap-1">
          <button class="btn btn-sm btn-outline-primary" data-testid="campaign-npc-edit" onclick="showCampaignNpcEditModal(${Number(n.id)})" aria-label="Edit campaign NPC ${esc(n.npc_name)}" title="Edit NPC"><i class="fa-solid fa-pen" aria-hidden="true"></i></button>
          <button class="btn btn-sm btn-outline-danger" data-testid="campaign-npc-unlink" onclick="unlinkCampaignNpc(${Number(n.id)})" aria-label="Unlink campaign NPC ${esc(n.npc_name)}" title="Unlink NPC"><i class="fa-solid fa-link-slash" aria-hidden="true"></i></button>
        </div>
      </div>
      ${n.description ? `<div class="small text-muted mt-1">${esc(n.description)}</div>` : ''}
      ${n.notes ? `<div class="small text-muted mt-1"><strong>Notes:</strong> ${esc(n.notes)}</div>` : ''}
    </div>`;
  }).join('');
}

export async function renderPartyNPCs(): Promise<void> {
  const content = document.getElementById('partyContent');
  if (!content) return;
  const cid = await activeCampaignId();
  let campaignNpcs: any[] = [];
  let personalNpcs: any[] = [];
  if (cid) {
    try {
      const res = await api('GET', `/api/campaigns/${cid}/npcs`);
      campaignNpcs = Array.isArray(res) ? res : [];
    } catch { campaignNpcs = []; }
  }
  try {
    const res = await api('GET', '/api/npcs');
    personalNpcs = Array.isArray(res) ? res : [];
  } catch { personalNpcs = []; }
  campaignNpcCache = campaignNpcs;
  personalNpcCache = personalNpcs;
  const rows = await fetchForMembers('npcs');
  const all: any[] = [];
  rows.forEach((r) => r.items.forEach((n) => all.push({ ...n, charName: r.member.name })));
  content.innerHTML =
    `<div class="d-flex justify-content-between align-items-center mb-2 flex-wrap gap-2">
      <h5 class="mb-0">Campaign NPCs</h5>
      <input id="partyNpcFilter" data-testid="campaign-npc-filter" class="form-control form-control-sm" style="max-width:220px" placeholder="Search NPCs..." aria-label="Search NPCs">
    </div>
    <section class="campaign-npc-hub mb-4" data-testid="campaign-npc-hub">
      <div class="d-flex justify-content-between align-items-center flex-wrap gap-2 mb-2">
        <h6 class="text-gold mb-0"><i class="fa-solid fa-users me-1" aria-hidden="true"></i>Campaign NPCs</h6>
        ${cid ? `<div class="d-flex gap-1">
          <button class="btn btn-sm btn-gold" data-testid="campaign-npc-add" onclick="showCampaignNpcCreateModal()"><i class="fa-solid fa-plus me-1" aria-hidden="true"></i>New NPC</button>
          <button class="btn btn-sm btn-outline-gold" data-testid="campaign-npc-link" onclick="showCampaignNpcLinkModal()"><i class="fa-solid fa-link me-1" aria-hidden="true"></i>Link Existing</button>
        </div>` : ''}
      </div>
      <div id="campaignNpcHubList">${renderCampaignNpcHubList(cid, campaignNpcs, '')}</div>
    </section>
    <section class="campaign-character-npcs">
      <h6 class="text-gold mb-2"><i class="fa-solid fa-user-group me-1" aria-hidden="true"></i>Character Relationships</h6>
      <div id="partyNpcList">${renderNpcList(all, '')}</div>
    </section>`;
  const input = document.getElementById('partyNpcFilter') as HTMLInputElement | null;
  if (input) input.addEventListener('input', () => {
    const q = input.value.trim().toLowerCase();
    const hub = document.getElementById('campaignNpcHubList');
    if (hub) hub.innerHTML = renderCampaignNpcHubList(cid, campaignNpcs, q);
    const list = document.getElementById('partyNpcList');
    if (list) list.innerHTML = renderNpcList(all, q);
  });
}

export function showCampaignNpcCreateModal(): void {
  showModal('New Campaign NPC', `
    <div class="mb-3"><label class="form-label" for="campaignNpcName">Name</label>
      <input id="campaignNpcName" class="form-control" required></div>
    <div class="row g-2 mb-3">
      <div class="col-6"><label class="form-label" for="campaignNpcRace">Race</label>
        <input id="campaignNpcRace" class="form-control"></div>
      <div class="col-6"><label class="form-label" for="campaignNpcClass">Class</label>
        <input id="campaignNpcClass" class="form-control"></div>
    </div>
    <div class="mb-3"><label class="form-label" for="campaignNpcDescription">Description</label>
      <textarea id="campaignNpcDescription" class="form-control" rows="2"></textarea></div>
    <div class="mb-3"><label class="form-label" for="campaignNpcRole">Role</label>
      <input id="campaignNpcRole" class="form-control" placeholder="ally, rival, merchant..."></div>
    <div class="mb-3"><label class="form-label" for="campaignNpcNotes">Notes</label>
      <textarea id="campaignNpcNotes" class="form-control" rows="2"></textarea></div>
    <button class="btn btn-gold w-100" data-testid="campaign-npc-save" onclick="saveCampaignNpcCreate()"><i class="fa-solid fa-floppy-disk me-1" aria-hidden="true"></i>Create NPC</button>
  `);
}

export async function saveCampaignNpcCreate(): Promise<void> {
  const cid = await activeCampaignId();
  if (!cid) { toast('Select a campaign first', true); return; }
  const name = ((document.getElementById('campaignNpcName') as HTMLInputElement | null)?.value || '').trim();
  if (!name) { toast('NPC name is required', true); return; }
  const race = (document.getElementById('campaignNpcRace') as HTMLInputElement | null)?.value || '';
  const npcClass = (document.getElementById('campaignNpcClass') as HTMLInputElement | null)?.value || '';
  const description = (document.getElementById('campaignNpcDescription') as HTMLTextAreaElement | null)?.value || '';
  const role = (document.getElementById('campaignNpcRole') as HTMLInputElement | null)?.value || '';
  const notes = (document.getElementById('campaignNpcNotes') as HTMLTextAreaElement | null)?.value || '';
  try {
    await api('POST', `/api/campaigns/${cid}/npcs/create-and-link`, {
      name, race, class: npcClass, description, role, notes,
    });
    hideModal();
    toast('Campaign NPC created');
    await renderPartyNPCs();
  } catch (e: any) { toast(e?.message || 'Failed to create NPC', true); }
}

export async function showCampaignNpcLinkModal(): Promise<void> {
  const cid = await activeCampaignId();
  if (!cid) { toast('Select a campaign first', true); return; }
  try {
    const res = await api('GET', '/api/npcs');
    if (Array.isArray(res)) personalNpcCache = res;
  } catch { /* use cached personal NPCs */ }
  const linked = new Set(campaignNpcCache.map((n: any) => Number(n.npc_id)));
  const available = personalNpcCache.filter((p: any) => !linked.has(Number(p.id)));
  const options = available.map((p: any) => {
    const meta = [p.race, p.class].filter(Boolean).join(' / ');
    return `<option value="${Number(p.id)}">${esc(p.name || 'Unnamed')}${meta ? ` (${esc(meta)})` : ''}</option>`;
  }).join('');
  showModal('Link Existing NPC', `
    <div class="mb-3"><label class="form-label" for="campaignNpcLinkSelect">Personal NPC</label>
      <select id="campaignNpcLinkSelect" class="form-select" ${available.length ? '' : 'disabled'}>
        ${options || '<option value="">No unlinked personal NPCs</option>'}
      </select>
      ${available.length ? '' : '<div class="form-text">Create a personal NPC first, or use New NPC.</div>'}
    </div>
    <div class="mb-3"><label class="form-label" for="campaignNpcLinkRole">Role</label>
      <input id="campaignNpcLinkRole" class="form-control" placeholder="ally, rival, merchant..."></div>
    <div class="mb-3"><label class="form-label" for="campaignNpcLinkNotes">Notes</label>
      <textarea id="campaignNpcLinkNotes" class="form-control" rows="2"></textarea></div>
    <button class="btn btn-gold w-100" data-testid="campaign-npc-save" onclick="saveCampaignNpcLink()"><i class="fa-solid fa-link me-1" aria-hidden="true"></i>Link NPC</button>
  `);
}

export async function saveCampaignNpcLink(): Promise<void> {
  const cid = await activeCampaignId();
  if (!cid) { toast('Select a campaign first', true); return; }
  const npcId = Number((document.getElementById('campaignNpcLinkSelect') as HTMLSelectElement | null)?.value || 0);
  if (!npcId) { toast('Choose an NPC to link', true); return; }
  const role = (document.getElementById('campaignNpcLinkRole') as HTMLInputElement | null)?.value || '';
  const notes = (document.getElementById('campaignNpcLinkNotes') as HTMLTextAreaElement | null)?.value || '';
  try {
    await api('POST', `/api/campaigns/${cid}/npcs`, { npc_id: npcId, role, notes });
    hideModal();
    toast('NPC linked');
    await renderPartyNPCs();
  } catch (e: any) { toast(e?.message || 'Failed to link NPC', true); }
}

export function showCampaignNpcEditModal(id: number): void {
  const existing = campaignNpcCache.find((n: any) => Number(n.id) === Number(id));
  const display = existing ? campaignNpcDisplay(existing) : null;
  showModal('Edit Campaign NPC', `
    ${display ? `<div class="mb-2 fw-bold">${esc(display.npc_name)}</div>` : ''}
    <div class="mb-3"><label class="form-label" for="campaignNpcEditRole">Role</label>
      <input id="campaignNpcEditRole" class="form-control" value="${esc(existing?.role || '')}"></div>
    <div class="mb-3"><label class="form-label" for="campaignNpcEditNotes">Notes</label>
      <textarea id="campaignNpcEditNotes" class="form-control" rows="3">${esc(existing?.notes || '')}</textarea></div>
    <button class="btn btn-gold w-100" data-testid="campaign-npc-save" onclick="saveCampaignNpcEdit(${Number(id)})"><i class="fa-solid fa-floppy-disk me-1" aria-hidden="true"></i>Save NPC</button>
  `);
}

export async function saveCampaignNpcEdit(id: number): Promise<void> {
  const role = (document.getElementById('campaignNpcEditRole') as HTMLInputElement | null)?.value || '';
  const notes = (document.getElementById('campaignNpcEditNotes') as HTMLTextAreaElement | null)?.value || '';
  try {
    await api('PUT', `/api/campaign-npcs/${id}`, { role, notes });
    hideModal();
    toast('Campaign NPC updated');
    await renderPartyNPCs();
  } catch (e: any) { toast(e?.message || 'Failed to update NPC', true); }
}

export async function unlinkCampaignNpc(id: number): Promise<void> {
  if (!(await confirmDialog('Unlink this NPC from the campaign?', { confirmLabel: 'Unlink' }))) return;
  try {
    await api('DELETE', `/api/campaign-npcs/${id}`);
    toast('NPC unlinked');
    await renderPartyNPCs();
  } catch (e: any) { toast(e?.message || 'Failed to unlink NPC', true); }
}

function renderNpcList(all: any[], q: string): string {
  const filtered = q
    ? all.filter((n) => [n.npc_name, n.name, n.relationship, n.notes]
        .some((v) => String(v || '').toLowerCase().includes(q)))
    : all;
  if (!filtered.length) return '<p class="text-muted">No NPCs found.</p>';
  const byChar = new Map<string, any[]>();
  filtered.forEach((n) => {
    const k = n.charName || 'Unknown';
    if (!byChar.has(k)) byChar.set(k, []);
    byChar.get(k)!.push(n);
  });
  return Array.from(byChar.entries())
    .map(([char, npcs]) =>
      `<div class="mb-3"><h6 class="text-gold">${esc(char)}</h6><ul class="list-unstyled">${npcs
        .map((n) => `<li class="mb-1"><i class="fa-solid fa-user me-1 text-muted"></i><strong>${esc(n.npc_name || n.name || 'Unnamed')}</strong>${n.npc_race ? ` <span class="badge bg-secondary">${esc(n.npc_race)}</span>` : ''}${n.npc_class ? ` <span class="badge bg-secondary">${esc(n.npc_class)}</span>` : ''}${n.relationship ? ` <span class="badge bg-info text-dark">${esc(n.relationship)}</span>` : ''}${n.notes ? `<div class="small text-muted">${esc(String(n.notes).slice(0, 140))}</div>` : ''}${n.npc_id ? ` <button class="btn btn-outline-primary btn-icon ms-1" onclick="editNPC(${n.npc_id})" aria-label="Edit NPC ${esc(n.npc_name || n.name || 'Unnamed')}" title="Edit NPC"><i class="fa-solid fa-pen" aria-hidden="true"></i></button>` : ''}</li>`)
        .join('')}</ul></div>`,
    )
    .join('');
}

export async function renderPartySessions(): Promise<void> {
  const content = document.getElementById('partyContent');
  if (!content) return;
  const rows = await fetchForMembers('sessions');
  const all: any[] = [];
  rows.forEach((r) => r.items.forEach((s) => all.push({ ...s, charName: r.member.name })));
  all.sort((a, b) => String(b.session_date || b.date || '').localeCompare(String(a.session_date || a.date || '')));
  content.innerHTML =
    `<h5>Session Log</h5>` +
    (all.length
      ? `<ul class="list-unstyled">${all
          .map((s) => `<li class="mb-2 p-2 border rounded"><i class="fa-solid fa-book me-1 text-gold"></i><strong>${esc(s.session_date || s.date || '')}</strong> — ${esc(s.title || 'Session')} <span class="badge bg-secondary">${esc(s.charName)}</span>${s.notes ? `<div class="small text-muted">${esc(String(s.notes).slice(0, 140))}</div>` : ''}</li>`)
          .join('')}</ul>`
      : '<p class="text-muted">No sessions logged.</p>');
}

// ─── Quests (shared campaign board + per-character history) ───

function sharedQuestItem(q: any): string {
  const status = String(q.status || 'open');
  const options = SHARED_QUEST_STATUSES.map((s) =>
    `<option value="${s.value}" ${s.value === status ? 'selected' : ''}>${s.label}</option>`).join('');
  const objectives = parseObjectives(q.objectives);
  const doneCount = objectives.filter((o) => o.done).length;
  const rewards = String(q.rewards || '');
  const dueDate = String(q.due_date || '');
  const overdue = !!dueDate && dueDate < todayIso();
  const npcNames = linkedNpcNames(q);
  const locNames = linkedLocationNames(q);
  return `<li class="mb-2 p-2 border rounded campaign-quest-item ${overdue ? 'campaign-quest-overdue' : ''}" data-testid="shared-quest-item">
    <div class="fw-bold"><i class="fa-solid fa-scroll me-1 text-muted" aria-hidden="true"></i>${esc(q.name || 'Quest')}</div>
    ${q.description ? `<div class="small text-muted">${esc(q.description)}</div>` : ''}
    ${q.notes ? `<div class="small fst-italic mt-1">${esc(q.notes)}</div>` : ''}
    ${(objectives.length || rewards || dueDate || npcNames.length || locNames.length)
      ? `<div class="d-flex flex-wrap align-items-center gap-1 mt-2">
          ${objectives.length ? `<span class="badge ${doneCount === objectives.length ? 'bg-success' : 'bg-secondary'}">${doneCount}/${objectives.length} objectives</span>` : ''}
          ${rewards ? `<span class="badge badge-gold" title="Rewards"><i class="fa-solid fa-coins me-1" aria-hidden="true"></i>${esc(rewards)}</span>` : ''}
          ${dueDate ? `<span class="badge ${overdue ? 'bg-danger' : 'bg-secondary'}">${overdue ? 'Overdue' : 'Due'} ${esc(dueDate)}</span>` : ''}
        </div>` : ''}
    ${npcNames.length ? `<div class="small text-muted mt-1"><i class="fa-solid fa-user me-1" aria-hidden="true"></i>${esc(npcNames.join(', '))}</div>` : ''}
    ${locNames.length ? `<div class="small text-muted mt-1"><i class="fa-solid fa-location-dot me-1" aria-hidden="true"></i>${esc(locNames.join(', '))}</div>` : ''}
    <div class="d-flex flex-wrap align-items-center gap-1 mt-2">
      <select class="form-select form-select-sm" style="max-width:160px" aria-label="Quest status" onchange="updateSharedQuestStatus(${q.id}, this.value)">${options}</select>
      <button class="btn btn-sm btn-outline-primary" onclick="showSharedQuestModal(${q.id})" aria-label="Edit shared quest ${esc(q.name || '')}" title="Edit quest"><i class="fa-solid fa-pen" aria-hidden="true"></i></button>
      <button class="btn btn-sm btn-outline-danger" onclick="deleteSharedQuest(${q.id})" aria-label="Delete shared quest ${esc(q.name || '')}" title="Delete quest"><i class="fa-solid fa-trash" aria-hidden="true"></i></button>
    </div>
  </li>`;
}

function sharedQuestMatchesQuery(q: any, query: string): boolean {
  if (!query) return true;
  const hay = [q.name, q.description, q.notes, q.rewards, ...linkedNpcNames(q), ...linkedLocationNames(q)]
    .map((v) => String(v || '').toLowerCase())
    .join(' ');
  return hay.includes(query);
}

function renderSharedQuestBoardBody(cid: number | null, shared: any[], query: string): string {
  const q = query.trim().toLowerCase();
  if (!cid) return '<p class="text-muted small mb-0">Select a campaign to use the shared quest board.</p>';
  const visible = q ? shared.filter((quest) => sharedQuestMatchesQuery(quest, q)) : shared;
  if (!shared.length) return '<div class="border rounded p-3 text-center text-muted small">No shared quests yet. Add one to rally the party.</div>';
  if (!visible.length) return '<div class="border rounded p-3 text-center text-muted small">No shared quests match your search.</div>';
  return SHARED_QUEST_STATUSES.map((status) => {
    const items = visible.filter((quest) => {
      const s = String(quest.status || 'open');
      const known = SHARED_QUEST_STATUSES.some((x) => x.value === s);
      return (known ? s : 'open') === status.value;
    });
    return `<div class="mb-3 campaign-quest-group">
      <div class="d-flex align-items-center gap-2 mb-1">
        <h6 class="text-gold mb-0">${status.label}</h6>
        <span class="badge bg-secondary">${items.length}</span>
      </div>
      ${items.length
        ? `<ul class="list-unstyled mb-0">${items.map(sharedQuestItem).join('')}</ul>`
        : '<p class="small text-muted mb-0">No quests in this status.</p>'}
    </div>`;
  }).join('');
}

function renderSharedQuestBoard(cid: number | null, shared: any[]): string {
  return `<section class="campaign-quest-board mb-4" data-testid="campaign-quest-board">
    <div class="d-flex justify-content-between align-items-center flex-wrap gap-2 mb-2">
      <div>
        <h6 class="text-gold mb-0"><i class="fa-solid fa-list-check me-1" aria-hidden="true"></i>Campaign Quest Board</h6>
        <p class="small text-muted mb-0">Shared quests visible to the whole party.</p>
      </div>
      <div class="d-flex align-items-center gap-2 flex-wrap">
        <input id="campaignQuestFilter" data-testid="campaign-quest-filter" class="form-control form-control-sm" style="max-width:220px" placeholder="Search quests..." aria-label="Filter shared quests">
        ${cid ? `<button class="btn btn-sm btn-gold" data-testid="campaign-quest-add" onclick="showSharedQuestModal()"><i class="fa-solid fa-plus me-1" aria-hidden="true"></i>New Shared Quest</button>` : ''}
      </div>
    </div>
    <div id="campaignQuestBoardBody">${renderSharedQuestBoardBody(cid, shared, '')}</div>
  </section>`;
}

export async function renderPartyQuests(): Promise<void> {
  const content = document.getElementById('partyContent');
  if (!content) return;
  const cid = await activeCampaignId();
  let shared: any[] = [];
  if (cid) {
    const [questsRes, npcsRes, locsRes] = await Promise.all([
      api('GET', `/api/campaigns/${cid}/quests`).catch(() => []),
      api('GET', `/api/campaigns/${cid}/npcs`).catch(() => []),
      api('GET', '/api/locations').catch(() => []),
    ]);
    shared = Array.isArray(questsRes) ? questsRes : [];
    campaignNpcCache = Array.isArray(npcsRes) ? npcsRes : [];
    worldLocationsCache = Array.isArray(locsRes) ? locsRes : [];
  }
  sharedQuestCache = shared;
  const rows = await fetchForMembers('quests');
  const all: any[] = [];
  rows.forEach((r) => r.items.forEach((q) => all.push({ ...q, charName: r.member.name })));
  const byStatus = new Map<string, any[]>();
  all.forEach((q) => {
    const k = q.status || 'active';
    if (!byStatus.has(k)) byStatus.set(k, []);
    byStatus.get(k)!.push(q);
  });
  const order = ['active', 'complete', 'failed'];
  const characterQuestDetail = (q: any) =>
    (q.description ? `<div class="small text-muted">${esc(String(q.description).slice(0, 160))}</div>` : '') +
    (q.notes ? `<div class="small fst-italic mt-1">${esc(String(q.notes).slice(0, 120))}</div>` : '');
  const charQuestsHtml = all.length
    ? order
        .filter((s) => byStatus.has(s))
        .map((s) => `<h6 class="text-gold mt-2">${esc(s === 'complete' ? 'Complete' : s.charAt(0).toUpperCase() + s.slice(1))}</h6><ul class="list-unstyled">${byStatus
            .get(s)!
            .map((q) => `<li class="mb-1"><i class="fa-solid fa-scroll me-1 text-muted"></i><strong>${esc(q.title || q.name || 'Quest')}</strong> <span class="badge bg-secondary">${esc(q.charName)}</span>${characterQuestDetail(q)}</li>`)
            .join('')}</ul>`)
        .join('') +
      (Array.from(byStatus.keys()).some((k) => !order.includes(k))
        ? `<h6 class="text-gold mt-2">Other</h6><ul class="list-unstyled">${Array.from(byStatus.entries())
            .filter(([k]) => !order.includes(k))
            .flatMap(([, qs]) => qs.map((q) => `<li class="mb-1"><i class="fa-solid fa-scroll me-1 text-muted"></i><strong>${esc(q.title || q.name || 'Quest')}</strong> (${esc(q.status || '')}) <span class="badge bg-secondary">${esc(q.charName)}</span>${characterQuestDetail(q)}</li>`))
            .join('')}</ul>`
        : '')
    : '<p class="text-muted">No character quests yet.</p>';
  content.innerHTML =
    `<h5 class="mb-2">Campaign Quests</h5>` +
    renderSharedQuestBoard(cid, shared) +
    `<section class="campaign-character-quests"><h6 class="text-gold mt-3"><i class="fa-solid fa-users me-1" aria-hidden="true"></i>Character Quests</h6>${charQuestsHtml}</section>`;
  const filterInput = document.getElementById('campaignQuestFilter') as HTMLInputElement | null;
  if (filterInput) filterInput.addEventListener('input', () => {
    const body = document.getElementById('campaignQuestBoardBody');
    if (body) body.innerHTML = renderSharedQuestBoardBody(cid, shared, filterInput.value);
  });
}

function linkSelectOptions(items: Array<{ id: number; label: string }>, selectedIds: number[]): string {
  const selected = new Set(selectedIds);
  const seen = new Set<number>();
  const options: string[] = [];
  for (const item of items) {
    if (!Number.isFinite(item.id) || seen.has(item.id)) continue;
    seen.add(item.id);
    options.push(`<option value="${item.id}" ${selected.has(item.id) ? 'selected' : ''}>${esc(item.label)}</option>`);
  }
  for (const id of selectedIds) {
    if (seen.has(id)) continue;
    seen.add(id);
    options.push(`<option value="${id}" selected>#${id}</option>`);
  }
  return options.join('');
}

function selectedNumericValues(select: HTMLSelectElement | null): number[] {
  if (!select) return [];
  return Array.from(select.options)
    .filter((o) => o.selected)
    .map((o) => Number(o.value))
    .filter((n) => Number.isFinite(n) && n > 0);
}

function syncSharedQuestObjectivesFromDom(): void {
  const rows = document.querySelectorAll('#sharedQuestObjectivesList .shared-quest-objective-row');
  if (!rows.length) return;
  const next: Array<{ text: string; done: boolean }> = [];
  rows.forEach((row) => {
    const textEl = row.querySelector('input[type="text"]') as HTMLInputElement | null;
    const checkEl = row.querySelector('input[type="checkbox"]') as HTMLInputElement | null;
    next.push({ text: textEl?.value ?? '', done: !!checkEl?.checked });
  });
  sharedQuestObjectivesDraft = next;
}

function renderSharedQuestObjectives(): void {
  const list = document.getElementById('sharedQuestObjectivesList');
  if (!list) return;
  if (!sharedQuestObjectivesDraft.length) {
    list.innerHTML = '<p class="small text-muted mb-0">No objectives yet.</p>';
    return;
  }
  list.innerHTML = sharedQuestObjectivesDraft.map((o, i) => `
    <div class="d-flex align-items-center gap-2 mb-1 shared-quest-objective-row" data-objective-index="${i}">
      <input type="checkbox" class="form-check-input mt-0" ${o.done ? 'checked' : ''} onchange="setSharedQuestObjectiveDone(${i}, this.checked)" aria-label="Objective ${i + 1} done">
      <input type="text" class="form-control form-control-sm" value="${esc(o.text)}" oninput="setSharedQuestObjectiveText(${i}, this.value)" aria-label="Objective ${i + 1} text">
      <button class="btn btn-sm btn-outline-danger" type="button" onclick="removeSharedQuestObjective(${i})" aria-label="Remove objective ${i + 1}" title="Remove objective"><i class="fa-solid fa-xmark" aria-hidden="true"></i></button>
    </div>`).join('');
}

export function addSharedQuestObjective(): void {
  syncSharedQuestObjectivesFromDom();
  const input = document.getElementById('sharedQuestNewObjective') as HTMLInputElement | null;
  const text = (input?.value || '').trim();
  if (!text) return;
  sharedQuestObjectivesDraft.push({ text, done: false });
  if (input) input.value = '';
  renderSharedQuestObjectives();
}

export function removeSharedQuestObjective(index: number): void {
  syncSharedQuestObjectivesFromDom();
  if (index >= 0 && index < sharedQuestObjectivesDraft.length) {
    sharedQuestObjectivesDraft.splice(index, 1);
  }
  renderSharedQuestObjectives();
}

export function setSharedQuestObjectiveDone(index: number, done: boolean): void {
  syncSharedQuestObjectivesFromDom();
  if (sharedQuestObjectivesDraft[index]) sharedQuestObjectivesDraft[index].done = !!done;
}

export function setSharedQuestObjectiveText(index: number, text: string): void {
  syncSharedQuestObjectivesFromDom();
  if (sharedQuestObjectivesDraft[index]) sharedQuestObjectivesDraft[index].text = text;
}

export function showSharedQuestModal(id?: number): void {
  const existing = id != null ? sharedQuestCache.find((q: any) => Number(q.id) === Number(id)) : null;
  const status = String(existing?.status || 'open');
  sharedQuestObjectivesDraft = parseObjectives(existing?.objectives).map((o) => ({ ...o }));
  const linkedNpcIds = parseIdList(existing?.linked_npc_ids);
  const linkedLocationIds = parseIdList(existing?.linked_location_ids);
  const npcItems = campaignNpcCache.map((n: any) => ({
    id: Number(n?.npc_id != null ? n.npc_id : n?.id),
    label: String(n?.npc_name || n?.name || 'Unnamed'),
  }));
  const locationItems = worldLocationsCache.map((l: any) => ({
    id: Number(l?.id),
    label: String(l?.name || 'Unnamed'),
  }));
  showModal(id != null ? 'Edit Shared Quest' : 'New Shared Quest', `
    <div class="mb-3"><label class="form-label" for="sharedQuestName">Name</label>
      <input id="sharedQuestName" class="form-control" value="${esc(existing?.name || '')}"></div>
    <div class="mb-3"><label class="form-label" for="sharedQuestDescription">Description</label>
      <textarea id="sharedQuestDescription" class="form-control" rows="2">${esc(existing?.description || '')}</textarea></div>
    <div class="mb-3"><label class="form-label" for="sharedQuestStatus">Status</label>
      <select id="sharedQuestStatus" class="form-select">${SHARED_QUEST_STATUSES.map((s) =>
        `<option value="${s.value}" ${s.value === status ? 'selected' : ''}>${s.label}</option>`).join('')}</select></div>
    <div class="mb-3"><label class="form-label" for="sharedQuestNotes">Notes</label>
      <textarea id="sharedQuestNotes" class="form-control" rows="2">${esc(existing?.notes || '')}</textarea></div>
    <div class="mb-3"><label class="form-label" for="sharedQuestRewards">Rewards</label>
      <textarea id="sharedQuestRewards" class="form-control" rows="2">${esc(existing?.rewards || '')}</textarea></div>
    <div class="mb-3"><label class="form-label" for="sharedQuestDueDate">Due date</label>
      <input id="sharedQuestDueDate" type="date" class="form-control" value="${esc(existing?.due_date || '')}"></div>
    <div class="mb-3"><label class="form-label">Objectives</label>
      <div id="sharedQuestObjectivesList" class="mb-2"></div>
      <div class="input-group input-group-sm">
        <input id="sharedQuestNewObjective" class="form-control" placeholder="Add an objective..." aria-label="New objective">
        <button class="btn btn-outline-gold" type="button" id="sharedQuestObjectiveAdd" onclick="addSharedQuestObjective()" aria-label="Add objective"><i class="fa-solid fa-plus" aria-hidden="true"></i></button>
      </div>
    </div>
    <div class="mb-3"><label class="form-label" for="sharedQuestNpcLinks">Linked NPCs</label>
      <select id="sharedQuestNpcLinks" class="form-select" multiple size="4">${linkSelectOptions(npcItems, linkedNpcIds)}</select></div>
    <div class="mb-3"><label class="form-label" for="sharedQuestLocationLinks">Linked Locations</label>
      <select id="sharedQuestLocationLinks" class="form-select" multiple size="4">${linkSelectOptions(locationItems, linkedLocationIds)}</select></div>
    <button class="btn btn-gold w-100" data-testid="shared-quest-save" onclick="saveSharedQuest(${id ?? ''})"><i class="fa-solid fa-floppy-disk me-1" aria-hidden="true"></i>${id != null ? 'Save' : 'Add Quest'}</button>
  `);
  renderSharedQuestObjectives();
}

export async function saveSharedQuest(id?: number): Promise<void> {
  const name = ((document.getElementById('sharedQuestName') as HTMLInputElement | null)?.value || '').trim();
  if (!name) { toast('Quest name is required', true); return; }
  const description = (document.getElementById('sharedQuestDescription') as HTMLTextAreaElement | null)?.value || '';
  const status = (document.getElementById('sharedQuestStatus') as HTMLSelectElement | null)?.value || 'open';
  const notes = (document.getElementById('sharedQuestNotes') as HTMLTextAreaElement | null)?.value || '';
  const rewards = (document.getElementById('sharedQuestRewards') as HTMLTextAreaElement | null)?.value || '';
  const dueDate = (document.getElementById('sharedQuestDueDate') as HTMLInputElement | null)?.value || '';
  syncSharedQuestObjectivesFromDom();
  const objectives = sharedQuestObjectivesDraft
    .map((o) => ({ text: String(o.text || '').trim(), done: !!o.done }))
    .filter((o) => o.text !== '');
  const npcIds = selectedNumericValues(document.getElementById('sharedQuestNpcLinks') as HTMLSelectElement | null);
  const locationIds = selectedNumericValues(document.getElementById('sharedQuestLocationLinks') as HTMLSelectElement | null);
  const payload = {
    name, description, status, notes,
    objectives: JSON.stringify(objectives),
    rewards,
    due_date: dueDate,
    linked_npc_ids: JSON.stringify(npcIds),
    linked_location_ids: JSON.stringify(locationIds),
  };
  try {
    if (id != null) {
      await api('PUT', `/api/campaign-quests/${id}`, payload);
    } else {
      const cid = await activeCampaignId();
      if (!cid) { toast('Select a campaign first', true); return; }
      await api('POST', `/api/campaigns/${cid}/quests`, payload);
    }
    hideModal();
    toast(id != null ? 'Quest updated' : 'Quest added');
    await renderPartyQuests();
  } catch (e: any) { toast(e?.message || 'Failed to save quest', true); }
}

export async function updateSharedQuestStatus(id: number, status: string): Promise<void> {
  try {
    await api('PUT', `/api/campaign-quests/${id}`, { status });
    toast('Quest updated');
    await renderPartyQuests();
  } catch (e: any) { toast(e?.message || 'Failed to update quest', true); }
}

export async function deleteSharedQuest(id: number): Promise<void> {
  if (!(await confirmDialog('Delete this shared quest?', { confirmLabel: 'Delete' }))) return;
  try {
    await api('DELETE', `/api/campaign-quests/${id}`);
    toast('Quest deleted');
    await renderPartyQuests();
  } catch (e: any) { toast(e?.message || 'Failed to delete quest', true); }
}

// ─── Graph / Analytics ───

export async function renderPartyGraph(): Promise<void> {
  const content = document.getElementById('partyContent');
  if (!content) return;
  const members = await campaignMembers();
  const npcRows = await fetchForMembers('npcs');
  const locRows = await fetchForMembers('locations');
  const nodes: any[] = [];
  const links: any[] = [];
  const nodeId = new Set<string>();
  const addNode = (id: string, label: string, group: string) => {
    if (!nodeId.has(id)) { nodeId.add(id); nodes.push({ id, label, group }); }
  };
  members.forEach((m) => addNode('c' + m.id, m.name || 'Char', 'char'));
  npcRows.forEach((r) => {
    r.items.forEach((n: any) => {
      const id = 'n' + (n.npc_id || n.id);
      addNode(id, n.npc_name || n.name || 'NPC', 'npc');
      links.push({ source: 'c' + r.member.id, target: id });
    });
  });
  locRows.forEach((r) => {
    r.items.forEach((l: any) => {
      const id = 'l' + (l.location_id || l.id);
      addNode(id, l.location_name || l.name || 'Loc', 'loc');
      links.push({ source: 'c' + r.member.id, target: id });
    });
  });
  content.innerHTML = `<h5>Campaign Graph</h5><div id="partyGraphSvg"></div>`;
  if (!nodes.length) { content.innerHTML += '<p class="text-muted">Nothing to graph yet.</p>'; return; }
  let d3: any;
  try {
    d3 = await import('d3');
  } catch (e) {
    console.warn('d3 load failed', e);
    content.innerHTML = `<h5>Campaign Graph</h5><div class="alert alert-warning" role="alert">Could not load the graph library. Please try again.</div>`;
    return;
  }
  // The user may have switched tabs while the graph library was loading.
  if (!document.getElementById('partyGraphSvg')) return;
  const width = Math.min(900, (document.getElementById('partyContent')?.clientWidth || 800) - 20);
  const height = 420;
  const svg = d3.select('#partyGraphSvg').append('svg').attr('width', width).attr('height', height);
  const color: Record<string, string> = { char: '#c9a227', npc: '#3b82f6', loc: '#22c55e' };
  const sim = d3.forceSimulation(nodes as any)
    .force('link', d3.forceLink(links as any).id((d: any) => d.id).distance(70))
    .force('charge', d3.forceManyBody().strength(-220))
    .force('center', d3.forceCenter(width / 2, height / 2));
  const link = svg.append('g').selectAll('line').data(links).join('line').attr('stroke', '#555').attr('stroke-opacity', 0.5);
  const node = svg.append('g').selectAll('circle').data(nodes).join('circle')
    .attr('r', 8).attr('fill', (d: any) => color[d.group] || '#888').attr('stroke', '#fff').attr('stroke-width', 1);
  node.append('title').text((d: any) => d.label);
  const label = svg.append('g').selectAll('text').data(nodes).join('text')
    .attr('x', 10).attr('y', 3).attr('font-size', 10).text((d: any) => d.label);
  sim.on('tick', () => {
    link.attr('x1', (d: any) => d.source.x).attr('y1', (d: any) => d.source.y).attr('x2', (d: any) => d.target.x).attr('y2', (d: any) => d.target.y);
    node.attr('cx', (d: any) => d.x).attr('cy', (d: any) => d.y);
    label.attr('x', (d: any) => d.x + 10).attr('y', (d: any) => d.y + 3);
  });
  (node as any).call(d3.drag().on('start', (ev: any, d: any) => { if (!ev.active) sim.alphaTarget(0.3).restart(); d.fx = d.x; d.fy = d.y; })
    .on('drag', (ev: any, d: any) => { d.fx = ev.x; d.fy = ev.y; })
    .on('end', (ev: any, d: any) => { if (!ev.active) sim.alphaTarget(0); d.fx = null; d.fy = null; }) as any);
}

export async function renderPartyAnalytics(): Promise<void> {
  const content = document.getElementById('partyContent');
  if (!content) return;
  const sharedPromise = (async () => {
    const cid = await activeCampaignId();
    if (!cid) return [];
    try {
      const data: any = await api('GET', `/api/campaigns/${cid}/quests`);
      return Array.isArray(data) ? data : [];
    } catch { return []; }
  })();
  const [members, sessions, quests, npcs, locs, sharedQuests] = await Promise.all([
    campaignMembers(),
    fetchForMembers('sessions'),
    fetchForMembers('quests'),
    fetchForMembers('npcs'),
    fetchForMembers('locations'),
    sharedPromise,
  ]);
  const sessionCount = sessions.reduce((a, r) => a + r.items.length, 0);
  const totalXp = sessions.reduce((a, r) => a + r.items.reduce((s: number, x: any) => s + (Number(x.xp_earned) || 0), 0), 0);
  const totalGold = sessions.reduce((a, r) => a + r.items.reduce((s: number, x: any) => s + (Number(x.gold_earned) || 0), 0), 0);
  const questCount = quests.reduce((a, r) => a + r.items.length, 0);
  const questCompleted = quests.reduce((a, r) => a + r.items.filter((q: any) => q.status === 'complete' || q.status === 'completed').length, 0);
  const sharedCount = sharedQuests.length;
  const sharedDone = sharedQuests.filter((q: any) => q.status === 'done').length;
  const npcCount = npcs.reduce((a, r) => a + r.items.length, 0);
  const locCount = locs.reduce((a, r) => a + r.items.length, 0);
  const avgLevel = members.length ? Math.round((members.reduce((a, m) => a + (Number(m.level) || 0), 0) / members.length) * 10) / 10 : 0;
  content.innerHTML =
    `<h5>Campaign Analytics</h5>` +
    `<div class="row g-3 mt-1">
      <div class="col-6 col-md-4"><div class="border rounded p-3 text-center"><div class="fs-3 fw-bold text-gold">${members.length}</div><div class="small text-muted">Characters</div></div></div>
      <div class="col-6 col-md-4"><div class="border rounded p-3 text-center"><div class="fs-3 fw-bold text-gold">${sessionCount}</div><div class="small text-muted">Sessions</div></div></div>
      <div class="col-6 col-md-4"><div class="border rounded p-3 text-center"><div class="fs-3 fw-bold text-gold">${totalXp}</div><div class="small text-muted">XP Earned</div></div></div>
      <div class="col-6 col-md-4"><div class="border rounded p-3 text-center"><div class="fs-3 fw-bold text-gold">${sharedDone}/${sharedCount}</div><div class="small text-muted">Shared Quests (${sharedDone} done)</div></div></div>
      <div class="col-6 col-md-4"><div class="border rounded p-3 text-center"><div class="fs-3 fw-bold text-gold">${questCount}</div><div class="small text-muted">Character Quests (${questCompleted} complete)</div></div></div>
      <div class="col-6 col-md-4"><div class="border rounded p-3 text-center"><div class="fs-3 fw-bold text-gold">${totalGold}</div><div class="small text-muted">Gold Earned</div></div></div>
      <div class="col-6 col-md-4"><div class="border rounded p-3 text-center"><div class="fs-3 fw-bold text-gold">${npcCount}</div><div class="small text-muted">NPCs</div></div></div>
      <div class="col-6 col-md-4"><div class="border rounded p-3 text-center"><div class="fs-3 fw-bold text-gold">${locCount}</div><div class="small text-muted">Locations</div></div></div>
      <div class="col-6 col-md-4"><div class="border rounded p-3 text-center"><div class="fs-3 fw-bold text-gold">${avgLevel}</div><div class="small text-muted">Avg level</div></div></div>
    </div>`;
}

expose('partySubTab', partySubTab);
expose('renderPartySubTabBar', renderPartySubTabBar);
expose('renderPartyHub', renderPartyHub);
expose('hubQuickAddQuest', hubQuickAddQuest);
expose('hubUpdateQuestStatus', hubUpdateQuestStatus);
expose('showHubQuestModal', showHubQuestModal);
expose('saveHubQuest', saveHubQuest);
expose('hubDeleteQuest', hubDeleteQuest);
expose('hubQuickAddNote', hubQuickAddNote);
expose('hubSetNoteStatus', hubSetNoteStatus);
expose('hubUpdateNoteVisibility', hubUpdateNoteVisibility);
expose('showHubNoteModal', showHubNoteModal);
expose('saveHubNote', saveHubNote);
expose('hubDeleteNote', hubDeleteNote);
expose('hubQuickAddTodo', hubQuickAddTodo);
expose('hubToggleTodo', hubToggleTodo);
expose('hubDeleteTodo', hubDeleteTodo);
expose('renderPartyLocations', renderPartyLocations);
expose('uploadCampaignMap', uploadCampaignMap);
expose('showCampaignLocationModal', showCampaignLocationModal);
expose('saveCampaignLocation', saveCampaignLocation);
expose('deleteCampaignLocation', deleteCampaignLocation);
expose('setCampaignLocationCurrent', setCampaignLocationCurrent);
expose('renderPartyNPCs', renderPartyNPCs);
expose('showCampaignNpcCreateModal', showCampaignNpcCreateModal);
expose('saveCampaignNpcCreate', saveCampaignNpcCreate);
expose('showCampaignNpcLinkModal', showCampaignNpcLinkModal);
expose('saveCampaignNpcLink', saveCampaignNpcLink);
expose('showCampaignNpcEditModal', showCampaignNpcEditModal);
expose('saveCampaignNpcEdit', saveCampaignNpcEdit);
expose('unlinkCampaignNpc', unlinkCampaignNpc);
expose('showCampaignMapModal', showCampaignMapModal);
expose('chooseCampaignMapImage', chooseCampaignMapImage);
expose('saveCampaignMap', saveCampaignMap);
expose('activateCampaignMap', activateCampaignMap);
expose('deleteCampaignMap', deleteCampaignMap);
expose('openCampaignMapManager', openCampaignMapManager);
expose('campaignMapManagerCanvasClick', campaignMapManagerCanvasClick);
expose('addCampaignMapPin', addCampaignMapPin);
expose('deleteCampaignMapPin', deleteCampaignMapPin);
expose('saveCampaignMapFog', saveCampaignMapFog);
expose('renderPartySessions', renderPartySessions);
expose('renderPartyQuests', renderPartyQuests);
expose('showSharedQuestModal', showSharedQuestModal);
expose('saveSharedQuest', saveSharedQuest);
expose('addSharedQuestObjective', addSharedQuestObjective);
expose('removeSharedQuestObjective', removeSharedQuestObjective);
expose('setSharedQuestObjectiveDone', setSharedQuestObjectiveDone);
expose('setSharedQuestObjectiveText', setSharedQuestObjectiveText);
expose('updateSharedQuestStatus', updateSharedQuestStatus);
expose('deleteSharedQuest', deleteSharedQuest);
expose('renderPartyGraph', renderPartyGraph);
expose('renderPartyAnalytics', renderPartyAnalytics);
