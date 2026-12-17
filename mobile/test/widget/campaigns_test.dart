import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';

import 'package:dnd/core/auth_store.dart';
import 'package:dnd/features/campaigns/campaign_hub_screen.dart';
import 'package:dnd/features/campaigns/campaigns_screen.dart';

import '../helpers/fake_api.dart';
import '../helpers/pump.dart';

Map<String, dynamic> _campaignJson({
  int id = 7,
  String name = 'Curse of Strahd',
  String partyName = 'The Sun Seekers',
  String role = 'dm',
  int memberCount = 4,
  int characterCount = 3,
  int activeQuestCount = 2,
  String? lastActivityAt = '2026-01-15T20:00:00Z',
  String? currentLocation = 'Vallaki',
}) => {
  'id': id,
  'user_id': 1,
  'name': name,
  'party_name': partyName,
  'description': 'Gothic horror in Barovia',
  'dm_notes': '',
  'created_at': '2026-01-01T00:00:00Z',
  'my_role': role,
  'member_count': memberCount,
  'character_count': characterCount,
  'active_quest_count': activeQuestCount,
  'last_activity_at': lastActivityAt,
  'current_location': currentLocation,
};

void main() {
  testWidgets('lists campaigns with role, counts, location and activity', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns',
      (o) async => jsonBody([_campaignJson()], 200),
    );

    await pumpScreen(
      tester,
      const CampaignsScreen(),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Campaigns'), findsOneWidget);
    expect(find.text('Curse of Strahd'), findsOneWidget);
    expect(find.text('The Sun Seekers'), findsOneWidget);
    expect(find.text('DM'), findsOneWidget);
    expect(find.text('4 members'), findsOneWidget);
    expect(find.text('3 characters'), findsOneWidget);
    expect(find.text('2 active quests'), findsOneWidget);
    expect(find.text('Current location: Vallaki'), findsOneWidget);
    expect(find.text('Last activity: 2026-01-15'), findsOneWidget);
  });

  testWidgets('shows player role badge for player campaigns', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns',
      (o) async => jsonBody([_campaignJson(role: 'player')], 200),
    );

    await pumpScreen(
      tester,
      const CampaignsScreen(),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Player'), findsOneWidget);
    expect(find.text('DM'), findsNothing);
  });

  testWidgets('shows empty state when there are no campaigns', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/campaigns', (o) async => jsonBody([], 200));

    await pumpScreen(
      tester,
      const CampaignsScreen(),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('No campaigns'), findsOneWidget);
    expect(find.textContaining('Villum web app'), findsOneWidget);
  });

  testWidgets('shows an error state and retries', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    var calls = 0;
    fake.onGet('/api/campaigns', (o) async {
      calls++;
      if (calls == 1) {
        return jsonBody({'error': 'access denied'}, 403);
      }
      return jsonBody([_campaignJson(name: 'Recovered')], 200);
    });

    await pumpScreen(
      tester,
      const CampaignsScreen(),
      fake: fake,
      store: store,
    );
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Something went wrong'), findsOneWidget);
    expect(find.text('access denied'), findsOneWidget);

    await tester.tap(find.text('Retry'));
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Recovered'), findsOneWidget);
  });

  testWidgets('tapping a campaign navigates to its hub route', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns',
      (o) async => jsonBody([_campaignJson(id: 42, name: 'Hub Campaign')], 200),
    );
    fake.onGet(
      '/api/campaigns/42/hub',
      (o) async => jsonBody({
        'campaign': {
          'id': 42,
          'name': 'Hub Campaign',
          'party_name': 'The Party',
          'my_role': 'dm',
        },
      }, 200),
    );

    final router = GoRouter(
      initialLocation: '/campaigns',
      routes: [
        GoRoute(
          path: '/campaigns',
          builder: (c, s) => const CampaignsScreen(),
        ),
        GoRoute(
          path: '/campaigns/:id',
          builder: (c, s) => CampaignHubScreen(
            campaignId: int.parse(s.pathParameters['id']!),
          ),
        ),
      ],
    );

    await tester.pumpWidget(
      ProviderScope(
        overrides: baseOverrides(fake: fake, store: store),
        child: MaterialApp.router(
          theme: testTheme(),
          routerConfig: router,
        ),
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Hub Campaign'), findsOneWidget);
    await tester.tap(find.byKey(const Key('campaign-card-42')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 400));

    expect(
      fake.requests.any((r) => r.path == '/api/campaigns/42/hub'),
      isTrue,
    );
    expect(find.text('Hub Campaign'), findsWidgets);
    expect(find.text('OVERVIEW'), findsOneWidget);
  });
}
