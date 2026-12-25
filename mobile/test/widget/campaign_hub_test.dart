import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:dnd/core/auth_store.dart';
import 'package:dnd/features/campaigns/campaign_hub_screen.dart';

import '../helpers/fake_api.dart';
import '../helpers/pump.dart';

Map<String, dynamic> _questJson({
  int id = 21,
  String name = 'Find the relic',
  String description = 'Search the abbey',
  String status = 'open',
  String notes = 'Ask the abbot',
}) => {
  'id': id,
  'campaign_id': 7,
  'name': name,
  'description': description,
  'status': status,
  'notes': notes,
  'created_at': '2026-01-03T00:00:00Z',
  'updated_at': '2026-01-04T00:00:00Z',
};

Map<String, dynamic> _locationJson({
  int id = 11,
  int locationId = 2,
  String relationship = 'current',
  String locationName = 'Vallaki',
  String notes = 'The party is here now',
}) => {
  'id': id,
  'campaign_id': 7,
  'location_id': locationId,
  'relationship': relationship,
  'notes': notes,
  'visited_at': '2026-02-01T10:00:00Z',
  'created_at': '2026-01-01T00:00:00Z',
  'updated_at': '2026-02-01T10:00:00Z',
  'location_name': locationName,
  'location_type': 'Town',
  'latitude': 45.5,
  'longitude': -12.25,
  'description': 'A walled town',
};

Map<String, dynamic> _noteJson({
  int id = 31,
  String title = 'Session zero',
  String content = 'Agreed on tone',
  String visibility = 'party',
  String status = 'open',
}) => {
  'id': id,
  'campaign_id': 7,
  'title': title,
  'content': content,
  'visibility': visibility,
  'status': status,
  'linked_type': '',
  'linked_id': null,
  'created_by': 1,
  'created_at': '2026-01-05T00:00:00Z',
  'updated_at': '2026-01-06T00:00:00Z',
};

Map<String, dynamic> _todoJson({
  int id = 51,
  String title = 'Buy rations',
  String notes = 'Ten days',
  bool isDone = false,
  String dueDate = '',
  int sortOrder = 0,
}) => {
  'id': id,
  'campaign_id': 7,
  'title': title,
  'notes': notes,
  'is_done': isDone,
  'due_date': dueDate,
  'sort_order': sortOrder,
  'created_at': '2026-01-05T00:00:00Z',
  'updated_at': '2026-01-06T00:00:00Z',
};

Map<String, dynamic> _wikiJson({
  int id = 61,
  int? parentId,
  String title = 'Barovia',
  String content = '# Barovia\n\n**Vampire** land.',
  String visibility = 'public',
  String tags = '',
  int sortOrder = 0,
}) => {
  'id': id,
  'campaign_id': 7,
  'user_id': 1,
  'parent_id': parentId,
  'title': title,
  'content': content,
  'visibility': visibility,
  'tags': tags,
  'sort_order': sortOrder,
  'created_at': '2026-01-05T00:00:00Z',
  'updated_at': '2026-01-06T00:00:00Z',
};

Map<String, dynamic> _hubJson({
  String role = 'dm',
  List<Map<String, dynamic>>? notes,
  List<Map<String, dynamic>>? quests,
}) => {
  'campaign': {
    'id': 7,
    'name': 'Curse of Strahd',
    'party_name': 'The Sun Seekers',
    'description': 'Gothic horror in Barovia',
    'my_role': role,
  },
  'current_location': _locationJson(),
  'locations': [
    _locationJson(),
    _locationJson(
      id: 10,
      locationId: 1,
      relationship: 'visited',
      locationName: 'Old Mill',
      notes: 'Old mill notes',
    ),
  ],
  'shared_quests': quests ?? [_questJson()],
  'notes': notes ?? [_noteJson()],
  'recent_history': [
    {
      'type': 'recap',
      'id': 41,
      'title': 'Session 3 recap',
      'detail': 'The party met Strahd',
      'date': '2026-02-02T00:00:00Z',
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

Future<void> _openTab(WidgetTester tester, String label) async {
  await tester.tap(find.text(label));
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('renders overview stats, current location and history', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/campaigns/7/hub', (o) async => jsonBody(_hubJson(), 200));

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Curse of Strahd'), findsWidgets);
    expect(find.text('The Sun Seekers'), findsOneWidget);
    expect(find.text('Members'), findsOneWidget);
    expect(find.text('Characters'), findsOneWidget);
    expect(find.text('Open quests'), findsOneWidget);
    expect(find.text('Visited locations'), findsOneWidget);
    expect(find.text('Open notes'), findsOneWidget);
    expect(find.text('CURRENT LOCATION'), findsOneWidget);
    expect(find.text('Vallaki'), findsWidgets);
    expect(find.text('Session 3 recap'), findsOneWidget);
  });

  testWidgets('renders quests, locations and notes tabs', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/campaigns/7/hub', (o) async => jsonBody(_hubJson(), 200));

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));

    await _openTab(tester, 'QUESTS');
    expect(find.text('Find the relic'), findsOneWidget);
    expect(find.text('Search the abbey'), findsOneWidget);
    expect(find.byKey(const Key('quest-filter-open')), findsOneWidget);

    await _openTab(tester, 'LOCATIONS');
    expect(find.text('Vallaki'), findsWidgets);
    expect(find.text('Old Mill'), findsOneWidget);
    expect(find.text('Old mill notes'), findsOneWidget);
    expect(find.text('Mark current'), findsWidgets);

    await _openTab(tester, 'NOTES');
    expect(find.text('Session zero'), findsOneWidget);
    expect(find.text('Agreed on tone'), findsOneWidget);
    expect(find.text('Party'), findsOneWidget);
  });

  testWidgets('creates, updates and deletes a shared quest', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/campaigns/7/hub', (o) async => jsonBody(_hubJson(), 200));
    fake.onPost(
      '/api/campaigns/7/quests',
      (o) async => jsonBody(_questJson(id: 88, name: 'Slay the vampire'), 201),
    );
    fake.onPut(
      '/api/campaign-quests/21',
      (o) async => jsonBody(
        _questJson(id: 21, name: 'Updated quest', status: 'done'),
        200,
      ),
    );
    fake.onDelete(
      '/api/campaign-quests/21',
      (o) async => jsonBody({'ok': true}, 200),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'QUESTS');

    // Create
    await tester.tap(find.byKey(const Key('add-quest-button')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('quest-name-field')),
      'Slay the vampire',
    );
    await tester.enterText(
      find.byKey(const Key('quest-description-field')),
      'Stake him before dusk',
    );
    await tester.tap(find.byKey(const Key('quest-status-in_progress')));
    await tester.pump();
    await tester.enterText(
      find.byKey(const Key('quest-notes-field')),
      'Bring holy water',
    );
    await tester.tap(find.byKey(const Key('quest-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    final post = fake.requests.firstWhere(
      (r) => r.method == 'POST' && r.path == '/api/campaigns/7/quests',
    );
    expect(post.body, {
      'name': 'Slay the vampire',
      'description': 'Stake him before dusk',
      'status': 'in_progress',
      'notes': 'Bring holy water',
      'objectives': '[]',
      'rewards': '',
      'due_date': '',
      'linked_npc_ids': '[]',
      'linked_location_ids': '[]',
    });

    // Update
    await tester.ensureVisible(find.byKey(const Key('quest-edit-21')));
    await tester.tap(find.byKey(const Key('quest-edit-21')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('quest-name-field')),
      'Updated quest',
    );
    await tester.tap(find.byKey(const Key('quest-status-done')));
    await tester.pump();
    await tester.tap(find.byKey(const Key('quest-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    final put = fake.requests.firstWhere(
      (r) => r.method == 'PUT' && r.path == '/api/campaign-quests/21',
    );
    final putBody = Map<String, dynamic>.from(put.body as Map);
    expect(putBody['name'], 'Updated quest');
    expect(putBody['status'], 'done');
    expect(putBody['description'], 'Search the abbey');
    expect(putBody['notes'], 'Ask the abbot');

    // Delete
    await tester.ensureVisible(find.byKey(const Key('quest-delete-21')));
    await tester.tap(find.byKey(const Key('quest-delete-21')));
    await tester.pumpAndSettle();
    expect(find.text('Delete quest?'), findsOneWidget);
    await tester.tap(find.byKey(const Key('confirm-delete')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    expect(
      fake.requests.any(
        (r) => r.method == 'DELETE' && r.path == '/api/campaign-quests/21',
      ),
      isTrue,
    );
    final hubGets = fake.requests
        .where((r) => r.method == 'GET' && r.path == '/api/campaigns/7/hub')
        .length;
    expect(hubGets, greaterThanOrEqualTo(4));
  });

  testWidgets('marks a location current and deletes a location', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/campaigns/7/hub', (o) async => jsonBody(_hubJson(), 200));
    fake.onPut(
      '/api/campaign-locations/10',
      (o) async =>
          jsonBody(_locationJson(id: 10, relationship: 'current'), 200),
    );
    fake.onDelete(
      '/api/campaign-locations/10',
      (o) async => jsonBody({'ok': true}, 200),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'LOCATIONS');

    await tester.ensureVisible(
      find.byKey(const Key('location-mark-current-10')),
    );
    await tester.tap(find.byKey(const Key('location-mark-current-10')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    final put = fake.requests.firstWhere(
      (r) => r.method == 'PUT' && r.path == '/api/campaign-locations/10',
    );
    expect(put.body, {'relationship': 'current'});

    await tester.ensureVisible(find.byKey(const Key('location-delete-10')));
    await tester.tap(find.byKey(const Key('location-delete-10')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('confirm-delete')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    expect(
      fake.requests.any(
        (r) => r.method == 'DELETE' && r.path == '/api/campaign-locations/10',
      ),
      isTrue,
    );
  });

  testWidgets('hides DM-only notes and visibility option from a player', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(
        _hubJson(
          role: 'player',
          notes: [
            _noteJson(),
            _noteJson(id: 32, title: 'Secret DM note', visibility: 'dm'),
          ],
        ),
        200,
      ),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'NOTES');

    expect(find.text('Session zero'), findsOneWidget);
    expect(find.text('Secret DM note'), findsNothing);

    await tester.tap(find.byKey(const Key('add-note-button')));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('note-visibility-party')), findsOneWidget);
    expect(find.byKey(const Key('note-visibility-dm')), findsNothing);
    expect(find.text('DM only'), findsNothing);
  });

  testWidgets('DM can create a DM-only note', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(role: 'dm'), 200),
    );
    fake.onPost(
      '/api/campaigns/7/notes',
      (o) async => jsonBody(
        _noteJson(id: 50, title: 'DM secret', visibility: 'dm'),
        201,
      ),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'NOTES');

    await tester.tap(find.byKey(const Key('add-note-button')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('note-visibility-dm')), findsOneWidget);
    await tester.enterText(
      find.byKey(const Key('note-title-field')),
      'DM secret',
    );
    await tester.enterText(
      find.byKey(const Key('note-content-field')),
      'Only the DM knows',
    );
    await tester.tap(find.byKey(const Key('note-visibility-dm')));
    await tester.pump();
    await tester.tap(find.byKey(const Key('note-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    final post = fake.requests.firstWhere(
      (r) => r.method == 'POST' && r.path == '/api/campaigns/7/notes',
    );
    expect(post.body, {
      'title': 'DM secret',
      'content': 'Only the DM knows',
      'visibility': 'dm',
      'status': 'open',
    });
  });

  testWidgets('toggles note status and deletes a note', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(role: 'dm'), 200),
    );
    fake.onPut(
      '/api/campaign-notes/31',
      (o) async => jsonBody(_noteJson(status: 'resolved'), 200),
    );
    fake.onDelete(
      '/api/campaign-notes/31',
      (o) async => jsonBody({'ok': true}, 200),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'NOTES');

    await tester.tap(find.byKey(const Key('note-toggle-31')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    final put = fake.requests.firstWhere(
      (r) => r.method == 'PUT' && r.path == '/api/campaign-notes/31',
    );
    expect(put.body, {'status': 'resolved'});

    await tester.tap(find.byKey(const Key('note-delete-31')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('confirm-delete')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    expect(
      fake.requests.any(
        (r) => r.method == 'DELETE' && r.path == '/api/campaign-notes/31',
      ),
      isTrue,
    );
  });

  testWidgets('surfaces API errors after a mutation via SnackBar', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(role: 'dm'), 200),
    );
    fake.onPost(
      '/api/campaigns/7/quests',
      (o) async => jsonBody({'error': 'access denied'}, 403),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'QUESTS');

    await tester.tap(find.byKey(const Key('add-quest-button')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('quest-name-field')),
      'Forbidden quest',
    );
    await tester.tap(find.byKey(const Key('quest-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pump(const Duration(milliseconds: 300));

    expect(find.text('access denied'), findsOneWidget);
  });

  testWidgets('shows a load error when the hub request is forbidden', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody({'error': 'access denied'}, 403),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Something went wrong'), findsOneWidget);
    expect(find.text('access denied'), findsOneWidget);
  });

  testWidgets('DM manages campaign NPCs: create, link, edit and unlink', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(role: 'dm'), 200),
    );
    fake.onGet(
      '/api/campaigns/7/npcs',
      (o) async =>
          jsonBody([campaignNpcJson(id: 10, campaignId: 7, npcId: 5)], 200),
    );
    fake.onPost(
      '/api/campaigns/7/npcs/create-and-link',
      (o) async => jsonBody({'npc_id': 6, 'link_id': 12}, 201),
    );
    fake.onPost(
      '/api/campaigns/7/npcs',
      (o) async => jsonBody({'id': 13}, 201),
    );
    fake.onPut(
      '/api/campaign-npcs/10',
      (o) async => jsonBody({'ok': true}, 200),
    );
    fake.onDelete(
      '/api/campaign-npcs/10',
      (o) async => jsonBody({'ok': true}, 200),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'NPCS');

    expect(find.text('Mordenkainen'), findsOneWidget);
    expect(find.text('Human · Wizard'), findsOneWidget);
    expect(find.text('ally'), findsOneWidget);
    expect(find.text('Knows the pass'), findsOneWidget);

    // Filter
    await tester.enterText(find.byKey(const Key('npc-filter-field')), 'zzz');
    await tester.pump();
    expect(find.text('Mordenkainen'), findsNothing);
    await tester.enterText(find.byKey(const Key('npc-filter-field')), 'morden');
    await tester.pump();
    expect(find.text('Mordenkainen'), findsOneWidget);

    // Create and link
    await tester.tap(find.byKey(const Key('add-npc-button')));
    await tester.pumpAndSettle();
    await tester.enterText(find.byKey(const Key('npc-name-field')), 'Strahd');
    await tester.enterText(find.byKey(const Key('npc-race-field')), 'Vampire');
    await tester.enterText(find.byKey(const Key('npc-class-field')), 'Warlord');
    await tester.enterText(find.byKey(const Key('npc-role-field')), 'enemy');
    await tester.enterText(
      find.byKey(const Key('npc-description-field')),
      'Lord of Barovia',
    );
    await tester.enterText(
      find.byKey(const Key('npc-notes-field')),
      'Lives in the castle',
    );
    await tester.tap(find.byKey(const Key('npc-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    final create = fake.requests.firstWhere(
      (r) =>
          r.method == 'POST' &&
          r.path == '/api/campaigns/7/npcs/create-and-link',
    );
    expect(create.body, {
      'name': 'Strahd',
      'race': 'Vampire',
      'class': 'Warlord',
      'description': 'Lord of Barovia',
      'role': 'enemy',
      'notes': 'Lives in the castle',
    });

    // Link existing
    await tester.tap(find.byKey(const Key('link-npc-button')));
    await tester.pumpAndSettle();
    await tester.enterText(find.byKey(const Key('npc-link-id-field')), '9');
    await tester.enterText(
      find.byKey(const Key('npc-link-role-field')),
      'contact',
    );
    await tester.enterText(
      find.byKey(const Key('npc-link-notes-field')),
      'Sends letters',
    );
    await tester.tap(find.byKey(const Key('npc-link-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    final link = fake.requests.firstWhere(
      (r) => r.method == 'POST' && r.path == '/api/campaigns/7/npcs',
    );
    expect(link.body, {
      'npc_id': 9,
      'role': 'contact',
      'notes': 'Sends letters',
    });

    // Edit role/notes
    await tester.ensureVisible(find.byKey(const Key('npc-edit-10')));
    await tester.tap(find.byKey(const Key('npc-edit-10')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('npc-edit-role-field')),
      'enemy',
    );
    await tester.enterText(
      find.byKey(const Key('npc-edit-notes-field')),
      'Turned traitor',
    );
    await tester.tap(find.byKey(const Key('npc-edit-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    final put = fake.requests.firstWhere(
      (r) => r.method == 'PUT' && r.path == '/api/campaign-npcs/10',
    );
    expect(put.body, {'role': 'enemy', 'notes': 'Turned traitor'});

    // Unlink
    await tester.ensureVisible(find.byKey(const Key('npc-unlink-10')));
    await tester.tap(find.byKey(const Key('npc-unlink-10')));
    await tester.pumpAndSettle();
    expect(find.text('Unlink NPC?'), findsOneWidget);
    await tester.tap(find.byKey(const Key('confirm-delete')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    expect(
      fake.requests.any(
        (r) => r.method == 'DELETE' && r.path == '/api/campaign-npcs/10',
      ),
      isTrue,
    );
  });

  testWidgets('non-DM sees campaign NPCs read-only without management', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(role: 'player'), 200),
    );
    fake.onGet(
      '/api/campaigns/7/npcs',
      (o) async =>
          jsonBody([campaignNpcJson(id: 10, campaignId: 7, npcId: 5)], 200),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'NPCS');

    expect(find.text('Mordenkainen'), findsOneWidget);
    expect(find.byKey(const Key('add-npc-button')), findsNothing);
    expect(find.byKey(const Key('link-npc-button')), findsNothing);
    expect(find.byKey(const Key('npc-edit-10')), findsNothing);
    expect(find.byKey(const Key('npc-unlink-10')), findsNothing);
    expect(
      fake.requests.any(
        (r) =>
            r.method != 'GET' &&
            (r.path.contains('/npcs') || r.path.contains('/campaign-npcs')),
      ),
      isFalse,
    );
  });

  testWidgets('quest cards show metadata, linked names and filter', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    final quests = [
      {
        ..._questJson(id: 21, name: 'Find the relic'),
        'objectives': '[{"text":"Find key","done":true},{"text":"Open gate","done":false}]',
        'rewards': '100 gold',
        'due_date': '2000-01-01',
        'linked_npc_ids': '[5]',
        'linked_location_ids': '[2]',
      },
      _questJson(id: 22, name: 'Other quest'),
    ];
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(role: 'dm', quests: quests), 200),
    );
    fake.onGet(
      '/api/campaigns/7/npcs',
      (o) async =>
          jsonBody([campaignNpcJson(id: 10, campaignId: 7, npcId: 5)], 200),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'QUESTS');
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Objectives 1/2'), findsOneWidget);
    expect(find.text('Rewards: 100 gold'), findsOneWidget);
    expect(find.textContaining('Overdue'), findsOneWidget);
    expect(find.textContaining('Due 2000-01-01'), findsOneWidget);
    expect(find.text('NPCs: Mordenkainen'), findsOneWidget);
    expect(find.text('Locations: Vallaki'), findsOneWidget);
    expect(find.text('Other quest'), findsOneWidget);

    await tester.enterText(find.byKey(const Key('quest-text-filter')), 'Other');
    await tester.pump();
    expect(find.text('Find the relic'), findsNothing);
    expect(find.text('Other quest'), findsOneWidget);
  });

  testWidgets('quest dialog saves objectives, rewards, due date and links', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(
        _hubJson(
          role: 'dm',
          quests: [_questJson(id: 21, name: 'Find the relic')],
        ),
        200,
      ),
    );
    fake.onGet(
      '/api/campaigns/7/npcs',
      (o) async =>
          jsonBody([campaignNpcJson(id: 10, campaignId: 7, npcId: 5)], 200),
    );
    fake.onPost(
      '/api/campaigns/7/quests',
      (o) async => jsonBody(_questJson(id: 88), 201),
    );
    fake.onPut(
      '/api/campaign-quests/21',
      (o) async => jsonBody(_questJson(id: 21), 200),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'QUESTS');
    await tester.pump(const Duration(milliseconds: 100));

    await tester.tap(find.byKey(const Key('add-quest-button')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('quest-name-field')),
      'Slay the vampire',
    );
    await tester.ensureVisible(find.byKey(const Key('quest-rewards-field')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('quest-rewards-field')),
      '500 gp',
    );
    await tester.ensureVisible(find.byKey(const Key('quest-due-date-field')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('quest-due-date-field')),
      '2026-12-31',
    );

    await tester.ensureVisible(
      find.byKey(const Key('quest-objective-new-field')),
    );
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('quest-objective-new-field')),
      'Find the lair',
    );
    await tester.ensureVisible(find.byKey(const Key('quest-objective-add')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('quest-objective-add')));
    await tester.pumpAndSettle();
    await tester.ensureVisible(
      find.byKey(const Key('quest-objective-check-0')),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('quest-objective-check-0')));
    await tester.pumpAndSettle();
    await tester.ensureVisible(
      find.byKey(const Key('quest-objective-new-field')),
    );
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('quest-objective-new-field')),
      'Stake him',
    );
    await tester.ensureVisible(find.byKey(const Key('quest-objective-add')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('quest-objective-add')));
    await tester.pumpAndSettle();

    await tester.ensureVisible(find.byKey(const Key('quest-link-npc-5')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('quest-link-npc-5')));
    await tester.pumpAndSettle();
    await tester.ensureVisible(find.byKey(const Key('quest-link-location-2')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('quest-link-location-2')));
    await tester.pumpAndSettle();
    await tester.ensureVisible(find.byKey(const Key('quest-save')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('quest-save')));
    await tester.pumpAndSettle();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    final post = fake.requests.firstWhere(
      (r) => r.method == 'POST' && r.path == '/api/campaigns/7/quests',
    );
    final body = Map<String, dynamic>.from(post.body as Map);
    expect(body['name'], 'Slay the vampire');
    expect(body['rewards'], '500 gp');
    expect(body['due_date'], '2026-12-31');
    expect(body['objectives'], isA<String>());
    expect(
      body['objectives'],
      '[{"text":"Find the lair","done":true},{"text":"Stake him","done":false}]',
    );
    expect(body['linked_npc_ids'], '[5]');
    expect(body['linked_location_ids'], '[2]');
  });

  testWidgets('DM manages map library, pins and fog grid', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(role: 'dm'), 200),
    );
    fake.onGet(
      '/api/campaigns/7/maps',
      (o) async => jsonBody([
        campaignMapJson(id: 1, campaignId: 7, name: 'Barovia'),
        campaignMapJson(id: 2, campaignId: 7, name: 'Castle', isActive: true),
      ], 200),
    );
    fake.onPost('/api/campaigns/7/maps', (o) async => jsonBody({'id': 3}, 201));
    fake.onPut('/api/maps/1', (o) async => jsonBody({'ok': true}, 200));
    fake.onDelete('/api/maps/1', (o) async => jsonBody({'ok': true}, 200));
    fake.onPost(
      '/api/campaigns/7/maps/1/activate',
      (o) async => jsonBody({'ok': true}, 200),
    );
    fake.onGet(
      '/api/maps/1/pins',
      (o) async =>
          jsonBody([mapPinJson(id: 1, mapId: 1, name: 'Vallaki')], 200),
    );
    fake.onPost('/api/maps/1/pins', (o) async => jsonBody({'id': 5}, 201));
    fake.onPut('/api/map-pins/1', (o) async => jsonBody({'ok': true}, 200));
    fake.onDelete('/api/map-pins/1', (o) async => jsonBody({'ok': true}, 200));
    fake.onPut('/api/maps/1/fog', (o) async => jsonBody({'ok': true}, 200));

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'LOCATIONS');
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.byKey(const Key('map-card-1')), findsOneWidget);
    expect(find.byKey(const Key('map-card-2')), findsOneWidget);
    expect(find.text('Barovia'), findsOneWidget);
    expect(find.text('Castle'), findsOneWidget);

    // Create map
    await tester.tap(find.byKey(const Key('add-map-button')));
    await tester.pumpAndSettle();
    await tester.enterText(find.byKey(const Key('map-name-field')), 'New Map');
    await tester.tap(find.byKey(const Key('map-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    final mapPost = fake.requests.firstWhere(
      (r) => r.method == 'POST' && r.path == '/api/campaigns/7/maps',
    );
    final mapBody = Map<String, dynamic>.from(mapPost.body as Map);
    expect(mapBody['name'], 'New Map');
    expect(mapBody['grid_units'], 'ft');
    expect(mapBody['width'], 800);
    expect(mapBody['height'], 600);
    expect(mapBody['grid_size'], 50);

    // Activate map
    await tester.ensureVisible(find.byKey(const Key('map-activate-1')));
    await tester.tap(find.byKey(const Key('map-activate-1')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    expect(
      fake.requests.any(
        (r) =>
            r.method == 'POST' && r.path == '/api/campaigns/7/maps/1/activate',
      ),
      isTrue,
    );

    // Open map manager
    await tester.ensureVisible(find.byKey(const Key('map-manage-1')));
    await tester.tap(find.byKey(const Key('map-manage-1')));
    await tester.pumpAndSettle();
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.byKey(const Key('map-pin-1')), findsOneWidget);
    expect(find.textContaining('Vallaki'), findsWidgets);

    // Add pin at default centre
    await tester.ensureVisible(find.byKey(const Key('map-pin-name-field')));
    await tester.enterText(find.byKey(const Key('map-pin-name-field')), 'Camp');
    await tester.ensureVisible(find.byKey(const Key('map-pin-add')));
    await tester.tap(find.byKey(const Key('map-pin-add')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    final pinPost = fake.requests.firstWhere(
      (r) => r.method == 'POST' && r.path == '/api/maps/1/pins',
    );
    final pinBody = Map<String, dynamic>.from(pinPost.body as Map);
    expect(pinBody['name'], 'Camp');
    expect(pinBody['x'], 400);
    expect(pinBody['y'], 300);
    expect(pinBody['is_hidden'], isFalse);

    // Toggle hidden
    await tester.ensureVisible(find.byKey(const Key('map-pin-toggle-1')));
    await tester.tap(find.byKey(const Key('map-pin-toggle-1')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    final pinPut = fake.requests.firstWhere(
      (r) => r.method == 'PUT' && r.path == '/api/map-pins/1',
    );
    expect((pinPut.body as Map)['is_hidden'], isTrue);

    // Delete pin
    await tester.ensureVisible(find.byKey(const Key('map-pin-delete-1')));
    await tester.tap(find.byKey(const Key('map-pin-delete-1')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    expect(
      fake.requests.any(
        (r) => r.method == 'DELETE' && r.path == '/api/map-pins/1',
      ),
      isTrue,
    );

    // Fog editor
    await tester.ensureVisible(find.byKey(const Key('fog-cell-0-0')));
    await tester.tap(find.byKey(const Key('fog-cell-0-0')));
    await tester.pump();
    await tester.ensureVisible(find.byKey(const Key('fog-cell-1-2')));
    await tester.tap(find.byKey(const Key('fog-cell-1-2')));
    await tester.pump();
    await tester.ensureVisible(find.byKey(const Key('fog-save')));
    await tester.tap(find.byKey(const Key('fog-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    final fogPut = fake.requests.firstWhere(
      (r) => r.method == 'PUT' && r.path == '/api/maps/1/fog',
    );
    final fogJson = (fogPut.body as Map)['fog_of_war'] as String;
    expect(fogJson, isA<String>());
    expect(fogJson.length, greaterThan(2));
    expect(fogJson.contains('[1,0,0'), isTrue);
    expect(fogJson.contains(',[0,0,1'), isTrue);

    // Close manager and delete map
    await tester.tap(find.byIcon(Icons.close).first);
    await tester.pumpAndSettle();
    await tester.ensureVisible(find.byKey(const Key('map-delete-1')));
    await tester.tap(find.byKey(const Key('map-delete-1')));
    await tester.pumpAndSettle();
    expect(find.text('Delete map?'), findsOneWidget);
    await tester.tap(find.byKey(const Key('confirm-delete')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    expect(
      fake.requests.any((r) => r.method == 'DELETE' && r.path == '/api/maps/1'),
      isTrue,
    );
  });

  testWidgets('todo tab lists, toggles, adds and deletes todos', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(role: 'dm'), 200),
    );
    var done = false;
    fake.onGet(
      '/api/campaigns/7/todos',
      (o) async => jsonBody([
        _todoJson(id: 51, isDone: done, dueDate: '2026-12-31', sortOrder: 1),
        _todoJson(id: 52, title: 'Polish armour', notes: '', sortOrder: 2),
      ], 200),
    );
    fake.onPut('/api/campaign-todos/51', (o) async {
      final body = Map<String, dynamic>.from(o.data as Map);
      if (body['is_done'] is bool) done = body['is_done'] as bool;
      return jsonBody(_todoJson(id: 51, isDone: done), 200);
    });
    fake.onPost(
      '/api/campaigns/7/todos',
      (o) async => jsonBody(_todoJson(id: 53, title: 'New task'), 201),
    );
    fake.onDelete(
      '/api/campaign-todos/51',
      (o) async => jsonBody({'ok': true}, 200),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'TODO');
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Buy rations'), findsOneWidget);
    expect(find.text('Ten days'), findsOneWidget);
    expect(find.text('Due 2026-12-31'), findsOneWidget);
    expect(find.text('Polish armour'), findsOneWidget);
    expect(find.text('0 of 2 done'), findsOneWidget);

    // Toggle done
    await tester.tap(find.byKey(const Key('todo-check-51')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    final put = fake.requests.firstWhere(
      (r) => r.method == 'PUT' && r.path == '/api/campaign-todos/51',
    );
    expect(put.body, {'is_done': true});
    expect(find.text('1 of 2 done'), findsOneWidget);

    // Add todo
    await tester.tap(find.byKey(const Key('add-todo-button')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('todo-title-field')),
      'New task',
    );
    await tester.enterText(
      find.byKey(const Key('todo-notes-field')),
      'Bring rope',
    );
    await tester.enterText(
      find.byKey(const Key('todo-due-date-field')),
      '2026-12-30',
    );
    await tester.tap(find.byKey(const Key('todo-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    final post = fake.requests.firstWhere(
      (r) => r.method == 'POST' && r.path == '/api/campaigns/7/todos',
    );
    expect(post.body, {
      'title': 'New task',
      'notes': 'Bring rope',
      'due_date': '2026-12-30',
    });

    // Delete todo
    await tester.ensureVisible(find.byKey(const Key('todo-delete-51')));
    await tester.tap(find.byKey(const Key('todo-delete-51')));
    await tester.pumpAndSettle();
    expect(find.text('Delete todo?'), findsOneWidget);
    await tester.tap(find.byKey(const Key('confirm-delete')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    expect(
      fake.requests.any(
        (r) => r.method == 'DELETE' && r.path == '/api/campaign-todos/51',
      ),
      isTrue,
    );
  });

  testWidgets('wiki tab lists nested pages, opens markdown and edits/deletes', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(role: 'dm'), 200),
    );
    fake.onGet(
      '/api/campaigns/7/wiki',
      (o) async => jsonBody([
        _wikiJson(id: 61),
        _wikiJson(
          id: 62,
          parentId: 61,
          title: 'Strahd',
          content: 'The vampire count',
          visibility: 'dm-only',
          sortOrder: 1,
        ),
        _wikiJson(id: 63, parentId: 999, title: 'Orphan page', content: 'Lost'),
      ], 200),
    );
    fake.onGet('/api/wiki/61', (o) async => jsonBody(_wikiJson(id: 61), 200));
    fake.onPut('/api/wiki/61', (o) async => jsonBody({'ok': true}, 200));
    fake.onDelete('/api/wiki/61', (o) async => jsonBody({'ok': true}, 200));
    fake.onPost(
      '/api/campaigns/7/wiki',
      (o) async => jsonBody({'id': 64, 'ok': true}, 201),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'WIKI');
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.byKey(const Key('wiki-card-61')), findsOneWidget);
    expect(find.byKey(const Key('wiki-card-62')), findsOneWidget);
    expect(find.byKey(const Key('wiki-card-63')), findsOneWidget);
    expect(find.text('Strahd'), findsOneWidget);
    expect(find.text('Orphan page'), findsOneWidget);
    expect(find.text('DM only'), findsOneWidget);
    expect(find.text('3 pages'), findsOneWidget);

    // Open the Barovia page and render markdown.
    await tester.tap(find.byKey(const Key('wiki-card-61')));
    await tester.pumpAndSettle();
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Barovia'), findsWidgets);
    expect(
      find.textContaining('Vampire land', findRichText: true),
      findsOneWidget,
    );

    // Edit the page.
    await tester.tap(find.byKey(const Key('wiki-edit-button')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('wiki-title-field')),
      'Barovia Updated',
    );
    await tester.enterText(
      find.byKey(const Key('wiki-content-field')),
      'Updated **lore**',
    );
    await tester.tap(find.byKey(const Key('wiki-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    final put = fake.requests.firstWhere(
      (r) => r.method == 'PUT' && r.path == '/api/wiki/61',
    );
    final putBody = Map<String, dynamic>.from(put.body as Map);
    expect(putBody['title'], 'Barovia Updated');
    expect(putBody['content'], 'Updated **lore**');
    expect(putBody['visibility'], 'public');
    expect(find.text('Barovia Updated'), findsOneWidget);

    // Delete the page from the viewer.
    await tester.tap(find.byKey(const Key('wiki-delete-button')));
    await tester.pumpAndSettle();
    expect(find.text('Delete wiki page?'), findsOneWidget);
    await tester.tap(find.byKey(const Key('confirm-delete')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    expect(
      fake.requests.any(
        (r) => r.method == 'DELETE' && r.path == '/api/wiki/61',
      ),
      isTrue,
    );

    // Back on the list, create a DM-only page.
    expect(find.byKey(const Key('add-wiki-page-button')), findsOneWidget);
    await tester.tap(find.byKey(const Key('add-wiki-page-button')));
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('wiki-title-field')),
      'Castle secrets',
    );
    await tester.enterText(
      find.byKey(const Key('wiki-content-field')),
      '## Ravens',
    );
    await tester.tap(find.byKey(const Key('wiki-visibility-dm')));
    await tester.pump();
    await tester.tap(find.byKey(const Key('wiki-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();
    final post = fake.requests.firstWhere(
      (r) => r.method == 'POST' && r.path == '/api/campaigns/7/wiki',
    );
    final postBody = Map<String, dynamic>.from(post.body as Map);
    expect(postBody['campaign_id'], 7);
    expect(postBody['title'], 'Castle secrets');
    expect(postBody['content'], '## Ravens');
    expect(postBody['visibility'], 'dm-only');
  });

  testWidgets('player wiki hides DM-only pages and cannot pick DM visibility', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(role: 'player'), 200),
    );
    fake.onGet(
      '/api/campaigns/7/wiki',
      (o) async => jsonBody([
        _wikiJson(id: 61),
        _wikiJson(
          id: 62,
          title: 'Secret DM page',
          content: 'Hidden from players',
          visibility: 'dm-only',
        ),
      ], 200),
    );
    fake.onPost(
      '/api/campaigns/7/wiki',
      (o) async => jsonBody({'id': 65, 'ok': true}, 201),
    );

    await pumpScreen(
      tester,
      const CampaignHubScreen(campaignId: 7),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));
    await _openTab(tester, 'WIKI');
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Barovia'), findsOneWidget);
    expect(find.text('Secret DM page'), findsNothing);
    expect(find.text('DM only'), findsNothing);

    await tester.tap(find.byKey(const Key('add-wiki-page-button')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('wiki-visibility-public')), findsOneWidget);
    expect(find.byKey(const Key('wiki-visibility-dm')), findsNothing);
    await tester.enterText(
      find.byKey(const Key('wiki-title-field')),
      'Player notes',
    );
    await tester.tap(find.byKey(const Key('wiki-save')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pumpAndSettle();

    final post = fake.requests.firstWhere(
      (r) => r.method == 'POST' && r.path == '/api/campaigns/7/wiki',
    );
    final postBody = Map<String, dynamic>.from(post.body as Map);
    expect(postBody['title'], 'Player notes');
    expect(postBody['visibility'], 'public');
  });
}
