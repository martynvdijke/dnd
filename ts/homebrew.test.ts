import { describe, it, expect, vi, beforeEach } from 'vitest';

const mocks = vi.hoisted(() => ({
  api: vi.fn(),
  showModal: vi.fn(),
  hideModal: vi.fn(),
  toast: vi.fn(),
  confirmDialog: vi.fn(),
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
  showModal: mocks.showModal,
  hideModal: mocks.hideModal,
  toast: mocks.toast,
  confirmDialog: mocks.confirmDialog,
}));
vi.mock('./lib/expose', () => ({ expose: () => {} }));
vi.mock('./navigation', () => ({ showView: vi.fn() }));

import { showHomebrew } from './homebrew';

const TYPES = ['races', 'classes', 'spells', 'feats', 'backgrounds', 'equipment', 'monsters'];

function setupDom(): void {
  document.body.innerHTML = '<div id="homebrewView"></div>';
}

function installModalMock(): void {
  mocks.showModal.mockImplementation((_title: string, body: string) => {
    let bodyEl = document.getElementById('genericModalBody');
    if (!bodyEl) {
      bodyEl = document.createElement('div');
      bodyEl.id = 'genericModalBody';
      document.body.appendChild(bodyEl);
    }
    bodyEl.innerHTML = body;
  });
  mocks.hideModal.mockImplementation(() => {
    const bodyEl = document.getElementById('genericModalBody');
    if (bodyEl) bodyEl.innerHTML = '';
  });
}

function listEl(): HTMLElement {
  return document.querySelector<HTMLElement>('[data-testid="homebrew-list"]')!;
}

function statusEl(): HTMLElement {
  return document.querySelector<HTMLElement>('[data-testid="homebrew-status"]')!;
}

function makeApi(rows: Record<string, unknown[]>) {
  return (method: string, path: string): Promise<unknown> => {
    if (method === 'GET') {
      const m = /^\/api\/homebrew\/([a-z]+)$/.exec(path);
      if (m) return Promise.resolve(rows[m[1]!] ?? []);
    }
    return Promise.resolve({});
  };
}

function typeSearch(value: string): void {
  const input = document.querySelector<HTMLInputElement>('#hbSearch')!;
  input.value = value;
  input.dispatchEvent(new Event('input', { bubbles: true }));
}

function submitForm(): void {
  const form = document.getElementById('hbForm') as HTMLFormElement;
  form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
}

async function settle(): Promise<void> {
  for (let i = 0; i < 12; i++) await Promise.resolve();
}

beforeEach(() => {
  mocks.api.mockReset();
  mocks.showModal.mockReset();
  mocks.hideModal.mockReset();
  mocks.toast.mockReset();
  mocks.confirmDialog.mockReset();
  mocks.confirmDialog.mockResolvedValue(true);
  installModalMock();
  setupDom();
});

describe('showHomebrew listing', () => {
  it('renders all type tabs and the races list from GET /api/homebrew/:type', async () => {
    mocks.api.mockImplementation(
      makeApi({
        races: [
          { id: 1, name: 'Ashborn', description: 'Born of ash and cinder.', size: 'Medium', speed: 30 },
          { id: 2, name: 'Duskling', description: 'Shadow folk.', size: 'Small', speed: 25 },
        ],
      }),
    );
    await showHomebrew();

    for (const type of TYPES) {
      expect(mocks.api).toHaveBeenCalledWith('GET', `/api/homebrew/${type}`);
    }
    const tabs = document.querySelectorAll<HTMLButtonElement>('[data-testid="homebrew-type-tab"]');
    expect(tabs).toHaveLength(TYPES.length);
    expect(document.querySelector('#hbTab-races')!.getAttribute('aria-selected')).toBe('true');
    expect(document.querySelector('#hbTab-spells')!.getAttribute('aria-selected')).toBe('false');

    const rows = listEl().querySelectorAll('[data-testid="homebrew-row"]');
    expect(rows).toHaveLength(2);
    expect(listEl().textContent).toContain('Ashborn');
    expect(listEl().textContent).toContain('Born of ash and cinder.');
    expect(listEl().textContent).toContain('Size: Medium');
    expect(listEl().textContent).toContain('Speed 30 ft.');
    expect(listEl().textContent).toContain('Duskling');
    expect(statusEl().textContent).toBe('2 races');
    expect(document.querySelector('[data-hb-count="races"]')!.textContent).toBe('2');
    expect(document.querySelector('[data-hb-count="classes"]')!.textContent).toBe('0');
  });

  it('normalizes wrapped response shapes ({items}, {entries}, {data})', async () => {
    mocks.api.mockImplementation((method: string, path: string) => {
      if (method !== 'GET') return Promise.resolve({});
      if (path === '/api/homebrew/races') return Promise.resolve({ items: [{ id: 1, name: 'Wrapped Race' }] });
      if (path === '/api/homebrew/classes') return Promise.resolve({ entries: [{ id: 2, name: 'Wrapped Class' }] });
      if (path === '/api/homebrew/spells') return Promise.resolve({ data: [{ id: 3, name: 'Wrapped Spell' }] });
      return Promise.resolve([]);
    });
    await showHomebrew();

    expect(listEl().textContent).toContain('Wrapped Race');
    document.querySelector<HTMLButtonElement>('[data-hb-type="classes"]')!.click();
    expect(listEl().textContent).toContain('Wrapped Class');
    document.querySelector<HTMLButtonElement>('[data-hb-type="spells"]')!.click();
    expect(listEl().textContent).toContain('Wrapped Spell');
  });

  it('switching type renders that type rows without refetching, and supports arrow keys', async () => {
    mocks.api.mockImplementation(
      makeApi({
        races: [{ id: 1, name: 'Ashborn' }],
        spells: [{ id: 2, name: 'Ember Lash', level: 0, school: 'Evocation' }],
      }),
    );
    await showHomebrew();

    const racesGets = mocks.api.mock.calls.filter((c) => c[1] === '/api/homebrew/races').length;
    document.querySelector<HTMLButtonElement>('[data-hb-type="spells"]')!.click();

    expect(document.querySelector('#hbTab-spells')!.getAttribute('aria-selected')).toBe('true');
    expect(document.querySelector('#hbTab-races')!.getAttribute('aria-selected')).toBe('false');
    expect(listEl().getAttribute('aria-labelledby')).toBe('hbTab-spells');
    expect(listEl().textContent).toContain('Ember Lash');
    expect(listEl().textContent).not.toContain('Ashborn');
    expect(listEl().textContent).toContain('Cantrip');
    expect(listEl().textContent).toContain('School: Evocation');
    expect(mocks.api.mock.calls.filter((c) => c[1] === '/api/homebrew/races').length).toBe(racesGets);
    expect(mocks.api.mock.calls.filter((c) => c[1] === '/api/homebrew/spells').length).toBe(1);

    // Keyboard navigation moves to the next tab.
    const search = document.querySelector<HTMLInputElement>('#hbSearch')!;
    expect(search).not.toBeNull();
    document.querySelector<HTMLButtonElement>('#hbTab-spells')!.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true }),
    );
    expect(document.querySelector('#hbTab-feats')!.getAttribute('aria-selected')).toBe('true');
  });

  it('filters rows by search across fields and shows a no-match empty state with clear', async () => {
    mocks.api.mockImplementation(
      makeApi({
        races: [
          { id: 1, name: 'Ashborn', description: 'Born of ash and cinder.' },
          { id: 2, name: 'Duskling', description: 'Shadow folk.' },
        ],
      }),
    );
    await showHomebrew();

    typeSearch('DUSK');
    expect(listEl().querySelectorAll('[data-testid="homebrew-row"]')).toHaveLength(1);
    expect(listEl().textContent).toContain('Duskling');
    expect(listEl().textContent).not.toContain('Ashborn');
    expect(statusEl().textContent).toBe('1 of 2 races match “DUSK”');
    expect(document.querySelector<HTMLButtonElement>('#hbSearchClear')!.hidden).toBe(false);

    typeSearch('cinder');
    expect(listEl().querySelectorAll('[data-testid="homebrew-row"]')).toHaveLength(1);
    expect(listEl().textContent).toContain('Ashborn');
    expect(listEl().innerHTML).toContain('<mark class="hb-mark">cinder</mark>');

    typeSearch('nothing-matches');
    expect(listEl().querySelector('[data-testid="homebrew-empty"]')).not.toBeNull();
    expect(listEl().textContent).toContain('No matches');

    listEl().querySelector<HTMLElement>('[data-hb-clear]')!.click();
    expect(document.querySelector<HTMLInputElement>('#hbSearch')!.value).toBe('');
    expect(listEl().querySelectorAll('[data-testid="homebrew-row"]')).toHaveLength(2);
    expect(statusEl().textContent).toBe('2 races');
  });

  it('shows the per-type empty state when the list is empty', async () => {
    mocks.api.mockImplementation(makeApi({}));
    await showHomebrew();

    expect(listEl().querySelector('[data-testid="homebrew-empty"]')).not.toBeNull();
    expect(listEl().textContent).toContain('No homebrew races yet');
    expect(document.querySelector<HTMLElement>('[data-hb-new]')).not.toBeNull();

    document.querySelector<HTMLButtonElement>('[data-hb-type="feats"]')!.click();
    expect(listEl().textContent).toContain('No homebrew feats yet');
  });

  it('shows an error state with retry and refetches only the failed type on retry', async () => {
    let failRaces = true;
    mocks.api.mockImplementation((method: string, path: string) => {
      if (method !== 'GET') return Promise.resolve({});
      if (path === '/api/homebrew/races') {
        if (failRaces) {
          failRaces = false;
          return Promise.reject(new Error('network down'));
        }
        return Promise.resolve([{ id: 4, name: 'Recovered' }]);
      }
      return Promise.resolve([]);
    });
    await showHomebrew();

    const error = listEl().querySelector('[data-testid="homebrew-error"]');
    expect(error).not.toBeNull();
    expect(listEl().textContent).toContain('network down');
    expect(listEl().getAttribute('aria-busy')).toBe('false');
    expect(document.querySelector('[data-hb-count="races"]')!.textContent).toBe('!');
    expect(statusEl().textContent).toBe('');

    const before = mocks.api.mock.calls.length;
    listEl().querySelector<HTMLElement>('[data-hb-action="retry"]')!.click();
    await settle();

    expect(mocks.api.mock.calls.length).toBe(before + 1);
    expect(mocks.api).toHaveBeenLastCalledWith('GET', '/api/homebrew/races');
    expect(listEl().querySelector('[data-testid="homebrew-error"]')).toBeNull();
    expect(listEl().querySelectorAll('[data-testid="homebrew-row"]')).toHaveLength(1);
    expect(listEl().textContent).toContain('Recovered');
    expect(document.querySelector('[data-hb-count="races"]')!.textContent).toBe('1');
  });

  it('escapes row names, descriptions and attributes (XSS)', async () => {
    mocks.api.mockImplementation(
      makeApi({
        races: [
          {
            id: 7,
            name: '<img src=x onerror=alert(1)>',
            description: '<script>alert(2)</script>',
          },
        ],
      }),
    );
    await showHomebrew();

    expect(listEl().querySelector('img')).toBeNull();
    expect(listEl().querySelector('script')).toBeNull();
    expect(listEl().querySelectorAll('img, script')).toHaveLength(0);
    expect(listEl().innerHTML).toContain('&lt;img');
    expect(listEl().innerHTML).toContain('&lt;script&gt;');
    expect(listEl().innerHTML).not.toContain('<script>');
    expect(listEl().innerHTML).not.toContain('><img');
    expect(listEl().textContent).toContain('<img src=x onerror=alert(1)>');
    expect(listEl().textContent).toContain('<script>alert(2)</script>');
    expect(document.querySelectorAll('[data-testid="homebrew-edit"]')).toHaveLength(1);
    expect(document.querySelectorAll('[data-testid="homebrew-delete"]')).toHaveLength(1);
  });
});

describe('homebrew create', () => {
  it('opens the modal, validates required name, POSTs the payload and refreshes the list', async () => {
    const rows: Record<string, unknown[]> = {};
    mocks.api.mockImplementation((method: string, path: string, body?: unknown) => {
      if (method === 'GET') {
        const m = /^\/api\/homebrew\/([a-z]+)$/.exec(path);
        if (m) return Promise.resolve(rows[m[1]!] ?? []);
      }
      if (method === 'POST' && path === '/api/homebrew/races') {
        const b = body as Record<string, unknown>;
        rows['races'] = [...(rows['races'] ?? []), { id: 99, ...b }];
        return Promise.resolve({ id: 99 });
      }
      return Promise.resolve({});
    });
    await showHomebrew();

    document.querySelector<HTMLElement>('[data-testid="homebrew-new-btn"]')!.click();
    expect(mocks.showModal).toHaveBeenCalledWith('New Homebrew Race', expect.stringContaining('id="hbForm"'));
    expect(document.getElementById('hbForm')).not.toBeNull();
    expect(document.querySelector<HTMLInputElement>('#hbFormName')!.value).toBe('');

    // Empty name: no API call, inline error shown, name marked invalid.
    submitForm();
    await settle();
    expect(mocks.api.mock.calls.some((c) => c[0] === 'POST')).toBe(false);
    const errorBox = document.querySelector<HTMLElement>('#hbFormError')!;
    expect(errorBox.hidden).toBe(false);
    expect(errorBox.textContent).toBe('Name is required.');
    expect(document.querySelector<HTMLInputElement>('#hbFormName')!.getAttribute('aria-invalid')).toBe('true');

    // Fill name + description and submit.
    document.querySelector<HTMLInputElement>('#hbFormName')!.value = 'Ashborn';
    document.querySelector<HTMLTextAreaElement>('[data-hb-field="description"]')!.value = 'Born in cinders.';
    submitForm();
    await settle();

    const postCall = mocks.api.mock.calls.find((c) => c[0] === 'POST');
    expect(postCall).toBeDefined();
    expect(postCall![1]).toBe('/api/homebrew/races');
    expect(postCall![2]).toEqual(expect.objectContaining({
      name: 'Ashborn',
      description: 'Born in cinders.',
      size: 'Medium',
      speed: 30,
      ability_bonuses: '{}',
      traits: '{}',
    }));
    expect(postCall![2]).not.toHaveProperty('source_page');

    expect(mocks.hideModal).toHaveBeenCalled();
    expect(mocks.toast).toHaveBeenCalledWith('Race created');
    // List refreshed after creation.
    expect(mocks.api.mock.calls.filter((c) => c[0] === 'GET' && c[1] === '/api/homebrew/races').length).toBe(2);
    expect(listEl().querySelectorAll('[data-testid="homebrew-row"]')).toHaveLength(1);
    expect(listEl().textContent).toContain('Ashborn');
  });

  it('clears an active search after creation so the new row is visible', async () => {
    const rows: Record<string, unknown[]> = { races: [{ id: 1, name: 'Old' }] };
    mocks.api.mockImplementation((method: string, path: string, body?: unknown) => {
      if (method === 'GET') {
        const m = /^\/api\/homebrew\/([a-z]+)$/.exec(path);
        if (m) return Promise.resolve(rows[m[1]!] ?? []);
      }
      if (method === 'POST') {
        rows['races'] = [...(rows['races'] ?? []), { id: 2, name: (body as Record<string, unknown>)['name'] }];
        return Promise.resolve({ id: 2 });
      }
      return Promise.resolve({});
    });
    await showHomebrew();
    typeSearch('old');
    expect(listEl().querySelectorAll('[data-testid="homebrew-row"]')).toHaveLength(1);

    document.querySelector<HTMLElement>('[data-testid="homebrew-new-btn"]')!.click();
    document.querySelector<HTMLInputElement>('#hbFormName')!.value = 'Fresh';
    submitForm();
    await settle();

    expect(document.querySelector<HTMLInputElement>('#hbSearch')!.value).toBe('');
    expect(listEl().textContent).toContain('Fresh');
    expect(listEl().textContent).toContain('Old');
  });

  it('rejects invalid JSON fields and extra JSON without POSTing', async () => {
    mocks.api.mockImplementation(makeApi({}));
    await showHomebrew();
    document.querySelector<HTMLElement>('[data-testid="homebrew-new-btn"]')!.click();

    document.querySelector<HTMLInputElement>('#hbFormName')!.value = 'Test';

    // Invalid JSON in a typed JSON field.
    const abilities = document.querySelector<HTMLTextAreaElement>('[data-hb-field="ability_bonuses"]')!;
    abilities.value = '{broken';
    submitForm();
    await settle();
    expect(mocks.api.mock.calls.some((c) => c[0] === 'POST')).toBe(false);
    expect(document.querySelector<HTMLElement>('#hbFormError')!.textContent).toBe('Ability bonuses must be valid JSON.');
    expect(abilities.getAttribute('aria-invalid')).toBe('true');

    // Restore the field; invalid extra JSON.
    abilities.value = '{}';
    const extra = document.querySelector<HTMLTextAreaElement>('#hbExtraFields')!;
    extra.value = '{not json';
    submitForm();
    await settle();
    expect(mocks.api.mock.calls.some((c) => c[0] === 'POST')).toBe(false);
    expect(document.querySelector<HTMLElement>('#hbFormError')!.textContent).toBe('More fields must be valid JSON.');
    expect(extra.getAttribute('aria-invalid')).toBe('true');

    // Extra JSON must be an object, not an array.
    extra.value = '["a"]';
    submitForm();
    await settle();
    expect(mocks.api.mock.calls.some((c) => c[0] === 'POST')).toBe(false);
    expect(document.querySelector<HTMLElement>('#hbFormError')!.textContent).toContain('must be a JSON object');

    // Invalid column name.
    extra.value = '{"bad-key": 1}';
    submitForm();
    await settle();
    expect(mocks.api.mock.calls.some((c) => c[0] === 'POST')).toBe(false);
    expect(document.querySelector<HTMLElement>('#hbFormError')!.textContent).toContain('bad-key');
    expect(document.querySelector<HTMLElement>('#hbFormError')!.textContent).toContain('may only use letters, numbers and underscores');
  });

  it('skips reserved keys in extra JSON and normalizes extra values', async () => {
    mocks.api.mockImplementation(makeApi({}));
    await showHomebrew();
    document.querySelector<HTMLElement>('[data-testid="homebrew-new-btn"]')!.click();

    document.querySelector<HTMLInputElement>('#hbFormName')!.value = 'Test';
    document.querySelector<HTMLTextAreaElement>('#hbExtraFields')!.value = JSON.stringify({
      name: 'Hacked',
      source: 'srd',
      id: 123,
      created_at: 'x',
      publisher: 'My Setting',
      nested: { a: 1 },
      flag: true,
      flagOff: false,
      nothing: null,
    });
    submitForm();
    await settle();

    const postCall = mocks.api.mock.calls.find((c) => c[0] === 'POST');
    expect(postCall).toBeDefined();
    const payload = postCall![2] as Record<string, unknown>;
    expect(payload['name']).toBe('Test');
    expect(payload).not.toHaveProperty('id');
    expect(payload).not.toHaveProperty('source');
    expect(payload).not.toHaveProperty('created_at');
    expect(payload['publisher']).toBe('My Setting');
    expect(payload['nested']).toBe('{"a":1}');
    expect(payload['flag']).toBe(1);
    expect(payload['flagOff']).toBe(0);
    expect(payload['nothing']).toBeNull();
  });

  it('keeps the form open and shows a toast when the POST fails', async () => {
    mocks.api.mockImplementation((method: string, path: string) => {
      if (method === 'POST') return Promise.reject(new Error('server exploded'));
      if (method === 'GET') {
        const m = /^\/api\/homebrew\/([a-z]+)$/.exec(path);
        if (m) return Promise.resolve([]);
      }
      return Promise.resolve({});
    });
    await showHomebrew();
    document.querySelector<HTMLElement>('[data-testid="homebrew-new-btn"]')!.click();
    document.querySelector<HTMLInputElement>('#hbFormName')!.value = 'Doomed';
    submitForm();
    await settle();

    expect(mocks.hideModal).not.toHaveBeenCalled();
    expect(document.querySelector<HTMLElement>('#hbFormError')!.textContent).toBe('server exploded');
    expect(mocks.toast).toHaveBeenCalledWith('server exploded', true);
    const submitBtn = document.querySelector<HTMLButtonElement>('#hbSubmit')!;
    expect(submitBtn.disabled).toBe(false);
  });
});

describe('homebrew edit and delete', () => {
  it('prefills the edit form, sends PUT and refreshes', async () => {
    const rows: Record<string, unknown[]> = {
      races: [
        {
          id: 9,
          name: 'Dwarf',
          description: 'Stout folk.',
          size: 'Small',
          speed: 25,
          publisher: 'My Setting',
        },
      ],
    };
    mocks.api.mockImplementation((method: string, path: string, body?: unknown) => {
      if (method === 'GET') {
        const m = /^\/api\/homebrew\/([a-z]+)$/.exec(path);
        if (m) return Promise.resolve(rows[m[1]!] ?? []);
      }
      if (method === 'PUT' && path === '/api/homebrew/races/9') {
        const b = body as Record<string, unknown>;
        rows['races'] = [{ id: 9, ...b }];
        return Promise.resolve({ id: 9 });
      }
      return Promise.resolve({});
    });
    await showHomebrew();

    document.querySelector<HTMLElement>('[data-testid="homebrew-edit"]')!.click();
    expect(mocks.showModal).toHaveBeenCalledWith('Edit Homebrew Race', expect.stringContaining('id="hbForm"'));
    expect(document.querySelector<HTMLInputElement>('#hbFormName')!.value).toBe('Dwarf');
    expect(document.querySelector<HTMLTextAreaElement>('[data-hb-field="description"]')!.value).toBe('Stout folk.');
    expect(document.querySelector<HTMLInputElement>('[data-hb-field="size"]')!.value).toBe('Small');
    expect(document.querySelector<HTMLInputElement>('[data-hb-field="speed"]')!.value).toBe('25');
    // Non-reserved extra columns are prefilled; reserved ones (id, source) are not.
    const extraValue = document.querySelector<HTMLTextAreaElement>('#hbExtraFields')!.value;
    expect(extraValue).toContain('"publisher": "My Setting"');
    expect(extraValue).not.toContain('"id"');

    document.querySelector<HTMLInputElement>('#hbFormName')!.value = 'Deep Dwarf';
    submitForm();
    await settle();

    const putCall = mocks.api.mock.calls.find((c) => c[0] === 'PUT');
    expect(putCall).toBeDefined();
    expect(putCall![1]).toBe('/api/homebrew/races/9');
    expect(putCall![2]).toEqual(expect.objectContaining({
      name: 'Deep Dwarf',
      description: 'Stout folk.',
      size: 'Small',
      speed: 25,
      publisher: 'My Setting',
    }));
    expect(putCall![2]).not.toHaveProperty('id');
    expect(mocks.hideModal).toHaveBeenCalled();
    expect(mocks.toast).toHaveBeenCalledWith('Race updated');
    expect(listEl().textContent).toContain('Deep Dwarf');
  });

  it('deletes a row only after confirm and refreshes the list', async () => {
    const rows: Record<string, unknown[]> = {
      races: [
        { id: 1, name: 'Alpha' },
        { id: 2, name: 'Beta' },
      ],
    };
    mocks.api.mockImplementation((method: string, path: string) => {
      if (method === 'GET') {
        const m = /^\/api\/homebrew\/([a-z]+)$/.exec(path);
        if (m) return Promise.resolve(rows[m[1]!] ?? []);
      }
      if (method === 'DELETE') {
        const id = Number(path.split('/').pop());
        rows['races'] = (rows['races'] ?? []).filter((r) => (r as { id: number }).id !== id);
        return Promise.resolve({});
      }
      return Promise.resolve({});
    });
    await showHomebrew();

    // Cancelled confirm: no DELETE.
    mocks.confirmDialog.mockResolvedValueOnce(false);
    document.querySelector<HTMLElement>('[data-testid="homebrew-delete"]')!.click();
    await settle();
    expect(mocks.api.mock.calls.some((c) => c[0] === 'DELETE')).toBe(false);
    expect(listEl().querySelectorAll('[data-testid="homebrew-row"]')).toHaveLength(2);

    // Confirmed: DELETE then refresh.
    mocks.confirmDialog.mockResolvedValueOnce(true);
    document.querySelector<HTMLElement>('[data-testid="homebrew-delete"]')!.click();
    await settle();

    expect(mocks.confirmDialog).toHaveBeenCalledWith(expect.stringContaining('Alpha'), expect.objectContaining({ confirmLabel: 'Delete' }));
    const deleteCall = mocks.api.mock.calls.find((c) => c[0] === 'DELETE');
    expect(deleteCall).toBeDefined();
    expect(deleteCall![1]).toBe('/api/homebrew/races/1');
    expect(mocks.toast).toHaveBeenCalledWith('Race deleted');
    expect(listEl().querySelectorAll('[data-testid="homebrew-row"]')).toHaveLength(1);
    expect(listEl().textContent).toContain('Beta');
    expect(listEl().textContent).not.toContain('Alpha');
  });

  it('shows an error toast when DELETE fails', async () => {
    mocks.api.mockImplementation((method: string, path: string) => {
      if (method === 'GET') {
        const m = /^\/api\/homebrew\/([a-z]+)$/.exec(path);
        if (m) return Promise.resolve(m[1] === 'races' ? [{ id: 1, name: 'Alpha' }] : []);
      }
      if (method === 'DELETE') return Promise.reject(new Error('cannot delete'));
      return Promise.resolve({});
    });
    await showHomebrew();
    mocks.confirmDialog.mockResolvedValueOnce(true);
    document.querySelector<HTMLElement>('[data-testid="homebrew-delete"]')!.click();
    await settle();

    expect(mocks.toast).toHaveBeenCalledWith('cannot delete', true);
    expect(listEl().querySelectorAll('[data-testid="homebrew-row"]')).toHaveLength(1);
  });
});
