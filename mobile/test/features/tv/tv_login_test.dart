import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/core/auth_repository.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dnd/core/config.dart';
import 'package:dnd/features/tv/tv_gate.dart';

import '../../helpers/fake_api.dart';
import '../../helpers/pump.dart';

Map<String, dynamic> _campaignJson() => {
  'id': 7,
  'user_id': 1,
  'name': 'Curse of Strahd',
  'party_name': 'The Sun Seekers',
  'description': 'Gothic horror in Barovia',
  'dm_notes': '',
  'created_at': '2026-01-01T00:00:00Z',
  'my_role': 'player',
  'member_count': 4,
  'character_count': 1,
  'active_quest_count': 2,
};

void main() {
  testWidgets('TV gate shows username/password login and hides OIDC', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    await pumpScreen(tester, const TvGate(), fake: fake, store: store);
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.byKey(const Key('tv-login-screen')), findsOneWidget);
    expect(find.byKey(const Key('tv-server-url')), findsOneWidget);
    expect(find.byKey(const Key('tv-username')), findsOneWidget);
    expect(find.byKey(const Key('tv-password')), findsOneWidget);
    expect(find.byKey(const Key('tv-login-button')), findsOneWidget);
    expect(find.textContaining('OIDC'), findsNothing);
    expect(find.textContaining('Authelia'), findsNothing);
    expect(find.textContaining('browser'), findsNothing);
    expect(find.textContaining('Single sign-on'), findsNothing);
    // No deep links / SSO buttons: one primary action only.
    expect(find.byType(FilledButton), findsOneWidget);
    // The TV login makes no OIDC or setup probe calls.
    expect(fake.requests.where((r) => r.path.contains('oidc')), isEmpty);
    expect(fake.requests.where((r) => r.path.contains('check-setup')), isEmpty);
  });

  testWidgets('TV login validates and reports a server error', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onPost(
      '/api/login',
      (o) async => jsonBody({'error': 'invalid credentials'}, 401),
    );
    await pumpScreen(tester, const TvGate(), fake: fake, store: store);
    await tester.pump(const Duration(milliseconds: 100));

    await tester.enterText(
      find.byKey(const Key('tv-server-url')),
      'http://villum.test',
    );
    await tester.enterText(find.byKey(const Key('tv-username')), 'alice');
    await tester.enterText(find.byKey(const Key('tv-password')), 'wrong');
    await tester.tap(find.byKey(const Key('tv-login-button')));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 150));

    expect(find.byKey(const Key('tv-login-error')), findsOneWidget);
    expect(find.textContaining('invalid credentials'), findsOneWidget);
    expect(await store.read(), isNull);
  });

  testWidgets(
    'TV login stores session and minted API token then shows campaigns',
    (tester) async {
      final fake = FakeApi();
      final store = InMemoryAuthStore();
      fake.onPost(
        '/api/login',
        (o) async => jsonBody({
          'session': 's-tv',
          'user': {'id': 1, 'username': 'alice', 'role': 'player'},
        }, 200),
      );
      fake.onPost(
        '/api/tokens',
        (o) async => jsonBody({'token': 'vlt_tv_token'}, 201),
      );
      fake.onGet(
        '/api/campaigns',
        (o) async => jsonBody([_campaignJson()], 200),
      );

      await pumpScreen(tester, const TvGate(), fake: fake, store: store);
      await tester.pump(const Duration(milliseconds: 100));

      await tester.enterText(
        find.byKey(const Key('tv-server-url')),
        'http://villum.test/',
      );
      await tester.enterText(find.byKey(const Key('tv-username')), 'alice');
      await tester.enterText(find.byKey(const Key('tv-password')), 'secret123');
      await tester.tap(find.byKey(const Key('tv-login-button')));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 150));
      await tester.pump(const Duration(milliseconds: 150));

      final stored = await store.read();
      expect(stored, isNotNull);
      expect(stored!.serverUrl, 'http://villum.test');
      expect(stored.sessionId, 's-tv');
      expect(stored.apiToken, 'vlt_tv_token');
      expect(stored.username, 'alice');
      expect(stored.userId, 1);
      expect(stored.role, 'player');

      // Login then token mint, no OIDC calls.
      expect(
        fake.requests.map((r) => '${r.method} ${r.path}'),
        containsAll(<String>[
          'POST /api/login',
          'POST /api/tokens',
          'GET /api/campaigns',
        ]),
      );
      expect(fake.requests.where((r) => r.path.contains('oidc')), isEmpty);

      // Gate swaps to the fullscreen TV campaign list.
      expect(find.byKey(const Key('tv-login-screen')), findsNothing);
      expect(find.byKey(const Key('tv-campaign-list')), findsOneWidget);
      expect(find.text('Curse of Strahd'), findsOneWidget);
    },
  );

  testWidgets('TV login D-pad/Tab keyboard traversal reaches password', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    await pumpScreen(tester, const TvGate(), fake: fake, store: store);
    await tester.pump(const Duration(milliseconds: 100));

    final username = tester.widget<TextField>(
      find.byKey(const Key('tv-username')),
    );
    final password = tester.widget<TextField>(
      find.byKey(const Key('tv-password')),
    );
    expect(username.focusNode?.hasFocus, isTrue);
    await tester.sendKeyEvent(LogicalKeyboardKey.tab);
    await tester.pump();
    expect(password.focusNode?.hasFocus, isTrue);
  });

  testWidgets('TV login prefills a saved server address', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    await store.write(
      const StoredAuth(
        serverUrl: 'https://selfhosted.example/',
        sessionId: 'old',
        userId: 1,
        username: 'alice',
        role: 'player',
      ),
    );
    await pumpScreen(
      tester,
      const TvGate(),
      fake: fake,
      store: store,
      authState: const AuthUnauthenticated(),
    );
    await tester.pump(const Duration(milliseconds: 100));
    final url = tester.widget<TextField>(
      find.byKey(const Key('tv-server-url')),
    );
    expect(url.controller?.text, 'https://selfhosted.example');
    expect(defaultServerUrl, isNotEmpty);
  });
}
