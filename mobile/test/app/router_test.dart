import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';

import 'package:dnd/app/router.dart';
import 'package:dnd/core/auth_repository.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dnd/core/selection_store.dart';
import 'package:dnd/features/character_sheet/character_sheet_screen.dart';
import 'package:dnd/features/onboarding/onboarding_screen.dart';
import 'package:dnd/features/overview/overview_screen.dart';

import '../helpers/fake_api.dart';
import '../helpers/pump.dart';

Map<String, dynamic> _campaignJson() => {
  'id': 7,
  'user_id': 1,
  'name': 'Curse of Strahd',
  'party_name': 'The Sun Seekers',
  'description': 'Gothic horror in Barovia',
  'dm_notes': '',
  'created_at': '2026-01-01T00:00:00Z',
  'my_role': 'dm',
  'member_count': 4,
  'character_count': 1,
  'active_quest_count': 2,
};

Map<String, dynamic> _hubJson() => {
  'campaign': {
    'id': 7,
    'name': 'Curse of Strahd',
    'party_name': 'The Sun Seekers',
    'description': 'Gothic horror in Barovia',
    'my_role': 'dm',
  },
  'current_location': null,
  'locations': const [],
  'shared_quests': const [],
  'notes': const [],
  'recent_history': const [],
  'stats': {
    'members': 4,
    'characters': 1,
    'open_quests': 2,
    'visited_locations': 0,
    'open_notes': 0,
  },
};

Map<String, dynamic> _summaryJson() => {
  'id': 1,
  'user_id': 1,
  'name': 'Aria',
  'race': 'Human',
  'class': 'Fighter',
  'level': 3,
  'hp_max': 30,
  'hp_current': 20,
  'portrait_url': '',
  'race_color': '',
  'character_type': 'pc',
  'can_edit': true,
  'campaigns': const [
    {'id': 7, 'name': 'Curse of Strahd'},
  ],
};

void main() {
  testWidgets(
    'signed-in app lands on Overview, redirects onboarding and keeps routes',
    (tester) async {
      final fake = FakeApi();
      final auth = InMemoryAuthStore();
      fake.onGet(
        '/api/campaigns',
        (o) async => jsonBody([_campaignJson()], 200),
      );
      fake.onGet(
        '/api/campaigns/7/hub',
        (o) async => jsonBody(_hubJson(), 200),
      );
      fake.onGet(
        '/api/characters',
        (o) async => jsonBody([_summaryJson()], 200),
      );
      fake.onGet(
        '/api/characters/1',
        (o) async => jsonBody(characterJson(id: 1, name: 'Aria'), 200),
      );

      late GoRouter router;
      await tester.pumpWidget(
        ProviderScope(
          overrides: baseOverrides(
            fake: fake,
            store: auth,
            selectionStore: InMemorySelectionStore(),
            authState: const AuthAuthenticated(
              UserSession(id: 1, username: 'alice', role: 'dm'),
              'http://localhost:6270',
            ),
          ),
          child: Consumer(
            builder: (context, ref, _) {
              router = ref.watch(goRouterProvider);
              return MaterialApp.router(
                theme: testTheme(),
                routerConfig: router,
              );
            },
          ),
        ),
      );
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));
      await tester.pump(const Duration(milliseconds: 100));

      // Signed-in initial location is the Overview inside a five-tab shell.
      expect(find.byType(OverviewScreen), findsOneWidget);
      expect(find.byType(NavigationBar), findsOneWidget);
      expect(find.text('Overview'), findsWidgets);
      final nav = tester.widget<NavigationBar>(find.byType(NavigationBar));
      final labels = [
        for (final d in nav.destinations) (d as NavigationDestination).label,
      ];
      expect(labels, ['Overview', 'Sheet', 'Combat', 'Map', 'Compendium']);
      // DM tools stay reachable from the Overview header for a DM.
      expect(find.byKey(const Key('overview-dm-tools')), findsOneWidget);

      // An authenticated visit to onboarding is sent back to the Overview.
      router.go('/onboarding');
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));
      expect(find.byType(OnboardingScreen), findsNothing);
      expect(find.byType(OverviewScreen), findsOneWidget);

      // Existing shell routes keep working.
      router.go('/sheet');
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));
      await tester.pump(const Duration(milliseconds: 100));
      expect(find.byType(CharacterSheetScreen), findsOneWidget);
    },
  );

  testWidgets('/tv route stays outside the phone shell and gates auth', (
    tester,
  ) async {
    final fake = FakeApi();
    final auth = InMemoryAuthStore();
    late GoRouter router;
    await tester.pumpWidget(
      ProviderScope(
        overrides: baseOverrides(
          fake: fake,
          store: auth,
          selectionStore: InMemorySelectionStore(),
          authState: const AuthUnauthenticated(),
        ),
        child: Consumer(
          builder: (context, ref, _) {
            router = ref.watch(goRouterProvider);
            return MaterialApp.router(theme: testTheme(), routerConfig: router);
          },
        ),
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));

    router.go('/tv');
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));
    await tester.pump(const Duration(milliseconds: 100));

    // Unauthenticated /tv shows the TV login, not phone onboarding.
    expect(find.byKey(const Key('tv-login-screen')), findsOneWidget);
    expect(find.byType(OnboardingScreen), findsNothing);
    expect(find.byType(NavigationBar), findsNothing);
    expect(find.byType(VillumShell), findsNothing);
  });

  testWidgets('signed-in /tv shows the TV campaign list outside the shell', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/campaigns', (o) async => jsonBody([_campaignJson()], 200));
    late GoRouter router;
    await tester.pumpWidget(
      ProviderScope(
        overrides: baseOverrides(
          fake: fake,
          store: store,
          selectionStore: InMemorySelectionStore(),
          authState: const AuthAuthenticated(
            UserSession(id: 1, username: 'alice', role: 'player'),
            'http://localhost:6270',
          ),
        ),
        child: Consumer(
          builder: (context, ref, _) {
            router = ref.watch(goRouterProvider);
            return MaterialApp.router(theme: testTheme(), routerConfig: router);
          },
        ),
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));

    router.go('/tv');
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));
    await tester.pump(const Duration(milliseconds: 150));

    expect(find.byKey(const Key('tv-campaign-list')), findsOneWidget);
    expect(find.byType(OverviewScreen), findsNothing);
    expect(find.byType(NavigationBar), findsNothing);
    expect(find.byType(CharacterSheetScreen), findsNothing);
  });
}
