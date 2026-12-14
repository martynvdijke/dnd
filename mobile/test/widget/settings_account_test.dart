import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/core/auth_repository.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dnd/features/settings/settings_screen.dart';

import '../helpers/fake_api.dart';
import '../helpers/pump.dart';

void main() {
  testWidgets(
    'shows identity and server, sign out confirms and clears session',
    (tester) async {
      final fake = FakeApi();
      final store = InMemoryAuthStore();
      await store.write(
        const StoredAuth(
          serverUrl: 'https://villum.test',
          sessionId: 'sess',
          apiToken: 'tok',
          userId: 1,
          username: 'alice',
          role: 'admin',
        ),
      );
      fake.onPost('/api/logout', (o) async => jsonBody({'ok': true}, 200));
      fake.onGet(
        '/api/push/config',
        (o) async => jsonBody({'enabled': false}, 200),
      );

      await pumpScreen(
        tester,
        const SettingsScreen(),
        fake: fake,
        store: store,
        authState: const AuthAuthenticated(
          UserSession(id: 1, username: 'alice', role: 'admin'),
          'https://villum.test',
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('alice'), findsOneWidget);
      expect(find.text('https://villum.test'), findsOneWidget);

      await tester.tap(find.byKey(const Key('settings-sign-out')));
      await tester.pumpAndSettle();
      expect(find.text('Sign out?'), findsOneWidget);

      // Cancelling leaves the session alone.
      await tester.tap(find.text('Cancel'));
      await tester.pumpAndSettle();
      expect(await store.read(), isNotNull);

      await tester.tap(find.byKey(const Key('settings-sign-out')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('settings-sign-out-confirm')));
      await tester.pumpAndSettle();

      expect(await store.read(), isNull);
      expect(fake.requests.any((r) => r.path == '/api/logout'), isTrue);
      expect(find.text('Not signed in'), findsOneWidget);

      await tester.scrollUntilVisible(
        find.byKey(const Key('settings-rules-tile')),
        200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('settings-rules-tile')), findsOneWidget);
      await tester.scrollUntilVisible(
        find.byKey(const Key('settings-dice-tile')),
        200,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('settings-dice-tile')), findsOneWidget);
    },
  );
}
