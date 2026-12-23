/**
 * Homebrew Content Manager.
 *
 * Lists, creates, edits and deletes homebrew compendium entries through
 * GET/POST /api/homebrew/:type and PUT/DELETE /api/homebrew/:type/:id.
 * Supported types: races, classes, spells, feats, backgrounds, equipment,
 * monsters. Entries are saved with source=homebrew by the API.
 */
import { api } from './lib/api';
import { esc, attrEscape, showModal, hideModal, toast , confirmDialog} from './lib/dom';
import { expose } from './lib/expose';
import { showView } from './navigation';

type HbTypeKey = 'races' | 'classes' | 'spells' | 'feats' | 'backgrounds' | 'equipment' | 'monsters';

interface HbRow {
  id: number;
  name: string;
  [key: string]: unknown;
}

type HbFieldKind = 'text' | 'textarea' | 'number' | 'json';

interface HbFieldDef {
  key: string;
  label: string;
  kind: HbFieldKind;
  placeholder?: string;
  help?: string;
  fallback?: string;
  step?: string;
  required?: boolean;
  wide?: boolean;
}

interface HbTypeDef {
  key: HbTypeKey;
  label: string;
  singular: string;
  icon: string;
  fields: HbFieldDef[];
}

// ─── Type configuration (matches the compendium_* table columns) ───

const HB_TYPES: HbTypeDef[] = [
  {
    key: 'races',
    label: 'Races',
    singular: 'Race',
    icon: 'fa-solid fa-users',
    fields: [
      { key: 'name', label: 'Name', kind: 'text', required: true, placeholder: 'e.g. Ashborn' },
      { key: 'description', label: 'Description', kind: 'textarea', wide: true, placeholder: 'Appearance, culture and lore…' },
      { key: 'size', label: 'Size', kind: 'text', fallback: 'Medium', placeholder: 'Medium' },
      { key: 'speed', label: 'Speed (ft.)', kind: 'number', fallback: '30', step: '1' },
      { key: 'languages', label: 'Languages', kind: 'text', placeholder: 'Common, Elvish' },
      { key: 'ability_bonuses', label: 'Ability bonuses', kind: 'json', fallback: '{}', placeholder: '{"str": 2, "dex": 1}', help: 'JSON object of ability score bonuses.' },
      { key: 'traits', label: 'Traits', kind: 'json', fallback: '{}', placeholder: '{"Darkvision": "60 ft."}', help: 'JSON object of racial traits.' },
      { key: 'source_page', label: 'Source page', kind: 'text', placeholder: 'Homebrew' },
    ],
  },
  {
    key: 'classes',
    label: 'Classes',
    singular: 'Class',
    icon: 'fa-solid fa-shield-halved',
    fields: [
      { key: 'name', label: 'Name', kind: 'text', required: true, placeholder: 'e.g. Runewright' },
      { key: 'description', label: 'Description', kind: 'textarea', wide: true, placeholder: 'Role, fantasy and features…' },
      { key: 'hit_die', label: 'Hit die', kind: 'number', fallback: '8', step: '1', placeholder: '8' },
      { key: 'primary_ability', label: 'Primary ability', kind: 'text', placeholder: 'Strength, Constitution' },
      { key: 'saving_throws', label: 'Saving throws', kind: 'json', fallback: '[]', placeholder: '["str", "con"]', help: 'JSON array of saving throw abilities.' },
      { key: 'spellcasting_ability', label: 'Spellcasting ability', kind: 'text', placeholder: 'Intelligence' },
      { key: 'proficiencies', label: 'Proficiencies', kind: 'json', fallback: '{}', placeholder: '{"armor": "Light, Medium"}', help: 'JSON object of proficiencies.' },
      { key: 'source_page', label: 'Source page', kind: 'text', placeholder: 'Homebrew' },
    ],
  },
  {
    key: 'spells',
    label: 'Spells',
    singular: 'Spell',
    icon: 'fa-solid fa-wand-sparkles',
    fields: [
      { key: 'name', label: 'Name', kind: 'text', required: true, placeholder: 'e.g. Ember Lash' },
      { key: 'level', label: 'Level', kind: 'number', fallback: '0', step: '1', placeholder: '0 = cantrip' },
      { key: 'school', label: 'School', kind: 'text', placeholder: 'Evocation' },
      { key: 'casting_time', label: 'Casting time', kind: 'text', placeholder: '1 action' },
      { key: 'range', label: 'Range', kind: 'text', placeholder: '60 feet' },
      { key: 'components', label: 'Components', kind: 'text', placeholder: 'V, S, M' },
      { key: 'duration', label: 'Duration', kind: 'text', placeholder: 'Instantaneous' },
      { key: 'description', label: 'Description', kind: 'textarea', wide: true, placeholder: 'What the spell does…' },
      { key: 'higher_levels', label: 'At higher levels', kind: 'textarea', wide: true, placeholder: 'Additional effects when cast with a higher slot.' },
      { key: 'classes', label: 'Class list', kind: 'json', fallback: '[]', placeholder: '["wizard", "sorcerer"]', help: 'JSON array of classes that can learn this spell.' },
      { key: 'source_page', label: 'Source page', kind: 'text', placeholder: 'Homebrew' },
    ],
  },
  {
    key: 'feats',
    label: 'Feats',
    singular: 'Feat',
    icon: 'fa-solid fa-medal',
    fields: [
      { key: 'name', label: 'Name', kind: 'text', required: true, placeholder: 'e.g. Shield Breaker' },
      { key: 'description', label: 'Description', kind: 'textarea', wide: true, placeholder: 'What the feat grants…' },
      { key: 'prerequisites', label: 'Prerequisites', kind: 'json', fallback: '[]', placeholder: '["Strength 13+"]', help: 'JSON array of prerequisite strings.' },
      { key: 'source_page', label: 'Source page', kind: 'text', placeholder: 'Homebrew' },
    ],
  },
  {
    key: 'backgrounds',
    label: 'Backgrounds',
    singular: 'Background',
    icon: 'fa-solid fa-scroll',
    fields: [
      { key: 'name', label: 'Name', kind: 'text', required: true, placeholder: 'e.g. Lantern Keeper' },
      { key: 'description', label: 'Description', kind: 'textarea', wide: true, placeholder: 'Where the character came from…' },
      { key: 'feature_name', label: 'Feature name', kind: 'text', placeholder: 'Keeper’s Lantern' },
      { key: 'source_page', label: 'Source page', kind: 'text', placeholder: 'Homebrew' },
      { key: 'feature_description', label: 'Feature description', kind: 'textarea', wide: true, placeholder: 'What the background feature does…' },
      { key: 'proficiencies', label: 'Proficiencies', kind: 'json', fallback: '{}', placeholder: '{"skills": ["perception"]}', help: 'JSON object of proficiencies and tools.' },
    ],
  },
  {
    key: 'equipment',
    label: 'Equipment',
    singular: 'Equipment',
    icon: 'fa-solid fa-bag-shopping',
    fields: [
      { key: 'name', label: 'Name', kind: 'text', required: true, placeholder: 'e.g. Wayfarer’s Lantern' },
      { key: 'category', label: 'Category', kind: 'text', placeholder: 'Weapon, Armor, Gear…' },
      { key: 'item_type', label: 'Item type', kind: 'text', placeholder: 'Wondrous item' },
      { key: 'item_rarity', label: 'Rarity', kind: 'text', placeholder: 'Common' },
      { key: 'weight', label: 'Weight (lb.)', kind: 'number', fallback: '0', step: '0.01' },
      { key: 'cost', label: 'Cost', kind: 'json', fallback: '{}', placeholder: '{"gp": 25}', help: 'JSON object for the cost (e.g. gp, sp, cp).' },
      { key: 'description', label: 'Description', kind: 'textarea', wide: true, placeholder: 'What the item is and does…' },
      { key: 'source_page', label: 'Source page', kind: 'text', placeholder: 'Homebrew' },
    ],
  },
  {
    key: 'monsters',
    label: 'Monsters',
    singular: 'Monster',
    icon: 'fa-solid fa-dragon',
    fields: [
      { key: 'name', label: 'Name', kind: 'text', required: true, placeholder: 'e.g. Fen Wisp' },
      { key: 'type', label: 'Creature type', kind: 'text', placeholder: 'humanoid, undead…' },
      { key: 'size', label: 'Size', kind: 'text', fallback: 'Medium', placeholder: 'Medium' },
      { key: 'cr', label: 'Challenge rating', kind: 'text', fallback: '0', placeholder: '1/4' },
      { key: 'ac', label: 'Armor class', kind: 'number', fallback: '10', step: '1' },
      { key: 'hp', label: 'Hit points', kind: 'number', fallback: '1', step: '1' },
      { key: 'str', label: 'STR', kind: 'number', fallback: '10', step: '1' },
      { key: 'dex', label: 'DEX', kind: 'number', fallback: '10', step: '1' },
      { key: 'con', label: 'CON', kind: 'number', fallback: '10', step: '1' },
      { key: 'int_', label: 'INT', kind: 'number', fallback: '10', step: '1' },
      { key: 'wis', label: 'WIS', kind: 'number', fallback: '10', step: '1' },
      { key: 'cha', label: 'CHA', kind: 'number', fallback: '10', step: '1' },
      { key: 'description', label: 'Description', kind: 'textarea', wide: true, placeholder: 'Appearance and lore…' },
      { key: 'actions', label: 'Actions', kind: 'textarea', wide: true, placeholder: 'Attacks and abilities used in combat…' },
      { key: 'special_abilities', label: 'Special abilities', kind: 'textarea', wide: true, placeholder: 'Traits that apply at all times…' },
      { key: 'legendary_actions', label: 'Legendary actions', kind: 'textarea', wide: true },
      { key: 'senses', label: 'Senses', kind: 'text', placeholder: 'Darkvision 60 ft.' },
      { key: 'languages', label: 'Languages', kind: 'text', placeholder: 'Common' },
    ],
  },
];

const RESERVED_EXTRA_KEYS = new Set(['id', 'source', 'is_homebrew', 'name', 'created_at', 'updated_at']);

// ─── State ───

let activeType: HbTypeKey = 'races';
let hbQuery = '';
let hbToken = 0;
let cache: Partial<Record<HbTypeKey, HbRow[]>> = {};
let hbErrors: Partial<Record<HbTypeKey, string>> = {};

// ─── Helpers ───

function typeDef(key: HbTypeKey): HbTypeDef {
  return HB_TYPES.find((t) => t.key === key) ?? HB_TYPES[0]!;
}

function errorMessage(e: unknown): string {
  if (e instanceof Error && e.message) return e.message;
  return 'Something went wrong. Please try again.';
}

function truncate(text: string, max: number): string {
  const clean = text.trim();
  return clean.length > max ? `${clean.slice(0, max).trimEnd()}…` : clean;
}

function highlight(text: string, needle: string): string {
  if (!needle || !text) return esc(text);
  const lower = text.toLowerCase();
  const q = needle.toLowerCase();
  if (!q) return esc(text);
  let out = '';
  let i = 0;
  while (i < text.length) {
    const idx = lower.indexOf(q, i);
    if (idx === -1) {
      out += esc(text.slice(i));
      break;
    }
    out += esc(text.slice(i, idx));
    out += `<mark class="hb-mark">${esc(text.slice(idx, idx + q.length))}</mark>`;
    i = idx + q.length;
  }
  return out;
}

function formatList(value: unknown): string {
  if (Array.isArray(value)) return value.map((v) => String(v)).join(', ');
  if (typeof value === 'string') {
    const s = value.trim();
    if (!s || s === '[]' || s === '{}') return '';
    if (s.startsWith('[')) {
      try {
        const parsed: unknown = JSON.parse(s);
        if (Array.isArray(parsed)) return parsed.map((v) => String(v)).join(', ');
      } catch {
        // fall through to raw text
      }
    }
    return s;
  }
  return '';
}

function shortDescription(row: HbRow): string {
  const candidates = [row['description'], row['feature_description'], row['special_abilities'], row['actions']];
  for (const c of candidates) {
    if (typeof c === 'string' && c.trim()) return c.trim();
  }
  return '';
}

function metaParts(type: HbTypeKey, row: HbRow): string[] {
  const out: string[] = [];
  const add = (label: string, value: unknown): void => {
    if (value === undefined || value === null) return;
    const s = String(value).trim();
    if (s) out.push(`${label}: ${s}`);
  };
  const v = (key: string): unknown => row[key];

  switch (type) {
    case 'races':
      add('Size', v('size'));
      if (v('speed') !== undefined) out.push(`Speed ${String(v('speed'))} ft.`);
      break;
    case 'classes':
      if (v('hit_die') !== undefined) out.push(`Hit die d${String(v('hit_die'))}`);
      add('Primary ability', v('primary_ability'));
      break;
    case 'spells': {
      if (v('level') !== undefined) {
        const level = Number(v('level'));
        out.push(level > 0 ? `Level ${level}` : 'Cantrip');
      }
      add('School', v('school'));
      add('Casting time', v('casting_time'));
      break;
    }
    case 'feats': {
      const prereq = formatList(v('prerequisites'));
      if (prereq) out.push(`Prerequisites: ${prereq}`);
      break;
    }
    case 'backgrounds':
      add('Feature', v('feature_name'));
      break;
    case 'equipment':
      add('Category', v('category'));
      if (v('weight') !== undefined && Number(v('weight')) > 0) out.push(`${String(v('weight'))} lb`);
      add('Rarity', v('item_rarity'));
      break;
    case 'monsters': {
      add('CR', v('cr'));
      if (v('ac') !== undefined) out.push(`AC ${String(v('ac'))}`);
      if (v('hp') !== undefined) out.push(`HP ${String(v('hp'))}`);
      const kind = [v('size'), v('type')].filter((x) => x !== undefined && x !== null && String(x).trim()).map(String).join(' ');
      add('Type', kind);
      break;
    }
  }
  return out;
}

function searchBlob(row: HbRow): string {
  const parts: string[] = [];
  for (const [key, value] of Object.entries(row)) {
    if (key === 'id' || key === 'source' || key === 'is_homebrew') continue;
    if (value === null || value === undefined) continue;
    if (typeof value === 'string') parts.push(value);
    else if (typeof value === 'number' || typeof value === 'boolean') parts.push(String(value));
  }
  return parts.join(' ').toLowerCase();
}

function normalizeRows(raw: unknown): HbRow[] {
  let list: unknown[] = [];
  if (Array.isArray(raw)) {
    list = raw;
  } else if (raw && typeof raw === 'object') {
    const obj = raw as Record<string, unknown>;
    const maybe = obj['items'] ?? obj['entries'] ?? obj['data'];
    if (Array.isArray(maybe)) list = maybe;
  }
  const rows: HbRow[] = [];
  for (const item of list) {
    if (!item || typeof item !== 'object') continue;
    const rec = item as Record<string, unknown>;
    const id = Number(rec['id']);
    if (!Number.isFinite(id)) continue;
    const name = typeof rec['name'] === 'string' && rec['name'].trim() ? rec['name'] : 'Unnamed';
    const row: HbRow = { id, name };
    for (const [key, value] of Object.entries(rec)) {
      if (key === 'id' || key === 'name') continue;
      row[key] = value;
    }
    rows.push(row);
  }
  return rows;
}

// ─── HTML builders ───

function skeletonHtml(): string {
  const card = `<div class="hb-skeleton-card" aria-hidden="true">
    <div class="hb-skeleton-line hb-skeleton-title"></div>
    <div class="hb-skeleton-line"></div>
    <div class="hb-skeleton-line hb-skeleton-short"></div>
  </div>`;
  return `<div class="hb-skeleton" aria-hidden="true">${card}${card}${card}${card}</div>
    <p class="hb-visually-hidden">Loading homebrew…</p>`;
}

function tabsHtml(): string {
  return HB_TYPES.map((t) => {
    const active = t.key === activeType;
    return `<button type="button" class="hb-tab${active ? ' is-active' : ''}" role="tab" id="hbTab-${t.key}"
        data-hb-type="${t.key}" data-testid="homebrew-type-tab" aria-selected="${active}"
        aria-controls="hbList" tabindex="${active ? '0' : '-1'}">
        <i class="${attrEscape(t.icon)}" aria-hidden="true"></i>
        <span>${esc(t.label)}</span>
        <span class="hb-tab-count" data-hb-count="${t.key}" aria-hidden="true">…</span>
      </button>`;
  }).join('');
}

function shellHtml(): string {
  return `<div class="homebrew-page" id="hbRoot" data-testid="homebrew-view">
    <div class="hb-shell">
      <header class="hb-hero">
        <div class="hb-hero-text">
          <p class="hb-eyebrow"><span class="hb-eyebrow-rule" aria-hidden="true"></span>GM’s Workshop</p>
          <h1 class="hb-title">Homebrew Content</h1>
          <p class="hb-subtitle">Homebrew entries are saved with <code>source=homebrew</code> and can replace or extend the SRD content in your campaign. Draft a race, spell, monster or item here and it is ready to use at the table.</p>
        </div>
        <button type="button" class="hb-btn hb-btn-gold" id="hbNewBtn" data-hb-new data-testid="homebrew-new-btn">
          <i class="fa-solid fa-plus" aria-hidden="true"></i> New Homebrew
        </button>
      </header>
      <div class="hb-tabs" id="hbTabs" role="tablist" aria-label="Homebrew content types" data-testid="homebrew-type-tabs">
        ${tabsHtml()}
      </div>
      <div class="hb-controls">
        <div class="hb-search">
          <label class="hb-visually-hidden" for="hbSearch">Filter homebrew content</label>
          <i class="fa-solid fa-magnifying-glass hb-search-icon" aria-hidden="true"></i>
          <input type="search" id="hbSearch" class="hb-search-input" data-testid="homebrew-search"
            placeholder="Search homebrew entries…" autocomplete="off" spellcheck="false"
            aria-label="Filter homebrew entries">
          <button type="button" class="hb-search-clear" id="hbSearchClear" data-hb-clear aria-label="Clear search" hidden>
            <i class="fa-solid fa-xmark" aria-hidden="true"></i>
          </button>
        </div>
        <div class="hb-status" id="hbStatus" data-testid="homebrew-status" role="status" aria-live="polite"></div>
      </div>
      <div class="hb-list" id="hbList" data-testid="homebrew-list" role="tabpanel"
        aria-labelledby="hbTab-${activeType}" aria-live="polite" aria-busy="true"></div>
    </div>
  </div>`;
}

function rowHtml(type: HbTypeKey, row: HbRow, needle: string): string {
  const name = row.name || 'Unnamed';
  const desc = shortDescription(row);
  const meta = metaParts(type, row);
  const id = Number(row.id);
  return `<article class="hb-row" data-testid="homebrew-row" data-id="${id}">
    <div class="hb-row-main">
      <div class="hb-row-title-line">
        <h3 class="hb-row-name">${highlight(truncate(name, 120), needle)}</h3>
        <span class="hb-badge hb-badge-homebrew"><i class="fa-solid fa-flask" aria-hidden="true"></i>Homebrew</span>
      </div>
      ${meta.length ? `<p class="hb-row-meta">${meta.map((m) => `<span class="hb-meta-chip">${esc(m)}</span>`).join('')}</p>` : ''}
      ${desc ? `<p class="hb-row-desc">${highlight(truncate(desc, 240), needle)}</p>` : ''}
    </div>
    <div class="hb-row-actions">
      <button type="button" class="hb-icon-btn" data-hb-action="edit" data-hb-id="${id}" data-testid="homebrew-edit"
        aria-label="Edit ${attrEscape(name)}" title="Edit"><i class="fa-solid fa-pen" aria-hidden="true"></i></button>
      <button type="button" class="hb-icon-btn hb-icon-btn-danger" data-hb-action="delete" data-hb-id="${id}" data-testid="homebrew-delete"
        aria-label="Delete ${attrEscape(name)}" title="Delete"><i class="fa-solid fa-trash-can" aria-hidden="true"></i></button>
    </div>
  </article>`;
}

function emptyHtml(def: HbTypeDef): string {
  return `<div class="hb-state" data-testid="homebrew-empty">
    <span class="hb-state-icon" aria-hidden="true"><i class="fa-solid fa-feather-pointed"></i></span>
    <h3>No homebrew ${esc(def.label.toLowerCase())} yet</h3>
    <p>Write your first ${esc(def.singular.toLowerCase())} and it will appear here, marked as Homebrew and available alongside SRD content.</p>
    <button type="button" class="hb-btn hb-btn-gold" data-hb-new>
      <i class="fa-solid fa-plus" aria-hidden="true"></i> New Homebrew ${esc(def.singular)}
    </button>
  </div>`;
}

function emptySearchHtml(def: HbTypeDef): string {
  return `<div class="hb-state" data-testid="homebrew-empty">
    <span class="hb-state-icon" aria-hidden="true"><i class="fa-solid fa-magnifying-glass"></i></span>
    <h3>No matches</h3>
    <p>No homebrew ${esc(def.label.toLowerCase())} match “${esc(hbQuery.trim())}”.</p>
    <button type="button" class="hb-btn hb-btn-ghost" data-hb-clear>Clear search</button>
  </div>`;
}

function errorHtml(def: HbTypeDef, message: string): string {
  return `<div class="hb-state hb-state-error" data-testid="homebrew-error" role="alert">
    <span class="hb-state-icon" aria-hidden="true"><i class="fa-solid fa-triangle-exclamation"></i></span>
    <h3>Couldn’t load homebrew ${esc(def.label.toLowerCase())}</h3>
    <p>${esc(message)}</p>
    <button type="button" class="hb-btn" data-hb-action="retry" data-testid="homebrew-retry">
      <i class="fa-solid fa-rotate-right" aria-hidden="true"></i> Try again
    </button>
  </div>`;
}

// ─── List rendering ───

function updateTabCounts(): void {
  const root = document.getElementById('hbRoot');
  if (!root) return;
  for (const t of HB_TYPES) {
    const el = root.querySelector<HTMLElement>(`[data-hb-count="${t.key}"]`);
    if (!el) continue;
    const rows = cache[t.key];
    if (rows) el.textContent = String(rows.length);
    else if (hbErrors[t.key]) el.textContent = '!';
    else el.textContent = '…';
  }
}

function renderList(): void {
  const list = document.getElementById('hbList');
  if (!list) return;
  const def = typeDef(activeType);
  const status = document.getElementById('hbStatus');
  const rows = cache[activeType];
  const error = hbErrors[activeType];

  if (rows === undefined && error) {
    list.setAttribute('aria-busy', 'false');
    list.innerHTML = errorHtml(def, error);
    if (status) status.textContent = '';
    return;
  }
  if (rows === undefined) {
    list.setAttribute('aria-busy', 'true');
    list.innerHTML = skeletonHtml();
    if (status) status.textContent = `Loading ${def.label.toLowerCase()}…`;
    return;
  }

  list.setAttribute('aria-busy', 'false');
  const needle = hbQuery.trim().toLowerCase();
  const filtered = needle ? rows.filter((row) => searchBlob(row).includes(needle)) : rows;

  if (status) {
    const noun = rows.length === 1 ? def.singular.toLowerCase() : def.label.toLowerCase();
    status.textContent = needle
      ? `${filtered.length} of ${rows.length} ${def.label.toLowerCase()} match “${hbQuery.trim()}”`
      : `${rows.length} ${noun}`;
  }

  if (!filtered.length) {
    list.innerHTML = needle ? emptySearchHtml(def) : emptyHtml(def);
    return;
  }
  list.innerHTML = filtered.map((row) => rowHtml(activeType, row, needle)).join('');
}

function syncTabs(): void {
  const root = document.getElementById('hbRoot');
  if (!root) return;
  root.querySelectorAll<HTMLButtonElement>('[data-hb-type]').forEach((btn) => {
    const on = btn.dataset['hbType'] === activeType;
    btn.classList.toggle('is-active', on);
    btn.setAttribute('aria-selected', String(on));
    btn.setAttribute('tabindex', on ? '0' : '-1');
  });
  const list = document.getElementById('hbList');
  if (list) list.setAttribute('aria-labelledby', `hbTab-${activeType}`);
}

function selectType(key: HbTypeKey, focusTab: boolean): void {
  if (key !== activeType) {
    activeType = key;
    syncTabs();
    renderList();
  }
  if (focusTab) {
    const btn = document.getElementById(`hbTab-${key}`);
    btn?.focus();
  }
}

function updateClear(): void {
  const root = document.getElementById('hbRoot');
  if (!root) return;
  const input = root.querySelector<HTMLInputElement>('#hbSearch');
  const clear = root.querySelector<HTMLButtonElement>('#hbSearchClear');
  if (clear) clear.hidden = !(input && input.value.trim());
}

// ─── Data loading ───

async function loadType(type: HbTypeKey, token: number): Promise<void> {
  const hadError = Boolean(hbErrors[type]);
  delete hbErrors[type];
  if (hadError) updateTabCounts();
  if (cache[type] === undefined && type === activeType && token === hbToken) renderList();

  try {
    const raw = await api<unknown>('GET', `/api/homebrew/${type}`);
    if (token !== hbToken) return;
    cache[type] = normalizeRows(raw);
    updateTabCounts();
    if (type === activeType) renderList();
  } catch (e: unknown) {
    if (token !== hbToken) return;
    const msg = errorMessage(e);
    if (cache[type] === undefined) {
      hbErrors[type] = msg;
    } else {
      toast(`Could not refresh ${type}: ${msg}`, true);
    }
    updateTabCounts();
    if (type === activeType) renderList();
  }
}

// ─── Modal form ───

function fieldValueString(value: unknown, field: HbFieldDef): string {
  if (value === undefined || value === null) return field.fallback ?? '';
  if (typeof value === 'string') return value;
  if (typeof value === 'number' || typeof value === 'boolean') return String(value);
  try {
    return JSON.stringify(value);
  } catch {
    return String(value);
  }
}

function fieldHtml(field: HbFieldDef, value: string): string {
  const isName = field.key === 'name';
  const id = isName ? 'hbFormName' : `hbField-${field.key}`;
  const testid = isName ? ' data-testid="homebrew-form-name"' : '';
  const describedBy = field.help ? ` aria-describedby="${id}-help"` : '';
  const requiredAttr = field.required ? ' aria-required="true"' : '';
  const baseAttrs = `id="${id}" name="${attrEscape(field.key)}" data-hb-field="${attrEscape(field.key)}"${describedBy}${requiredAttr}${testid}`;
  const wideClass = field.wide || field.kind === 'textarea' || field.kind === 'json' ? ' hb-field-wide' : '';

  let control: string;
  if (field.kind === 'textarea' || field.kind === 'json') {
    const rows = field.kind === 'json' ? '2' : '3';
    const mono = field.kind === 'json' ? ' hb-mono' : '';
    const spellcheck = field.kind === 'json' ? ' spellcheck="false"' : '';
    control = `<textarea ${baseAttrs} class="hb-textarea${mono}" rows="${rows}"${spellcheck}
      placeholder="${attrEscape(field.placeholder || '')}">${esc(value)}</textarea>`;
  } else if (field.kind === 'number') {
    control = `<input type="number" ${baseAttrs} class="hb-input" inputmode="decimal"
      step="${attrEscape(field.step || '1')}" value="${attrEscape(value)}"
      placeholder="${attrEscape(field.placeholder || '')}">`;
  } else {
    control = `<input type="text" ${baseAttrs} class="hb-input" autocomplete="off"
      value="${attrEscape(value)}" placeholder="${attrEscape(field.placeholder || '')}">`;
  }

  return `<div class="hb-field${wideClass}">
    <label class="hb-label" for="${id}">${esc(field.label)}${field.required ? ' <span class="hb-required" aria-hidden="true">*</span>' : ''}</label>
    ${control}
    ${field.help ? `<p class="hb-help" id="${id}-help">${esc(field.help)}</p>` : ''}
  </div>`;
}

function extraFieldsJson(def: HbTypeDef, row: HbRow): string {
  const fieldKeys = new Set(def.fields.map((f) => f.key));
  const extra: Record<string, unknown> = {};
  for (const [key, value] of Object.entries(row)) {
    if (fieldKeys.has(key) || RESERVED_EXTRA_KEYS.has(key)) continue;
    if (def.key === 'monsters' && key === 'int') continue;
    if (value === undefined || value === null || value === '' || value === 0 || value === false) continue;
    extra[key] = value;
  }
  return Object.keys(extra).length ? JSON.stringify(extra, null, 2) : '';
}

function formHtml(def: HbTypeDef, values: Record<string, string>, extraJson: string, isEdit: boolean): string {
  const fields = def.fields.map((f) => fieldHtml(f, values[f.key] ?? '')).join('');
  const verb = isEdit ? 'Save changes' : 'Create entry';
  return `<div class="homebrew-page">
    <form class="hb-form" id="hbForm" data-testid="homebrew-form" novalidate>
      <div class="hb-form-head">
        <span class="hb-form-badge"><i class="${attrEscape(def.icon)}" aria-hidden="true"></i>${esc(def.label)}</span>
        <h3 class="hb-form-heading">${isEdit ? 'Edit' : 'New'} Homebrew ${esc(def.singular)}</h3>
        <p class="hb-form-sub">Fields marked <span class="hb-required" aria-hidden="true">*</span> are required. Entries are saved as <code>source: homebrew</code> and can replace or extend SRD content.</p>
      </div>
      <div class="hb-form-error" id="hbFormError" data-testid="homebrew-form-error" role="alert" hidden></div>
      <div class="hb-form-grid">${fields}</div>
      <details class="hb-advanced">
        <summary><i class="fa-solid fa-code" aria-hidden="true"></i> More fields (JSON)</summary>
        <div class="hb-advanced-body">
          <label class="hb-label" for="hbExtraFields">Additional columns (JSON object)</label>
          <textarea id="hbExtraFields" name="extra_fields" class="hb-textarea hb-mono" data-testid="homebrew-form-extra"
            rows="3" spellcheck="false" placeholder='{"publisher": "My Setting"}'>${esc(extraJson)}</textarea>
          <p class="hb-help">Optional. Keys are column names for this content type and must be valid JSON. Values override the fields above; <code>id</code>, <code>source</code> and <code>name</code> are managed for you.</p>
        </div>
      </details>
      <div class="hb-form-actions">
        <button type="button" class="hb-btn hb-btn-ghost" id="hbCancel" data-testid="homebrew-form-cancel">Cancel</button>
        <button type="submit" class="hb-btn hb-btn-gold" id="hbSubmit" data-testid="homebrew-form-submit">
          <i class="fa-solid fa-floppy-disk" aria-hidden="true"></i> ${verb}
        </button>
      </div>
    </form>
  </div>`;
}

function fieldControl(form: HTMLFormElement, key: string): HTMLElement | null {
  return form.querySelector<HTMLElement>(`[data-hb-field="${key}"]`);
}

function showFormError(form: HTMLFormElement, message: string, control?: HTMLElement | null): void {
  const box = form.querySelector<HTMLElement>('#hbFormError');
  if (box) {
    box.textContent = message;
    box.hidden = false;
  }
  if (control) {
    control.setAttribute('aria-invalid', 'true');
    control.focus();
  }
}

function clearFormError(form: HTMLFormElement): void {
  const box = form.querySelector<HTMLElement>('#hbFormError');
  if (box) {
    box.hidden = true;
    box.textContent = '';
  }
  form.querySelectorAll('[aria-invalid="true"]').forEach((el) => el.removeAttribute('aria-invalid'));
}

function openForm(type: HbTypeKey, row: HbRow | null): void {
  const def = typeDef(type);
  const values: Record<string, string> = {};
  for (const field of def.fields) {
    if (!row) {
      values[field.key] = field.fallback ?? '';
      continue;
    }
    let value: unknown = row[field.key];
    if (value === undefined && field.key === 'int_') value = row['int'];
    values[field.key] = fieldValueString(value, field);
  }
  const extra = row ? extraFieldsJson(def, row) : '';
  const isEdit = row !== null;

  showModal(
    isEdit ? `Edit Homebrew ${def.singular}` : `New Homebrew ${def.singular}`,
    formHtml(def, values, extra, isEdit),
  );

  const form = document.getElementById('hbForm') as HTMLFormElement | null;
  if (!form) return;
  form.addEventListener('submit', (ev) => {
    ev.preventDefault();
    void submitForm(form, def, row, type);
  });
  document.getElementById('hbCancel')?.addEventListener('click', () => hideModal());
  window.setTimeout(() => {
    if (typeof document === 'undefined') return;
    (document.getElementById('hbFormName') as HTMLInputElement | null)?.focus();
  }, 120);
}

function normalizeExtraValue(value: unknown): unknown {
  if (value === null) return null;
  if (typeof value === 'boolean') return value ? 1 : 0;
  if (typeof value === 'object') return JSON.stringify(value);
  return value;
}

async function submitForm(
  form: HTMLFormElement,
  def: HbTypeDef,
  editingRow: HbRow | null,
  type: HbTypeKey,
): Promise<void> {
  clearFormError(form);

  const raw: Record<string, string> = {};
  form.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>('[data-hb-field]').forEach((el) => {
    const key = el.dataset['hbField'];
    if (key) raw[key] = el.value;
  });

  const name = (raw['name'] ?? '').trim();
  if (!name) {
    showFormError(form, 'Name is required.', fieldControl(form, 'name'));
    return;
  }

  const isEdit = editingRow !== null;
  const payload: Record<string, unknown> = { name };

  for (const field of def.fields) {
    if (field.key === 'name') continue;
    const value = (raw[field.key] ?? '').trim();
    if (value === '') {
      if (field.fallback !== undefined) {
        payload[field.key] = field.kind === 'number' ? Number(field.fallback) : field.fallback;
      } else if (isEdit) {
        payload[field.key] = field.kind === 'number' ? 0 : '';
      }
      continue;
    }
    if (field.kind === 'json') {
      try {
        const parsed: unknown = JSON.parse(value);
        payload[field.key] = JSON.stringify(parsed);
      } catch {
        showFormError(form, `${field.label} must be valid JSON.`, fieldControl(form, field.key));
        return;
      }
    } else if (field.kind === 'number') {
      const n = Number(value);
      if (!Number.isFinite(n)) {
        showFormError(form, `${field.label} must be a number.`, fieldControl(form, field.key));
        return;
      }
      payload[field.key] = n;
    } else {
      payload[field.key] = value;
    }
  }

  const extraEl = form.querySelector<HTMLTextAreaElement>('#hbExtraFields');
  const extraText = extraEl?.value.trim() ?? '';
  if (extraText) {
    let parsed: unknown;
    try {
      parsed = JSON.parse(extraText);
    } catch {
      showFormError(form, 'More fields must be valid JSON.', extraEl);
      return;
    }
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      showFormError(form, 'More fields must be a JSON object, e.g. {"publisher": "My Setting"}.', extraEl);
      return;
    }
    for (const [key, value] of Object.entries(parsed as Record<string, unknown>)) {
      if (!/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(key)) {
        showFormError(form, `Field name “${key}” may only use letters, numbers and underscores.`, extraEl);
        return;
      }
      if (RESERVED_EXTRA_KEYS.has(key)) continue;
      payload[key] = normalizeExtraValue(value);
    }
  }

  const submitBtn = form.querySelector<HTMLButtonElement>('#hbSubmit');
  const originalLabel = submitBtn ? submitBtn.innerHTML : '';
  if (submitBtn) {
    submitBtn.disabled = true;
    submitBtn.innerHTML = '<i class="fa-solid fa-spinner fa-spin" aria-hidden="true"></i> Saving…';
  }

  try {
    if (isEdit && editingRow) {
      await api('PUT', `/api/homebrew/${type}/${editingRow.id}`, payload);
    } else {
      await api('POST', `/api/homebrew/${type}`, payload);
    }
    hideModal();
    toast(isEdit ? `${def.singular} updated` : `${def.singular} created`);
    if (!isEdit) {
      // A leftover search could hide the new row — show the full list again.
      hbQuery = '';
      const searchInput = document.getElementById('hbSearch') as HTMLInputElement | null;
      if (searchInput) searchInput.value = '';
      updateClear();
    }
    await loadType(type, hbToken);
  } catch (e: unknown) {
    const msg = errorMessage(e);
    if (form.isConnected) {
      if (submitBtn) {
        submitBtn.disabled = false;
        submitBtn.innerHTML = originalLabel;
      }
      showFormError(form, msg);
    }
    toast(msg, true);
  }
}

// ─── Delete ───

async function deleteRow(type: HbTypeKey, id: number): Promise<void> {
  const def = typeDef(type);
  const row = (cache[type] ?? []).find((r) => Number(r.id) === id);
  const name = row && typeof row.name === 'string' && row.name.trim() ? row.name.trim() : 'this entry';
  if (!(await confirmDialog(`Delete "${name}" from homebrew? This cannot be undone.`, { confirmLabel: 'Delete' }))) return;
  try {
    await api('DELETE', `/api/homebrew/${type}/${id}`);
    toast(`${def.singular} deleted`);
    await loadType(type, hbToken);
  } catch (e: unknown) {
    toast(errorMessage(e), true);
  }
}

// ─── Binding ───

function bindHomebrew(host: HTMLElement): void {
  const root = host.querySelector<HTMLElement>('.homebrew-page');
  if (!root) return;

  const tabs = root.querySelector<HTMLElement>('#hbTabs');
  tabs?.addEventListener('click', (ev) => {
    const btn = (ev.target as HTMLElement | null)?.closest<HTMLButtonElement>('[data-hb-type]');
    if (!btn) return;
    const type = btn.dataset['hbType'] as HbTypeKey | undefined;
    if (type) selectType(type, false);
  });
  tabs?.addEventListener('keydown', (ev) => {
    if (!['ArrowRight', 'ArrowLeft', 'Home', 'End'].includes(ev.key)) return;
    const current = (ev.target as HTMLElement | null)?.closest<HTMLButtonElement>('[data-hb-type]');
    if (!current) return;
    ev.preventDefault();
    const idx = HB_TYPES.findIndex((t) => t.key === activeType);
    let next = idx < 0 ? 0 : idx;
    if (ev.key === 'ArrowRight') next = (next + 1) % HB_TYPES.length;
    else if (ev.key === 'ArrowLeft') next = (next - 1 + HB_TYPES.length) % HB_TYPES.length;
    else if (ev.key === 'Home') next = 0;
    else if (ev.key === 'End') next = HB_TYPES.length - 1;
    const target = HB_TYPES[next];
    if (target) selectType(target.key, true);
  });

  const search = root.querySelector<HTMLInputElement>('#hbSearch');
  search?.addEventListener('input', () => {
    hbQuery = search.value;
    updateClear();
    renderList();
  });

  root.addEventListener('click', (ev) => {
    const target = ev.target as HTMLElement | null;
    if (!target) return;

    if (target.closest('[data-hb-new]')) {
      openForm(activeType, null);
      return;
    }
    if (target.closest('[data-hb-clear]')) {
      hbQuery = '';
      if (search) {
        search.value = '';
        search.focus();
      }
      updateClear();
      renderList();
      return;
    }
    const actionBtn = target.closest<HTMLButtonElement>('[data-hb-action]');
    if (!actionBtn) return;
    const action = actionBtn.dataset['hbAction'];
    const id = Number(actionBtn.dataset['hbId']);
    if (action === 'edit') {
      if (!Number.isFinite(id)) return;
      const row = (cache[activeType] ?? []).find((r) => Number(r.id) === id);
      if (row) openForm(activeType, row);
      return;
    }
    if (action === 'delete') {
      if (!Number.isFinite(id)) return;
      void deleteRow(activeType, id);
      return;
    }
    if (action === 'retry') {
      void loadType(activeType, hbToken);
    }
  });
}

// ─── Public entry ───

export async function showHomebrew(): Promise<void> {
  // `homebrew` is registered as a view by the app shell.
  showView('homebrew' as any);
  const host = document.getElementById('homebrewView');
  if (!host) return;

  const token = ++hbToken;
  activeType = 'races';
  hbQuery = '';
  cache = {};
  hbErrors = {};
  host.innerHTML = shellHtml();
  bindHomebrew(host);
  await Promise.all(HB_TYPES.map((t) => loadType(t.key, token)));
}

expose('showHomebrew', showHomebrew);
