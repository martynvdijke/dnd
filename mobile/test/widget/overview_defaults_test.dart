import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:dnd/core/auth_repository.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dnd/core/selection_store.dart';
import 'package:dnd/features/battlemap/battlemap_screen.dart';
import 'package:dnd/features/character_sheet/character_sheet_screen.dart';
import 'package:dnd/features/combat/combat_screen.dart';
import 'package:dnd/features/dm_tools/dm_tools_screen.dart';

import '../helpers/fake_api.dart';
import '../helpers/pump.dart';

Map<String, dynamic> _campaignJson(int id, String name) => {
  'id': id,
  'user_id': 1,
  'name': name,
  'party_name': '',
  'description': '',
  'dm_notes': '',
  'created_at': '',
  'my_role': 'dm',
};

Map<String, dynamic> _summaryJson(int id, String name) => {
  'id': id,
  'user_id': 1,
  'name': name,
  'race': 'Human',
  'class': 'Fighter',
  'level': 3,
  'hp_max': 30,
  'hp_current': 20,
  'portrait_url': '',
  'race_color': '',
  'character_type': 'pc',
  'can_edit': true,
  'campaigns': const [],
};

void _wireCampaigns(FakeApi fake, List<Map<String, dynamic>> campaigns) {
  fake.onGet('/api/campaigns', (o) async => jsonBody(campaigns, 200));
}

void main() {
  testWidgets('character sheet opens on the persisted character', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore(
      const PersistedSelection(characterId: 2),
    );
    fake.onGet(
      '/api/characters',
      (o) async =>
          jsonBody([_summaryJson(1, 'Aria'), _summaryJson(2, 'Borin')], 200),
    );
    fake.onGet(
      '/api/characters/1',
      (o) async => jsonBody(characterJson(id: 1, name: 'Aria'), 200),
    );
    fake.onGet(
      '/api/characters/2',
      (o) async => jsonBody(characterJson(id: 2, name: 'Borin'), 200),
    );
    _wireCampaigns(fake, []);

    await pumpScreen(
      tester,
      const CharacterSheetScreen(),
      fake: fake,
      store: auth,
      selectionStore: selection,
    );
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pump(const Duration(milliseconds: 100));

    expect(fake.requests.any((r) => r.path == '/api/characters/2'), isTrue);
    expect(find.textContaining('Borin'), findsWidgets);
    expect(find.textContaining('Aria'), findsNothing);
  });

  testWidgets('character sheet initialCharacterId overrides persisted', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore(
      const PersistedSelection(characterId: 2),
    );
    fake.onGet(
      '/api/characters',
      (o) async =>
          jsonBody([_summaryJson(1, 'Aria'), _summaryJson(2, 'Borin')], 200),
    );
    fake.onGet(
      '/api/characters/1',
      (o) async => jsonBody(characterJson(id: 1, name: 'Aria'), 200),
    );
    fake.onGet(
      '/api/characters/2',
      (o) async => jsonBody(characterJson(id: 2, name: 'Borin'), 200),
    );
    _wireCampaigns(fake, []);

    await pumpScreen(
      tester,
      const CharacterSheetScreen(initialCharacterId: 1),
      fake: fake,
      store: auth,
      selectionStore: selection,
    );
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pump(const Duration(milliseconds: 100));

    expect(fake.requests.any((r) => r.path == '/api/characters/1'), isTrue);
    expect(find.textContaining('Aria'), findsWidgets);
  });

  testWidgets('combat defaults to the persisted campaign', (tester) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore(
      const PersistedSelection(campaignId: 2),
    );
    _wireCampaigns(fake, [
      _campaignJson(1, 'First'),
      _campaignJson(2, 'Second'),
    ]);
    fake.onGet(
      '/api/characters',
      (o) async => jsonBody([_summaryJson(1, 'Aria')], 200),
    );
    fake.onGet('/api/combat', (o) async => jsonBody([], 200));

    await pumpScreen(
      tester,
      const CombatScreen(),
      fake: fake,
      store: auth,
      selectionStore: selection,
    );
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pump(const Duration(milliseconds: 100));

    expect(
      fake.requests.any(
        (r) => r.path == '/api/combat' && r.queryParams?['campaign_id'] == '2',
      ),
      isTrue,
    );
    expect(find.text('Second'), findsOneWidget);
  });

  testWidgets('combat falls back to the first campaign without a selection', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    _wireCampaigns(fake, [
      _campaignJson(1, 'First'),
      _campaignJson(2, 'Second'),
    ]);
    fake.onGet(
      '/api/characters',
      (o) async => jsonBody([_summaryJson(1, 'Aria')], 200),
    );
    fake.onGet('/api/combat', (o) async => jsonBody([], 200));

    await pumpScreen(
      tester,
      const CombatScreen(),
      fake: fake,
      store: auth,
      selectionStore: InMemorySelectionStore(),
    );
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pump(const Duration(milliseconds: 100));

    expect(
      fake.requests.any(
        (r) => r.path == '/api/combat' && r.queryParams?['campaign_id'] == '1',
      ),
      isTrue,
    );
  });

  testWidgets('battlemap defaults to the persisted campaign', (tester) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore(
      const PersistedSelection(campaignId: 2),
    );
    _wireCampaigns(fake, [
      _campaignJson(1, 'First'),
      _campaignJson(2, 'Second'),
    ]);
    fake.onGet(
      '/api/campaigns/2/battlemap',
      (o) async => jsonBody(battlemapJson(campaignId: 2), 200),
    );
    fake.onGet(
      '/api/campaigns/1/battlemap',
      (o) async => jsonBody(battlemapJson(campaignId: 1), 200),
    );

    await pumpScreen(
      tester,
      const BattlemapScreen(),
      fake: fake,
      store: auth,
      selectionStore: selection,
      authState: const AuthAuthenticated(
        UserSession(id: 1, username: 'p', role: 'player'),
        'http://localhost:6270',
      ),
    );
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pump(const Duration(milliseconds: 100));

    expect(
      fake.requests.any((r) => r.path == '/api/campaigns/2/battlemap'),
      isTrue,
    );
    expect(find.byType(InteractiveViewer), findsWidgets);
  });

  testWidgets('battlemap keeps its choose-a-campaign fallback', (tester) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    _wireCampaigns(fake, [
      _campaignJson(1, 'First'),
      _campaignJson(2, 'Second'),
    ]);

    await pumpScreen(
      tester,
      const BattlemapScreen(),
      fake: fake,
      store: auth,
      selectionStore: InMemorySelectionStore(),
      authState: const AuthAuthenticated(
        UserSession(id: 1, username: 'p', role: 'player'),
        'http://localhost:6270',
      ),
    );
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Choose a campaign'), findsOneWidget);
    expect(fake.requests.any((r) => r.path.endsWith('/battlemap')), isFalse);
  });

  testWidgets('DM tools defaults to the persisted campaign', (tester) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore(
      const PersistedSelection(campaignId: 2),
    );
    _wireCampaigns(fake, [
      _campaignJson(1, 'First'),
      _campaignJson(2, 'Second'),
    ]);
    fake.onGet(
      '/api/campaigns/2/dm-screen',
      (o) async => jsonBody({
        'campaign': {
          'id': 2,
          'name': 'Second',
          'party_name': '',
          'dm_notes': '',
        },
        'combat': {'active': false, 'current_turn': '', 'entries': []},
        'party': [],
        'ambience': {'track': '', 'action': ''},
      }, 200),
    );

    await pumpScreen(
      tester,
      const DmToolsScreen(),
      fake: fake,
      store: auth,
      selectionStore: selection,
      authState: const AuthAuthenticated(
        UserSession(id: 1, username: 'dm', role: 'dm'),
        'http://localhost:6270',
      ),
    );
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pump(const Duration(milliseconds: 100));

    expect(
      fake.requests.any((r) => r.path == '/api/campaigns/2/dm-screen'),
      isTrue,
    );
    expect(find.text('Second'), findsWidgets);
  });
}
