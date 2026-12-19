import 'dart:async';

import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';

import 'package:dnd/core/auth_store.dart';
import 'package:dnd/core/selection_store.dart';
import 'package:dnd/features/overview/overview_screen.dart';

import '../helpers/fake_api.dart';
import '../helpers/pump.dart';

Map<String, dynamic> _campaignJson({
  int id = 7,
  String name = 'Curse of Strahd',
  String partyName = 'The Sun Seekers',
  String role = 'dm',
}) => {
  'id': id,
  'user_id': 1,
  'name': name,
  'party_name': partyName,
  'description': 'Gothic horror in Barovia',
  'dm_notes': '',
  'created_at': '2026-01-01T00:00:00Z',
  'my_role': role,
  'member_count': 4,
  'character_count': 3,
  'active_quest_count': 2,
  'last_activity_at': '2026-01-15T20:00:00Z',
  'current_location': 'Vallaki',
};

Map<String, dynamic> _hubJson({
  required int id,
  required String name,
  String partyName = 'The Sun Seekers',
  String role = 'dm',
  String description = 'Gothic horror in Barovia',
  String? locationName = 'Vallaki',
  String locationType = 'Town',
  String locationDescription = 'A walled town',
  String locationNotes = 'The party is here now',
  List<String> history = const ['Session 3 recap'],
}) => {
  'campaign': {
    'id': id,
    'name': name,
    'party_name': partyName,
    'description': description,
    'my_role': role,
  },
  'current_location': locationName == null
      ? null
      : {
          'id': 11,
          'campaign_id': id,
          'location_id': 2,
          'relationship': 'current',
          'notes': locationNotes,
          'location_name': locationName,
          'location_type': locationType,
          'description': locationDescription,
        },
  'locations': const [],
  'shared_quests': const [],
  'notes': const [],
  'recent_history': [
    for (var i = 0; i < history.length; i++)
      {
        'type': 'recap',
        'id': 41 + i,
        'title': history[i],
        'detail': 'Detail ${i + 1}',
        'date': '2026-02-0${i + 1}T00:00:00Z',
      },
  ],
  'stats': {
    'members': 4,
    'characters': 3,
    'open_quests': 2,
    'visited_locations': 5,
    'open_notes': 1,
  },
};

Map<String, dynamic> _summaryJson({
  int id = 1,
  String name = 'Aria',
  int level = 3,
  int hpMax = 30,
  int hpCurrent = 18,
  List<dynamic> campaigns = const [
    {'id': 7, 'name': 'Curse of Strahd'},
  ],
}) => {
  'id': id,
  'user_id': 1,
  'name': name,
  'race': 'Human',
  'class': 'Fighter',
  'level': level,
  'hp_max': hpMax,
  'hp_current': hpCurrent,
  'portrait_url': '',
  'race_color': '',
  'character_type': 'pc',
  'can_edit': true,
  'campaigns': campaigns,
};

Map<String, dynamic> _detailJson({
  int id = 1,
  String name = 'Aria',
  int ac = 17,
  int hpCurrent = 18,
  int hpMax = 30,
  int tempHp = 4,
  List<dynamic> campaigns = const [
    {'id': 7, 'name': 'Curse of Strahd'},
  ],
}) => {
  ...characterJson(
    id: id,
    name: name,
    hpCurrent: hpCurrent,
    hpMax: hpMax,
    tempHp: tempHp,
  ),
  'ac': ac,
  'campaigns': campaigns,
};

void _wireStandard(
  FakeApi fake, {
  List<Map<String, dynamic>>? campaigns,
  List<Map<String, dynamic>>? characters,
  Map<int, Map<String, dynamic>>? hubs,
  Map<int, Map<String, dynamic>>? details,
}) {
  final camps =
      campaigns ??
      [
        _campaignJson(),
        _campaignJson(
          id: 9,
          name: 'Storm King',
          partyName: 'The Stormwatch',
          role: 'player',
        ),
      ];
  final chars =
      characters ?? [_summaryJson(), _summaryJson(id: 2, name: 'Borin')];
  fake.onGet('/api/campaigns', (o) async => jsonBody(camps, 200));
  fake.onGet('/api/characters', (o) async => jsonBody(chars, 200));
  for (final c in camps) {
    final id = c['id'] as int;
    final hub =
        hubs?[id] ??
        _hubJson(
          id: id,
          name: c['name'] as String,
          partyName: c['party_name'] as String,
          role: c['my_role'] as String,
        );
    fake.onGet('/api/campaigns/$id/hub', (o) async => jsonBody(hub, 200));
  }
  for (final c in chars) {
    final id = c['id'] as int;
    final detail =
        details?[id] ?? _detailJson(id: id, name: c['name'] as String);
    fake.onGet('/api/characters/$id', (o) async => jsonBody(detail, 200));
  }
}

Future<void> _pumpOverview(
  WidgetTester tester, {
  required FakeApi fake,
  required InMemoryAuthStore auth,
  required InMemorySelectionStore selection,
}) async {
  await pumpScreen(
    tester,
    const OverviewScreen(),
    fake: fake,
    store: auth,
    selectionStore: selection,
  );
  await tester.pump(const Duration(milliseconds: 100));
  await tester.pump(const Duration(milliseconds: 100));
}

void main() {
  testWidgets('shows the selected campaign hub summary and character summary', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore(
      const PersistedSelection(campaignId: 7, characterId: 1),
    );
    _wireStandard(
      fake,
      hubs: {
        7: _hubJson(
          id: 7,
          name: 'Curse of Strahd',
          history: ['Recap 1', 'Recap 2', 'Recap 3', 'Recap 4', 'Recap 5'],
        ),
      },
    );

    await _pumpOverview(tester, fake: fake, auth: auth, selection: selection);

    // Campaign identity, role and description.
    expect(find.text('Curse of Strahd'), findsOneWidget);
    expect(find.text('The Sun Seekers'), findsOneWidget);
    expect(find.text('DM'), findsOneWidget);
    expect(find.text('Gothic horror in Barovia'), findsOneWidget);

    // Stats tiles.
    expect(find.text('Members'), findsOneWidget);
    expect(find.text('Characters'), findsOneWidget);
    expect(find.text('Open quests'), findsOneWidget);
    expect(find.text('Visited locations'), findsOneWidget);
    expect(find.text('Open notes'), findsOneWidget);
    expect(find.text('4'), findsOneWidget);
    expect(find.text('5'), findsOneWidget);

    // Current location.
    expect(find.text('CURRENT LOCATION'), findsOneWidget);
    expect(find.text('Vallaki'), findsOneWidget);
    expect(find.text('Town'), findsOneWidget);
    expect(find.text('A walled town'), findsOneWidget);
    expect(find.text('The party is here now'), findsOneWidget);

    // Recent history is bounded to the latest three.
    expect(find.text('RECENT HISTORY'), findsOneWidget);
    expect(find.text('Recap 1'), findsOneWidget);
    expect(find.text('Recap 2'), findsOneWidget);
    expect(find.text('Recap 3'), findsOneWidget);
    expect(find.text('Recap 4'), findsNothing);
    expect(find.text('Recap 5'), findsNothing);
    expect(find.text('All 5 in campaign hub'), findsOneWidget);

    // Character summary: identity, HP/temp HP, AC and membership.
    expect(find.text('Aria'), findsOneWidget);
    expect(find.text('Human · Fighter · Lv 3'), findsOneWidget);
    expect(find.text('AC 17'), findsOneWidget);
    expect(find.text('18 / 30'), findsOneWidget);
    expect(find.text('+4 temp'), findsOneWidget);
    expect(find.text('Campaign: Curse of Strahd'), findsOneWidget);
    expect(find.byKey(const Key('overview-character-initial')), findsOneWidget);
  });

  testWidgets('shows loading states until the lists arrive', (tester) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore();
    final campaignsGate = Completer<ResponseBody>();
    final charactersGate = Completer<ResponseBody>();
    fake.onGet('/api/campaigns', (o) => campaignsGate.future);
    fake.onGet('/api/characters', (o) => charactersGate.future);
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(id: 7, name: 'Curse of Strahd'), 200),
    );
    fake.onGet('/api/characters/1', (o) async => jsonBody(_detailJson(), 200));

    await pumpScreen(
      tester,
      const OverviewScreen(),
      fake: fake,
      store: auth,
      selectionStore: selection,
    );
    await tester.pump();

    expect(find.text('Loading campaigns…'), findsOneWidget);
    expect(find.text('Loading characters…'), findsOneWidget);

    campaignsGate.complete(jsonBody([_campaignJson()], 200));
    charactersGate.complete(jsonBody([_summaryJson()], 200));
    await tester.pump(const Duration(milliseconds: 100));
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.byKey(const Key('overview-campaign-name')), findsOneWidget);
    expect(find.text('Curse of Strahd'), findsOneWidget);
    expect(find.text('Aria'), findsOneWidget);
  });

  testWidgets('campaign list error shows a retry that recovers', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore();
    var calls = 0;
    fake.onGet('/api/campaigns', (o) async {
      calls++;
      if (calls == 1) {
        return jsonBody({'error': 'access denied'}, 403);
      }
      return jsonBody([_campaignJson()], 200);
    });
    fake.onGet('/api/characters', (o) async => jsonBody([_summaryJson()], 200));
    fake.onGet('/api/characters/1', (o) async => jsonBody(_detailJson(), 200));
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(id: 7, name: 'Curse of Strahd'), 200),
    );

    await _pumpOverview(tester, fake: fake, auth: auth, selection: selection);

    expect(find.text('Something went wrong'), findsOneWidget);
    expect(find.text('access denied'), findsOneWidget);
    // The character section still renders independently.
    expect(find.text('Aria'), findsOneWidget);

    await tester.tap(find.text('Retry'));
    await tester.pump(const Duration(milliseconds: 100));
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Curse of Strahd'), findsOneWidget);
    expect(find.text('Something went wrong'), findsNothing);
    expect(calls, 2);
  });

  testWidgets('campaign hub error shows a retry that recovers', (tester) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore();
    var hubCalls = 0;
    _wireStandard(fake);
    fake.onGet('/api/campaigns/7/hub', (o) async {
      hubCalls++;
      if (hubCalls == 1) {
        return jsonBody({'error': 'hub unavailable'}, 403);
      }
      return jsonBody(_hubJson(id: 7, name: 'Curse of Strahd'), 200);
    });

    await _pumpOverview(tester, fake: fake, auth: auth, selection: selection);

    expect(find.text('Something went wrong'), findsOneWidget);
    expect(find.text('hub unavailable'), findsOneWidget);
    expect(find.text('Aria'), findsOneWidget);

    await tester.tap(find.text('Retry'));
    await tester.pump(const Duration(milliseconds: 100));
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Curse of Strahd'), findsOneWidget);
    expect(find.text('Something went wrong'), findsNothing);
    expect(hubCalls, 2);
  });

  testWidgets('character detail error shows an inline retry that recovers', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore();
    var detailCalls = 0;
    _wireStandard(fake);
    fake.onGet('/api/characters/1', (o) async {
      detailCalls++;
      if (detailCalls == 1) {
        return jsonBody({'error': 'character unavailable'}, 403);
      }
      return jsonBody(_detailJson(), 200);
    });

    await _pumpOverview(tester, fake: fake, auth: auth, selection: selection);

    // Identity comes from the list, but no HP/AC is invented on failure.
    expect(find.text('Aria'), findsOneWidget);
    expect(find.text('character unavailable'), findsOneWidget);
    expect(find.text('AC 17'), findsNothing);
    expect(find.text('18 / 30'), findsNothing);

    final retry = find.byKey(const Key('overview-character-retry'));
    await tester.ensureVisible(retry);
    await tester.pumpAndSettle();
    await tester.tap(retry);
    await tester.pump(const Duration(milliseconds: 100));
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('AC 17'), findsOneWidget);
    expect(find.text('18 / 30'), findsOneWidget);
    expect(detailCalls, 2);
  });

  testWidgets('stale persisted ids fall back to available items', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore(
      const PersistedSelection(campaignId: 999, characterId: 999),
    );
    _wireStandard(fake);

    await _pumpOverview(tester, fake: fake, auth: auth, selection: selection);

    expect(find.text('Curse of Strahd'), findsOneWidget);
    expect(find.text('Aria'), findsOneWidget);
    expect(find.text('Something went wrong'), findsNothing);
    expect(
      fake.requests.any((r) => r.path == '/api/campaigns/999/hub'),
      isFalse,
    );
    expect(fake.requests.any((r) => r.path == '/api/characters/999'), isFalse);
  });

  testWidgets('shows empty states when there are no campaigns or characters', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore();
    _wireStandard(fake, campaigns: const [], characters: const []);

    await _pumpOverview(tester, fake: fake, auth: auth, selection: selection);

    expect(find.text('No campaigns'), findsOneWidget);
    expect(find.textContaining('Villum web app'), findsWidgets);
    expect(find.text('No characters'), findsOneWidget);
    expect(find.textContaining('Create a character'), findsOneWidget);
    expect(find.byKey(const Key('overview-switch-campaign')), findsNothing);
    expect(find.byKey(const Key('overview-switch-character')), findsNothing);
    expect(
      fake.requests.any(
        (r) => r.path.contains('/hub') || r.path.startsWith('/api/characters/'),
      ),
      isFalse,
    );
  });

  testWidgets('campaign and character pickers switch and persist selection', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore();
    _wireStandard(fake);

    await _pumpOverview(tester, fake: fake, auth: auth, selection: selection);
    expect(find.text('Curse of Strahd'), findsOneWidget);
    expect(find.text('Aria'), findsOneWidget);

    await tester.tap(find.byKey(const Key('overview-switch-campaign')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('campaign-picker-sheet')), findsOneWidget);
    expect(find.text('Switch campaign'), findsWidgets);
    expect(find.byIcon(Icons.check_circle), findsOneWidget);

    await tester.tap(find.byKey(const Key('campaign-option-9')));
    await tester.pumpAndSettle();

    expect(selection.value.campaignId, 9);
    expect(find.text('Storm King'), findsOneWidget);
    expect(fake.requests.any((r) => r.path == '/api/campaigns/9/hub'), isTrue);
    expect(find.byKey(const Key('campaign-picker-sheet')), findsNothing);

    final switchCharacter = find.byKey(const Key('overview-switch-character'));
    await tester.ensureVisible(switchCharacter);
    await tester.pumpAndSettle();
    await tester.tap(switchCharacter);
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('character-picker-sheet')), findsOneWidget);
    expect(find.text('Switch character'), findsWidgets);

    await tester.tap(find.byKey(const Key('character-option-2')));
    await tester.pumpAndSettle();

    expect(selection.value.characterId, 2);
    final name = tester.widget<Text>(
      find.byKey(const Key('overview-character-name')),
    );
    expect(name.data, 'Borin');
    expect(fake.requests.any((r) => r.path == '/api/characters/2'), isTrue);
    expect(find.byKey(const Key('character-picker-sheet')), findsNothing);
  });

  testWidgets('picker shows search when the list is long and filters it', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore();
    final campaigns = [
      _campaignJson(),
      for (var i = 2; i <= 5; i++)
        _campaignJson(id: i, name: 'Campaign $i', partyName: 'Party $i'),
      _campaignJson(
        id: 12,
        name: 'Dragon Coast',
        partyName: 'The Wyrmguard',
        role: 'player',
      ),
    ];
    _wireStandard(fake, campaigns: campaigns);

    await _pumpOverview(tester, fake: fake, auth: auth, selection: selection);

    await tester.tap(find.byKey(const Key('overview-switch-campaign')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('campaign-picker-search')), findsOneWidget);
    // The first entry is visible before filtering.
    expect(find.byKey(const Key('campaign-option-7')), findsOneWidget);

    await tester.enterText(
      find.byKey(const Key('campaign-picker-search')),
      'dragon',
    );
    await tester.pump();

    expect(find.byKey(const Key('campaign-option-12')), findsOneWidget);
    expect(find.byKey(const Key('campaign-option-7')), findsNothing);

    await tester.tap(find.byKey(const Key('campaign-option-12')));
    await tester.pumpAndSettle();

    expect(selection.value.campaignId, 12);
    expect(find.text('Dragon Coast'), findsOneWidget);
  });

  testWidgets('Open campaign hub pushes the campaign hub route', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore();
    _wireStandard(fake);
    final router = GoRouter(
      initialLocation: '/overview',
      routes: [
        GoRoute(path: '/overview', builder: (c, s) => const OverviewScreen()),
        GoRoute(
          path: '/campaigns/:id',
          builder: (c, s) =>
              Scaffold(body: Text('stub hub ${s.pathParameters['id']}')),
        ),
      ],
    );
    await tester.pumpWidget(
      ProviderScope(
        overrides: baseOverrides(
          fake: fake,
          store: auth,
          selectionStore: selection,
        ),
        child: MaterialApp.router(theme: testTheme(), routerConfig: router),
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));
    await tester.pump(const Duration(milliseconds: 100));

    await tester.tap(find.byKey(const Key('overview-open-campaign-hub')));
    await tester.pumpAndSettle();

    expect(find.text('stub hub 7'), findsOneWidget);
  });

  testWidgets('Open character sheet goes to the sheet with the character id', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    final selection = InMemorySelectionStore();
    _wireStandard(fake);
    final router = GoRouter(
      initialLocation: '/overview',
      routes: [
        GoRoute(path: '/overview', builder: (c, s) => const OverviewScreen()),
        GoRoute(
          path: '/sheet',
          builder: (c, s) =>
              Scaffold(body: Text('stub sheet ${s.uri.queryParameters['id']}')),
        ),
      ],
    );
    await tester.pumpWidget(
      ProviderScope(
        overrides: baseOverrides(
          fake: fake,
          store: auth,
          selectionStore: selection,
        ),
        child: MaterialApp.router(theme: testTheme(), routerConfig: router),
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));
    await tester.pump(const Duration(milliseconds: 100));

    final openSheet = find.byKey(const Key('overview-open-character-sheet'));
    await tester.ensureVisible(openSheet);
    await tester.pumpAndSettle();
    await tester.tap(openSheet);
    await tester.pumpAndSettle();

    expect(find.text('stub sheet 1'), findsOneWidget);
  });
}
