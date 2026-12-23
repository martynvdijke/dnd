import { esc, attrEscape, showModal, hideModal, toast , confirmDialog} from './lib/dom';
import { api } from './lib/api';
import { showView } from './navigation';
import { animateHpChange, animateTurnChange } from './lib/animations';
import { expose } from './lib/expose';
import { currentCampaign } from './lib/state';

interface CombatEntry {
  id: number;
  name: string;
  type: string;
  ac: number;
  hp_current: number;
  hp_max: number;
  initiative_roll: number;
  initiative_mod: number;
  turn_order: number;
  is_active: boolean;
  character_id?: number | null;
  action_used?: boolean;
  bonus_action_used?: boolean;
  reaction_used?: boolean;
  movement_used?: number;
  movement_max?: number;
}

// ─── Combat Tracker ───

expose('showCombatTracker', async function (): Promise<void> {
  showView('combatTracker');
  const el = document.getElementById('combatTrackerContent')!;
  el.innerHTML = '<div class="ornament">✧ Loading combat tracker... ✧</div>';
  try {
    const [entries, _campaigns] = await Promise.all([
      api<CombatEntry[]>('GET', '/api/combat'),
      api<unknown[]>('GET', '/api/campaigns'),
    ]);
    if (!entries.length) {
      el.innerHTML = '<div class="empty-state"><i class="fa-solid fa-swords fa-3x mb-2 d-block text-muted"></i><p class="fw-bold">No Combatants</p><p class="small text-muted">Add combat entries from a character sheet or create them here.</p><button class="btn btn-gold btn-sm mt-2" onclick="showAddCombatEntry()"><i class="fa-solid fa-plus me-1"></i>Add Combatant</button></div><div data-testid="combat-log" id="combatLogPanel"></div>';
      await refreshCombatLog();
      return;
    }
    const sorted = [...entries].sort((a, b) => b.initiative_roll - a.initiative_roll || b.turn_order - a.turn_order);

    let html = `<div class="d-flex justify-content-between align-items-center mb-3 flex-wrap gap-2">
      <div class="d-flex gap-2">
        <button class="btn btn-gold btn-sm" onclick="showAddCombatEntry()"><i class="fa-solid fa-plus me-1"></i>Add</button>
        <button class="btn btn-outline-primary btn-sm" onclick="rollAllInitiative()"><i class="fa-solid fa-dice me-1"></i>Roll Init</button>
        <button class="btn btn-outline-primary btn-sm" onclick="advanceCombatTurn()"><i class="fa-solid fa-forward me-1"></i>Next Turn</button>
        <button class="btn btn-outline-primary btn-sm" onclick="showCastSpellModal()"><i class="fa-solid fa-wand-sparkles me-1"></i>Cast</button>
        <button class="btn btn-outline-primary btn-sm" data-testid="combat-end-encounter-btn" onclick="showEndEncounterModal()"><i class="fa-solid fa-flag-checkered me-1"></i>End Encounter</button>
      </div>
    </div>
    <div class="table-responsive">
      <table class="table table-hover align-middle mb-0" id="combatTrackerTable">
        <thead><tr>
          <th style="width:30px"></th>
          <th>Name</th>
          <th style="width:60px">Init</th>
          <th style="width:80px">AC</th>
          <th style="width:120px">HP</th>
          <th style="width:60px">Status</th>
          <th style="width:110px">Economy</th>
          <th style="width:140px">Actions</th>
        </tr></thead>
        <tbody id="combatTrackerBody">`;

    for (const entry of sorted) {
      const active = entry.is_active;
      const hpPct = entry.hp_max > 0 ? Math.round((entry.hp_current / entry.hp_max) * 100) : 0;
      const hpColor = hpPct > 50 ? 'var(--success)' : hpPct > 25 ? 'var(--gold)' : 'var(--danger)';
      const rowClass = active ? 'combat-active fw-bold' : '';
      const icon = entry.type === 'character' ? 'fa-user' : entry.type === 'monster' ? 'fa-dragon' : 'fa-user-group';
      html += `<tr class="${rowClass}" draggable="true" id="ce-${entry.id}"
        ondragstart="dragCombatEntry(event, ${entry.id})"
        ondrop="dropCombatEntry(event, ${entry.id})"
        ondragover="event.preventDefault()">
        <td class="text-muted" style="cursor:grab"><i class="fa-solid fa-grip-vertical"></i></td>
        <td><i class="fa-solid ${icon} me-1 text-muted"></i>${esc(entry.name)}
          ${entry.type === 'character' ? '<span class="badge badge-blood ms-1" style="font-size:0.6rem">PC</span>' : ''}
        </td>
        <td class="text-center fw-bold">${entry.initiative_roll > 0 ? entry.initiative_roll : '-'}</td>
        <td class="text-center">${entry.ac}</td>
        <td>
          <div class="d-flex align-items-center gap-1">
            <div class="hp-bar flex-grow-1" style="height:6px;min-width:50px">
              <div class="hp-bar-fill" style="width:${hpPct}%;height:100%;background:${hpColor}"></div>
            </div>
            <span class="small" style="font-size:0.7rem;white-space:nowrap">${entry.hp_current}/${entry.hp_max}</span>
          </div>
          <div class="d-flex gap-1 mt-1">
            <input type="number" class="form-control form-control-sm combat-hp-input" id="qdamage-${entry.id}" placeholder="dmg" aria-label="Damage or heal amount for ${attrEscape(entry.name)}">
            <button class="btn btn-danger btn-icon" onclick="combatTrackerDamage(${entry.id})" aria-label="Apply damage to ${attrEscape(entry.name)}" title="Apply damage"><i class="fa-solid fa-minus" aria-hidden="true"></i></button>
            <button class="btn btn-success btn-icon" onclick="combatTrackerHeal(${entry.id})" aria-label="Heal ${attrEscape(entry.name)}" title="Heal"><i class="fa-solid fa-plus" aria-hidden="true"></i></button>
          </div>
        </td>
        <td class="text-center">
          <button class="btn ${active ? 'btn-gold' : 'btn-outline-secondary'} btn-icon" onclick="toggleCombatActive(${entry.id})" aria-label="${active ? 'Pause turn for' : 'Set active turn for'} ${attrEscape(entry.name)}" title="${active ? 'Pause turn' : 'Set active turn'}">
            ${active ? '<i class="fa-solid fa-check" aria-hidden="true"></i>' : '<i class="fa-solid fa-pause" aria-hidden="true"></i>'}
          </button>
        </td>
        <td>
          <div class="d-flex gap-1">
            ${entry.type !== 'character' ? `<button class="btn btn-outline-secondary btn-icon" data-testid="combat-statblock-toggle" aria-label="Show statblock for ${attrEscape(entry.name)}" title="Show statblock" onclick="toggleCombatStatblock(${entry.id})"><i class="fa-solid fa-book" aria-hidden="true"></i></button>` : ''}
            <button class="btn btn-sm btn-outline-primary" data-testid="combat-attack-btn" onclick="showAttackModal(${entry.id})" title="Attack"><i class="fa-solid fa-crosshairs me-1" aria-hidden="true"></i>Attack</button>
            <button class="btn btn-outline-danger btn-icon" onclick="deleteCombatEntry(${entry.id})" aria-label="Remove ${attrEscape(entry.name)} from combat" title="Remove from combat"><i class="fa-solid fa-trash" aria-hidden="true"></i></button>
          </div>
        </td>
        <td class="text-center">
          <div class="d-flex gap-1 justify-content-center">
            <button class="btn btn-sm combat-economy-btn ${entry.action_used ? 'btn-secondary' : 'btn-outline-success'}" title="Action" aria-label="Spend action" data-testid="combat-economy-action" onclick="useCombatEconomy(${entry.id},'action')">A</button>
            <button class="btn btn-sm combat-economy-btn ${entry.bonus_action_used ? 'btn-secondary' : 'btn-outline-success'}" title="Bonus action" aria-label="Spend bonus action" data-testid="combat-economy-bonus" onclick="useCombatEconomy(${entry.id},'bonus_action')">B</button>
            <button class="btn btn-sm combat-economy-btn ${entry.reaction_used ? 'btn-secondary' : 'btn-outline-success'}" title="Reaction" aria-label="Spend reaction" data-testid="combat-economy-reaction" onclick="useCombatEconomy(${entry.id},'reaction')">R</button>
          </div>
          <div class="d-flex gap-1 align-items-center justify-content-center mt-1">
            <span class="combat-movement">${entry.movement_used || 0}/${entry.movement_max || 30}ft</span>
            <button class="btn btn-outline-primary btn-icon" title="Spend 5 ft" aria-label="Spend 5 ft of movement" data-testid="combat-economy-move" onclick="useCombatEconomy(${entry.id},'move')"><i class="fa-solid fa-shoe-prints" aria-hidden="true"></i></button>
          </div>
        </td>
      </tr>`;
    }
    html += '</tbody></table></div><div data-testid="combat-log" id="combatLogPanel" class="mt-4"></div>';
    el.innerHTML = html;
    await refreshCombatLog();
  } catch (e: unknown) {
    const msg = e instanceof Error ? e.message : String(e);
    el.innerHTML = `<div class="empty-state"><p class="small text-muted">Error: ${esc(msg)}</p></div><div data-testid="combat-log" id="combatLogPanel"></div>`;
  }
});

async function findCombatEntry(id: number): Promise<CombatEntry | undefined> {
  const entries = await api<CombatEntry[]>('GET', '/api/combat');
  return entries.find((entry) => entry.id === id);
}

expose('combatTrackerDamage', async function (id: number): Promise<void> {
  const input = document.getElementById('qdamage-' + id) as HTMLInputElement | null;
  const dmg = parseInt(input?.value || '0', 10);
  if (!dmg) return;
  try {
    const entry = await findCombatEntry(id);
    if (!entry) { toast('Entry not found', true); return; }
    const oldHp = entry.hp_current;
    entry.hp_current = Math.max(0, entry.hp_current - dmg);
    await api('PUT', '/api/combat/' + id, entry);
    await window.showCombatTracker();
    const row = document.getElementById('ce-' + id);
    if (row) {
      const bar = row.querySelector('.hp-bar-fill') as HTMLElement | null;
      const hpText = row.querySelector('span.small') as HTMLElement | null;
      if (bar && hpText) {
        bar.style.width = Math.max(0, Math.min(100, (oldHp / entry.hp_max) * 100)) + '%';
        animateHpChange(hpText, bar, oldHp, entry.hp_current, entry.hp_max);
      }
    }
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

expose('combatTrackerHeal', async function (id: number): Promise<void> {
  const input = document.getElementById('qdamage-' + id) as HTMLInputElement | null;
  const heal = parseInt(input?.value || '0', 10);
  if (!heal) return;
  try {
    const entry = await findCombatEntry(id);
    if (!entry) { toast('Entry not found', true); return; }
    const oldHp = entry.hp_current;
    entry.hp_current = Math.min(entry.hp_max, entry.hp_current + heal);
    await api('PUT', '/api/combat/' + id, entry);
    await window.showCombatTracker();
    const row = document.getElementById('ce-' + id);
    if (row) {
      const bar = row.querySelector('.hp-bar-fill') as HTMLElement | null;
      const hpText = row.querySelector('span.small') as HTMLElement | null;
      if (bar && hpText) {
        bar.style.width = Math.max(0, Math.min(100, (oldHp / entry.hp_max) * 100)) + '%';
        animateHpChange(hpText, bar, oldHp, entry.hp_current, entry.hp_max);
      }
    }
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

expose('toggleCombatActive', async function (id: number): Promise<void> {
  try {
    const entry = await findCombatEntry(id);
    if (!entry) { toast('Entry not found', true); return; }
    entry.is_active = !entry.is_active;
    await api('PUT', '/api/combat/' + id, entry);
    window.showCombatTracker();
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

expose('deleteCombatEntry', async function (id: number): Promise<void> {
  if (!(await confirmDialog('Remove this combatant?', { confirmLabel: 'Remove' }))) return;
  try {
    await api('DELETE', '/api/combat/' + id);
    window.showCombatTracker();
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

expose('rollAllInitiative', async function (): Promise<void> {
  try {
    const entries = await api<CombatEntry[]>('GET', '/api/combat');
    if (!Array.isArray(entries) || !entries.length) {
      toast('Add a combatant before rolling initiative', true);
      return;
    }
    const cid = (currentCampaign as any)?.id;
    await api('POST', '/api/combat/roll-initiative', cid ? { campaign_id: cid } : {});
    await window.showCombatTracker();
    toast('Initiative rolled for all combatants');
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

expose('advanceCombatTurn', async function (): Promise<void> {
  try {
    const prevActiveRow = document.querySelector('tr.combat-active') as HTMLElement | null;
    const result = await api<{ current_entry?: { name: string } }>('POST', '/api/combat/next-turn');
    await window.showCombatTracker();
    const nextActiveRow = document.querySelector('tr.combat-active') as HTMLElement | null;
    if (nextActiveRow) {
      const isMonster = nextActiveRow.querySelector('.fa-dragon') !== null;
      animateTurnChange(prevActiveRow, nextActiveRow, isMonster);
    }
    toast(result.current_entry ? `Turn: ${result.current_entry.name}` : 'Turn advanced');
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

expose('useCombatEconomy', async function (id: number, kind: string): Promise<void> {
  const body: Record<string, unknown> = {};
  if (kind === 'move') body.movement = 5;
  else body[kind] = true;
  try {
    await api('POST', `/api/combat/${id}/economy`, body);
    await window.showCombatTracker();
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

expose('showAddCombatEntry', function (): void {
  showModal('Add Combatant', `
    <div class="mb-3"><label class="form-label">Name</label><input class="form-control" id="ceName"></div>
    <div class="row g-3 mb-3">
      <div class="col-6"><label class="form-label">Type</label>
        <select class="form-select" id="ceType"><option value="character">Character</option><option value="monster">Monster</option><option value="npc">NPC</option></select></div>
      <div class="col-6"><label class="form-label">AC</label><input class="form-control" id="ceAC" type="number" value="10"></div>
    </div>
    <div class="row g-3 mb-3">
      <div class="col-6"><label class="form-label">HP Max</label><input class="form-control" id="ceHPMax" type="number" value="10"></div>
      <div class="col-6"><label class="form-label">Init Mod</label><input class="form-control" id="ceInitMod" type="number" value="0"></div>
    </div>
    <button class="btn btn-primary w-100" onclick="saveNewCombatEntry()"><i class="fa-solid fa-plus me-1"></i>Add</button>
  `);
});

expose('saveNewCombatEntry', async function (): Promise<void> {
  const payload: Record<string, unknown> = {
    name: (document.getElementById('ceName') as HTMLInputElement).value,
    type: (document.getElementById('ceType') as HTMLSelectElement).value,
    ac: +(document.getElementById('ceAC') as HTMLInputElement).value || 10,
    hp_max: +(document.getElementById('ceHPMax') as HTMLInputElement).value || 10,
    hp_current: +(document.getElementById('ceHPMax') as HTMLInputElement).value || 10,
    initiative_mod: +(document.getElementById('ceInitMod') as HTMLInputElement).value || 0,
  };
  const cid = (currentCampaign as any)?.id;
  if (cid) payload.campaign_id = cid;
  await api('POST', '/api/combat', payload);
  hideModal();
  window.showCombatTracker();
  toast('Combatant added');
});

let draggedCombatId: number | null = null;

expose('dragCombatEntry', function (ev: DragEvent, id: number): void {
  draggedCombatId = id;
  if (ev.dataTransfer) ev.dataTransfer.effectAllowed = 'move';
});

expose('dropCombatEntry', async function (ev: DragEvent, targetId: number): Promise<void> {
  ev.preventDefault();
  if (draggedCombatId === null || draggedCombatId === targetId) return;
  try {
    const entries = await api<CombatEntry[]>('GET', '/api/combat');
    const dragged = entries.find((e) => e.id === draggedCombatId);
    const target = entries.find((e) => e.id === targetId);
    if (!dragged || !target) return;
    const tempOrder = dragged.turn_order;
    dragged.turn_order = target.turn_order;
    target.turn_order = tempOrder;
    await api('PUT', '/api/combat/' + dragged.id, dragged);
    await api('PUT', '/api/combat/' + target.id, target);
    draggedCombatId = null;
    window.showCombatTracker();
    toast('Reordered');
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

// ─── Compendium statblock preview ───

const monsterCache: Record<string, any | null> = {};

function baseMonsterName(name: string): string {
  return name.replace(/\s*#?\d+$/, '').trim();
}

function monsterStatblockHtml(m: any): string {
  const abil = ['str', 'dex', 'con', 'int', 'wis', 'cha']
    .map((k) => `${k.toUpperCase()} ${m[k] ?? '—'}`).join(' · ');
  const actions = Array.isArray(m.actions) ? m.actions : [];
  const traits = Array.isArray(m.special_abilities) ? m.special_abilities : [];
  return `<div class="border rounded p-2 bg-body-tertiary">
    <div class="fw-bold">${esc(m.name || 'Monster')} <span class="text-muted small">CR ${esc(String(m.cr ?? '—'))} · AC ${esc(String(m.ac ?? '—'))} · HP ${esc(String(m.hp ?? '—'))}</span></div>
    <div class="small text-muted mb-1">${abil}</div>
    ${traits.length ? `<div class="small mb-1">${traits.map((t: any) => `<div><strong>${esc(t.name || '')}.</strong> ${esc(t.desc || '')}</div>`).join('')}</div>` : ''}
    ${actions.length ? `<div class="small">${actions.map((a: any) => `<div class="mb-1"><strong>${esc(a.name || 'Action')}.</strong> ${esc(a.desc || '')}</div>`).join('')}</div>` : '<div class="small text-muted">No actions listed.</div>'}
  </div>`;
}

expose('toggleCombatStatblock', async function (id: number): Promise<void> {
  const existing = document.getElementById('statblock-' + id);
  if (existing) { existing.remove(); return; }
  const row = document.getElementById('ce-' + id);
  if (!row) return;
  const tr = document.createElement('tr');
  tr.id = 'statblock-' + id;
  tr.innerHTML = '<td></td><td colspan="7" class="small text-muted">Loading statblock...</td>';
  row.after(tr);
  try {
    const entries = await api<CombatEntry[]>('GET', '/api/combat');
    const entry = entries.find((e) => e.id === id);
    const base = baseMonsterName(entry?.name || '');
    if (!(base in monsterCache)) {
      try {
        const list = await api<any[]>('GET', `/api/compendium/monsters?q=${encodeURIComponent(base)}`);
        monsterCache[base] = (list || []).find((m) => String(m.name).toLowerCase() === base.toLowerCase()) || (list || [])[0] || null;
      } catch { monsterCache[base] = null; }
    }
    const monster = monsterCache[base];
    tr.innerHTML = `<td></td><td colspan="7" class="small">${monster
      ? monsterStatblockHtml(monster)
      : `<span class="text-muted">No compendium statblock matched "${esc(base)}". Use the Attack modal with a custom bonus and damage dice.</span>`}</td>`;
  } catch (e: unknown) {
    tr.innerHTML = `<td></td><td colspan="7" class="small text-danger">${esc(e instanceof Error ? e.message : String(e))}</td>`;
  }
});

// ─── End encounter & rewards ───

let endEncounterData: { campaignId: number | null; defeated: any[]; xpTotal: number; share: number; party: any[] } | null = null;

let monsterXPMap: Record<string, number> | null = null;

async function monsterXPFor(name: string): Promise<number> {
  const base = baseMonsterName(name);
  try {
    const list = await api<any[]>('GET', `/api/compendium/monsters?q=${encodeURIComponent(base)}`);
    const m = (list || []).find((x) => String(x.name).toLowerCase() === base.toLowerCase()) || (list || [])[0];
    if (!m) return 0;
    if (!monsterXPMap) monsterXPMap = await api<Record<string, number>>('GET', '/api/monster-xp');
    return Number((monsterXPMap || {})[String(m.cr)]) || 0;
  } catch { return 0; }
}

expose('showEndEncounterModal', async function (): Promise<void> {
  const cid = (currentCampaign as any)?.id || null;
  let entries: CombatEntry[] = [];
  let party: any[] = [];
  try {
    entries = await api<CombatEntry[]>('GET', '/api/combat');
    const chars: any[] = await api<any[]>('GET', '/api/characters');
    party = (Array.isArray(chars) ? chars : []).filter((c: any) => !cid || !c.campaigns?.length || c.campaigns.some((ca: any) => ca.id === cid));
  } catch { /* handled below */ }
  const defeated = entries.filter((e) => e.type !== 'character' && e.hp_current <= 0);
  let xpTotal = 0;
  for (const d of defeated) xpTotal += await monsterXPFor(d.name);
  const share = party.length ? Math.floor(xpTotal / party.length) : 0;
  endEncounterData = { campaignId: cid, defeated, xpTotal, share, party };

  showModal('End Encounter', `
    <div class="mb-2"><strong>Defeated:</strong> ${defeated.length
      ? defeated.map((d) => `<span class="badge badge-blood me-1">${esc(d.name)}</span>`).join('')
      : '<span class="text-muted">None (no monster at 0 HP)</span>'}</div>
    <div class="mb-3 row g-2 align-items-end">
      <div class="col-6"><label class="form-label small mb-0" for="endEncounterXp">Encounter XP</label><input class="form-control form-control-sm" type="number" min="0" id="endEncounterXp" data-testid="combat-end-xp-override" value="${xpTotal}"></div>
      <div class="col-6 small text-muted">Per character: <span id="endEncounterShare">${share}</span></div>
    </div>
    <div class="mb-2 fw-semibold small">Award XP to</div>
    <div class="mb-3" data-testid="combat-end-xp-party">
      ${party.length ? party.map((c: any) => `<div class="form-check"><input class="form-check-input" type="checkbox" id="endXpChar-${c.id}" data-testid="combat-end-xp-character" checked><label class="form-check-label" for="endXpChar-${c.id}">${esc(c.name)} (${c.xp || 0} XP)</label></div>`).join('') : '<div class="small text-muted">No party characters in this campaign.</div>'}
    </div>
    <div class="form-check mb-3"><input class="form-check-input" type="checkbox" id="endEncounterTreasure" data-testid="combat-end-treasure"><label class="form-check-label" for="endEncounterTreasure">Roll a treasure hoard into Party Inventory</label></div>
    <button class="btn btn-success w-100" data-testid="combat-end-confirm" onclick="completeEncounter()"><i class="fa-solid fa-flag-checkered me-1"></i>Complete &amp; Clear Encounter</button>
  `);
});

expose('completeEncounter', async function (): Promise<void> {
  if (!endEncounterData) return;
  const { campaignId, party } = endEncounterData;
  const totalXp = Math.max(0, Math.floor(Number((document.getElementById('endEncounterXp') as HTMLInputElement | null)?.value) || endEncounterData.xpTotal));
  const selected = party.filter((c: any) => (document.getElementById('endXpChar-' + c.id) as HTMLInputElement | null)?.checked);
  const share = selected.length ? Math.floor(totalXp / selected.length) : 0;
  try {
    if (share > 0) {
      for (const c of selected) {
        try { await api('POST', `/api/characters/${c.id}/xp`, { amount: share }); } catch { /* keep going */ }
      }
    }
    const treasure = (document.getElementById('endEncounterTreasure') as HTMLInputElement | null)?.checked;
    if (treasure && campaignId) {
      try {
        const hoard = await api<any>('GET', '/api/generate/treasure?tier=1');
        const gp = Math.round(((hoard?.coins?.gp || 0) + (hoard?.coins?.pp || 0) * 10 + (hoard?.coins?.ep || 0) / 2 + (hoard?.coins?.sp || 0) / 10 + (hoard?.coins?.cp || 0) / 100) * 100) / 100;
        if (gp > 0) await api('POST', `/api/campaigns/${campaignId}/party-items`, { name: `${gp} gp in coins`, quantity: 1, notes: 'Encounter treasure hoard' });
        for (const g of hoard?.gems || []) await api('POST', `/api/campaigns/${campaignId}/party-items`, { name: String(g), quantity: 1, notes: 'Gem' });
        for (const a of hoard?.art_objects || []) await api('POST', `/api/campaigns/${campaignId}/party-items`, { name: String(a), quantity: 1, notes: 'Art object' });
        for (const m of hoard?.magic_items || []) await api('POST', `/api/campaigns/${campaignId}/party-items`, { name: String(m), quantity: 1, notes: 'Magic item' });
      } catch { /* treasure is best-effort */ }
    }
    await api('POST', '/api/combat/clear', campaignId ? { campaign_id: campaignId } : {});
    hideModal();
    endEncounterData = null;
    await window.showCombatTracker();
    toast('Encounter complete');
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

// ─── Attack modal ───

let pendingAttackTargetId: number | null = null;

expose('showAttackModal', async function (entryId: number): Promise<void> {
  pendingAttackTargetId = entryId;
  let chars: any[] = [];
  try {
    const res: any = await api('GET', '/api/characters');
    chars = Array.isArray(res) ? res : (res.items || res.characters || []);
  } catch { chars = []; }
  const cid = (currentCampaign as any)?.id;
  if (cid) {
    const filtered = chars.filter((c: any) => !c.campaigns || !c.campaigns.length || c.campaigns.some((ca: any) => ca.id === cid));
    if (filtered.length) chars = filtered;
  }
  let entries: CombatEntry[] = [];
  try { entries = await api<CombatEntry[]>('GET', '/api/combat'); } catch { entries = []; }
  const monsterAttackers = entries.filter((e) => e.type !== 'character' && e.id !== entryId);
  const attackerOptions = [
    ...chars.map((c: any) => `<option value="${c.id}">${esc(c.name)}</option>`),
    ...monsterAttackers.map((e) => `<option value="entry:${e.id}">${esc(e.name)} (monster)</option>`),
  ].join('');
  showModal('Attack', `
    <div class="mb-3"><label class="form-label">Attacker</label><select class="form-select" id="atkAttacker" data-testid="combat-attack-attacker">${attackerOptions || '<option value="">No attackers</option>'}</select></div>
    <div class="mb-3"><label class="form-label">Weapon</label><select class="form-select" id="atkWeapon" data-testid="combat-attack-weapon"><option value="">Loading...</option></select></div>
    <div class="row g-2 mb-3">
      <div class="col-4"><label class="form-label small">Attack Bonus</label><input class="form-control" id="atkBonus" type="number" value="5" data-testid="combat-attack-bonus"></div>
      <div class="col-4"><label class="form-label small">Damage Dice</label><input class="form-control" id="atkDice" value="1d8" data-testid="combat-attack-dice"></div>
      <div class="col-4"><label class="form-label small">Damage Type</label><input class="form-control" id="atkDmgType" value="" placeholder="slashing" data-testid="combat-attack-dmgtype"></div>
    </div>
    <div class="row g-2 mb-3">
      <div class="col-6"><label class="form-label small">Advantage</label><select class="form-select" id="atkAdv" data-testid="combat-attack-advantage"><option value="">Normal</option><option value="advantage">Advantage</option><option value="disadvantage">Disadvantage</option></select></div>
      <div class="col-6"><label class="form-label small">Condition (optional)</label><input class="form-control" id="atkCondition" placeholder="prone" data-testid="combat-attack-condition"></div>
    </div>
    <div class="row g-2 mb-3">
      <div class="col-4"><label class="form-label small">Cover</label><select class="form-select" id="atkCover" data-testid="combat-attack-cover"><option value="">None</option><option value="half">Half (+2)</option><option value="three_quarters">3/4 (+5)</option><option value="total">Total (blocks)</option></select></div>
      <div class="col-4"><label class="form-label small">Distance (ft)</label><input class="form-control" id="atkDistance" type="number" value="0" data-testid="combat-attack-distance"></div>
      <div class="col-4 d-flex align-items-end pb-1"><div class="form-check"><input class="form-check-input" type="checkbox" id="atkFlanking" data-testid="combat-attack-flanking"><label class="form-check-label small" for="atkFlanking">Flanking (+adv)</label></div></div>
    </div>
    <div class="row g-2 mb-3">
      <div class="col-6"><label class="form-label small">Normal range (ft)</label><input class="form-control" id="atkNormalRange" type="number" value="0" data-testid="combat-attack-normal-range"></div>
      <div class="col-6"><label class="form-label small">Long range (ft)</label><input class="form-control" id="atkLongRange" type="number" value="0" data-testid="combat-attack-long-range"></div>
    </div>
    <div class="d-flex gap-2 mb-3">
      <button class="btn btn-outline-primary flex-fill" data-testid="combat-attack-preview" onclick="previewAttack()">Preview</button>
      <button class="btn btn-primary flex-fill" data-testid="combat-attack-apply" onclick="applyAttack()">Apply</button>
    </div>
    <div id="atkResult" data-testid="combat-attack-result" class="small border rounded p-2" style="min-height:40px"></div>
  `);
  // populate weapons for first attacker
  const sel = document.getElementById('atkAttacker') as HTMLSelectElement | null;
  const loadWeapons = async () => {
    const aid = (document.getElementById('atkAttacker') as HTMLSelectElement)?.value;
    const wsel = document.getElementById('atkWeapon') as HTMLSelectElement | null;
    if (!wsel || !aid) return;
    if (aid.startsWith('entry:')) {
      // Monsters attack with a custom bonus and damage dice.
      wsel.innerHTML = '<option value="">Monster action / manual</option>';
      (document.getElementById('atkBonus') as HTMLInputElement).value = '4';
      (document.getElementById('atkDice') as HTMLInputElement).value = '1d6+2';
      return;
    }
    try {
      const char = await api<any>('GET', `/api/characters/${aid}`);
      const inv: any[] = char.inventory || [];
      const weapons = inv.filter((i: any) => i.damage_dice);
      wsel.innerHTML = '<option value="">No weapon / manual</option>' + weapons.map((w: any) => `<option value="${w.id}" data-dice="${esc(w.damage_dice)}" data-dtype="${esc(w.damage_type || '')}">${esc(w.name)} (${esc(w.damage_dice)}${w.damage_type ? ' ' + esc(w.damage_type) : ''})</option>`).join('');
      // auto-fill first weapon
      if (weapons.length) {
        // leave manual fields as-is; user can select
      }
    } catch {
      wsel.innerHTML = '<option value="">No weapon / manual</option>';
    }
  };
  sel?.addEventListener('change', loadWeapons);
  const wsel = document.getElementById('atkWeapon') as HTMLSelectElement | null;
  wsel?.addEventListener('change', () => {
    const opt = wsel.selectedOptions[0] as HTMLOptionElement | undefined;
    if (opt && opt.value) {
      (document.getElementById('atkDice') as HTMLInputElement).value = opt.dataset.dice || '';
      (document.getElementById('atkDmgType') as HTMLInputElement).value = opt.dataset.dtype || '';
    }
  });
  await loadWeapons();
});

function buildAttackBody(apply: boolean): Record<string, unknown> {
  const attackerValue = (document.getElementById('atkAttacker') as HTMLSelectElement)?.value || '';
  const attackerIsMonster = attackerValue.startsWith('entry:');
  const attackerId = attackerIsMonster ? +attackerValue.slice('entry:'.length) : (+attackerValue || 0);
  const weaponId = (document.getElementById('atkWeapon') as HTMLSelectElement)?.value || '';
  const adv = (document.getElementById('atkAdv') as HTMLSelectElement)?.value || '';
  const bonusVal = (document.getElementById('atkBonus') as HTMLInputElement)?.value;
  const diceVal = (document.getElementById('atkDice') as HTMLInputElement)?.value;
  const dmgType = (document.getElementById('atkDmgType') as HTMLInputElement)?.value;
  const cond = (document.getElementById('atkCondition') as HTMLInputElement)?.value || undefined;
  const body: Record<string, unknown> = {
    attacker_type: attackerIsMonster ? 'combat' : 'character',
    attacker_id: attackerId,
    target_type: 'combat',
    target_id: pendingAttackTargetId,
    apply,
  };
  if (attackerIsMonster) {
    const opt = (document.getElementById('atkAttacker') as HTMLSelectElement)?.selectedOptions[0];
    body.attacker_name = (opt?.textContent || 'Monster').replace(/\s*\(monster\)\s*$/, '');
  }
  if (weaponId) body.item_id = +weaponId;
  else {
    if (bonusVal !== '' && bonusVal !== undefined) body.attack_bonus = +bonusVal;
    if (diceVal) body.damage_dice = diceVal;
    if (dmgType) body.damage_type = dmgType;
  }
  if (diceVal && weaponId) {
    // also send manual dice override if typed
    body.damage_dice = diceVal;
    if (dmgType) body.damage_type = dmgType;
  }
  if (adv === 'advantage') body.advantage = 'advantage';
  else if (adv === 'disadvantage') body.advantage = 'disadvantage';
  if (cond) body.condition = cond;
  const cover = (document.getElementById('atkCover') as HTMLSelectElement)?.value || '';
  if (cover) body.cover = cover;
  if ((document.getElementById('atkFlanking') as HTMLInputElement)?.checked) body.flanking = true;
  const distance = +(document.getElementById('atkDistance') as HTMLInputElement)?.value || 0;
  const normalRange = +(document.getElementById('atkNormalRange') as HTMLInputElement)?.value || 0;
  const longRange = +(document.getElementById('atkLongRange') as HTMLInputElement)?.value || 0;
  if (distance) body.distance = distance;
  if (normalRange) body.normal_range = normalRange;
  if (longRange) body.long_range = longRange;
  const cid = (currentCampaign as any)?.id;
  if (cid) body.campaign_id = cid;
  return body;
}

function renderAttackResult(r: any): void {
  const el = document.getElementById('atkResult');
  if (!el) return;
  const hitStr = r.cannot_target ? 'Blocked' : r.critical ? 'Critical Hit!' : r.fumble ? 'Fumble!' : r.hit ? 'Hit' : 'Miss';
  const coverStr = r.cover_bonus ? ` (cover +${r.cover_bonus})` : '';
  el.innerHTML = `<div>Roll: ${r.attack_roll ?? ''} + ${r.attack_bonus ?? ''} = ${r.attack_total ?? ''} vs AC ${r.target_ac ?? ''}${coverStr} — <strong>${hitStr}</strong></div>${r.cannot_target ? '<div class="text-danger">Target has total cover or is out of range.</div>' : ''}${r.damage !== undefined ? `<div>Damage: ${r.damage} ${esc(r.damage_type || '')} ${r.damage_breakdown ? '(' + esc(r.damage_breakdown) + ')' : ''}</div>` : ''}${r.condition_applied ? `<div>Condition: ${esc(r.condition_applied)}</div>` : ''}`;
}

expose('previewAttack', async function (): Promise<void> {
  try {
    const body = buildAttackBody(false);
    const res = await api<any>('POST', '/api/combat/attack', body);
    renderAttackResult(res);
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

expose('applyAttack', async function (): Promise<void> {
  try {
    const body = buildAttackBody(true);
    const res = await api<any>('POST', '/api/combat/attack', body);
    renderAttackResult(res);
    hideModal();
    await window.showCombatTracker();
    await refreshCombatLog();
    if (res.target_hp !== undefined) toast(`Applied: ${res.damage ?? 0} damage`);
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

// ─── Combat log ───

// Cast a spell at one or more combat targets. Backend rolls the shared damage
// dice, halves on a successful save for character-backed targets, and applies
// HP via the same authority used for attacks.
expose('showCastSpellModal', async function (): Promise<void> {
  const entries = await api<CombatEntry[]>('GET', '/api/combat');
  const casters = entries.filter((e) => e.type === 'character' && e.character_id);
  if (!casters.length) { toast('No player characters in combat', true); return; }
  const targets = entries.filter((e) => e.is_active);
  showModal('Cast Spell', `
    <div class="mb-2">
      <label class="form-label small" for="castCaster">Caster</label>
      <select class="form-select form-select-sm" id="castCaster" onchange="loadCastSpells()">
        ${casters.map((c) => `<option value="${c.character_id}">${esc(c.name)}</option>`).join('')}
      </select>
    </div>
    <div class="mb-2">
      <label class="form-label small" for="castSpellSelect">Spell</label>
      <select class="form-select form-select-sm" id="castSpellSelect"></select>
    </div>
    <div class="row g-2 mb-2">
      <div class="col-6"><label class="form-label small" for="castDamage">Damage dice</label><input class="form-control form-control-sm" id="castDamage" placeholder="8d6"></div>
      <div class="col-6"><label class="form-label small" for="castDamageType">Damage type</label><input class="form-control form-control-sm" id="castDamageType" placeholder="fire"></div>
    </div>
    <div class="row g-2 mb-2 align-items-end">
      <div class="col-4"><label class="form-label small" for="castSaveAbility">Save ability</label>
        <select class="form-select form-select-sm" id="castSaveAbility">
          <option value="">none</option>${['str', 'dex', 'con', 'int', 'wis', 'cha'].map((a) => `<option value="${a}">${a.toUpperCase()}</option>`).join('')}
        </select>
      </div>
      <div class="col-4"><label class="form-label small" for="castSaveDC">Save DC</label><input type="number" class="form-control form-control-sm" id="castSaveDC" value="0"></div>
      <div class="col-4"><div class="form-check"><input class="form-check-input" type="checkbox" id="castHealing"><label class="form-check-label small" for="castHealing">Healing</label></div></div>
    </div>
    <div class="mb-2">
      <label class="form-label small">Targets <span class="text-muted">(half damage on a successful save)</span></label>
      <div class="border rounded p-2" style="max-height:160px;overflow:auto">
        ${targets.map((t) => `<div class="form-check"><input class="form-check-input cast-target" type="checkbox" value="${t.id}" id="castTarget-${t.id}"><label class="form-check-label small" for="castTarget-${t.id}">${esc(t.name)} <span class="text-muted">(${t.hp_current}/${t.hp_max} HP)</span></label></div>`).join('') || '<div class="small text-muted">No active targets</div>'}
      </div>
    </div>
    <button class="btn btn-gold btn-sm w-100" onclick="castSpellAtTargets()"><i class="fa-solid fa-wand-sparkles me-1"></i>Cast</button>
  `);
  await (window as any).loadCastSpells?.();
});

expose('loadCastSpells', async function (): Promise<void> {
  const caster = document.getElementById('castCaster') as HTMLSelectElement | null;
  const sel = document.getElementById('castSpellSelect') as HTMLSelectElement | null;
  if (!caster || !sel) return;
  sel.innerHTML = '<option value="">Loading…</option>';
  try {
    const ch = await api<any>('GET', '/api/characters/' + caster.value);
    const spells = (ch.spells || []) as Array<{ id: number; name: string; level: number }>;
    sel.innerHTML = spells.length
      ? spells.map((s) => `<option value="${s.id}">${esc(s.name)}${s.level ? ' (Lv ' + s.level + ')' : ' (cantrip)'}</option>`).join('')
      : '<option value="">No spells</option>';
  } catch {
    sel.innerHTML = '<option value="">Error</option>';
  }
});

expose('castSpellAtTargets', async function (): Promise<void> {
  const caster = (document.getElementById('castCaster') as HTMLSelectElement | null)?.value;
  const spellId = (document.getElementById('castSpellSelect') as HTMLSelectElement | null)?.value;
  if (!caster || !spellId) { toast('Select a caster and spell', true); return; }
  const damage = (document.getElementById('castDamage') as HTMLInputElement | null)?.value || '';
  const damage_type = (document.getElementById('castDamageType') as HTMLInputElement | null)?.value || '';
  const save_ability = (document.getElementById('castSaveAbility') as HTMLSelectElement | null)?.value || '';
  const save_dc = parseInt((document.getElementById('castSaveDC') as HTMLInputElement | null)?.value || '0', 10) || 0;
  const healing = (document.getElementById('castHealing') as HTMLInputElement | null)?.checked || false;
  const targets = Array.from(document.querySelectorAll<HTMLInputElement>('.cast-target'))
    .filter((el) => el.checked)
    .map((el) => ({ type: 'combat', id: parseInt(el.value, 10) }));
  try {
    const res = await api<any>('POST', `/api/characters/${caster}/cast-spell`, {
      spell_id: parseInt(spellId, 10), damage, damage_type, healing, save_ability, save_dc, targets,
    });
    const applied = (res.applied || []) as Array<{ target: string; healing: number; damage: number; saved: boolean; save_rolled: boolean }>;
    if (applied.length) {
      const summary = applied.map((a) => `${a.target}: ${a.healing ? '+' + a.healing : '-' + a.damage}${a.save_rolled && a.saved ? ' (saved)' : ''}`).join(', ');
      toast(`${res.spell} → ${summary}`);
    } else {
      toast(`${res.spell} cast`);
    }
    hideModal();
    await (window as any).showCombatTracker?.();
  } catch (e: unknown) { toast(e instanceof Error ? e.message : String(e), true); }
});

export async function refreshCombatLog(): Promise<void> {
  const panel = document.getElementById('combatLogPanel');
  if (!panel) return;
  try {
    const cid = (currentCampaign as any)?.id;
    const q = cid ? `?campaign_id=${cid}&limit=50` : '?limit=50';
    const entries = await api<any[]>('GET', `/api/combat-log${q}`);
    if (!entries.length) {
      panel.innerHTML = '<div class="text-muted small fst-italic mt-3">No combat log entries.</div>';
      return;
    }
    panel.innerHTML = '<h6 class="mt-3">Combat Log</h6>' + entries.map((e: any) => `
      <div class="small border rounded p-2 mb-1">
        <span class="fw-bold">${esc(e.actor_name)}</span> ${esc(e.action)} <span class="fw-bold">${esc(e.target_name || '')}</span>
        ${e.damage ? `<span class="badge bg-danger ms-1">${e.damage} ${esc(e.damage_type || '')}</span>` : ''}
        ${e.healing ? `<span class="badge bg-success ms-1">+${e.healing} HP</span>` : ''}
        ${e.roll_expression ? `<span class="text-muted ms-1">${esc(e.roll_expression)}=${e.roll_total}</span>` : ''}
        ${e.is_critical ? '<span class="badge bg-warning ms-1">crit</span>' : ''}
        ${e.condition_applied ? `<span class="badge bg-info ms-1">${esc(e.condition_applied)}</span>` : ''}
        <div class="text-muted">${esc(e.description || '')}</div>
      </div>
    `).join('');
  } catch {
    panel.innerHTML = '<div class="text-muted small">Could not load combat log.</div>';
  }
}

expose('refreshCombatLog', refreshCombatLog);
