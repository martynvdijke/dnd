import { describe, it, expect, vi, beforeEach } from 'vitest';

const { exposed, state, mocks } = vi.hoisted(() => ({
  exposed: {} as Record<string, any>,
  state: { currentCampaign: null as any },
  mocks: {
    api: vi.fn(),
    pick: vi.fn(),
    toast: vi.fn(),
    hideModal: vi.fn(),
    showModal: vi.fn((title: string, body: string) => {
      let bodyEl = document.getElementById('genericModalBody');
      if (!bodyEl) {
        bodyEl = document.createElement('div');
        bodyEl.id = 'genericModalBody';
        document.body.appendChild(bodyEl);
      }
      bodyEl.innerHTML = body;
      const titleEl = document.getElementById('genericModalTitle');
      if (!titleEl) {
        const t = document.createElement('div');
        t.id = 'genericModalTitle';
        document.body.appendChild(t);
      }
      document.getElementById('genericModalTitle')!.textContent = title;
    }),
  },
}));

vi.mock('./lib/expose', () => ({
  expose: (name: string, value: any) => { exposed[name] = value; return value; },
}));
vi.mock('./lib/dom', () => ({
  esc: (s: any) => String(s ?? ''),
  showModal: (title: string, body: string) => mocks.showModal(title, body),
  hideModal: () => mocks.hideModal(),
  toast: (...args: any[]) => mocks.toast(...args),
}));
vi.mock('./lib/api', () => ({
  api: (...args: any[]) => mocks.api(...args),
}));
vi.mock('./lib/state', () => ({
  get currentCampaign() { return state.currentCampaign; },
}));
vi.mock('./file-picker', () => ({
  FilePicker: { pick: () => mocks.pick() },
}));

import './party-subtabs';

const api = mocks.api;

function setupDom(): void {
  document.body.innerHTML = '<div id="partyView"><div id="partyContent"></div></div>';
}

const hubPayload = {
  campaign: { id: 5, name: 'Storm King', party_name: 'The Thunder Guard', description: 'Giants stir.', my_role: 'dm' },
  current_location: { location_name: 'Waterdeep', location_type: 'city', notes: 'Safe for now' },
  locations: [],
  shared_quests: [
    { id: 11, campaign_id: 5, name: 'Find the Giant Relic', description: 'A relic in the north', status: 'open', notes: 'Ask the innkeeper' },
    { id: 12, campaign_id: 5, name: 'Escort the Caravan', description: '', status: 'in_progress', notes: '' },
  ],
  notes: [
    { id: 21, campaign_id: 5, title: 'Strange Dreams', content: 'Party dreams of a storm giant', visibility: 'party', status: 'open' },
    { id: 22, campaign_id: 5, title: 'Secret Betrayal', content: 'Only the DM knows', visibility: 'dm', status: 'resolved' },
  ],
  recent_history: [
    { type: 'quest', id: 11, title: 'Quest added: Find the Giant Relic', detail: 'Posted to the board', date: '2026-02-01T12:00:00Z' },
  ],
  stats: { members: 4, characters: 4, open_quests: 1, visited_locations: 3, open_notes: 1 },
};

const campaignLocationsPayload = [
  { id: 31, campaign_id: 5, location_id: 101, relationship: 'current', notes: 'Party headquarters', visited_at: '2026-02-03T00:00:00Z', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-02-03T00:00:00Z', location_name: 'Waterdeep', location_type: 'city', latitude: 47.0, longitude: -122.0, description: 'City of Splendors' },
  { id: 32, campaign_id: 5, location_id: 102, relationship: 'visited', notes: 'Met the mayor', visited_at: '2026-01-15T00:00:00Z', created_at: '2026-01-10T00:00:00Z', updated_at: '2026-01-15T00:00:00Z', location_name: 'Neverwinter', location_type: 'city', latitude: 0, longitude: 0, description: '' },
  { id: 33, campaign_id: 5, location_id: 103, relationship: 'plan', notes: 'Next stop', visited_at: null, created_at: '2026-02-01T00:00:00Z', updated_at: '2026-02-01T00:00:00Z', location_name: 'Baldur\'s Gate', location_type: 'city', latitude: 0, longitude: 0, description: '' },
];

const sharedQuestsPayload = [
  { id: 41, campaign_id: 5, name: 'Shared Open Quest', description: 'Open desc', status: 'open', notes: 'Open notes', created_at: '', updated_at: '' },
  { id: 42, campaign_id: 5, name: 'Shared Progress Quest', description: '', status: 'in_progress', notes: '', created_at: '', updated_at: '' },
  { id: 43, campaign_id: 5, name: 'Shared Done Quest', description: '', status: 'done', notes: '', created_at: '', updated_at: '' },
  { id: 44, campaign_id: 5, name: 'Shared Failed Quest', description: '', status: 'failed', notes: '', created_at: '', updated_at: '' },
];

beforeEach(() => {
  api.mockReset();
  mocks.toast.mockReset();
  mocks.pick.mockReset();
  mocks.hideModal.mockReset();
  mocks.showModal.mockClear();
  state.currentCampaign = { id: 5, name: 'Storm King', my_role: 'dm' };
  vi.stubGlobal('confirm', vi.fn(() => true));
  setupDom();
});

describe('party hub tab', () => {
  it('shows a Hub tab and renders the campaign hub cards', async () => {
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/hub') return Promise.resolve(hubPayload);
      return Promise.resolve([]);
    });

    await exposed.partySubTab('hub');

    const bar = document.getElementById('partySubTabBar')!.innerHTML;
    expect(bar).toContain('Hub');
    expect(document.querySelector('[data-testid="party-hub"]')).toBeTruthy();
    expect(document.querySelector('[data-testid="hub-current-location"]')!.textContent).toContain('Waterdeep');
    expect(document.querySelector('[data-testid="hub-current-location"]')!.textContent).toContain('Safe for now');
    const stats = document.querySelector('[data-testid="hub-stats"]')!.textContent || '';
    expect(stats).toContain('Members');
    expect(stats).toContain('Open Quests');
    expect(stats).toContain('Visited Locations');
    expect(document.querySelector('[data-testid="hub-quests"]')!.textContent).toContain('Find the Giant Relic');
    expect(document.querySelector('[data-testid="hub-quest-item"]')).toBeTruthy();
    expect(document.querySelector('[data-testid="hub-notes"]')!.textContent).toContain('Strange Dreams');
    expect(document.querySelector('[data-testid="hub-note-item"]')).toBeTruthy();
    expect(document.querySelector('[data-testid="hub-history"]')!.textContent).toContain('Quest added: Find the Giant Relic');
    expect(document.querySelector('[data-testid="hub-add-quest"]')).toBeTruthy();
    expect(document.querySelector('[data-testid="hub-add-note"]')).toBeTruthy();
  });

  it('does not guess a campaign from /api/party when none is selected', async () => {
    state.currentCampaign = null;
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/party') return Promise.resolve({ groups: [{ id: 9, members: [] }] });
      if (path === '/api/campaigns/9/hub') return Promise.resolve({ ...hubPayload, campaign: { id: 9, name: 'Fallback Camp' } });
      return Promise.resolve([]);
    });
    await exposed.renderPartyHub();
    expect(api).not.toHaveBeenCalledWith('GET', '/api/campaigns/9/hub');
    expect(document.querySelector('[data-testid="party-hub"]')!.textContent).toContain('Select a campaign');
  });

  it('quick-adds, edits, updates status and deletes shared quests from the hub', async () => {
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/hub') return Promise.resolve(hubPayload);
      return Promise.resolve({});
    });
    await exposed.renderPartyHub();

    (document.getElementById('hubQuestQuickName') as HTMLInputElement).value = 'New Hub Quest';
    await exposed.hubQuickAddQuest();
    expect(api).toHaveBeenCalledWith('POST', '/api/campaigns/5/quests', { name: 'New Hub Quest', status: 'open' });

    exposed.showHubQuestModal(11);
    expect((document.getElementById('genericModalBody') as HTMLElement).innerHTML).toContain('data-testid="hub-quest-save"');
    expect((document.getElementById('hubQuestName') as HTMLInputElement).value).toBe('Find the Giant Relic');
    (document.getElementById('hubQuestName') as HTMLInputElement).value = 'Find the Giant Relic (updated)';
    (document.getElementById('hubQuestStatus') as HTMLSelectElement).value = 'done';
    await exposed.saveHubQuest(11);
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-quests/11', {
      name: 'Find the Giant Relic (updated)', description: 'A relic in the north', status: 'done', notes: 'Ask the innkeeper',
    });
    expect(mocks.hideModal).toHaveBeenCalled();

    await exposed.hubUpdateQuestStatus(12, 'failed');
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-quests/12', { status: 'failed' });

    await exposed.hubDeleteQuest(12);
    expect(api).toHaveBeenCalledWith('DELETE', '/api/campaign-quests/12');
  });

  it('quick-adds notes with visibility and resolves, updates visibility and deletes them', async () => {
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/hub') return Promise.resolve(hubPayload);
      return Promise.resolve({});
    });
    await exposed.renderPartyHub();

    (document.getElementById('hubNoteQuickTitle') as HTMLInputElement).value = 'DM Secret';
    (document.getElementById('hubNoteQuickVisibility') as HTMLSelectElement).value = 'dm';
    await exposed.hubQuickAddNote();
    expect(api).toHaveBeenCalledWith('POST', '/api/campaigns/5/notes', {
      title: 'DM Secret', content: '', visibility: 'dm', status: 'open',
    });

    exposed.showHubNoteModal(21);
    expect((document.getElementById('genericModalBody') as HTMLElement).innerHTML).toContain('data-testid="hub-note-save"');
    (document.getElementById('hubNoteTitle') as HTMLInputElement).value = 'Strange Dreams';
    (document.getElementById('hubNoteContent') as HTMLTextAreaElement).value = 'Updated dream text';
    await exposed.saveHubNote(21);
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-notes/21', {
      title: 'Strange Dreams', content: 'Updated dream text', visibility: 'party', status: 'open',
    });

    await exposed.hubSetNoteStatus(21, 'resolved');
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-notes/21', { status: 'resolved' });

    await exposed.hubUpdateNoteVisibility(21, 'dm');
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-notes/21', { visibility: 'dm' });

    await exposed.hubDeleteNote(21);
    expect(api).toHaveBeenCalledWith('DELETE', '/api/campaign-notes/21');
  });

  it('shows an empty state when no campaign can be resolved', async () => {
    state.currentCampaign = null;
    api.mockResolvedValue([]);
    await exposed.renderPartyHub();
    expect(document.querySelector('[data-testid="party-hub"]')!.textContent).toContain('Select a campaign');
  });
});

describe('campaign travel board on locations tab', () => {
  function mockLocationsApi() {
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/locations') return Promise.resolve(campaignLocationsPayload);
      if (path === '/api/party') {
        return Promise.resolve([{ id: 5, members: [{ id: 3, name: 'Aria' }] }]);
      }
      if (path === '/api/characters/3/locations') {
        return Promise.resolve([{ location_id: 900, location_name: 'Silverymoon', location_type: 'city', relationship: 'home', description: 'Home city' }]);
      }
      if (path === '/api/locations') {
        return Promise.resolve([{ id: 101, name: 'Waterdeep', type: 'city' }, { id: 104, name: 'Phandalin', type: 'town' }]);
      }
      return Promise.resolve([]);
    });
  }

  it('renders current, visited and planned campaign travel above character history', async () => {
    mockLocationsApi();
    await exposed.renderPartyLocations();
    const content = document.getElementById('partyContent')!;
    expect(content.querySelector('h5')!.textContent).toContain('Campaign Locations');
    expect(content.querySelector('[data-testid="campaign-travel-board"]')).toBeTruthy();
    const cards = content.querySelectorAll('[data-testid="campaign-location-card"]');
    expect(cards.length).toBe(3);
    expect(content.querySelector('.campaign-location-card.is-current')!.textContent).toContain('Waterdeep');
    expect(content.textContent).toContain('Neverwinter');
    expect(content.textContent).toContain('Met the mayor');
    expect(content.textContent).toContain('Planned');
    expect(content.textContent).toContain('Silverymoon');
    expect(content.textContent).toContain('Character Location History');
    expect(content.querySelector('[data-testid="campaign-location-add"]')).toBeTruthy();
    expect(content.querySelector('#partyLocationMap')).toBeTruthy();
  });

  it('opens the add-location modal with fetched locations and saves relation + notes', async () => {
    mockLocationsApi();
    await exposed.renderPartyLocations();
    await exposed.showCampaignLocationModal();
    const modal = document.getElementById('genericModalBody') as HTMLElement;
    expect(modal.innerHTML).toContain('data-testid="campaign-location-save"');
    expect(modal.innerHTML).toContain('Phandalin');
    (document.getElementById('campaignLocationSelect') as HTMLSelectElement).value = '104';
    (document.getElementById('campaignLocationRelationship') as HTMLSelectElement).value = 'plan';
    (document.getElementById('campaignLocationNotes') as HTMLTextAreaElement).value = 'Heading there next';
    await exposed.saveCampaignLocation();
    expect(api).toHaveBeenCalledWith('POST', '/api/campaigns/5/locations', {
      location_id: 104, relationship: 'plan', notes: 'Heading there next',
    });
    expect(mocks.hideModal).toHaveBeenCalled();
  });

  it('edits, sets current and deletes campaign locations', async () => {
    mockLocationsApi();
    await exposed.renderPartyLocations();
    await exposed.showCampaignLocationModal(32);
    const modal = document.getElementById('genericModalBody') as HTMLElement;
    expect(document.getElementById('genericModalTitle')!.textContent).toBe('Edit Campaign Location');
    expect((document.getElementById('campaignLocationNotes') as HTMLTextAreaElement).value).toBe('Met the mayor');
    expect(modal.innerHTML).toContain('value="102" selected');
    (document.getElementById('campaignLocationSelect') as HTMLSelectElement).value = '102';
    (document.getElementById('campaignLocationRelationship') as HTMLSelectElement).value = 'quest';
    await exposed.saveCampaignLocation(32);
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-locations/32', {
      location_id: 102, relationship: 'quest', notes: 'Met the mayor',
    });

    await exposed.setCampaignLocationCurrent(33);
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-locations/33', { relationship: 'current' });

    await exposed.deleteCampaignLocation(33);
    expect(api).toHaveBeenCalledWith('DELETE', '/api/campaign-locations/33');
    expect(modal).toBeTruthy();
  });

  it('renders the campaign map panel and uploads a first map via POST', async () => {
    mockLocationsApi();
    mocks.pick.mockResolvedValue('/media/hub-map.png');
    await exposed.renderPartyLocations();
    const content = document.getElementById('partyContent')!;
    expect(content.querySelector('[data-testid="campaign-map-panel"]')!.textContent).toContain('No map uploaded yet.');
    expect(content.querySelector('[data-testid="campaign-map-upload"]')!.textContent).toContain('Upload map');
    expect(content.querySelector('[data-testid="campaign-map-preview"]')).toBeNull();

    await exposed.uploadCampaignMap();
    expect(api).toHaveBeenCalledWith('POST', '/api/campaigns/5/maps', { name: 'World Map', image_url: '/media/hub-map.png' });
    expect(mocks.toast).toHaveBeenCalledWith('Campaign map updated');
  });

  it('previews an existing campaign map and uploads over it via PUT', async () => {
    const existingMap = { id: 88, name: 'World Map', image_url: '/media/old.png' };
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/locations') return Promise.resolve([]);
      if (path === '/api/campaigns/5/maps') return Promise.resolve([existingMap]);
      if (path === '/api/party') return Promise.resolve([]);
      return Promise.resolve([]);
    });
    mocks.pick.mockResolvedValue('/media/new.png');
    await exposed.renderPartyLocations();
    const content = document.getElementById('partyContent')!;
    expect(content.querySelector('[data-testid="campaign-map-panel"]')!.textContent).toContain('World Map');
    expect(content.querySelector('[data-testid="campaign-map-preview"]')!.getAttribute('src')).toBe('/media/old.png');
    expect(content.querySelector('[data-testid="campaign-map-upload"]')!.textContent).toContain('Change map');

    await exposed.uploadCampaignMap();
    expect(api).toHaveBeenCalledWith('PUT', '/api/maps/88', { ...existingMap, image_url: '/media/new.png' });
    expect(api).not.toHaveBeenCalledWith('POST', '/api/campaigns/5/maps', expect.anything());
  });

  it('does not show an upload action without a resolved campaign', async () => {
    state.currentCampaign = null;
    api.mockResolvedValue([]);
    localStorage.removeItem('villum_campaign');
    await exposed.renderPartyLocations();
    const content = document.getElementById('partyContent')!;
    expect(content.querySelector('[data-testid="campaign-map-upload"]')).toBeNull();
    expect(content.querySelector('[data-testid="campaign-map-panel"]')!.textContent).toContain('Select a campaign');
  });
});

describe('shared campaign quest board on quests tab', () => {
  function mockQuestsApi() {
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/quests') return Promise.resolve(sharedQuestsPayload);
      if (path === '/api/party') {
        return Promise.resolve([{ id: 5, members: [{ id: 3, name: 'Aria' }] }]);
      }
      if (path === '/api/characters/3/quests') {
        return Promise.resolve([{ id: 77, name: 'Save the Village', status: 'active', notes: 'Village in peril' }]);
      }
      return Promise.resolve([]);
    });
  }

  it('renders grouped shared quest statuses above per-character quests', async () => {
    mockQuestsApi();
    await exposed.renderPartyQuests();
    const content = document.getElementById('partyContent')!;
    expect(content.querySelector('h5')!.textContent).toContain('Quests');
    const board = content.querySelector('[data-testid="campaign-quest-board"]')!;
    expect(board).toBeTruthy();
    expect(board.textContent).toContain('Campaign Quest Board');
    expect(board.querySelectorAll('[data-testid="shared-quest-item"]').length).toBe(4);
    for (const label of ['Open', 'In Progress', 'Done', 'Failed']) {
      expect(board.textContent).toContain(label);
    }
    expect(board.textContent).toContain('Shared Open Quest');
    expect(board.textContent).toContain('Open notes');
    expect(content.querySelector('[data-testid="campaign-quest-add"]')).toBeTruthy();
    expect(content.textContent).toContain('Character Quests');
    expect(content.textContent).toContain('Save the Village');
  });

  it('creates, edits, updates status and deletes shared quests', async () => {
    mockQuestsApi();
    await exposed.renderPartyQuests();

    exposed.showSharedQuestModal();
    expect((document.getElementById('genericModalBody') as HTMLElement).innerHTML).toContain('data-testid="shared-quest-save"');
    (document.getElementById('sharedQuestName') as HTMLInputElement).value = 'New Shared Quest';
    (document.getElementById('sharedQuestDescription') as HTMLTextAreaElement).value = 'Description';
    (document.getElementById('sharedQuestStatus') as HTMLSelectElement).value = 'open';
    (document.getElementById('sharedQuestNotes') as HTMLTextAreaElement).value = 'Notes';
    await exposed.saveSharedQuest();
    expect(api).toHaveBeenCalledWith('POST', '/api/campaigns/5/quests', {
      name: 'New Shared Quest', description: 'Description', status: 'open', notes: 'Notes',
    });

    exposed.showSharedQuestModal(41);
    expect((document.getElementById('sharedQuestName') as HTMLInputElement).value).toBe('Shared Open Quest');
    (document.getElementById('sharedQuestName') as HTMLInputElement).value = 'Edited Shared Quest';
    await exposed.saveSharedQuest(41);
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-quests/41', {
      name: 'Edited Shared Quest', description: 'Open desc', status: 'open', notes: 'Open notes',
    });

    await exposed.updateSharedQuestStatus(41, 'done');
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-quests/41', { status: 'done' });

    await exposed.deleteSharedQuest(41);
    expect(api).toHaveBeenCalledWith('DELETE', '/api/campaign-quests/41');
  });
});

describe('campaign scoping, NPC details and analytics on party tabs', () => {
  function mockCampaignApi(extra: Record<string, any> = {}) {
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/party') {
        return Promise.resolve([
          { id: 5, members: [{ id: 3, name: 'Aria', level: 4 }, { id: 4, name: 'Bram', level: 6 }] },
          { id: 6, members: [{ id: 9, name: 'Other Campaign Hero', level: 1 }] },
        ]);
      }
      if (Object.prototype.hasOwnProperty.call(extra, path)) return Promise.resolve(extra[path]);
      return Promise.resolve([]);
    });
  }

  it('limits per-character requests to members of the active campaign', async () => {
    mockCampaignApi({
      '/api/characters/3/sessions': [{ id: 1, session_date: '2026-02-02', title: 'Aria Session', notes: '' }],
      '/api/characters/4/sessions': [{ id: 2, session_date: '2026-02-01', title: 'Bram Session', notes: '' }],
      '/api/characters/9/sessions': [{ id: 3, session_date: '2026-02-03', title: 'Other Campaign Session', notes: '' }],
    });
    await exposed.renderPartySessions();
    const content = document.getElementById('partyContent')!.textContent || '';
    expect(content).toContain('Aria Session');
    expect(content).toContain('Bram Session');
    expect(content).not.toContain('Other Campaign Session');
    expect(api).not.toHaveBeenCalledWith('GET', '/api/characters/9/sessions');
  });

  it('shows NPC relationships and notes and searches across them', async () => {
    mockCampaignApi({
      '/api/characters/3/npcs': [
        { id: 1, npc_id: 101, npc_name: 'Mentor', relationship: 'mentor', notes: 'Met in the tavern' },
      ],
      '/api/characters/4/npcs': [
        { id: 2, npc_id: 102, npc_name: 'Rival', relationship: 'rival', notes: 'Stole the seals' },
      ],
    });
    await exposed.renderPartyNPCs();
    const content = document.getElementById('partyContent')!;
    expect(content.textContent).toContain('mentor');
    expect(content.textContent).toContain('Met in the tavern');
    const input = document.getElementById('partyNpcFilter') as HTMLInputElement;
    input.value = 'rival';
    input.dispatchEvent(new Event('input'));
    expect(content.textContent).toContain('Rival');
    expect(content.textContent).not.toContain('Mentor');
  });

  it('groups complete character quests and renders descriptions', async () => {
    mockCampaignApi({
      '/api/characters/3/quests': [{ id: 7, name: 'Slay Dragon', description: 'Dragon desc', status: 'complete', notes: 'Reward claimed' }],
    });
    await exposed.renderPartyQuests();
    const content = document.getElementById('partyContent')!;
    expect(content.textContent).toContain('Slay Dragon');
    expect(content.textContent).toContain('Complete');
    expect(content.textContent).toContain('Dragon desc');
    expect(content.textContent).toContain('Reward claimed');
  });

  it('aggregates session XP/gold and shared/character quest completion', async () => {
    mockCampaignApi({
      '/api/characters/3/sessions': [{ id: 1, title: 'Win', xp_earned: 120, gold_earned: 75 }],
      '/api/characters/3/quests': [{ id: 2, name: 'Done Quest', status: 'complete' }],
      '/api/campaigns/5/quests': [
        { id: 8, name: 'Shared Done', status: 'done' },
        { id: 9, name: 'Shared Open', status: 'open' },
      ],
    });
    await exposed.renderPartyAnalytics();
    const content = document.getElementById('partyContent')!.textContent || '';
    expect(content).toContain('120');
    expect(content).toContain('XP Earned');
    expect(content).toContain('75');
    expect(content).toContain('1/2');
    expect(content).toContain('Character Quests (1 complete)');
  });
});
