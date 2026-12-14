import { beforeEach, describe, expect, it, vi } from 'vitest';

const { api, toast, showModal, hideModal } = vi.hoisted(() => ({
  api: vi.fn(),
  toast: vi.fn(),
  showModal: vi.fn(),
  hideModal: vi.fn(),
}));
vi.mock('./lib/api', () => ({ api }));
vi.mock('./navigation', () => ({ showView: vi.fn() }));
vi.mock('./lib/animations', () => ({ animateHpChange: vi.fn(), animateTurnChange: vi.fn() }));
vi.mock('./lib/dom', async (importOriginal) => {
  const orig: any = await importOriginal();
  return { ...orig, toast, showModal, hideModal };
});

import './combat-tracker';
import { setCurrentCampaign } from './lib/state';

const entry = (over: Record<string, unknown> = {}) => ({
  id: 5,
  name: 'Goblin',
  type: 'monster',
  ac: 15,
  hp_current: 7,
  hp_max: 7,
  initiative_roll: 0,
  initiative_mod: 2,
  turn_order: 1,
  is_active: true,
  ...over,
});

function addForm(values: { name?: string; type?: string; ac?: string; hpMax?: string; initMod?: string } = {}): void {
  document.body.innerHTML = `
    <input id="ceName" value="${values.name ?? 'Goblin'}">
    <select id="ceType">
      <option value="character">Character</option>
      <option value="monster">Monster</option>
      <option value="npc">NPC</option>
    </select>
    <input id="ceAC" type="number" value="${values.ac ?? '15'}">
    <input id="ceHPMax" type="number" value="${values.hpMax ?? '7'}">
    <input id="ceInitMod" type="number" value="${values.initMod ?? '2'}">
  `;
  (document.getElementById('ceType') as HTMLSelectElement).value = values.type ?? 'monster';
}

describe('combat tracker', () => {
  beforeEach(() => {
    api.mockReset();
    toast.mockReset();
    showModal.mockReset();
    hideModal.mockReset();
    document.body.innerHTML = '<div id="combatTrackerView"></div><div id="combatTrackerContent"></div>';
    (window as any).showCombatTracker = vi.fn();
    setCurrentCampaign(null);
  });

  describe('action economy', () => {
    beforeEach(() => { api.mockResolvedValue({}); });

    it('spends an action', async () => {
      await (window as any).useCombatEconomy(5, 'action');
      expect(api).toHaveBeenCalledWith('POST', '/api/combat/5/economy', { action: true });
    });

    it('spends 5 ft of movement', async () => {
      await (window as any).useCombatEconomy(7, 'move');
      expect(api).toHaveBeenCalledWith('POST', '/api/combat/7/economy', { movement: 5 });
    });
  });

  describe('saveNewCombatEntry', () => {
    it('POSTs campaign_id when a current campaign exists', async () => {
      setCurrentCampaign({ id: 42, name: 'Test Campaign' });
      addForm();
      api.mockResolvedValue({});

      await (window as any).saveNewCombatEntry();

      expect(api).toHaveBeenCalledWith('POST', '/api/combat', {
        name: 'Goblin',
        type: 'monster',
        ac: 15,
        hp_max: 7,
        hp_current: 7,
        initiative_mod: 2,
        campaign_id: 42,
      });
      expect(hideModal).toHaveBeenCalled();
      expect((window as any).showCombatTracker).toHaveBeenCalled();
      expect(toast).toHaveBeenCalledWith('Combatant added');
    });

    it('omits campaign_id when there is no current campaign', async () => {
      addForm({ name: 'Bandit', type: 'npc', ac: '12', hpMax: '11', initMod: '1' });
      api.mockResolvedValue({});

      await (window as any).saveNewCombatEntry();

      const [, , payload] = api.mock.calls[0];
      expect(payload).toEqual({
        name: 'Bandit',
        type: 'npc',
        ac: 12,
        hp_max: 11,
        hp_current: 11,
        initiative_mod: 1,
      });
      expect(payload).not.toHaveProperty('campaign_id');
    });

    it('falls back to default AC/HP/init when fields are empty', async () => {
      addForm({ ac: '', hpMax: '', initMod: '' });
      api.mockResolvedValue({});

      await (window as any).saveNewCombatEntry();

      const [, , payload] = api.mock.calls[0];
      expect(payload.ac).toBe(10);
      expect(payload.hp_max).toBe(10);
      expect(payload.hp_current).toBe(10);
      expect(payload.initiative_mod).toBe(0);
    });
  });

  describe('rollAllInitiative', () => {
    it('POSTs campaign_id when a campaign is present and toasts success', async () => {
      setCurrentCampaign({ id: 9 });
      api.mockImplementation((method: string, url: string) => {
        if (method === 'GET' && url === '/api/combat') return Promise.resolve([entry()]);
        if (method === 'POST' && url === '/api/combat/roll-initiative') return Promise.resolve({});
        return Promise.resolve({});
      });

      await (window as any).rollAllInitiative();

      expect(api).toHaveBeenCalledWith('POST', '/api/combat/roll-initiative', { campaign_id: 9 });
      expect(toast).toHaveBeenCalledWith('Initiative rolled for all combatants');
      expect((window as any).showCombatTracker).toHaveBeenCalled();
    });

    it('POSTs an empty body when there is no campaign', async () => {
      api.mockImplementation((method: string, url: string) => {
        if (method === 'GET' && url === '/api/combat') return Promise.resolve([entry()]);
        return Promise.resolve({});
      });

      await (window as any).rollAllInitiative();

      expect(api).toHaveBeenCalledWith('POST', '/api/combat/roll-initiative', {});
      expect(toast).toHaveBeenCalledWith('Initiative rolled for all combatants');
    });

    it('shows a helpful message and does not POST when there are no entries', async () => {
      api.mockResolvedValue([]);

      await (window as any).rollAllInitiative();

      expect(api).toHaveBeenCalledWith('GET', '/api/combat');
      expect(api).not.toHaveBeenCalledWith('POST', '/api/combat/roll-initiative', expect.anything());
      expect(toast).toHaveBeenCalledWith('Add a combatant before rolling initiative', true);
      expect(toast).not.toHaveBeenCalledWith('Initiative rolled for all combatants');
      expect((window as any).showCombatTracker).not.toHaveBeenCalled();
    });

    it('toasts the error and no success when the API call fails', async () => {
      api.mockImplementation((method: string, url: string) => {
        if (method === 'GET' && url === '/api/combat') return Promise.resolve([entry()]);
        if (method === 'POST' && url === '/api/combat/roll-initiative') return Promise.reject(new Error('boom'));
        return Promise.resolve({});
      });

      await (window as any).rollAllInitiative();

      expect(toast).toHaveBeenCalledWith('boom', true);
      expect(toast).not.toHaveBeenCalledWith('Initiative rolled for all combatants');
      expect((window as any).showCombatTracker).not.toHaveBeenCalled();
    });
  });

  describe('advanceCombatTurn', () => {
    it('POSTs next-turn and toasts the current entry name', async () => {
      api.mockResolvedValue({ current_entry: { name: 'Goblin' } });

      await (window as any).advanceCombatTurn();

      expect(api).toHaveBeenCalledWith('POST', '/api/combat/next-turn');
      expect(toast).toHaveBeenCalledWith('Turn: Goblin');
      expect((window as any).showCombatTracker).toHaveBeenCalled();
    });

    it('falls back to generic toast when no current entry is returned', async () => {
      api.mockResolvedValue({});

      await (window as any).advanceCombatTurn();

      expect(toast).toHaveBeenCalledWith('Turn advanced');
    });

    it('toasts the error when next-turn fails', async () => {
      api.mockRejectedValue(new Error('nope'));

      await (window as any).advanceCombatTurn();

      expect(toast).toHaveBeenCalledWith('nope', true);
    });
  });

  describe('combatTrackerDamage / combatTrackerHeal', () => {
    it('clamps damage at 0 and PUTs the updated entry', async () => {
      document.body.innerHTML = '<input id="qdamage-5" value="20">';
      api.mockImplementation((method: string) => {
        if (method === 'GET') return Promise.resolve([entry({ hp_current: 5 })]);
        return Promise.resolve({});
      });

      await (window as any).combatTrackerDamage(5);

      const putCall = api.mock.calls.find(([method]) => method === 'PUT');
      expect(putCall).toBeDefined();
      expect(putCall![1]).toBe('/api/combat/5');
      expect(putCall![2].hp_current).toBe(0);
      expect((window as any).showCombatTracker).toHaveBeenCalled();
    });

    it('clamps heal at hp_max and PUTs the updated entry', async () => {
      document.body.innerHTML = '<input id="qdamage-5" value="20">';
      api.mockImplementation((method: string) => {
        if (method === 'GET') return Promise.resolve([entry({ hp_current: 2, hp_max: 10 })]);
        return Promise.resolve({});
      });

      await (window as any).combatTrackerHeal(5);

      const putCall = api.mock.calls.find(([method]) => method === 'PUT');
      expect(putCall).toBeDefined();
      expect(putCall![1]).toBe('/api/combat/5');
      expect(putCall![2].hp_current).toBe(10);
    });

    it('toasts "Entry not found" when the entry is missing', async () => {
      document.body.innerHTML = '<input id="qdamage-5" value="3">';
      api.mockResolvedValue([]);

      await (window as any).combatTrackerDamage(5);

      expect(toast).toHaveBeenCalledWith('Entry not found', true);
      expect(api).not.toHaveBeenCalledWith('PUT', expect.anything(), expect.anything());
    });

    it('toasts the error when the PUT fails', async () => {
      document.body.innerHTML = '<input id="qdamage-5" value="3">';
      api.mockImplementation((method: string) => {
        if (method === 'GET') return Promise.resolve([entry({ hp_current: 5 })]);
        return Promise.reject(new Error('save failed'));
      });

      await (window as any).combatTrackerDamage(5);

      expect(toast).toHaveBeenCalledWith('save failed', true);
    });
  });
});
