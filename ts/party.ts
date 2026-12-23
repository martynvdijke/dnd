import { showView } from './navigation';
import { esc, attrEscape, showModal, hideModal, toast , confirmDialog} from './lib/dom';
import { api } from './lib/api';
import { currentUser, currentChar, currentCampaign } from './lib/state';
import { expose } from './lib/expose';

// ─── Party View & Campaign Management ───

// DM notes cache, keyed by character id, populated while rendering so notes can
// be passed to the notes modal without fragile inline-string escaping.
interface RosterCandidate { id: number; name: string; race: string; class: string; level: number; portrait_url?: string | null; owned: boolean; in_roster?: boolean; owner_username?: string; }
interface PartyGroup { id?: number; name?: string; party_name?: string; owner_name?: string; members: PartyMember[] }
interface PartyMember { id: number; name: string; race: string; class: string; level: number; hp_current: number; hp_max: number; ac: number; status: string; character_type?: string; user_id: number; owner_name?: string; portrait_url?: string | null; race_color?: string; dm_notes?: string }
interface FactionInfo { id: number; name: string; type?: string }
interface CampaignInfo { id: number; name: string; party_name?: string; description?: string; dm_notes?: string; user_id?: number; my_role?: string }

const dmNotesCache: Record<number, string> = {};
const dmNotesNames: Record<number, string> = {};

const PARTY_SKILLS = ['Athletics', 'Acrobatics', 'Sleight of Hand', 'Stealth', 'Arcana', 'History', 'Investigation', 'Nature', 'Religion', 'Animal Handling', 'Insight', 'Medicine', 'Perception', 'Survival', 'Deception', 'Intimidation', 'Performance', 'Persuasion'];
const PARTY_SAVES = ['str', 'dex', 'con', 'int', 'wis', 'cha'];

/** Passive score: 10 + ability modifier + proficiency bonus when proficient. */
export function partyPassive(ch: any, skill: string, ability: string): number {
  if (!ch) return 10;
  const mod = Number(ch[ability + '_mod']) || 0;
  const profs: any[] = Array.isArray(ch.proficiencies) ? ch.proficiencies : [];
  const proficient = profs.some((p: any) => String(p.name || '').toLowerCase() === skill.toLowerCase() && (p.type === 'skill' || !p.type));
  return 10 + mod + (proficient ? (Number(ch.proficiency_bonus) || 0) : 0);
}

function partyPassivesHtml(m: PartyMember, ch: any): string {
  const pp = partyPassive(ch, 'Perception', 'wis');
  const pi = partyPassive(ch, 'Insight', 'wis');
  const inv = partyPassive(ch, 'Investigation', 'int');
  return `<div class="d-flex gap-2 mt-1 small" data-testid="party-member-passives" title="Passive Perception · Passive Insight · Passive Investigation">
    <span><i class="fa-solid fa-eye" aria-hidden="true"></i> ${pp}</span>
    <span><i class="fa-solid fa-lightbulb" aria-hidden="true"></i> ${pi}</span>
    <span><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i> ${inv}</span>
  </div>`;
}

function partyGroupRollControls(campaignId: number): string {
  const skillOpts = PARTY_SKILLS.map((n) => `<option value="skill:${n}">${n}</option>`).join('');
  const saveOpts = PARTY_SAVES.map((a) => `<option value="save:${a}">${a.toUpperCase()} save</option>`).join('');
  return `<select class="form-select form-select-sm" id="partyGroupRoll-${campaignId}" data-testid="party-group-roll-select" style="max-width:190px" aria-label="Group roll">
      ${skillOpts}${saveOpts}
    </select>
    <button class="btn btn-sm btn-outline-primary" data-testid="party-group-roll-btn" onclick="partyGroupRoll(${campaignId})"><i class="fa-solid fa-dice-d20 me-1"></i>Group Roll</button>
    <button class="btn btn-sm btn-outline-secondary" data-testid="party-short-rest-btn" onclick="partyRest(${campaignId},'short')"><i class="fa-solid fa-campground me-1"></i>Short Rest</button>
    <button class="btn btn-sm btn-outline-secondary" data-testid="party-long-rest-btn" onclick="partyRest(${campaignId},'long')"><i class="fa-solid fa-moon me-1"></i>Long Rest</button>`;
}

expose('showParty', async function () {
  showView('party');
  const el = document.getElementById('partyContent')!;
  el.innerHTML = '<div class="ornament mb-3">✧ Assembling the party... ✧</div>';
  try {
    const [groups, campaigns, allChars] = await Promise.all([
      api('GET', '/api/party'),
      api('GET', '/api/campaigns'),
      api<any[]>('GET', '/api/characters').catch(() => []),
    ]);
    const charDetail: Record<number, any> = {};
    (Array.isArray(allChars) ? allChars : []).forEach((c: any) => { charDetail[c.id] = c; });

    const getCampaign = (campaignId: number) => campaigns.find((c: CampaignInfo) => c.id === campaignId);
    const isOwner = (campaignId: number) => { const c = getCampaign(campaignId); return c && c.user_id === currentUser?.id; };
    const isDm = (campaignId: number) => { const c = getCampaign(campaignId); return c && (c.my_role === 'dm' || c.user_id === currentUser?.id); };

    let html = `<div class="page-header mb-3">
      <div><h1 class="page-header-title"><i class="fa-solid fa-flag me-2" aria-hidden="true"></i>Party View</h1></div>
      <div class="page-header-actions">
        <button class="btn btn-gold btn-sm" onclick="showCreateCampaign()"><i class="fa-solid fa-plus me-1"></i>New Campaign</button>
        ${currentUser?.role === 'dm' || currentUser?.role === 'admin' ? `<button class="btn btn-outline-primary btn-sm" onclick="showCreateParty()"><i class="fa-solid fa-flag me-1"></i>New Party</button>` : ''}
      </div>
    </div>`;

    // DM/Admin: Party management section
    if (currentUser?.role === 'dm' || currentUser?.role === 'admin') {
      try {
        const parties = await api('GET', '/api/parties');
        if (parties.length) {
          html += `<h5 class="mb-2"><i class="fa-solid fa-flag me-1"></i>Parties</h5>`;
          for (const p of parties) {
            const factions = await api('GET', `/api/parties/${p.id}/factions`).catch(() => []);
            const uploads = await api('GET', `/api/parties/${p.id}/uploads`).catch(() => []);
            const fileCount = uploads.length;
            html += `<div class="card mb-3">
              <div class="card-header d-flex justify-content-between align-items-center py-2">
                <span><strong>${esc(p.name)}</strong> ${p.description ? `<span class="text-muted small ms-2">${esc(p.description)}</span>` : ''}</span>
                <div class="d-flex gap-1">
                  <span class="badge badge-gold">${factions.length} factions</span>
                  ${fileCount ? `<span class="badge bg-info">${fileCount} files</span>` : ''}
                  <button class="btn btn-sm btn-outline-primary js-rename-party" data-id="${p.id}" data-name="${attrEscape(p.name)}" data-desc="${attrEscape(p.description || '')}"><i class="fa-solid fa-pen"></i></button>
                  <button class="btn btn-sm btn-outline-danger" onclick="deleteParty(${p.id})"><i class="fa-solid fa-trash"></i></button>
                </div>
              </div>
              ${factions.length ? `<div class="card-body py-2">
                <div class="small"><strong>Factions:</strong></div>
                <div class="d-flex flex-wrap gap-1 mt-1">${factions.map((f: FactionInfo) =>
                  `<span class="badge bg-light text-dark border">${esc(f.name)}${f.type ? ` <span class="text-muted">(${esc(f.type)})</span>` : ''}</span>`
                ).join('')}</div>
              </div>` : ''}
              ${uploads.length ? `<div class="card-footer py-1">
                <div class="small text-muted">${fileCount} file(s) uploaded</div>
              </div>` : ''}
            </div>`;
          }
        }
      } catch {}
    }

    // Campaign-based party groups
    html += groups.map((g: PartyGroup) => {
      const own = g.id ? isOwner(g.id) : false;
      const dm = g.id ? isDm(g.id) : false;
      // Admin can always view/edit DM notes, even for uncategorized characters.
      const canNotes = dm || currentUser?.role === 'admin';
      const canOpen = (userId: number) => userId === currentUser?.id || currentUser?.role === 'admin' || dm;
      const partyLabel = g.party_name ? esc(g.party_name) : esc(g.name || 'Unnamed Campaign');
      const subLabel = g.party_name ? `<span class="small text-muted ms-2">Campaign: ${esc(g.name)}</span>` : '';

      // Party overview summary
      const members = g.members || [];
      const totalHp = members.reduce((s:number, m: PartyMember) => s + (m.hp_current || 0), 0);
      const totalHpMax = members.reduce((s:number, m: PartyMember) => s + (m.hp_max || 0), 0);
      const avgLevel = members.length ? Math.round(members.reduce((s:number, m: PartyMember) => s + (m.level || 0), 0) / members.length) : 0;
      const downed = members.filter((m: PartyMember) => m.status === 'down').length;
      const injured = members.filter((m: PartyMember) => m.status === 'injured').length;
      const summaryChips = members.length ? `
        <div class="d-flex flex-wrap gap-3 small text-muted mt-2 mb-1">
          <span><i class="fa-solid fa-arrow-up me-1" aria-hidden="true"></i>Avg Lv ${avgLevel}</span>
          <span><i class="fa-solid fa-heart-pulse me-1" aria-hidden="true"></i>HP ${totalHp}/${totalHpMax}</span>
          ${injured ? `<span style="color:var(--gold)"><i class="fa-solid fa-bandage me-1" aria-hidden="true"></i>${injured} injured</span>` : ''}
          ${downed ? `<span style="color:var(--danger)"><i class="fa-solid fa-skull me-1" aria-hidden="true"></i>${downed} down</span>` : ''}
        </div>` : '';
      return `<div class="card mb-3">
        <div class="card-header d-flex justify-content-between align-items-center">
          <div>
            <strong>${partyLabel}</strong>
            ${subLabel}
            ${g.owner_name ? `<span class="ms-2 small text-muted">DM: ${esc(g.owner_name)}</span>` : ''}
          </div>
          <div class="d-flex align-items-center gap-2">
            <span class="badge badge-gold">${g.members.length} members</span>
            ${g.id ? `<button class="btn btn-outline-info btn-sm js-campaign-overview" data-id="${g.id}" data-testid="campaign-overview-open-${g.id}" title="Campaign Overview" aria-label="Campaign Overview: ${attrEscape(g.name || g.party_name || 'campaign')}"><i class="fa-solid fa-chart-line" aria-hidden="true"></i></button>` : ''}
            ${g.id && (own || dm) ? `
              <button class="btn btn-outline-gold btn-sm js-campaign-dashboard" data-id="${g.id}" data-name="${attrEscape(g.name)}" title="Dashboard"><i class="fa-solid fa-chart-simple"></i></button>
              <button class="btn btn-outline-primary btn-sm js-manage-campaign" data-id="${g.id}" data-name="${attrEscape(g.name)}" data-party="${attrEscape(g.party_name || '')}" title="Manage"><i class="fa-solid fa-users-gear"></i></button>
              <button class="btn btn-outline-info btn-sm" onclick="shareParty(${g.id})" title="Share Party"><i class="fa-solid fa-share-nodes"></i></button>
            ` : ''}
            ${g.id && own ? `<button class="btn btn-outline-danger btn-sm" onclick="deleteCampaign(${g.id})" title="Delete"><i class="fa-solid fa-trash"></i></button>` : ''}
            ${g.id && (own || dm) && currentUser?.role === 'admin' ? `<button class="btn btn-outline-gold btn-sm" onclick="sendCampaignHighlights(${g.id})" title="Email Highlights"><i class="fa-solid fa-envelope"></i></button>` : ''}
          </div>
        </div>
        <div class="card-body">
          ${summaryChips}
          <div class="row g-3">
            ${g.members.map((m: PartyMember) => {
              const pct = m.hp_max > 0 ? Math.round((m.hp_current / m.hp_max) * 100) : 0;
              const sc = m.status === 'down' ? 'var(--danger)' : m.status === 'injured' ? 'var(--gold)' : 'var(--success)';
              const isLinked = m.character_type === 'linked';
              const clickable = canOpen(m.user_id) && !isLinked;
              if (canNotes) {
                dmNotesCache[m.id] = m.dm_notes || '';
                dmNotesNames[m.id] = m.name;
              }
              return `<div class="col-md-6 col-lg-4">
                <div class="character-card" ${clickable ? `role="button" tabindex="0" onclick="openChar(${m.id})" onkeydown="if(event.target===this&&(event.key==='Enter'||event.key===' ')){event.preventDefault();openChar(${m.id})}"` : ''} style="${clickable ? '' : 'cursor:default;opacity:0.75'}">
                  <div class="d-flex align-items-center gap-2 mb-1">
                    ${m.portrait_url ? `<img src="${esc(m.portrait_url)}" class="character-portrait" style="width:28px;height:28px;object-fit:cover;border-radius:50%" alt="">` : ''}
                    <div class="char-name" style="font-size:0.95rem">${esc(m.name)}</div>
                  </div>
                  <div class="char-detail">
                    ${m.race_color ? `<span class="badge" style="background:${m.race_color};color:#fff">${esc(m.race)}</span>` : esc(m.race)}
                    ${esc(m.class)} · Level ${m.level}
                    ${isLinked ? '<span class="badge bg-secondary ms-1" title="Linked character — view only from party view">linked</span>' : ''}
                  </div>
                  ${m.owner_name && m.owner_name !== currentUser?.username ? `<div class="small text-muted"><i class="fa-solid fa-user me-1"></i>${esc(m.owner_name)}</div>` : ''}
                  <div class="d-flex gap-3 mt-1 small text-muted">
                    <span>AC: ${m.ac}</span><span style="color:${sc}">${esc(m.status)}</span>
                  </div>
                  ${partyPassivesHtml(m, charDetail[m.id])}
                  <div class="hp-bar position-relative mt-2" style="height:12px">
                    <div class="hp-bar-fill" style="width:${pct}%;height:100%"></div>
                    <div class="position-absolute top-0 start-0 end-0 bottom-0 d-flex align-items-center justify-content-center text-white" style="font-size:0.65rem">${m.hp_current}/${m.hp_max}</div>
                  </div>
                  <div class="d-flex gap-1 mt-2">
                    ${isLinked ? `<button class="btn btn-sm btn-outline-primary" onclick="event.stopPropagation();showCharStatsModal(${m.id})"><i class="fa-solid fa-eye me-1"></i>View Stats</button>` : ''}
                    ${canNotes ? `<button class="btn btn-sm btn-outline-secondary" onclick="event.stopPropagation();showCharNotes(${m.id})" title="Private DM notes"><i class="fa-solid fa-note-sticky me-1"></i>DM Notes</button>` : ''}
                  </div>
                </div>
              </div>`;
            }).join('')}
          </div>
        </div>
        ${g.id && (own || dm) ? `
        <div class="card-footer py-2">
          <div class="d-flex gap-2 flex-wrap">
            ${g.id ? partyGroupRollControls(g.id) : ''}
            <button class="btn btn-sm btn-outline-gold" onclick="showPartyInventory(${g.id})"><i class="fa-solid fa-box me-1"></i>Party Inventory</button>
            <button class="btn btn-sm btn-outline-primary" onclick="showSessionPlanner(${g.id})"><i class="fa-solid fa-calendar me-1"></i>Session Planner</button>
            <button class="btn btn-sm btn-outline-gold" onclick="showEncounterDifficulty()"><i class="fa-solid fa-crosshairs me-1"></i>Difficulty</button>
            <button class="btn btn-sm btn-outline-gold" onclick="showTreasureGenerator()"><i class="fa-solid fa-coins me-1"></i>Treasure</button>
            <button class="btn btn-sm btn-outline-primary" onclick="showRaceColors()"><i class="fa-solid fa-palette me-1"></i>Race Colors</button>
            <button class="btn btn-sm btn-outline-secondary" onclick="showCampaignTelegram(${g.id})" data-testid="telegram-campaign-open-${g.id}"><i class="fa-brands fa-telegram me-1"></i>Telegram</button>
          </div>
        </div>
        ` : ''}
      </div>`;
    }).join('') || '<div class="empty-state"><i class="fa-solid fa-flag fa-2x mb-2 d-block text-muted"></i>No characters yet. Create a campaign and add members to build your party!</div>';

    el.innerHTML = html;
    el.querySelectorAll<HTMLButtonElement>('.js-rename-party').forEach(btn => {
      btn.addEventListener('click', () => (window as any).renameParty(Number(btn.dataset.id), btn.dataset.name || '', btn.dataset.desc || ''));
    });
    el.querySelectorAll<HTMLButtonElement>('.js-campaign-dashboard').forEach(btn => {
      btn.addEventListener('click', () => (window as any).showCampaignDashboard(Number(btn.dataset.id), btn.dataset.name || ''));
    });
    el.querySelectorAll<HTMLButtonElement>('.js-campaign-overview').forEach(btn => {
      btn.addEventListener('click', () => {
        const id = Number(btn.dataset.id);
        if (id) (window as any).showCampaignOverview(id);
      });
    });
    el.querySelectorAll<HTMLButtonElement>('.js-manage-campaign').forEach(btn => {
      btn.addEventListener('click', () => (window as any).showManageCampaign(Number(btn.dataset.id), btn.dataset.name || '', btn.dataset.party || ''));
    });
  } catch (e: unknown) {
    el.innerHTML = `<div class="empty-state"><i class="fa-solid fa-circle-exclamation fa-2x mb-2 d-block text-muted"></i><p class="small text-muted">Failed: ${esc(e instanceof Error ? e.message : String(e))}</p></div>`;
  }
});

expose('partyGroupRoll', async function (campaignId: number): Promise<void> {
  const sel = document.getElementById('partyGroupRoll-' + campaignId) as HTMLSelectElement | null;
  const [type, name] = (sel?.value || 'skill:Perception').split(':');
  const groups: PartyGroup[] = await api('GET', '/api/party');
  const group = groups.find((g) => g.id === campaignId);
  const members = (group?.members || []).filter((m) => m.character_type !== 'linked');
  if (!members.length) { toast('No party members to roll for', true); return; }
  const rows: string[] = [];
  for (const m of members) {
    try {
      const r = await api<{ text: string; total?: number }>('POST', '/api/roll/check', { character_id: m.id, type, name, advantage: 'normal' });
      rows.push(`<li class="d-flex justify-content-between"><span>${esc(m.name)}</span><strong>${esc(r.text || String(r.total ?? ''))}</strong></li>`);
    } catch (e) {
      rows.push(`<li class="d-flex justify-content-between"><span>${esc(m.name)}</span><span class="text-danger">${esc(e instanceof Error ? e.message : String(e))}</span></li>`);
    }
  }
  showModal(`Group ${name} ${type === 'save' ? 'save' : 'check'}`, `<ul class="list-unstyled mb-0">${rows.join('')}</ul>`);
});

expose('partyRest', async function (campaignId: number, type: string): Promise<void> {
  const groups: PartyGroup[] = await api('GET', '/api/party');
  const group = groups.find((g) => g.id === campaignId);
  const members = (group?.members || []).filter((m) => m.character_type !== 'linked');
  if (!members.length) { toast('No party members to rest', true); return; }
  let healed = 0;
  for (const m of members) {
    try {
      const r = await api<{ hp_healed?: number }>('POST', `/api/characters/${m.id}/rest`, { rest_type: type, hit_dice_count: type === 'short' ? 1 : 0 });
      healed += r.hp_healed || 0;
    } catch { /* keep resting the others */ }
  }
  toast(`Party ${type} rest complete (+${healed} HP)`);
  (window as any).showParty();
});

// ─── Roster picker (campaign characters) ───
//
// Reusable grouped multi-select for campaign rosters: player-controlled
// characters (owned by the current user) and external characters (owned by
// other campaign members). Loads candidates from the roster candidates
// endpoint; characters already in the roster render pre-selected.

async function loadRosterCandidates(campaignId: number): Promise<RosterCandidate[]> {
  return api('GET', `/api/campaigns/${campaignId}/character-candidates`);
}

function rosterCandidateRow(ch: RosterCandidate): string {
  const inRoster = !!ch.in_roster;
  return `
    <div class="form-check roster-candidate" data-testid="roster-candidate-${ch.id}">
      <input class="form-check-input roster-cb" type="checkbox" id="rosterCb-${ch.id}" data-id="${ch.id}" ${inRoster ? 'checked' : ''} ${inRoster ? 'disabled' : ''}>
      <label class="form-check-label d-flex align-items-center gap-2 flex-wrap" for="rosterCb-${ch.id}">
        ${ch.portrait_url ? `<img src="${esc(ch.portrait_url)}" class="character-portrait" style="width:24px;height:24px;object-fit:cover;border-radius:50%" alt="">` : ''}
        <span><strong>${esc(ch.name)}</strong></span>
        <span class="text-muted small">${esc(ch.race)} ${esc(ch.class)} · Level ${ch.level}</span>
        <span class="badge ${ch.owned ? 'bg-success' : 'bg-secondary'}">${ch.owned ? 'Player-controlled' : 'External'}</span>
        ${!ch.owned ? `<span class="badge bg-info"><i class="fa-solid fa-user me-1"></i>${esc(ch.owner_username)}</span>` : ''}
        ${inRoster ? '<span class="badge badge-gold">In roster</span>' : ''}
      </label>
    </div>`;
}

function rosterPickerHtml(candidates: RosterCandidate[]): string {
  if (!candidates.length) {
    return '<p class="small text-muted mb-2">No characters available yet. Create characters, then add members so their characters can join the roster.</p>';
  }
  const own = candidates.filter((ch: RosterCandidate) => ch.owned);
  const external = candidates.filter((ch: RosterCandidate) => !ch.owned);
  const section = (title: string, emptyNote: string, items: RosterCandidate[]) => `
    <div class="mb-2">
      <div class="small fw-bold text-muted mb-1">${title}</div>
      ${items.length ? items.map(rosterCandidateRow).join('') : `<p class="small text-muted fst-italic">${emptyNote}</p>`}
    </div>`;
  return section('Your Characters (player-controlled)', 'No characters yet.', own) +
         section("Campaign Members' Characters (external)", "No other members' characters yet.", external);
}

function getSelectedRosterIds(): number[] {
  const ids: number[] = [];
  document.querySelectorAll<HTMLInputElement>('input.roster-cb:checked:not(:disabled)').forEach((cb) => {
    const id = parseInt(cb.dataset.id || '0', 10);
    if (id) ids.push(id);
  });
  return ids;
}

expose('showCreateCampaign', function () {
  showModal('Create Campaign', `
    <div class="mb-3"><label class="form-label">Campaign Name</label><input class="form-control" id="newCampaignName"></div>
    <div class="mb-3"><label class="form-label">Party Name</label><input class="form-control" id="newPartyName" placeholder="e.g. The Dawnbringers"></div>
    <div class="mb-3"><label class="form-label">Description</label><textarea class="form-control" id="newCampaignDesc" rows="2"></textarea></div>
    <div class="mb-3"><label class="form-label">DM Notes</label><textarea class="form-control" id="newCampaignDmNotes" rows="2" placeholder="Private notes for the Dungeon Master"></textarea></div>
    <button class="btn btn-primary w-100" onclick="doCreateCampaign()">Create</button>
  `);
});

expose('doCreateCampaign', async function () {
  try {
    const name = (document.getElementById('newCampaignName') as HTMLInputElement).value;
    if (!name) { toast('Name required', true); return; }
    const partyName = (document.getElementById('newPartyName') as HTMLInputElement).value;
    const description = (document.getElementById('newCampaignDesc') as HTMLTextAreaElement).value;
    const dmNotes = (document.getElementById('newCampaignDmNotes') as HTMLTextAreaElement).value;
    const created = await api('POST', '/api/campaigns', { name, party_name: partyName, description, dm_notes: dmNotes });
    // Creating from the empty campaign picker: adopt the new campaign as DM
    // so the roster flow and the following Party View operate on it.
    if (!currentCampaign) {
      (window as any).adoptCampaign?.(created);
    }
    // Step 2: pick characters to attach to the new campaign's roster.
    try {
      const candidates = await loadRosterCandidates(created.id);
      showModal(`Roster: ${esc(created.name)}`, `
        <p class="small text-muted mb-2">Select one or more characters to attach to this campaign. You can change the roster any time from Manage.</p>
        ${rosterPickerHtml(candidates)}
        <button class="btn btn-gold w-100 mt-2" data-testid="roster-picker-confirm" onclick="finishCreateCampaign(${created.id})"><i class="fa-solid fa-check me-1"></i>Done</button>
      `);
    } catch {
      // Roster picker unavailable — the campaign itself was created.
      hideModal();
      toast('Campaign created');
      (window as any).showParty();
    }
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('finishCreateCampaign', async function (campaignId: number) {
  const ids = getSelectedRosterIds();
  try {
    for (const id of ids) {
      await api('POST', `/api/campaigns/${campaignId}/characters`, { character_id: id });
    }
    hideModal();
    toast(ids.length ? `Campaign created with ${ids.length} character(s) in the roster` : 'Campaign created');
    (window as any).showParty();
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('showManageCampaign', async function (campaignId: number, name: string, partyName: string = '') {
  const [campaigns, members, roster, muteState, invites] = await Promise.all([
    api('GET', '/api/campaigns'),
    api('GET', `/api/campaigns/${campaignId}/members`).catch(() => []),
    api('GET', `/api/campaigns/${campaignId}/characters`).catch(() => []),
    api('GET', `/api/campaigns/${campaignId}/push-mute`).catch(() => ({ muted: false })),
    api('GET', `/api/campaigns/${campaignId}/invitations`).catch(() => []),
  ]);
  const c = campaigns.find((x: CampaignInfo) => x.id === campaignId);
  const curName = (c && c.name) || name;
  const curPartyName = (c && c.party_name) || partyName;
  const curDesc = (c && c.description) || '';
  const curDmNotes = (c && c.dm_notes) || '';
  const ownerNames: Record<number, string> = {};
  (members as Array<{user_id:number;username:string}>).forEach((m) => { ownerNames[m.user_id] = m.username; });
  const pushMuted = !!(muteState && muteState.muted);
  const notificationsHtml = `
    <hr>
    <h6 class="mb-2"><i class="fa-solid fa-bell me-1"></i>Notifications</h6>
    <div class="d-flex justify-content-between align-items-center mb-3">
      <span class="small text-muted">Push notifications for this campaign</span>
      <button class="btn btn-sm ${pushMuted ? 'btn-outline-secondary' : 'btn-outline-gold'}"
              data-testid="push-mute-toggle"
              onclick="doTogglePushMute(${campaignId}, ${!pushMuted})"
              title="${pushMuted ? 'Notifications are muted' : 'Notifications are on'}">
        <i class="fa-solid ${pushMuted ? 'fa-bell-slash' : 'fa-bell'} me-1"></i>${pushMuted ? 'Muted' : 'On'}
      </button>
    </div>`;
  const membersHtml = members.length
    ? `<ul class="list-group mb-3">${members.map((m: {username:string; user_id:number; role:string}) => {
        const isDmMember = m.role === 'dm';
        return `<li class="list-group-item d-flex justify-content-between align-items-center">
          <span>
            <i class="fa-solid ${isDmMember ? 'fa-crown text-gold' : 'fa-user'} me-2"></i>
            ${esc(m.username)}
            ${isDmMember ? '<span class="badge badge-gold ms-2">DM</span>' : ''}
          </span>
          <div class="d-flex gap-1">
            ${m.username !== currentUser?.username ? `
              <button class="btn btn-sm ${isDmMember ? 'btn-outline-secondary' : 'btn-outline-gold'}" onclick="doToggleDm(${campaignId}, ${m.user_id}, '${isDmMember ? 'player' : 'dm'}')" title="${isDmMember ? 'Remove DM' : 'Make DM'}">
                <i class="fa-solid ${isDmMember ? 'fa-user' : 'fa-crown'}"></i>
              </button>
              <button class="btn btn-outline-danger btn-sm" onclick="doRemoveMember(${campaignId}, ${m.user_id})"><i class="fa-solid fa-xmark"></i></button>
            ` : '<span class="text-muted small">(you)</span>'}
          </div>
        </li>`;
      }).join('')}</ul>`
    : '<p class="text-muted mb-3">No members yet. Add players by username.</p>';
  const rosterHtml = roster.length
    ? `<ul class="list-group mb-3">${roster.map((ch: RosterCandidate & {user_id:number}) => {
        // `owned` from the characters endpoint reflects edit rights (true for
        // admins/DM), so derive player-controlled vs external from ownership.
        const isOwned = ch.user_id === currentUser?.id;
        return `
        <li class="list-group-item d-flex justify-content-between align-items-center" data-testid="roster-member-${ch.id}">
          <span class="d-flex align-items-center gap-2 flex-wrap">
            ${ch.portrait_url ? `<img src="${esc(ch.portrait_url)}" class="character-portrait" style="width:24px;height:24px;object-fit:cover;border-radius:50%" alt="">` : ''}
            <strong>${esc(ch.name)}</strong>
            <span class="text-muted small">${esc(ch.race)} ${esc(ch.class)} · Level ${ch.level}</span>
            <span class="badge ${isOwned ? 'bg-success' : 'bg-secondary'}">${isOwned ? 'Player-controlled' : 'External'}</span>
            ${!isOwned ? `<span class="badge bg-info"><i class="fa-solid fa-user me-1"></i>${esc(ownerNames[ch.user_id] || '')}</span>` : ''}
          </span>
          <button class="btn btn-outline-danger btn-sm" data-testid="roster-remove-${ch.id}" onclick="doRemoveRosterCharacter(${campaignId}, ${ch.id})" title="Remove from roster"><i class="fa-solid fa-xmark"></i></button>
        </li>`;
      }).join('')}</ul>`
    : '<p class="text-muted small mb-3">No characters in this campaign yet. Add characters to build the party.</p>';
  const invitesHtml = `
    <hr>
    <h6 class="mb-2"><i class="fa-solid fa-envelope me-1"></i>Email Invitations</h6>
    ${(invites as Array<{id:number;email:string;role:string}>).length
      ? `<ul class="list-group mb-2">${(invites as Array<{id:number;email:string;role:string}>).map((i) => `
        <li class="list-group-item d-flex justify-content-between align-items-center">
          <span>${esc(i.email)} <span class="badge bg-secondary ms-1">${esc(i.role)}</span></span>
          <button class="btn btn-outline-danger btn-sm" onclick="revokeInvitation(${campaignId}, ${i.id})" title="Revoke invitation"><i class="fa-solid fa-xmark"></i></button>
        </li>`).join('')}</ul>`
      : '<p class="text-muted small mb-2">No pending invitations.</p>'}
    <div class="input-group mb-3">
      <input class="form-control" id="inviteEmail" type="email" placeholder="player@example.com">
      <select class="form-select" id="inviteRole" style="max-width:110px">
        <option value="player">Player</option>
        <option value="dm">DM</option>
      </select>
      <button class="btn btn-gold" onclick="doInviteMember(${campaignId})" title="Send invitation"><i class="fa-solid fa-paper-plane"></i></button>
    </div>`;
  showModal(`Manage: ${esc(curName)}`, `
    <div class="mb-2"><label class="form-label small">Campaign Name</label><input class="form-control" id="editCampaignName" value="${esc(curName)}"></div>
    <div class="mb-2"><label class="form-label small">Party Name</label><input class="form-control" id="editPartyName" value="${esc(curPartyName)}" placeholder="e.g. The Dawnbringers"></div>
    <div class="mb-2"><label class="form-label small">Description</label><textarea class="form-control" id="editCampaignDesc" rows="2">${esc(curDesc)}</textarea></div>
    <div class="mb-3"><label class="form-label small">DM Notes</label><textarea class="form-control" id="editCampaignDmNotes" rows="2">${esc(curDmNotes)}</textarea></div>
    <button class="btn btn-gold w-100 mb-3" onclick="doUpdateCampaign(${campaignId})"><i class="fa-solid fa-floppy-disk me-1"></i>Save Settings</button>
    <hr>
    <h6 class="mb-2"><i class="fa-solid fa-users me-1"></i>Roster</h6>
    ${rosterHtml}
    <button class="btn btn-outline-primary w-100 mb-3" data-testid="roster-add-open" onclick="showRosterPicker(${campaignId})"><i class="fa-solid fa-user-plus me-1"></i>Add Characters</button>
    <hr>
    ${membersHtml}
    ${notificationsHtml}
    <div class="input-group mb-3">
      <input class="form-control" id="addMemberUsername" placeholder="Username to add">
      <button class="btn btn-gold" onclick="doAddMember(${campaignId})"><i class="fa-solid fa-plus"></i></button>
    </div>
    <div id="userSuggestions" class="mb-2"></div>
    ${invitesHtml}
    <button class="btn btn-outline-secondary w-100" onclick="(window as any).showParty();hideModal()">Done</button>
  `);
  const input = document.getElementById('addMemberUsername') as HTMLInputElement;
  if (input) {
    input.addEventListener('input', () => searchUsers(input.value));
  }
});

expose('showRosterPicker', async function (campaignId: number) {
  try {
    const candidates = await loadRosterCandidates(campaignId);
    showModal('Add Characters to Roster', `
      <p class="small text-muted mb-2">Characters already in the roster are pre-selected. Check the ones you want to add; remove characters from the roster list.</p>
      ${rosterPickerHtml(candidates)}
      <button class="btn btn-gold w-100 mt-2" data-testid="roster-picker-confirm" onclick="doRosterPickerConfirm(${campaignId})"><i class="fa-solid fa-plus me-1"></i>Add Selected</button>
    `);
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('doRosterPickerConfirm', async function (campaignId: number) {
  const ids = getSelectedRosterIds();
  try {
    for (const id of ids) {
      await api('POST', `/api/campaigns/${campaignId}/characters`, { character_id: id });
    }
    toast(ids.length ? `Added ${ids.length} character(s) to the roster` : 'No characters selected');
    // Re-render the manage modal in place (hideModal+show would race
    // Bootstrap's transition, leaving the modal closed).
    (window as any).showManageCampaign(campaignId, '');
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('doRemoveRosterCharacter', async function (campaignId: number, characterId: number) {
  if (!(await confirmDialog('Remove this character from the campaign roster?', { confirmLabel: 'Remove' }))) return;
  try {
    await api('DELETE', `/api/campaigns/${campaignId}/characters/${characterId}`);
    toast('Character removed from roster');
    (window as any).showManageCampaign(campaignId, '');
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('doUpdateCampaign', async function (campaignId: number) {
  try {
    const name = (document.getElementById('editCampaignName') as HTMLInputElement).value;
    if (!name) { toast('Name required', true); return; }
    const partyName = (document.getElementById('editPartyName') as HTMLInputElement).value;
    const description = (document.getElementById('editCampaignDesc') as HTMLTextAreaElement).value;
    const dmNotes = (document.getElementById('editCampaignDmNotes') as HTMLTextAreaElement).value;
    await api('PUT', `/api/campaigns/${campaignId}`, { name, party_name: partyName, description, dm_notes: dmNotes });
    toast('Campaign updated');
    (window as any).showParty();
    hideModal();
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

let searchTimeout: ReturnType<typeof setTimeout> | undefined = undefined;
function searchUsers(q: string) {
  clearTimeout(searchTimeout);
  if (q.length < 2) { document.getElementById('userSuggestions')!.innerHTML = ''; return; }
  searchTimeout = setTimeout(async () => {
    try {
      const users = await api('GET', `/api/users/search?q=${encodeURIComponent(q)}`);
      const el = document.getElementById('userSuggestions')!;
      el.innerHTML = users.map((u: {username:string}) =>
        `<div class="d-flex justify-content-between align-items-center p-1 border-bottom js-user-suggestion" style="cursor:pointer" data-username="${attrEscape(u.username)}">
          <span>${esc(u.username)}</span>
        </div>`
      ).join('');
      el.querySelectorAll<HTMLElement>('.js-user-suggestion').forEach(row => {
        row.addEventListener('click', () => {
          (document.getElementById('addMemberUsername') as HTMLInputElement)!.value = row.dataset.username || '';
          el.innerHTML = '';
        });
      });
    } catch {}
  }, 300);
}

expose('doAddMember', async function (campaignId: number) {
  const username = (document.getElementById('addMemberUsername') as HTMLInputElement).value.trim();
  if (!username) return;
  try {
    await api('POST', `/api/campaigns/${campaignId}/members`, { username });
    toast('Member added');
    (window as any).showManageCampaign(campaignId, '');
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('doInviteMember', async function (campaignId: number) {
  const email = (document.getElementById('inviteEmail') as HTMLInputElement).value.trim();
  const role = (document.getElementById('inviteRole') as HTMLSelectElement).value;
  if (!email) { toast('Email required', true); return; }
  try {
    const res = await api('POST', `/api/campaigns/${campaignId}/invitations`, { email, role });
    try { await navigator.clipboard.writeText(res.url); } catch { /* clipboard optional */ }
    toast(res.email_sent ? 'Invitation emailed and link copied' : 'Invite link copied (email not configured)');
    (window as any).showManageCampaign(campaignId, '');
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('revokeInvitation', async function (campaignId: number, inviteId: number) {
  if (!(await confirmDialog('Revoke this invitation?', { confirmLabel: 'Revoke' }))) return;
  try {
    await api('DELETE', `/api/campaigns/${campaignId}/invitations/${inviteId}`);
    toast('Invitation revoked');
    (window as any).showManageCampaign(campaignId, '');
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('doToggleDm', async function (campaignId: number, userId: number, newRole: string) {
  try {
    await api('PUT', `/api/campaigns/${campaignId}/members/${userId}`, { role: newRole });
    (window as any).showManageCampaign(campaignId, '');
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('doRemoveMember', async function (campaignId: number, userId: number) {
  if (!(await confirmDialog('Remove this member?', { confirmLabel: 'Remove' }))) return;
  try {
    await api('DELETE', `/api/campaigns/${campaignId}/members/${userId}`);
    (window as any).showManageCampaign(campaignId, '');
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('doTogglePushMute', async function (campaignId: number, muted: boolean) {
  try {
    await api('PUT', `/api/campaigns/${campaignId}/push-mute`, { muted });
    toast(muted ? 'Notifications muted for this campaign' : 'Notifications on for this campaign');
    (window as any).showManageCampaign(campaignId, '');
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('deleteCampaign', async function (campaignId: number) {
  if (!(await confirmDialog('Delete this campaign? Characters will be unlinked.', { confirmLabel: 'Delete' }))) return;
  try {
    await api('DELETE', `/api/campaigns/${campaignId}`);
    toast('Campaign deleted');
    (window as any).showParty();
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

// ─── Party Management ───

expose('showCreateParty', function () {
  showModal('Create Party', `
    <div class="mb-3"><label class="form-label">Party Name</label><input class="form-control" id="newPartyNameInput"></div>
    <div class="mb-3"><label class="form-label">Description</label><textarea class="form-control" id="newPartyDesc" rows="2"></textarea></div>
    <button class="btn btn-primary w-100" onclick="doCreateParty()">Create</button>
  `);
});

expose('doCreateParty', async function () {
  const name = (document.getElementById('newPartyNameInput') as HTMLInputElement).value;
  if (!name) { toast('Party name required', true); return; }
  const description = (document.getElementById('newPartyDesc') as HTMLTextAreaElement).value;
  try {
    await api('POST', '/api/parties', { name, description });
    hideModal();
    toast('Party created');
    (window as any).showParty();
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

expose('renameParty', function (id: number, name: string, description: string) {
  showModal('Rename Party', `
    <div class="mb-3"><label class="form-label">Party Name</label><input class="form-control" id="editPartyNameInput" value="${esc(name)}"></div>
    <div class="mb-3"><label class="form-label">Description</label><textarea class="form-control" id="editPartyDesc" rows="2">${esc(description)}</textarea></div>
    <button class="btn btn-primary w-100" onclick="doRenameParty(${id})">Save</button>
  `);
});

expose('doRenameParty', async function (id: number) {
  const name = (document.getElementById('editPartyNameInput') as HTMLInputElement).value;
  if (!name) { toast('Party name required', true); return; }
  const description = (document.getElementById('editPartyDesc') as HTMLTextAreaElement).value;
  try {
    await api('PUT', `/api/parties/${id}`, { name, description });
    hideModal();
    toast('Party updated');
    (window as any).showParty();
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

expose('deleteParty', async function (id: number) {
  if (!(await confirmDialog('Delete this party?', { confirmLabel: 'Delete' }))) return;
  try {
    await api('DELETE', `/api/parties/${id}`);
    toast('Party deleted');
    (window as any).showParty();
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

// ─── Share & Email ───

expose('shareCharacter', async function () {
  if (!currentChar) return;
  try {
    const result = await api('POST', '/api/share', {
      entity_type: 'character',
      entity_id: currentChar.id,
    });
    showModal('Share Character', `
      <p>Share this link to let others view <strong>${esc(currentChar.name)}</strong>.</p>
      <div class="input-group mb-3">
        <input class="form-control" id="shareUrl" value="${esc(result.url)}" readonly onclick="this.select()">
        <button class="btn btn-gold" onclick="copyShareUrl()"><i class="fa-solid fa-copy"></i></button>
      </div>
      <div class="d-flex gap-2">
        <button class="btn btn-primary flex-grow-1 js-share-mail" data-name="${attrEscape(currentChar.name)}" data-url="${attrEscape(result.url)}"><i class="fa-solid fa-envelope me-1"></i>Email</button>
        <button class="btn btn-outline-secondary" onclick="hideModal()">Close</button>
      </div>
    `);
    setTimeout(() => {
      const btn = document.querySelector<HTMLButtonElement>('.js-share-mail');
      if (btn) btn.addEventListener('click', () => window.open(`mailto:?subject=Check out my character ${encodeURIComponent(btn.dataset.name || '')}&body=${encodeURIComponent(btn.dataset.url || '')}`, '_blank'));
    }, 0);
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('copyShareUrl', function () {
  const input = document.getElementById('shareUrl') as HTMLInputElement;
  if (input) {
    input.select();
    navigator.clipboard.writeText(input.value).then(() => toast('Link copied!')).catch(() => {});
  }
});

expose('shareParty', async function (campaignId: number) {
  try {
    const result = await api('POST', '/api/share', {
      entity_type: 'party',
      entity_id: campaignId,
    });
    showModal('Share Party', `
      <p>Share this link to let others view your party.</p>
      <div class="input-group mb-3">
        <input class="form-control" id="shareUrl" value="${esc(result.url)}" readonly onclick="this.select()">
        <button class="btn btn-gold" onclick="copyShareUrl()"><i class="fa-solid fa-copy"></i></button>
      </div>
      <div class="d-flex gap-2">
        <button class="btn btn-primary flex-grow-1" onclick="window.open('mailto:?subject=Check out our party&body=${encodeURIComponent(result.url)}','_blank')"><i class="fa-solid fa-envelope me-1"></i>Email</button>
        <button class="btn btn-outline-secondary" onclick="hideModal()">Close</button>
      </div>
    `);
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

// ─── Read-only character stats modal (linked characters) ───

expose('showCharStatsModal', async function (charId: number) {
  try {
    const c = await api<Record<string, unknown>>('GET', `/api/characters/${charId}`);
    const mod = (s: number) => Math.floor((s - 10) / 2);
    const statBox = (label: string, val: number) => `
      <div class="text-center px-3 py-2 border rounded">
        <div class="small text-muted">${label}</div>
        <div class="fs-4 fw-bold">${val}</div>
        <div class="small text-muted">${mod(val) >= 0 ? '+' : ''}${mod(val)}</div>
      </div>`;
    const skills = c.skills
      ? `<div class="mt-1">${esc(c.skills as string)}</div>`
      : '<div class="mt-1 text-muted small">None</div>';
    showModal(`Stats: ${esc(c.name as string)}`, `
      <div class="mb-3 small text-muted">
        ${esc(c.race as string)} ${esc(c.class as string)}${c.subclass ? ` (${esc(c.subclass as string)})` : ''} · Level ${c.level as number} · ${c.hp_current as number}/${c.hp_max as number} HP · AC ${c.ac as number}
      </div>
      <div class="d-flex flex-wrap justify-content-center gap-2 mb-3">
        ${statBox('STR', c.str as number)}${statBox('DEX', c.dex as number)}${statBox('CON', c.con as number)}${statBox('INT', c.int as number)}${statBox('WIS', c.wis as number)}${statBox('CHA', c.cha as number)}
      </div>
      <div class="small"><strong>Skills:</strong>${skills}</div>
      <div class="d-flex justify-content-end mt-3">
        <button class="btn btn-outline-secondary" onclick="hideModal()">Close</button>
      </div>
    `);
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

// ─── DM notes on characters ───

expose('showCharNotes', function (charId: number) {
  const name = dmNotesNames[charId] || 'Character';
  const notes = dmNotesCache[charId] || '';
  showModal(`DM Notes: ${esc(name)}`, `
    <p class="small text-muted mb-2">Private notes only visible to the DM. Great for plot hooks, secrets, or observations about this character.</p>
    <div class="mb-3">
      <textarea class="form-control" id="dmNotesInput" rows="6">${esc(notes)}</textarea>
    </div>
    <button class="btn btn-gold w-100" onclick="saveCharNotes(${charId})"><i class="fa-solid fa-floppy-disk me-1"></i>Save Notes</button>
  `);
});

expose('saveCharNotes', async function (charId: number) {
  const value = (document.getElementById('dmNotesInput') as HTMLTextAreaElement).value;
  try {
    await api('PUT', `/api/characters/${charId}/dm-notes`, { dm_notes: value });
    dmNotesCache[charId] = value;
    hideModal();
    toast('DM notes saved');
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});

expose('sendCampaignHighlights', async function (campaignId: number) {
  try {
    const result = await api('POST', '/api/admin/campaign-highlights', { campaign_id: campaignId });
    const msg = result.errors && result.errors.length
      ? `Sent to ${result.sent} recipients, but ${result.errors.length} failed.`
      : `Campaign highlights sent to ${result.sent} recipient(s)!`;
    toast(msg);
    if (result.errors && import.meta.env.DEV) console.warn('Email errors:', result.errors);
  } catch (e: unknown) {
    toast(e instanceof Error ? e.message : String(e), true);
  }
});
