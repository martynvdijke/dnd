import { describe, it, expect, vi, beforeEach } from 'vitest';

const apiMock = vi.fn();
vi.mock('./lib/api', () => ({ api: (...args: unknown[]) => apiMock(...args) }));
vi.mock('./lib/expose', () => ({ expose: () => {} }));
let activeView = 'characters';
const showViewMock = vi.fn((view?: unknown) => {
  if (typeof view === 'string') activeView = view;
});
const getCurrentViewMock = vi.fn(() => activeView);
vi.mock('./navigation', () => ({
  showView: (...args: unknown[]) => showViewMock(...args),
  getCurrentView: () => getCurrentViewMock(),
}));
const toastMock = vi.fn();
vi.mock('./lib/dom', async (importOriginal) => {
  const orig: any = await importOriginal();
  return { ...orig, toast: (...a: unknown[]) => toastMock(...a) };
});

import {
  enterDefaultView,
  continueAsDm,
  selectCampaign,
  loadCampaignPicker,
  backFromCampaignPicker,
  clearCampaignPickerSearch,
  adoptCampaign,
} from './selection';
import { setCurrentCampaign, setCurrentChar, currentCampaign, currentChar } from './lib/state';

const storage: Record<string, string> = {};
vi.stubGlobal('localStorage', {
  getItem: (k: string) => storage[k] ?? null,
  setItem: (k: string, v: string) => { storage[k] = v; },
  removeItem: (k: string) => { delete storage[k]; },
  clear: () => { Object.keys(storage).forEach((k) => delete storage[k]); },
});

beforeEach(() => {
  apiMock.mockReset();
  showViewMock.mockReset();
  showViewMock.mockImplementation((view?: unknown) => {
    if (typeof view === 'string') activeView = view;
  });
  getCurrentViewMock.mockReset();
  getCurrentViewMock.mockImplementation(() => activeView);
  activeView = 'characters';
  toastMock.mockReset();
  localStorage.clear();
  setCurrentCampaign(null);
  setCurrentChar(null);
  delete (window as any).showParty;
  document.body.innerHTML = '<div id="campaignPickerView"><button id="campaignPickerBackBtn" style="display:none"></button><div id="campaignPickerList"></div></div><div id="characterPickerList"></div><button id="continueAsDmBtn"></button>';
});

describe('role-aware campaign selection', () => {
  it('sends DMs to the party view on the default view', () => {
    setCurrentCampaign({ id: 1, name: 'DM Camp', my_role: 'dm' });
    (window as any).showParty = vi.fn();
    enterDefaultView();
    expect((window as any).showParty).toHaveBeenCalled();
    expect(showViewMock).not.toHaveBeenCalled();
  });

  it('sends players to the characters view on the default view', () => {
    setCurrentCampaign({ id: 2, name: 'Player Camp', my_role: 'player' });
    enterDefaultView();
    expect(showViewMock).toHaveBeenCalledWith('characters');
  });

  it('skips the character picker when selecting a campaign you run', async () => {
    apiMock.mockResolvedValue([{ id: 7, name: 'Curse of Strahd', my_role: 'dm' }]);
    (window as any).showParty = vi.fn();
    await selectCampaign(7);
    expect((window as any).showParty).toHaveBeenCalled();
    expect(showViewMock).not.toHaveBeenCalledWith('characterPicker');
  });

  it('offers the character picker for campaigns you play in', async () => {
    apiMock.mockImplementation((_method: string, path: string) => {
      if (path === '/api/campaigns/mine') return Promise.resolve([{ id: 3, name: 'Tomb', my_role: 'player' }]);
      return Promise.resolve([]);
    });
    await selectCampaign(3);
    expect(showViewMock).toHaveBeenCalledWith('characterPicker');
    expect(document.getElementById('characterPickerList')!.innerHTML).toContain('No characters in this campaign yet.');
    expect((document.getElementById('continueAsDmBtn') as HTMLElement).style.display).toBe('none');
  });

  it('continueAsDm clears the character and opens the party view', () => {
    setCurrentCampaign({ id: 4, name: 'One-shot', my_role: 'dm' });
    setCurrentChar({ id: 99, name: 'Aria' });
    (window as any).showParty = vi.fn();
    continueAsDm(4);
    expect(currentChar).toBeNull();
    expect((window as any).showParty).toHaveBeenCalled();
  });
});


const sampleCampaigns = [
  {
    id: 1, name: 'Alpha Chronicles', party_name: 'The Bright Blades', my_role: 'player',
    member_count: 3, character_count: 2, active_quest_count: 1, current_location: 'Waterdeep',
    last_activity_at: '2026-01-01T10:00:00Z', created_at: '2025-12-01T10:00:00Z',
  },
  {
    id: 2, name: 'Zeta Depths', party_name: 'Deep Delvers', my_role: 'dm',
    member_count: 1, character_count: 1, active_quest_count: 0,
    current_location: { location_name: 'Neverwinter' }, last_activity_at: '2025-06-01T10:00:00Z',
    created_at: '2025-05-01T10:00:00Z',
  },
];

describe('campaign picker toolbar, cards and sorting', () => {
  it('renders richer cards with counts, role, location and activity', async () => {
    apiMock.mockResolvedValue(sampleCampaigns);
    await loadCampaignPicker();
    const html = document.getElementById('campaignPickerList')!.innerHTML;
    expect(html).toContain('The Bright Blades');
    expect(html).toContain('3 members');
    expect(html).toContain('2 characters');
    expect(html).toContain('1 active quest');
    expect(html).toContain('Waterdeep');
    expect(html).toContain('Last active');
    expect(html).toContain('DM');
    expect(html).toContain('Neverwinter');
    expect(document.querySelector('[data-testid="campaign-picker-search"]')).toBeTruthy();
    expect(document.querySelector('[data-testid="campaign-picker-sort"]')).toBeTruthy();
    expect((document.getElementById('campaignPickerToolbar') as HTMLElement).style.display).toBe('flex');
  });

  it('filters cards by search and shows a no-match state that can be cleared', async () => {
    apiMock.mockResolvedValue(sampleCampaigns);
    await loadCampaignPicker();
    const search = document.getElementById('campaignPickerSearch') as HTMLInputElement;
    search.value = 'neverwinter';
    search.dispatchEvent(new Event('input'));
    let cards = document.querySelectorAll('[data-testid="campaign-picker-card"]');
    expect(cards.length).toBe(1);
    expect(cards[0].textContent).toContain('Zeta Depths');

    search.value = 'does-not-exist';
    search.dispatchEvent(new Event('input'));
    expect(document.querySelector('[data-testid="campaign-picker-no-match"]')).toBeTruthy();
    expect(document.querySelectorAll('[data-testid="campaign-picker-card"]').length).toBe(0);

    clearCampaignPickerSearch();
    cards = document.querySelectorAll('[data-testid="campaign-picker-card"]');
    expect(cards.length).toBe(2);
    expect((document.getElementById('campaignPickerSearch') as HTMLInputElement).value).toBe('');
  });

  it('sorts by name, role and recently played with local recency winning', async () => {
    apiMock.mockResolvedValue(sampleCampaigns);
    await loadCampaignPicker();
    const sort = document.getElementById('campaignPickerSort') as HTMLSelectElement;
    const firstCard = () => document.querySelector('[data-testid="campaign-picker-card"]')!.textContent || '';

    sort.value = 'name';
    sort.dispatchEvent(new Event('change'));
    expect(firstCard()).toContain('Alpha Chronicles');

    sort.value = 'role';
    sort.dispatchEvent(new Event('change'));
    expect(firstCard()).toContain('Zeta Depths');

    sort.value = 'recent';
    sort.dispatchEvent(new Event('change'));
    // Server last_activity_at puts Alpha first...
    expect(firstCard()).toContain('Alpha Chronicles');
    // ...until the user has locally opened Zeta more recently.
    localStorage.setItem('villum_campaign_recency', JSON.stringify({ '2': Date.now() }));
    sort.dispatchEvent(new Event('change'));
    expect(firstCard()).toContain('Zeta Depths');
  });

  it('shows the empty state and hides the toolbar when there are no campaigns', async () => {
    apiMock.mockResolvedValue([]);
    await loadCampaignPicker();
    const html = document.getElementById('campaignPickerList')!.innerHTML;
    expect(html).toContain('You are not part of any campaign yet.');
    expect(html).toContain('create-campaign-from-picker');
    expect((document.getElementById('campaignPickerToolbar') as HTMLElement).style.display).toBe('none');
  });

  it('records local recency when adopting or selecting a campaign', async () => {
    adoptCampaign({ id: 12, name: 'Local Camp', my_role: 'player' });
    expect(JSON.parse(localStorage.getItem('villum_campaign_recency')!)['12']).toBeGreaterThan(0);
    apiMock.mockResolvedValue([{ id: 7, name: 'Curse of Strahd', my_role: 'dm' }]);
    (window as any).showParty = vi.fn();
    await selectCampaign(7);
    expect(JSON.parse(localStorage.getItem('villum_campaign_recency')!)['7']).toBeGreaterThan(0);
  });
});

describe('campaign picker back and resume behaviour', () => {
  const backBtn = () => document.getElementById('campaignPickerBackBtn') as HTMLElement;

  it('hides Back when no campaign is selected (first-run flow)', async () => {
    apiMock.mockResolvedValue([]);
    await loadCampaignPicker();
    expect(backBtn().style.display).toBe('none');
  });

  it('remembers the active view and preserves selection when opened with a campaign', async () => {
    activeView = 'world';
    setCurrentCampaign({ id: 9, name: 'Camp', my_role: 'dm' });
    setCurrentChar({ id: 3, name: 'Aria' });
    apiMock.mockResolvedValue([{ id: 9, name: 'Camp', my_role: 'dm' }]);
    await loadCampaignPicker();

    expect(currentCampaign?.id).toBe(9);
    expect(currentChar?.id).toBe(3);
    expect(backBtn().style.display).toBe('');

    backFromCampaignPicker();
    expect(showViewMock).toHaveBeenLastCalledWith('world');
    expect(currentCampaign?.id).toBe(9);
    expect(currentChar?.id).toBe(3);
  });

  it('returns to characters when Back is used without a remembered view', async () => {
    activeView = 'characterPicker';
    setCurrentCampaign({ id: 5, name: 'Camp', my_role: 'player' });
    apiMock.mockResolvedValue([]);
    await loadCampaignPicker();
    expect(backBtn().style.display).toBe('');

    backFromCampaignPicker();
    expect(showViewMock).toHaveBeenLastCalledWith('characters');
    expect(currentCampaign?.id).toBe(5);
  });

  it('resumes the remembered view for a DM re-picking a campaign', async () => {
    activeView = 'encounter';
    setCurrentCampaign({ id: 1, name: 'First', my_role: 'dm' });
    apiMock.mockResolvedValue([{ id: 1, name: 'First', my_role: 'dm' }]);
    await loadCampaignPicker();

    apiMock.mockResolvedValue([{ id: 2, name: 'Second', my_role: 'dm' }]);
    (window as any).showParty = vi.fn();
    await selectCampaign(2);
    expect(showViewMock).toHaveBeenLastCalledWith('encounter');
    expect((window as any).showParty).not.toHaveBeenCalled();
    expect(currentCampaign?.id).toBe(2);
  });

  it('falls back to Party View when a DM picks with no remembered view', async () => {
    activeView = 'characters';
    apiMock.mockResolvedValue([{ id: 2, name: 'Second', my_role: 'dm' }]);
    (window as any).showParty = vi.fn();
    await selectCampaign(2);
    expect((window as any).showParty).toHaveBeenCalled();
  });

  it('does not resume a remembered view for a player (character picker flow)', async () => {
    activeView = 'world';
    setCurrentCampaign({ id: 1, name: 'First', my_role: 'player' });
    apiMock.mockResolvedValue([{ id: 3, name: 'Tomb', my_role: 'player' }]);
    await loadCampaignPicker();

    apiMock.mockImplementation((_method: string, path: string) => {
      if (path === '/api/campaigns/mine') return Promise.resolve([{ id: 3, name: 'Tomb', my_role: 'player' }]);
      return Promise.resolve([]);
    });
    await selectCampaign(3);
    expect(showViewMock).toHaveBeenCalledWith('characterPicker');
    expect(showViewMock).not.toHaveBeenCalledWith('world');
  });
});
