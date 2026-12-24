import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dnd/core/device_pairing.dart';
import 'package:dnd/features/onboarding/onboarding_screen.dart';

import '../helpers/fake_api.dart';
import '../helpers/pump.dart';

void _mockStart(FakeApi fake, {String userCode = 'K7M4QX'}) {
  fake.onPost(
    '/auth/device/start',
    (o) async => jsonBody({
      'device_code': 'device-code',
      'user_code': userCode,
      'verification_uri': 'http://villum.test/auth/device',
      'verification_uri_complete':
          'http://villum.test/auth/device?code=$userCode',
      'expires_in': 600,
      'interval': 2,
    }, 200),
  );
}

OnboardingScreen _screen(FakeApi fake) => OnboardingScreen(
  pairingClientFactory: (url) =>
      DevicePairingClient(fake.buildDio(baseUrl: url), url),
);

Future<void> _tapVisible(WidgetTester tester, Finder finder) async {
  await tester.ensureVisible(finder);
  await tester.pump();
  await tester.tap(finder);
}

Future<void> _openPairing(WidgetTester tester, FakeApi fake) async {
  await tester.enterText(find.byType(TextField).first, 'http://villum.test');
  await tester.pump();
  final toggle = find.byKey(const Key('device-pairing-toggle'));
  await tester.ensureVisible(toggle);
  await tester.pumpAndSettle();
  await tester.tap(toggle);
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 50));
}

void main() {
  testWidgets('reveals pairing card with grouped code and cancel stops it', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/check-setup', (o) async => jsonBody({'setup': true}, 200));
    fake.onGet(
      '/api/auth/oidc/status',
      (o) async => jsonBody({'enabled': false}, 200),
    );
    _mockStart(fake);
    fake.onPost(
      '/auth/device/poll',
      (o) async => jsonBody({'error': 'authorization_pending'}, 400),
    );

    await pumpScreen(tester, _screen(fake), fake: fake, store: store);
    await _openPairing(tester, fake);

    expect(find.text('Sign in with code'), findsNothing);
    expect(find.text('Pair this device'), findsOneWidget);
    expect(find.text('K7M-4QX'), findsOneWidget);
    expect(
      find.textContaining('http://villum.test/auth/device'),
      findsOneWidget,
    );
    expect(find.text('Open browser'), findsOneWidget);
    expect(find.text('Copy code'), findsOneWidget);
    expect(find.text('Cancel'), findsOneWidget);

    await _tapVisible(tester, find.byKey(const Key('pairing-cancel')));
    await tester.pump();
    expect(find.text('Pair this device'), findsNothing);
    expect(find.text('Sign in with code'), findsOneWidget);
    // The polling timer was cancelled with the card.
    await tester.pump(const Duration(seconds: 3));
    expect(fake.requests.where((r) => r.path == '/auth/device/poll'), isEmpty);
  });

  testWidgets('copy code places the code on the clipboard', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/check-setup', (o) async => jsonBody({'setup': true}, 200));
    fake.onGet(
      '/api/auth/oidc/status',
      (o) async => jsonBody({'enabled': false}, 200),
    );
    _mockStart(fake);
    fake.onPost(
      '/auth/device/poll',
      (o) async => jsonBody({'error': 'authorization_pending'}, 400),
    );
    final calls = <MethodCall>[];
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(SystemChannels.platform, (call) async {
          calls.add(call);
          return null;
        });
    addTearDown(
      () => TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(SystemChannels.platform, null),
    );

    await pumpScreen(tester, _screen(fake), fake: fake, store: store);
    await _openPairing(tester, fake);
    await _tapVisible(tester, find.byKey(const Key('pairing-copy-code')));
    await tester.pump();
    final copy = calls.firstWhere((c) => c.method == 'Clipboard.setData');
    expect((copy.arguments as Map)['text'], 'K7M4QX');
    await _tapVisible(tester, find.byKey(const Key('pairing-cancel')));
    await tester.pump();
  });

  testWidgets('approved pairing signs in with the returned session', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/check-setup', (o) async => jsonBody({'setup': true}, 200));
    fake.onGet(
      '/api/auth/oidc/status',
      (o) async => jsonBody({'enabled': false}, 200),
    );
    _mockStart(fake);
    fake.onPost(
      '/auth/device/poll',
      (o) async => jsonBody({
        'session': 'paired-session',
        'token': 'paired-session',
        'token_type': 'Cookie',
        'cookie_name': 'session',
        'user': {'id': 7, 'username': 'martyn', 'role': 'dm'},
      }, 200),
    );
    fake.onGet(
      '/api/user/me',
      (o) async => jsonBody({'id': 7, 'username': 'martyn', 'role': 'dm'}, 200),
    );
    fake.onPost(
      '/api/tokens',
      (o) async => jsonBody({'token': 'vlt_pair'}, 201),
    );

    await pumpScreen(tester, _screen(fake), fake: fake, store: store);
    await _openPairing(tester, fake);
    expect(find.text('K7M-4QX'), findsOneWidget);

    // First poll fires after the server's 2s interval.
    await tester.pump(const Duration(seconds: 2));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));

    final stored = await store.read();
    expect(stored, isNotNull);
    expect(stored!.serverUrl, 'http://villum.test');
    expect(stored.sessionId, 'paired-session');
    expect(stored.apiToken, 'vlt_pair');
    expect(stored.username, 'martyn');
    expect(stored.role, 'dm');
    expect(find.text('Pair this device'), findsNothing);
    expect(
      fake.requests.any(
        (r) => r.method == 'POST' && r.path == '/auth/device/poll',
      ),
      isTrue,
    );
  });

  testWidgets('denied pairing shows the error and keeps the card open', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/check-setup', (o) async => jsonBody({'setup': true}, 200));
    fake.onGet(
      '/api/auth/oidc/status',
      (o) async => jsonBody({'enabled': false}, 200),
    );
    _mockStart(fake);
    fake.onPost(
      '/auth/device/poll',
      (o) async => jsonBody({'error': 'access_denied'}, 400),
    );

    await pumpScreen(tester, _screen(fake), fake: fake, store: store);
    await _openPairing(tester, fake);
    await tester.pump(const Duration(seconds: 2));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 50));

    expect(find.textContaining('denied'), findsOneWidget);
    expect(find.text('Pair this device'), findsOneWidget);
    expect(await store.read(), isNull);
    await _tapVisible(tester, find.byKey(const Key('pairing-cancel')));
    await tester.pump();
  });

  testWidgets('slow_down backs off before polling again', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/check-setup', (o) async => jsonBody({'setup': true}, 200));
    fake.onGet(
      '/api/auth/oidc/status',
      (o) async => jsonBody({'enabled': false}, 200),
    );
    _mockStart(fake);
    var polls = 0;
    fake.onPost('/auth/device/poll', (o) async {
      polls++;
      if (polls == 1) {
        return jsonBody({'error': 'slow_down'}, 400);
      }
      return jsonBody({'error': 'authorization_pending'}, 400);
    });

    await pumpScreen(tester, _screen(fake), fake: fake, store: store);
    await _openPairing(tester, fake);
    await tester.pump(const Duration(seconds: 2));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 50));
    expect(polls, 1);
    // slow_down adds five seconds to the 2s interval (7s total).
    await tester.pump(const Duration(seconds: 8));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 50));
    expect(polls, 2);
    await _tapVisible(tester, find.byKey(const Key('pairing-cancel')));
    await tester.pump();
  });
}
