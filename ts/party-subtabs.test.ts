import { describe, it, expect, vi, beforeEach } from 'vitest';

const { exposed, state, mocks } = vi.hoisted(() => ({
  exposed: {} as Record<string, any>,
  state: { currentCampaign: null as any },
  mocks: {
    api: vi.fn(),
    pick: vi.fn(),
    toast: vi.fn(),
    confirmDialog: vi.fn(async (..._args: any[]) => true),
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
  confirmDialog: (...args: any[]) => mocks.confirmDialog(...args),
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
  todos: [
    { id: 31, campaign_id: 5, title: 'Prep the ambush', notes: 'North road', is_done: false, due_date: '2026-03-01', sort_order: 0 },
    { id: 32, campaign_id: 5, title: 'Buy torches', notes: '', is_done: true, due_date: '', sort_order: 1 },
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
  mocks.confirmDialog.mockReset();
  mocks.confirmDialog.mockResolvedValue(true);
  mocks.showModal.mockClear();
  state.currentCampaign = { id: 5, name: 'Storm King', my_role: 'dm' };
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

  it('renders campaign todos with done state, notes and due date', async () => {
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/hub') return Promise.resolve(hubPayload);
      return Promise.resolve([]);
    });
    await exposed.renderPartyHub();

    const card = document.querySelector('[data-testid="hub-todos"]')!;
    expect(card).toBeTruthy();
    expect(card.textContent).toContain('Prep the ambush');
    expect(card.textContent).toContain('North road');
    expect(card.textContent).toContain('2026-03-01');
    expect(card.textContent).toContain('Buy torches');
    expect(card.querySelectorAll('[data-testid="hub-todo-item"]').length).toBe(2);
    expect(card.querySelector('[data-testid="hub-add-todo"]')).toBeTruthy();

    const items = card.querySelectorAll('[data-testid="hub-todo-item"]');
    const openToggle = items[0].querySelector('[data-testid="hub-todo-toggle"]') as HTMLInputElement;
    const doneToggle = items[1].querySelector('[data-testid="hub-todo-toggle"]') as HTMLInputElement;
    expect(openToggle.checked).toBe(false);
    expect(doneToggle.checked).toBe(true);
    expect(items[0].classList.contains('hub-todo-done')).toBe(false);
    expect(items[1].classList.contains('hub-todo-done')).toBe(true);
    expect(items[1].textContent).toContain('Buy torches');
    expect(card.querySelectorAll('[data-testid="hub-todo-delete"]').length).toBe(2);
  });

  it('fetches campaign todos when the hub payload omits them', async () => {
    const { todos: _omitted, ...hubWithoutTodos } = hubPayload;
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/hub') return Promise.resolve(hubWithoutTodos);
      if (path === '/api/campaigns/5/todos') return Promise.resolve(hubPayload.todos);
      return Promise.resolve([]);
    });
    await exposed.renderPartyHub();
    expect(api).toHaveBeenCalledWith('GET', '/api/campaigns/5/todos');
    expect(document.querySelector('[data-testid="hub-todos"]')!.textContent).toContain('Prep the ambush');
  });

  it('toggles, adds and deletes todos and refreshes the hub after each mutation', async () => {
    let hubGets = 0;
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/hub') { hubGets++; return Promise.resolve(hubPayload); }
      return Promise.resolve({});
    });
    await exposed.renderPartyHub();
    expect(hubGets).toBe(1);

    await exposed.hubToggleTodo(31, true);
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-todos/31', { is_done: true });
    expect(mocks.toast).toHaveBeenCalledWith('Todo completed');
    expect(hubGets).toBe(2);

    await exposed.hubToggleTodo(32, false);
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-todos/32', { is_done: false });
    expect(mocks.toast).toHaveBeenCalledWith('Todo reopened');
    expect(hubGets).toBe(3);

    (document.getElementById('hubTodoQuickTitle') as HTMLInputElement).value = 'New todo';
    await exposed.hubQuickAddTodo();
    expect(api).toHaveBeenCalledWith('POST', '/api/campaigns/5/todos', { title: 'New todo' });
    expect(mocks.toast).toHaveBeenCalledWith('Todo added');
    expect(hubGets).toBe(4);

    (document.getElementById('hubTodoQuickTitle') as HTMLInputElement).value = '   ';
    const postCallsBefore = api.mock.calls.filter((c: any[]) => c[0] === 'POST').length;
    await exposed.hubQuickAddTodo();
    expect(api.mock.calls.filter((c: any[]) => c[0] === 'POST').length).toBe(postCallsBefore);
    expect(mocks.toast).toHaveBeenCalledWith('Todo title is required', true);

    await exposed.hubDeleteTodo(31);
    expect(mocks.confirmDialog).toHaveBeenCalledWith('Delete this todo?', { confirmLabel: 'Delete' });
    expect(api).toHaveBeenCalledWith('DELETE', '/api/campaign-todos/31');
    expect(mocks.toast).toHaveBeenCalledWith('Todo deleted');
    expect(hubGets).toBe(5);
  });

  it('does not delete a todo when the confirmation is cancelled', async () => {
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/hub') return Promise.resolve(hubPayload);
      return Promise.resolve({});
    });
    mocks.confirmDialog.mockResolvedValueOnce(false);
    await exposed.renderPartyHub();
    await exposed.hubDeleteTodo(31);
    expect(api).not.toHaveBeenCalledWith('DELETE', '/api/campaign-todos/31');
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
      objectives: '[]', rewards: '', due_date: '', linked_npc_ids: '[]', linked_location_ids: '[]',
    });

    exposed.showSharedQuestModal(41);
    expect((document.getElementById('sharedQuestName') as HTMLInputElement).value).toBe('Shared Open Quest');
    (document.getElementById('sharedQuestName') as HTMLInputElement).value = 'Edited Shared Quest';
    await exposed.saveSharedQuest(41);
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-quests/41', {
      name: 'Edited Shared Quest', description: 'Open desc', status: 'open', notes: 'Open notes',
      objectives: '[]', rewards: '', due_date: '', linked_npc_ids: '[]', linked_location_ids: '[]',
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

describe('campaign NPC hub on npcs tab', () => {
  function mockNpcApi() {
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/npcs') {
        return Promise.resolve([
          { id: 71, campaign_id: 5, npc_id: 101, npc_name: 'Mentor', npc_race: 'Elf', npc_class: 'Wizard', npc_race_color: '#7dd3fc', role: 'ally', notes: 'Knows the pass' },
          { id: 72, campaign_id: 5, npc_id: 102, npc_name: 'Rival', npc_race: 'Human', npc_class: 'Rogue', role: 'rival', notes: '' },
        ]);
      }
      if (path === '/api/npcs') {
        return Promise.resolve([
          { id: 101, name: 'Mentor', race: 'Elf', class: 'Wizard', description: 'Old sage' },
          { id: 102, name: 'Rival', race: 'Human', class: 'Rogue', description: 'Sly thief' },
          { id: 103, name: 'Unlinked', race: 'Dwarf', class: 'Cleric', description: '' },
        ]);
      }
      if (path === '/api/party') {
        return Promise.resolve([{ id: 5, members: [{ id: 3, name: 'Aria' }] }]);
      }
      if (path === '/api/characters/3/npcs') {
        return Promise.resolve([{ id: 1, npc_id: 101, npc_name: 'Mentor', relationship: 'mentor', notes: 'Met in the tavern' }]);
      }
      return Promise.resolve({});
    });
  }

  it('renders the campaign NPC hub with merged personal details and filters both sections', async () => {
    mockNpcApi();
    await exposed.renderPartyNPCs();
    const content = document.getElementById('partyContent')!;
    expect(content.querySelector('[data-testid="campaign-npc-hub"]')).toBeTruthy();
    expect(content.querySelector('[data-testid="campaign-npc-filter"]')).toBeTruthy();
    expect(content.querySelector('[data-testid="campaign-npc-add"]')).toBeTruthy();
    expect(content.querySelector('[data-testid="campaign-npc-link"]')).toBeTruthy();
    const items = content.querySelectorAll('[data-testid="campaign-npc-item"]');
    expect(items.length).toBe(2);
    const hubText = content.querySelector('[data-testid="campaign-npc-hub"]')!.textContent || '';
    expect(hubText).toContain('Mentor');
    expect(hubText).toContain('Elf');
    expect(hubText).toContain('Wizard');
    expect(hubText).toContain('ally');
    expect(hubText).toContain('Old sage');
    expect(hubText).toContain('Knows the pass');
    expect(content.querySelector('[data-testid="campaign-npc-hub"]')!.innerHTML).toContain('#7dd3fc');
    expect(content.querySelector('[data-testid="campaign-npc-edit"]')).toBeTruthy();
    expect(content.querySelector('[data-testid="campaign-npc-unlink"]')).toBeTruthy();
    // Character relationships remain below the hub.
    expect(content.textContent).toContain('Character Relationships');
    expect(content.textContent).toContain('Met in the tavern');

    const input = document.getElementById('partyNpcFilter') as HTMLInputElement;
    input.value = 'rival';
    input.dispatchEvent(new Event('input'));
    const hubAfter = content.querySelector('[data-testid="campaign-npc-hub"]')!.textContent || '';
    expect(hubAfter).toContain('Rival');
    expect(hubAfter).not.toContain('Mentor');
    expect(content.querySelector('#partyNpcList')!.textContent).not.toContain('Mentor');
  });

  it('creates, links, edits and unlinks campaign NPCs', async () => {
    mockNpcApi();
    await exposed.renderPartyNPCs();
    const api = mocks.api;

    exposed.showCampaignNpcCreateModal();
    const modal = document.getElementById('genericModalBody') as HTMLElement;
    expect(modal.innerHTML).toContain('data-testid="campaign-npc-save"');
    (document.getElementById('campaignNpcName') as HTMLInputElement).value = 'Innkeeper';
    (document.getElementById('campaignNpcRace') as HTMLInputElement).value = 'Halfling';
    (document.getElementById('campaignNpcClass') as HTMLInputElement).value = 'Bard';
    (document.getElementById('campaignNpcDescription') as HTMLTextAreaElement).value = 'Friendly owner';
    (document.getElementById('campaignNpcRole') as HTMLInputElement).value = 'ally';
    (document.getElementById('campaignNpcNotes') as HTMLTextAreaElement).value = 'Owns the inn';
    await exposed.saveCampaignNpcCreate();
    expect(api).toHaveBeenCalledWith('POST', '/api/campaigns/5/npcs/create-and-link', {
      name: 'Innkeeper', race: 'Halfling', class: 'Bard', description: 'Friendly owner', role: 'ally', notes: 'Owns the inn',
    });
    expect(mocks.hideModal).toHaveBeenCalled();

    await exposed.showCampaignNpcLinkModal();
    expect(modal.innerHTML).toContain('data-testid="campaign-npc-save"');
    expect(modal.innerHTML).toContain('Unlinked');
    expect(modal.innerHTML).not.toContain('value="101"');
    (document.getElementById('campaignNpcLinkSelect') as HTMLSelectElement).value = '103';
    (document.getElementById('campaignNpcLinkRole') as HTMLInputElement).value = 'merchant';
    (document.getElementById('campaignNpcLinkNotes') as HTMLTextAreaElement).value = 'Sells maps';
    await exposed.saveCampaignNpcLink();
    expect(api).toHaveBeenCalledWith('POST', '/api/campaigns/5/npcs', {
      npc_id: 103, role: 'merchant', notes: 'Sells maps',
    });

    exposed.showCampaignNpcEditModal(71);
    expect(modal.innerHTML).toContain('data-testid="campaign-npc-save"');
    expect((document.getElementById('campaignNpcEditRole') as HTMLInputElement).value).toBe('ally');
    (document.getElementById('campaignNpcEditRole') as HTMLInputElement).value = 'mentor';
    (document.getElementById('campaignNpcEditNotes') as HTMLTextAreaElement).value = 'Updated notes';
    await exposed.saveCampaignNpcEdit(71);
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-npcs/71', { role: 'mentor', notes: 'Updated notes' });

    await exposed.unlinkCampaignNpc(72);
    expect(api).toHaveBeenCalledWith('DELETE', '/api/campaign-npcs/72');
  });

  it('shows guidance when no campaign is selected', async () => {
    state.currentCampaign = null;
    localStorage.removeItem('villum_campaign');
    api.mockResolvedValue({});
    await exposed.renderPartyNPCs();
    const content = document.getElementById('partyContent')!;
    expect(content.querySelector('[data-testid="campaign-npc-hub"]')!.textContent).toContain('Select a campaign');
    expect(content.querySelector('[data-testid="campaign-npc-add"]')).toBeNull();
  });
});

describe('campaign map library and manager on locations tab', () => {
  const mapA = { id: 81, campaign_id: 5, name: 'World Map', image_url: '/media/world.png', width: 1000, height: 800, grid_size: 50, grid_units: 'ft', is_active: false, fog_of_war: '[]' };
  const mapB = { id: 82, campaign_id: 5, name: 'Cave', image_url: '', width: 1000, height: 800, grid_size: 25, grid_units: 'ft', is_active: true, fog_of_war: '[[0,1],[1,0]]' };

  function mockMapApi(pins: any[] = []) {
    api.mockImplementation((method: string, path: string) => {
      if (path === '/api/campaigns/5/locations') return Promise.resolve([]);
      if (path === '/api/campaigns/5/maps') return Promise.resolve([mapA, mapB]);
      if (path === '/api/maps/82/pins') return Promise.resolve([...pins]);
      if (path === '/api/party') return Promise.resolve([]);
      return Promise.resolve({});
    });
  }

  it('lists the map library and activates, creates, edits and deletes maps', async () => {
    mockMapApi();
    await exposed.renderPartyLocations();
    const content = document.getElementById('partyContent')!;
    expect(content.querySelector('[data-testid="campaign-map-library"]')).toBeTruthy();
    expect(content.querySelectorAll('[data-testid="campaign-map-card"]').length).toBe(2);
    expect(content.querySelector('[data-testid="campaign-map-create"]')).toBeTruthy();
    expect(content.querySelector('[data-testid="campaign-map-activate"]')).toBeTruthy();
    expect(content.querySelector('[data-testid="campaign-map-manage"]')).toBeTruthy();
    expect(content.querySelector('[data-testid="campaign-map-edit"]')).toBeTruthy();
    expect(content.querySelector('[data-testid="campaign-map-delete"]')).toBeTruthy();
    expect(content.querySelector('[data-testid="campaign-map-library"]')!.textContent).toContain('Cave');
    expect(content.querySelector('[data-testid="campaign-map-library"]')!.textContent).toContain('Active');

    await exposed.activateCampaignMap(81);
    expect(api).toHaveBeenCalledWith('POST', '/api/campaigns/5/maps/81/activate');

    mocks.pick.mockResolvedValue('/media/new-map.png');
    exposed.showCampaignMapModal();
    const modal = document.getElementById('genericModalBody') as HTMLElement;
    expect(modal.innerHTML).toContain('data-testid="campaign-map-save"');
    (document.getElementById('campaignMapName') as HTMLInputElement).value = 'Ruins';
    (document.getElementById('campaignMapGridSize') as HTMLInputElement).value = '25';
    (document.getElementById('campaignMapGridUnits') as HTMLInputElement).value = 'm';
    await exposed.chooseCampaignMapImage();
    expect(document.getElementById('campaignMapImageLabel')!.textContent).toContain('/media/new-map.png');
    await exposed.saveCampaignMap();
    expect(api).toHaveBeenCalledWith('POST', '/api/campaigns/5/maps', {
      name: 'Ruins', image_url: '/media/new-map.png', grid_size: 25, grid_units: 'm', width: 1000, height: 800,
    });

    exposed.showCampaignMapModal(82);
    expect((document.getElementById('campaignMapName') as HTMLInputElement).value).toBe('Cave');
    expect((document.getElementById('campaignMapGridSize') as HTMLInputElement).value).toBe('25');
    (document.getElementById('campaignMapName') as HTMLInputElement).value = 'Cavern';
    (document.getElementById('campaignMapGridSize') as HTMLInputElement).value = '30';
    await exposed.saveCampaignMap(82);
    expect(api).toHaveBeenCalledWith('PUT', '/api/maps/82', expect.objectContaining({
      name: 'Cavern', grid_size: 30, grid_units: 'ft', width: 1000, height: 800, is_active: true, fog_of_war: '[[0,1],[1,0]]',
    }));

    await exposed.deleteCampaignMap(81);
    expect(api).toHaveBeenCalledWith('DELETE', '/api/maps/81');
  });

  it('opens the map manager, toggles pins, and saves fog cells', async () => {
    const pins: any[] = [
      { id: 55, map_id: 82, name: 'Entrance', type: 'dungeon', x: 250, y: 400, icon: 'fa-map-pin', color: '#b8963e', is_hidden: false, sort_order: 0, snap_to_grid: false },
    ];
    api.mockImplementation((method: string, path: string, body: any) => {
      if (path === '/api/campaigns/5/locations') return Promise.resolve([]);
      if (path === '/api/campaigns/5/maps') return Promise.resolve([mapA, mapB]);
      if (path === '/api/party') return Promise.resolve([]);
      if (path === '/api/maps/82/pins' && method === 'GET') return Promise.resolve([...pins]);
      if (path === '/api/maps/82/pins' && method === 'POST') {
        pins.push({ id: 56, map_id: 82, ...body });
        return Promise.resolve({ id: 56 });
      }
      if (path.startsWith('/api/map-pins/') && method === 'DELETE') {
        const id = Number(path.split('/').pop());
        const idx = pins.findIndex((p) => Number(p.id) === id);
        if (idx >= 0) pins.splice(idx, 1);
        return Promise.resolve({ ok: true });
      }
      return Promise.resolve({});
    });
    await exposed.renderPartyLocations();
    await exposed.openCampaignMapManager(82);
    const modal = document.getElementById('genericModalBody') as HTMLElement;
    expect(modal.querySelector('[data-testid="campaign-map-manager"]')).toBeTruthy();
    const canvas = modal.querySelector('[data-testid="campaign-map-manager-canvas"]') as HTMLElement;
    expect(canvas).toBeTruthy();
    expect(modal.querySelectorAll('[data-testid="campaign-map-pin-item"]').length).toBe(1);
    expect(modal.querySelectorAll('[data-testid="campaign-map-fog-cell"]').length).toBe(8 * 12);
    const markedCell = modal.querySelector('[data-fog-row="0"][data-fog-col="1"]') as HTMLElement;
    const clearCell = modal.querySelector('[data-fog-row="0"][data-fog-col="0"]') as HTMLElement;
    expect(markedCell.style.background).not.toBe(clearCell.style.background);

    canvas.getBoundingClientRect = () => ({ left: 0, top: 0, width: 1000, height: 800, right: 1000, bottom: 800, x: 0, y: 0, toJSON() {} }) as any;
    exposed.campaignMapManagerCanvasClick({ clientX: 500, clientY: 200, target: canvas } as any);
    (document.getElementById('campaignMapPinName') as HTMLInputElement).value = 'Secret Door';
    (document.getElementById('campaignMapPinType') as HTMLInputElement).value = 'dungeon';
    (document.getElementById('campaignMapPinHidden') as HTMLInputElement).checked = true;
    await exposed.addCampaignMapPin();
    expect(api).toHaveBeenCalledWith('POST', '/api/maps/82/pins', {
      name: 'Secret Door', type: 'dungeon', x: 500, y: 200, icon: 'fa-map-pin', color: '#b8963e',
      is_hidden: true, sort_order: 0, snap_to_grid: false,
    });
    expect(document.querySelectorAll('[data-testid="campaign-map-pin-item"]').length).toBe(2);

    await exposed.deleteCampaignMapPin(55);
    expect(api).toHaveBeenCalledWith('DELETE', '/api/map-pins/55');
    expect(document.querySelectorAll('[data-testid="campaign-map-pin-item"]').length).toBe(1);

    const cell = document.querySelector('[data-fog-row="0"][data-fog-col="0"]') as HTMLElement;
    exposed.campaignMapManagerCanvasClick({ clientX: 10, clientY: 10, target: cell } as any);
    expect(cell.style.background).toContain('rgba');
    await exposed.saveCampaignMapFog();
    const fogCall = api.mock.calls.find((c: any[]) => c[0] === 'PUT' && c[1] === '/api/maps/82/fog');
    expect(fogCall).toBeTruthy();
    const grid = JSON.parse(fogCall![2].fog_of_war);
    expect(grid.length).toBe(8);
    expect(grid[0].length).toBe(12);
    expect(grid[0][0]).toBe(1);
    expect(grid[0][1]).toBe(1);
    expect(grid[1][0]).toBe(1);
    expect(grid[2][0]).toBe(0);
  });
});

describe('shared quest tracker metadata and modal', () => {
  const trackedQuests = [
    {
      id: 41, campaign_id: 5, name: 'Find the Relic', description: 'North of the city', status: 'open', notes: '',
      rewards: '500 gp', due_date: '2000-01-01',
      objectives: JSON.stringify([{ text: 'Talk to the sage', done: true }, { text: 'Cross the river', done: false }]),
      linked_npc_ids: '[101]', linked_location_ids: '[201]',
    },
    {
      id: 45, campaign_id: 5, name: 'Escort the Caravan', description: 'South road', status: 'in_progress', notes: '',
      rewards: '', due_date: '', objectives: '[]', linked_npc_ids: '[]', linked_location_ids: '[]',
    },
  ];

  function mockQuestApi() {
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/quests') return Promise.resolve(trackedQuests);
      if (path === '/api/campaigns/5/npcs') {
        return Promise.resolve([{ id: 71, campaign_id: 5, npc_id: 101, npc_name: 'Sage', role: 'ally' }]);
      }
      if (path === '/api/locations') return Promise.resolve([{ id: 201, name: 'River Crossing', type: 'region' }]);
      if (path === '/api/party') return Promise.resolve([{ id: 5, members: [{ id: 3, name: 'Aria' }] }]);
      if (path === '/api/characters/3/quests') return Promise.resolve([]);
      return Promise.resolve({});
    });
  }

  it('shows objective progress, rewards, overdue due date and linked names, and filters cards', async () => {
    mockQuestApi();
    await exposed.renderPartyQuests();
    const content = document.getElementById('partyContent')!;
    const boardText = content.querySelector('[data-testid="campaign-quest-board"]')!.textContent || '';
    expect(boardText).toContain('1/2 objectives');
    expect(boardText).toContain('500 gp');
    expect(boardText).toContain('Overdue');
    expect(boardText).toContain('2000-01-01');
    expect(boardText).toContain('Sage');
    expect(boardText).toContain('River Crossing');
    expect(content.querySelectorAll('[data-testid="shared-quest-item"]').length).toBe(2);

    const filter = document.getElementById('campaignQuestFilter') as HTMLInputElement;
    filter.value = 'caravan';
    filter.dispatchEvent(new Event('input'));
    expect(content.querySelectorAll('[data-testid="shared-quest-item"]').length).toBe(1);
    expect(content.querySelector('[data-testid="campaign-quest-board"]')!.textContent).toContain('Escort the Caravan');
    expect(content.querySelector('[data-testid="campaign-quest-board"]')!.textContent).not.toContain('Find the Relic');

    filter.value = 'river';
    filter.dispatchEvent(new Event('input'));
    expect(content.querySelectorAll('[data-testid="shared-quest-item"]').length).toBe(1);
    expect(content.querySelector('[data-testid="campaign-quest-board"]')!.textContent).toContain('Find the Relic');

    filter.value = 'nothing-matches';
    filter.dispatchEvent(new Event('input'));
    expect(content.querySelectorAll('[data-testid="shared-quest-item"]').length).toBe(0);
    expect(content.querySelector('[data-testid="campaign-quest-board"]')!.textContent).toContain('No shared quests match');
  });

  it('parses array-shaped objectives and linked ids defensively', async () => {
    api.mockImplementation((_m: string, path: string) => {
      if (path === '/api/campaigns/5/quests') {
        return Promise.resolve([{
          id: 46, campaign_id: 5, name: 'Array Quest', description: '', status: 'open', notes: '',
          rewards: '', due_date: '', objectives: [{ text: 'Array objective', done: true }],
          linked_npc_ids: [101], linked_location_ids: [201],
        }]);
      }
      if (path === '/api/campaigns/5/npcs') return Promise.resolve([{ id: 71, npc_id: 101, npc_name: 'Sage' }]);
      if (path === '/api/locations') return Promise.resolve([{ id: 201, name: 'River Crossing' }]);
      if (path === '/api/party') return Promise.resolve([{ id: 5, members: [{ id: 3, name: 'Aria' }] }]);
      return Promise.resolve([]);
    });
    await exposed.renderPartyQuests();
    const text = document.getElementById('partyContent')!.textContent || '';
    expect(text).toContain('1/1 objectives');
    expect(text).toContain('Sage');
    expect(text).toContain('River Crossing');
  });

  it('adds objectives, links NPCs/locations and saves the encoded tracker payload', async () => {
    mockQuestApi();
    await exposed.renderPartyQuests();
    exposed.showSharedQuestModal();
    const modal = document.getElementById('genericModalBody') as HTMLElement;
    expect(modal.innerHTML).toContain('id="sharedQuestObjectivesList"');
    expect(modal.innerHTML).toContain('id="sharedQuestNewObjective"');
    expect(modal.innerHTML).toContain('id="sharedQuestRewards"');
    expect(modal.innerHTML).toContain('id="sharedQuestDueDate"');
    expect(modal.innerHTML).toContain('id="sharedQuestNpcLinks"');
    expect(modal.innerHTML).toContain('id="sharedQuestLocationLinks"');
    expect(modal.innerHTML).toContain('Sage');
    expect(modal.innerHTML).toContain('River Crossing');

    (document.getElementById('sharedQuestName') as HTMLInputElement).value = 'New Tracker Quest';
    (document.getElementById('sharedQuestDescription') as HTMLTextAreaElement).value = 'Tracked';
    (document.getElementById('sharedQuestRewards') as HTMLTextAreaElement).value = '100 gp';
    (document.getElementById('sharedQuestDueDate') as HTMLInputElement).value = '2026-12-31';
    (document.getElementById('sharedQuestNewObjective') as HTMLInputElement).value = 'Find the key';
    exposed.addSharedQuestObjective();
    (document.getElementById('sharedQuestNewObjective') as HTMLInputElement).value = 'Open the vault';
    exposed.addSharedQuestObjective();
    const rows = modal.querySelectorAll('.shared-quest-objective-row');
    expect(rows.length).toBe(2);
    (rows[0].querySelector('input[type="checkbox"]') as HTMLInputElement).checked = true;

    const npcSelect = document.getElementById('sharedQuestNpcLinks') as HTMLSelectElement;
    Array.from(npcSelect.options).forEach((o) => { o.selected = o.value === '101'; });
    const locSelect = document.getElementById('sharedQuestLocationLinks') as HTMLSelectElement;
    Array.from(locSelect.options).forEach((o) => { o.selected = o.value === '201'; });

    await exposed.saveSharedQuest();
    expect(api).toHaveBeenCalledWith('POST', '/api/campaigns/5/quests', {
      name: 'New Tracker Quest', description: 'Tracked', status: 'open', notes: '',
      objectives: JSON.stringify([{ text: 'Find the key', done: true }, { text: 'Open the vault', done: false }]),
      rewards: '100 gp', due_date: '2026-12-31', linked_npc_ids: '[101]', linked_location_ids: '[201]',
    });
  });

  it('prefills the edit modal, removes an objective and saves encoded updates', async () => {
    mockQuestApi();
    await exposed.renderPartyQuests();
    exposed.showSharedQuestModal(41);
    const modal = document.getElementById('genericModalBody') as HTMLElement;
    expect(modal.querySelectorAll('.shared-quest-objective-row').length).toBe(2);
    expect((document.getElementById('sharedQuestRewards') as HTMLTextAreaElement).value).toBe('500 gp');
    expect((document.getElementById('sharedQuestDueDate') as HTMLInputElement).value).toBe('2000-01-01');
    const npcOption = Array.from((document.getElementById('sharedQuestNpcLinks') as HTMLSelectElement).options)
      .find((o) => o.value === '101');
    expect(npcOption?.selected).toBe(true);

    exposed.removeSharedQuestObjective(0);
    expect(modal.querySelectorAll('.shared-quest-objective-row').length).toBe(1);
    (document.getElementById('sharedQuestName') as HTMLInputElement).value = 'Find the Relic (updated)';
    await exposed.saveSharedQuest(41);
    expect(api).toHaveBeenCalledWith('PUT', '/api/campaign-quests/41', {
      name: 'Find the Relic (updated)', description: 'North of the city', status: 'open', notes: '',
      objectives: JSON.stringify([{ text: 'Cross the river', done: false }]),
      rewards: '500 gp', due_date: '2000-01-01', linked_npc_ids: '[101]', linked_location_ids: '[201]',
    });
  });
});
