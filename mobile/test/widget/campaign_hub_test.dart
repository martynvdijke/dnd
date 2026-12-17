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
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(), 200),
    );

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
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(), 200),
    );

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
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(), 200),
    );
    fake.onPost(
      '/api/campaigns/7/quests',
      (o) async => jsonBody(
        _questJson(id: 88, name: 'Slay the vampire'),
        201,
      ),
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
    fake.onGet(
      '/api/campaigns/7/hub',
      (o) async => jsonBody(_hubJson(), 200),
    );
    fake.onPut(
      '/api/campaign-locations/10',
      (o) async => jsonBody(_locationJson(id: 10, relationship: 'current'), 200),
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
        (r) =>
            r.method == 'DELETE' && r.path == '/api/campaign-locations/10',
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
            _noteJson(
              id: 32,
              title: 'Secret DM note',
              visibility: 'dm',
            ),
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
}
