/**
 * Rules & Quick Reference view.
 *
 * Renders GET /api/quickref (an array of {title, icon, entries}) into
 * #rulesView with instant client-side filtering, section chips, and
 * loading/error/empty states. Every listener is attached to nodes created
 * for the current render, so re-showing the view never leaves handlers behind.
 */
import { api } from './lib/api';
import { esc, attrEscape } from './lib/dom';
import { expose } from './lib/expose';
import { showView } from './navigation';

interface QuickRefEntry {
  name: string;
  description: string;
  source: string;
}

interface RuleSection {
  key: string;
  title: string;
  icon: string;
  entries: QuickRefEntry[];
}

interface FilteredSection {
  section: RuleSection;
  entries: QuickRefEntry[];
}

let sections: RuleSection[] = [];
let activeSection: string | null = null;
let query = '';
let loaded = false;
let firstPaint = false;
let loadToken = 0;

// ─── Helpers ───

function errorMessage(e: unknown): string {
  if (e instanceof Error && e.message) return e.message;
  return 'Something went wrong while loading the reference.';
}

function slugify(value: string): string {
  return value
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '') || 'section';
}

function uniqueKey(base: string, used: Set<string>): string {
  let key = base;
  let n = 2;
  while (used.has(key)) key = `${base}-${n++}`;
  used.add(key);
  return key;
}

function safeIcon(raw: unknown): string {
  const value = typeof raw === 'string' ? raw.trim() : '';
  if (!value || !/^[a-zA-Z0-9 _-]+$/.test(value)) return 'fa-solid fa-book-open';
  return /(^|\s)fa-(solid|regular|brands|light|thin|duotone)(\s|$)/.test(value)
    ? value
    : `fa-solid ${value}`;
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
    out += `<mark class="rules-mark">${esc(text.slice(idx, idx + q.length))}</mark>`;
    i = idx + q.length;
  }
  return out;
}

function normalizeSections(raw: unknown): RuleSection[] {
  let list: unknown[] = [];
  if (Array.isArray(raw)) {
    list = raw;
  } else if (raw && typeof raw === 'object') {
    const obj = raw as Record<string, unknown>;
    if (Array.isArray(obj['sections'])) list = obj['sections'];
    else if (Array.isArray(obj['entries'])) list = [raw];
    else list = Object.values(obj);
  }

  const usedKeys = new Set<string>();
  const out: RuleSection[] = [];
  for (const item of list) {
    if (!item || typeof item !== 'object') continue;
    const rec = item as Record<string, unknown>;
    const rawTitle = typeof rec['title'] === 'string' ? rec['title'].trim() : '';
    const title = rawTitle || 'Untitled section';
    const rawEntries = Array.isArray(rec['entries']) ? rec['entries'] : [];
    const entries: QuickRefEntry[] = [];
    for (const ent of rawEntries) {
      if (!ent || typeof ent !== 'object') continue;
      const er = ent as Record<string, unknown>;
      const name = typeof er['name'] === 'string' ? er['name'].trim() : '';
      if (!name) continue;
      entries.push({
        name,
        description: typeof er['description'] === 'string' ? er['description'] : '',
        source: typeof er['source'] === 'string' ? er['source'].trim() : '',
      });
    }
    if (!entries.length) continue;
    out.push({
      key: uniqueKey(slugify(title), usedKeys),
      title,
      icon: safeIcon(rec['icon']),
      entries,
    });
  }
  return out;
}

function filteredSections(): FilteredSection[] {
  const needle = query.trim().toLowerCase();
  return sections.map((section) => {
    const entries = needle
      ? section.entries.filter(
          (e) =>
            e.name.toLowerCase().includes(needle) ||
            e.description.toLowerCase().includes(needle),
        )
      : section.entries;
    return { section, entries };
  });
}

// ─── HTML builders ───

function skeletonHtml(): string {
  const card = `<div class="rules-skeleton-card" aria-hidden="true">
    <div class="rules-skeleton-line rules-skeleton-title"></div>
    <div class="rules-skeleton-line"></div>
    <div class="rules-skeleton-line rules-skeleton-short"></div>
    <div class="rules-skeleton-line"></div>
    <div class="rules-skeleton-line rules-skeleton-mid"></div>
  </div>`;
  return `<div class="rules-skeleton" aria-hidden="true">${card}${card}${card}${card}</div>
    <p class="rules-visually-hidden">Loading rules…</p>`;
}

function entryHtml(entry: QuickRefEntry, needle: string): string {
  return `<li class="rules-entry">
    <div class="rules-entry-body">
      <h3 class="rules-entry-name">${highlight(entry.name, needle)}</h3>
      <p class="rules-entry-desc">${highlight(entry.description, needle)}</p>
    </div>
    ${entry.source ? `<span class="rules-source">${esc(entry.source)}</span>` : ''}
  </li>`;
}

function sectionHtml(fs: FilteredSection, needle: string): string {
  const { section, entries } = fs;
  return `<section class="rules-section" id="rules-section-${section.key}" data-testid="rules-section" data-section="${attrEscape(section.key)}" aria-labelledby="rules-section-title-${section.key}">
    <header class="rules-section-head">
      <span class="rules-section-icon" aria-hidden="true"><i class="${attrEscape(section.icon)}"></i></span>
      <h2 class="rules-section-title" id="rules-section-title-${section.key}">${esc(section.title)}</h2>
      <span class="rules-section-count" title="${entries.length} entries">${entries.length}</span>
    </header>
    <ul class="rules-entries" role="list">
      ${entries.map((e) => entryHtml(e, needle)).join('')}
    </ul>
  </section>`;
}

function emptyStateHtml(hasQuery: boolean): string {
  if (hasQuery) {
    return `<div class="rules-state" data-testid="rules-empty">
      <span class="rules-state-icon" aria-hidden="true"><i class="fa-solid fa-magnifying-glass"></i></span>
      <h2>No rules match “${esc(query.trim())}”</h2>
      <p>Try a condition name, an action, a damage type or a skill — or clear the search to browse everything.</p>
      <button type="button" class="rules-btn rules-btn-ghost" data-rules-clear>Clear search</button>
    </div>`;
  }
  return `<div class="rules-state" data-testid="rules-empty">
    <span class="rules-state-icon" aria-hidden="true"><i class="fa-solid fa-book-open"></i></span>
    <h2>No reference sections yet</h2>
    <p>The quick reference has no entries to show right now. Try again in a moment.</p>
  </div>`;
}

function errorStateHtml(message: string): string {
  return `<div class="rules-state rules-state-error" data-testid="rules-error" role="alert">
    <span class="rules-state-icon" aria-hidden="true"><i class="fa-solid fa-triangle-exclamation"></i></span>
    <h2>Couldn’t load the rules</h2>
    <p>${esc(message)}</p>
    <button type="button" class="rules-btn" id="rulesRetry" data-testid="rules-retry">
      <i class="fa-solid fa-rotate-right" aria-hidden="true"></i> Try again
    </button>
  </div>`;
}

function shellHtml(): string {
  return `<div class="rules-page" data-testid="rules-view">
    <div class="rules-shell">
      <header class="rules-hero">
        <div class="rules-hero-text">
          <p class="rules-eyebrow"><span class="rules-eyebrow-rule" aria-hidden="true"></span>Table Reference</p>
          <h1 class="rules-title">Rules &amp; Quick Reference</h1>
          <p class="rules-subtitle">Conditions, combat actions, damage types, skills and more — searchable at a moment’s notice, so the table never waits on a rulebook.</p>
        </div>
        <div class="rules-search">
          <label class="rules-visually-hidden" for="rulesSearch">Filter rules</label>
          <i class="fa-solid fa-magnifying-glass rules-search-icon" aria-hidden="true"></i>
          <input type="search" id="rulesSearch" class="rules-search-input" data-testid="rules-search"
            placeholder="Search conditions, actions, skills…" autocomplete="off" spellcheck="false"
            aria-label="Filter rules by name or description">
          <button type="button" class="rules-search-clear" id="rulesClear" data-rules-clear aria-label="Clear search" hidden>
            <i class="fa-solid fa-xmark" aria-hidden="true"></i>
          </button>
        </div>
      </header>
      <div class="rules-toolbar">
        <nav class="rules-chips" id="rulesChips" aria-label="Quick reference sections"></nav>
        <div class="rules-status" id="rulesStatus" data-testid="rules-status" role="status" aria-live="polite"></div>
      </div>
      <div class="rules-list" id="rulesList" data-testid="rules-list" aria-busy="true"></div>
    </div>
  </div>`;
}

// ─── Rendering ───

function updateClearButton(root: HTMLElement): void {
  const input = root.querySelector<HTMLInputElement>('#rulesSearch');
  const clear = root.querySelector<HTMLButtonElement>('#rulesClear');
  if (clear) clear.hidden = !(input && input.value.trim());
}

function paint(root: HTMLElement): void {
  const listEl = root.querySelector<HTMLElement>('#rulesList');
  const chipsEl = root.querySelector<HTMLElement>('#rulesChips');
  const statusEl = root.querySelector<HTMLElement>('#rulesStatus');
  if (!listEl || !chipsEl || !statusEl) return;

  if (activeSection && !sections.some((s) => s.key === activeSection)) activeSection = null;

  const needle = query.trim().toLowerCase();
  const allFiltered = filteredSections();
  const matchedTotal = allFiltered.reduce((sum, f) => sum + f.entries.length, 0);
  const totalEntries = sections.reduce((sum, s) => sum + s.entries.length, 0);
  const visible = activeSection
    ? allFiltered.filter((f) => f.section.key === activeSection)
    : allFiltered;
  const visibleTotal = visible.reduce((sum, f) => sum + f.entries.length, 0);

  // Section chips (counts follow the current search).
  const allLabel = activeSection === null ? 'is-active' : '';
  chipsEl.innerHTML = `
    <button type="button" class="rules-chip ${allLabel}" data-testid="rules-chip" data-rules-chip=""
      aria-pressed="${activeSection === null}">
      All <span class="rules-chip-count">${matchedTotal}</span>
    </button>
    ${allFiltered
      .map((f) => {
        const isActive = activeSection === f.section.key;
        return `<button type="button" class="rules-chip ${isActive ? 'is-active' : ''}" data-testid="rules-chip"
            data-rules-chip="${attrEscape(f.section.key)}" aria-pressed="${isActive}">
            <i class="${attrEscape(f.section.icon)}" aria-hidden="true"></i> ${esc(f.section.title)}
            <span class="rules-chip-count">${f.entries.length}</span>
          </button>`;
      })
      .join('')}`;

  // Status line.
  if (!sections.length) {
    statusEl.textContent = '';
  } else if (needle) {
    const scope = activeSection
      ? ` in ${sections.find((s) => s.key === activeSection)?.title ?? ''}`
      : '';
    statusEl.textContent =
      matchedTotal === 0
        ? `No entries match “${query.trim()}”`
        : `Showing ${visibleTotal} of ${totalEntries} entries${scope}`;
  } else if (activeSection) {
    statusEl.textContent = `${visibleTotal} entries in ${
      sections.find((s) => s.key === activeSection)?.title ?? ''
    }`;
  } else {
    statusEl.textContent = `${totalEntries} entries across ${sections.length} ${
      sections.length === 1 ? 'section' : 'sections'
    }`;
  }

  // List.
  listEl.setAttribute('aria-busy', 'false');
  listEl.classList.toggle('rules-list-single', visible.length === 1);
  listEl.classList.toggle('rules-list-enter', firstPaint);
  firstPaint = false;
  if (!sections.length) {
    listEl.innerHTML = emptyStateHtml(false);
    return;
  }
  if (visibleTotal === 0) {
    // A section chip with zero entries while searching is still an empty result.
    listEl.innerHTML = emptyStateHtml(needle.length > 0);
    return;
  }
  listEl.innerHTML = visible.map((f) => sectionHtml(f, needle)).join('');
}

function renderLoading(root: HTMLElement): void {
  const listEl = root.querySelector<HTMLElement>('#rulesList');
  const chipsEl = root.querySelector<HTMLElement>('#rulesChips');
  const statusEl = root.querySelector<HTMLElement>('#rulesStatus');
  if (chipsEl) chipsEl.innerHTML = '';
  if (statusEl) statusEl.textContent = 'Loading rules…';
  if (listEl) {
    listEl.setAttribute('aria-busy', 'true');
    listEl.classList.remove('rules-list-single');
    listEl.innerHTML = skeletonHtml();
  }
}

async function fetchRules(host: HTMLElement): Promise<void> {
  const root = host.querySelector<HTMLElement>('.rules-page');
  if (!root) return;
  const token = ++loadToken;
  loaded = false;
  renderLoading(root);
  try {
    const raw = await api<unknown>('GET', '/api/quickref');
    if (token !== loadToken) return;
    sections = normalizeSections(raw);
    loaded = true;
    firstPaint = true;
    paint(root);
  } catch (e: unknown) {
    if (token !== loadToken) return;
    const listEl = root.querySelector<HTMLElement>('#rulesList');
    const statusEl = root.querySelector<HTMLElement>('#rulesStatus');
    const chipsEl = root.querySelector<HTMLElement>('#rulesChips');
    if (chipsEl) chipsEl.innerHTML = '';
    if (statusEl) statusEl.textContent = '';
    if (listEl) {
      listEl.setAttribute('aria-busy', 'false');
      listEl.classList.remove('rules-list-single');
      listEl.innerHTML = errorStateHtml(errorMessage(e));
    }
  }
}

function bindRules(host: HTMLElement): void {
  const root = host.querySelector<HTMLElement>('.rules-page');
  if (!root) return;
  const input = root.querySelector<HTMLInputElement>('#rulesSearch');

  input?.addEventListener('input', () => {
    query = input.value;
    // A new search spans every section, so drop any narrowed chip selection.
    activeSection = null;
    updateClearButton(root);
    if (loaded) paint(root);
  });

  root.addEventListener('click', (ev) => {
    const target = ev.target as HTMLElement | null;
    if (!target) return;

    if (target.closest('[data-rules-clear]')) {
      query = '';
      activeSection = null;
      if (input) {
        input.value = '';
        input.focus();
      }
      updateClearButton(root);
      if (loaded) paint(root);
      return;
    }

    const chip = target.closest<HTMLButtonElement>('[data-rules-chip]');
    if (chip) {
      const key = chip.dataset['rulesChip'] ?? '';
      activeSection = key === '' ? null : key;
      if (loaded) paint(root);
      return;
    }

    if (target.closest('#rulesRetry')) {
      void fetchRules(host);
    }
  });
}

// ─── Public entry ───

export async function showRules(): Promise<void> {
  // `rules` is registered as a view by the app shell.
  showView('rules' as any);
  const host = document.getElementById('rulesView');
  if (!host) return;

  sections = [];
  activeSection = null;
  query = '';
  loaded = false;
  firstPaint = false;
  host.innerHTML = shellHtml();
  bindRules(host);
  await fetchRules(host);
}

expose('showRules', showRules);
