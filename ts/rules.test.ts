import { describe, it, expect, vi, beforeEach } from 'vitest';

const mocks = vi.hoisted(() => ({
  api: vi.fn(),
  showView: vi.fn(),
}));

vi.mock('./lib/api', () => ({ api: mocks.api }));
vi.mock('./lib/dom', () => ({
  esc: (s: string | null | undefined) => {
    if (!s) return '';
    const d = document.createElement('div');
    d.textContent = s;
    return d.innerHTML;
  },
  attrEscape: (s: string | null | undefined) => {
    if (!s) return '';
    return String(s)
      .replace(/&/g, '&amp;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;');
  },
}));
vi.mock('./lib/expose', () => ({ expose: () => {} }));
vi.mock('./navigation', () => ({ showView: mocks.showView }));

import { showRules } from './rules';

const SAMPLE = [
  {
    title: 'Conditions',
    icon: 'fa-solid fa-heart-pulse',
    entries: [
      { name: 'Blinded', description: "Can't see and automatically fails sight checks.", source: 'PHB' },
      { name: 'Prone', description: 'Crawling costs extra movement.', source: '' },
    ],
  },
  {
    title: 'Combat',
    icon: 'fa-solid fa-swords',
    entries: [
      { name: 'Shove', description: 'Push a creature 5 feet away using Strength.', source: 'PHB' },
      { name: 'Grapple', description: 'Grab a creature so it cannot move.', source: '' },
    ],
  },
];

function setupDom(): void {
  document.body.innerHTML = '<div id="rulesView"></div>';
}

function listEl(): HTMLElement {
  return document.querySelector<HTMLElement>('[data-testid="rules-list"]')!;
}

function statusEl(): HTMLElement {
  return document.querySelector<HTMLElement>('[data-testid="rules-status"]')!;
}

function typeSearch(value: string): void {
  const input = document.querySelector<HTMLInputElement>('#rulesSearch')!;
  input.value = value;
  input.dispatchEvent(new Event('input', { bubbles: true }));
}

async function settle(): Promise<void> {
  for (let i = 0; i < 8; i++) await Promise.resolve();
}

beforeEach(() => {
  mocks.api.mockReset();
  mocks.showView.mockReset();
  setupDom();
});

describe('showRules', () => {
  it('shows the loading state while the request is pending', async () => {
    let resolveApi!: (value: unknown) => void;
    mocks.api.mockReturnValue(new Promise((resolve) => { resolveApi = resolve; }));

    const pending = showRules();
    expect(mocks.showView).toHaveBeenCalledWith('rules');
    expect(document.querySelector('[data-testid="rules-view"]')).not.toBeNull();
    expect(listEl().getAttribute('aria-busy')).toBe('true');
    expect(listEl().innerHTML).toContain('rules-skeleton');
    expect(statusEl().textContent).toBe('Loading rules…');

    resolveApi(SAMPLE);
    await pending;
    expect(listEl().getAttribute('aria-busy')).toBe('false');
  });

  it('renders sections, entries, counts and chips from GET /api/quickref', async () => {
    mocks.api.mockResolvedValue(SAMPLE);
    await showRules();

    expect(mocks.api).toHaveBeenCalledWith('GET', '/api/quickref');
    expect(listEl().querySelectorAll('[data-testid="rules-section"]')).toHaveLength(2);
    expect(listEl().textContent).toContain('Conditions');
    expect(listEl().textContent).toContain('Combat');
    expect(listEl().textContent).toContain('Blinded');
    expect(listEl().textContent).toContain('Prone');
    expect(listEl().textContent).toContain('Shove');
    expect(listEl().textContent).toContain('Grapple');
    expect(listEl().textContent).toContain('PHB');

    const chips = document.querySelectorAll<HTMLButtonElement>('[data-testid="rules-chip"]');
    expect(chips).toHaveLength(3);
    expect(chips[0]!.getAttribute('aria-pressed')).toBe('true');
    expect(chips[0]!.textContent).toContain('All');
    expect(chips[0]!.textContent).toContain('4');
    expect(statusEl().textContent).toBe('4 entries across 2 sections');
  });

  it('filters entries case-insensitively across sections, highlights matches and shows empty state', async () => {
    mocks.api.mockResolvedValue(SAMPLE);
    await showRules();

    typeSearch('PRONE');
    // Sections with zero matching entries are still rendered, but empty.
    expect(listEl().querySelectorAll('.rules-entry')).toHaveLength(1);
    expect(listEl().textContent).toContain('Prone');
    expect(listEl().textContent).not.toContain('Blinded');
    expect(listEl().textContent).not.toContain('Shove');
    expect(listEl().innerHTML).toContain('<mark class="rules-mark">Prone</mark>');
    expect(statusEl().textContent).toBe('Showing 1 of 4 entries');

    typeSearch('strength');
    expect(listEl().querySelectorAll('.rules-entry')).toHaveLength(1);
    expect(listEl().textContent).toContain('Shove');
    expect(listEl().textContent).not.toContain('Prone');
    expect(statusEl().textContent).toBe('Showing 1 of 4 entries');

    typeSearch('zzz-does-not-exist');
    expect(listEl().querySelector('[data-testid="rules-empty"]')).not.toBeNull();
    expect(listEl().textContent).toContain('No rules match');
    expect(statusEl().textContent).toBe('No entries match “zzz-does-not-exist”');

    // Clear from the empty-state button restores every section.
    listEl().querySelector<HTMLElement>('[data-rules-clear]')!.click();
    expect(document.querySelector<HTMLInputElement>('#rulesSearch')!.value).toBe('');
    expect(listEl().querySelectorAll('[data-testid="rules-section"]')).toHaveLength(2);
    expect(statusEl().textContent).toBe('4 entries across 2 sections');
  });

  it('clears a search with the header clear button and restores entries', async () => {
    mocks.api.mockResolvedValue(SAMPLE);
    await showRules();

    typeSearch('grapple');
    const clear = document.querySelector<HTMLButtonElement>('#rulesClear')!;
    expect(clear.hidden).toBe(false);
    clear.click();

    expect(document.querySelector<HTMLInputElement>('#rulesSearch')!.value).toBe('');
    expect(clear.hidden).toBe(true);
    expect(statusEl().textContent).toBe('4 entries across 2 sections');
  });

  it('filters by section chip with aria-pressed and resets on search', async () => {
    mocks.api.mockResolvedValue(SAMPLE);
    await showRules();

    const combatChip = document.querySelector<HTMLButtonElement>('[data-rules-chip="combat"]')!;
    combatChip.click();

    expect(listEl().querySelectorAll('[data-testid="rules-section"]')).toHaveLength(1);
    expect(listEl().textContent).toContain('Shove');
    expect(listEl().textContent).not.toContain('Blinded');
    expect(statusEl().textContent).toBe('2 entries in Combat');
    expect(document.querySelector('[data-rules-chip="combat"]')!.getAttribute('aria-pressed')).toBe('true');
    expect(document.querySelector('[data-rules-chip=""]')!.getAttribute('aria-pressed')).toBe('false');

    // A new search spans all sections again.
    typeSearch('prone');
    expect(document.querySelector('[data-rules-chip=""]')!.getAttribute('aria-pressed')).toBe('true');
    expect(document.querySelector('[data-rules-chip="combat"]')!.getAttribute('aria-pressed')).toBe('false');
    expect(listEl().textContent).toContain('Prone');

    // Clicking All restores the full list.
    document.querySelector<HTMLButtonElement>('[data-rules-chip=""]')!.click();
    expect(listEl().querySelectorAll('[data-testid="rules-section"]')).toHaveLength(2);
  });

  it('shows an error state with retry and refetches on retry', async () => {
    mocks.api.mockRejectedValueOnce(new Error('network down')).mockResolvedValueOnce(SAMPLE);
    await showRules();

    const error = listEl().querySelector('[data-testid="rules-error"]');
    expect(error).not.toBeNull();
    expect(listEl().textContent).toContain('network down');
    expect(listEl().getAttribute('aria-busy')).toBe('false');
    expect(statusEl().textContent).toBe('');

    document.querySelector<HTMLButtonElement>('#rulesRetry')!.click();
    await settle();

    expect(mocks.api).toHaveBeenCalledTimes(2);
    expect(listEl().querySelector('[data-testid="rules-error"]')).toBeNull();
    expect(listEl().querySelectorAll('[data-testid="rules-section"]')).toHaveLength(2);
    expect(listEl().textContent).toContain('Blinded');
  });

  it('falls back to a generic error message for non-Error rejections', async () => {
    mocks.api.mockRejectedValueOnce('oops');
    await showRules();
    expect(listEl().textContent).toContain('Something went wrong while loading the reference.');
  });

  it('escapes entry names, descriptions, sources, titles and icons (XSS)', async () => {
    mocks.api.mockResolvedValue([
      {
        title: '<b>Evil</b>',
        icon: '<script>alert(1)</script>',
        entries: [
          {
            name: '<script>alert(2)</script>',
            description: '<img src=x onerror=alert(3)>',
            source: 'x & "y"',
          },
        ],
      },
      {
        title: 'Plain',
        icon: 'fa-dice',
        entries: [{ name: 'Fine', description: 'safe' }],
      },
    ]);
    await showRules();

    expect(listEl().querySelector('script')).toBeNull();
    expect(listEl().querySelector('img')).toBeNull();
    expect(listEl().querySelector('b')).toBeNull();
    expect(listEl().innerHTML).not.toContain('<script>');
    expect(listEl().innerHTML).not.toContain('<img');
    expect(listEl().textContent).toContain('<script>alert(2)</script>');
    expect(listEl().textContent).toContain('<b>Evil</b>');

    const sections = listEl().querySelectorAll<HTMLElement>('[data-testid="rules-section"]');
    const firstIcon = sections[0]!.querySelector<HTMLElement>('.rules-section-icon i')!;
    expect(firstIcon.className).toBe('fa-solid fa-book-open');
    const secondIcon = sections[1]!.querySelector<HTMLElement>('.rules-section-icon i')!;
    expect(secondIcon.className).toBe('fa-solid fa-dice');
  });

  it('shows the no-sections empty state when the response has no usable entries', async () => {
    mocks.api.mockResolvedValue([
      { title: 'Empty', entries: [] },
      { title: 'No names', entries: [{ description: 'missing name' }] },
      'not-an-object',
    ]);
    await showRules();

    expect(listEl().querySelector('[data-testid="rules-empty"]')).not.toBeNull();
    expect(listEl().textContent).toContain('No reference sections yet');
    expect(statusEl().textContent).toBe('');
  });

  it('normalizes a single section object response', async () => {
    mocks.api.mockResolvedValue({
      title: 'Combat',
      entries: [{ name: 'Grapple', description: 'Grab a creature.' }],
    });
    await showRules();

    expect(listEl().querySelectorAll('[data-testid="rules-section"]')).toHaveLength(1);
    expect(listEl().textContent).toContain('Grapple');
    expect(statusEl().textContent).toBe('1 entries across 1 section');
  });

  it('normalizes a keyed object response and a {sections} wrapper', async () => {
    mocks.api.mockResolvedValueOnce({
      combat: { title: 'Combat', entries: [{ name: 'Shove', description: '' }] },
      conditions: { title: 'Conditions', entries: [{ name: 'Prone', description: '' }] },
    });
    await showRules();
    expect(listEl().querySelectorAll('[data-testid="rules-section"]')).toHaveLength(2);
    expect(listEl().textContent).toContain('Shove');
    expect(listEl().textContent).toContain('Prone');

    mocks.api.mockResolvedValueOnce({
      sections: [{ title: 'Skills', entries: [{ name: 'Stealth', description: '' }] }],
    });
    await showRules();
    expect(listEl().querySelectorAll('[data-testid="rules-section"]')).toHaveLength(1);
    expect(listEl().textContent).toContain('Stealth');
  });

  it('handles missing titles and duplicate section titles with unique keys', async () => {
    mocks.api.mockResolvedValue([
      { entries: [{ name: 'A', description: '' }] },
      { title: 'Combat', entries: [{ name: 'B', description: '' }] },
      { title: 'Combat', entries: [{ name: 'C', description: '' }] },
    ]);
    await showRules();

    const sections = listEl().querySelectorAll<HTMLElement>('[data-testid="rules-section"]');
    expect(sections).toHaveLength(3);
    expect(listEl().textContent).toContain('Untitled section');
    expect(sections[0]!.dataset['section']).toBe('untitled-section');
    expect(sections[1]!.dataset['section']).toBe('combat');
    expect(sections[2]!.dataset['section']).toBe('combat-2');
  });
});
