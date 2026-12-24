import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/core/device_pairing.dart';

import '../helpers/fake_api.dart';

void main() {
  test('formatPairingCode groups six characters', () {
    expect(formatPairingCode('K7M4QX'), 'K7M-4QX');
    expect(formatPairingCode('k7m4qx'), 'K7M-4QX');
    expect(formatPairingCode('ABC'), 'ABC');
  });

  test('PairingStart parses and validates server fields', () {
    final start = PairingStart.fromJson({
      'device_code': 'device-code',
      'user_code': 'k7m4qx',
      'verification_uri': 'https://dnd.example.test/auth/device',
      'verification_uri_complete':
          'https://dnd.example.test/auth/device?code=K7M4QX',
      'expires_in': 600,
      'interval': 2,
    });
    expect(start.userCode, 'K7M4QX');
    expect(start.displayCode, 'K7M-4QX');
    expect(start.expiresIn, 600);
    expect(start.interval, 2);
    expect(
      () => PairingStart.fromJson({'device_code': 'x'}),
      throwsA(isA<PairingException>()),
    );
  });

  test('parsePairingPollResponse maps all protocol outcomes', () {
    expect(
      parsePairingPollResponse(400, {'error': 'authorization_pending'}),
      isA<PairingPending>(),
    );
    expect(
      parsePairingPollResponse(400, {'error': 'slow_down'}),
      isA<PairingSlowDown>(),
    );
    for (final code in [
      'access_denied',
      'expired_token',
      'invalid_grant',
      'rate_limited',
    ]) {
      final result = parsePairingPollResponse(400, {'error': code});
      expect(result, isA<PairingFailure>());
      expect((result as PairingFailure).code, code);
    }
    final approved = parsePairingPollResponse(200, {
      'session': 'session-value',
      'token': 'session-value',
      'token_type': 'Cookie',
      'cookie_name': 'session',
      'user': {'id': 1, 'username': 'alice'},
    });
    expect(approved, isA<PairingApproved>());
    expect((approved as PairingApproved).session, 'session-value');
    expect(approved.token, 'session-value');
    expect(approved.cookieName, 'session');
    expect(approved.user['username'], 'alice');
    // Token-only and wrapped payloads are accepted for server compatibility.
    final tokenOnly = parsePairingPollResponse(200, {
      'data': {
        'token': 'token-value',
        'user': {'id': 1},
      },
    });
    expect((tokenOnly as PairingApproved).session, 'token-value');
    expect(
      parsePairingPollResponse(200, {
        'user': {'id': 1},
      }),
      isA<PairingFailure>(),
    );
  });

  test('DevicePairingClient calls start and poll endpoints', () async {
    final fake = FakeApi();
    fake.onPost(
      '/auth/device/start',
      (o) async => jsonBody({
        'device_code': 'dc',
        'user_code': 'K7M4QX',
        'verification_uri': 'https://dnd.example.test/auth/device',
        'verification_uri_complete':
            'https://dnd.example.test/auth/device?code=K7M4QX',
        'expires_in': 600,
        'interval': 2,
      }, 200),
    );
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
    final client = DevicePairingClient(
      fake.buildDio(baseUrl: 'https://dnd.example.test'),
      'https://dnd.example.test/',
    );
    final start = await client.start(deviceName: 'Living Room TV');
    expect(start.userCode, 'K7M4QX');
    expect(start.displayCode, 'K7M-4QX');
    expect(start.verificationUriComplete, contains('code=K7M4QX'));
    final poll = await client.poll(start.deviceCode);
    expect(poll, isA<PairingApproved>());
    expect((poll as PairingApproved).session, 'paired-session');
    expect(fake.requests.map((r) => r.path), [
      '/auth/device/start',
      '/auth/device/poll',
    ]);
    expect(fake.requests.first.body, {'device_name': 'Living Room TV'});
    expect(fake.requests.last.body, {'device_code': 'dc'});
  });

  test('DevicePairingClient maps start failure and network error', () async {
    final fake = FakeApi();
    fake.onPost(
      '/auth/device/start',
      (o) async => jsonBody({
        'error': 'rate_limited',
        'error_description': 'Too many pairing requests.',
      }, 429),
    );
    final client = DevicePairingClient(
      fake.buildDio(baseUrl: 'https://dnd.example.test'),
      'https://dnd.example.test',
    );
    await expectLater(
      client.start(),
      throwsA(
        isA<PairingException>().having((e) => e.code, 'code', 'rate_limited'),
      ),
    );

    final offline = Dio(
      BaseOptions(
        baseUrl: 'https://dnd.example.test',
        validateStatus: (_) => true,
      ),
    );
    offline.httpClientAdapter = _ThrowingAdapter();
    await expectLater(
      DevicePairingClient(offline, 'https://dnd.example.test').start(),
      throwsA(isA<PairingException>().having((e) => e.code, 'code', 'network')),
    );
  });
}

class _ThrowingAdapter implements HttpClientAdapter {
  @override
  Future<ResponseBody> fetch(
    RequestOptions options,
    Stream<List<int>>? requestStream,
    Future<void>? cancelFuture,
  ) async {
    throw DioException(requestOptions: options, message: 'offline');
  }

  @override
  void close({bool force = false}) {}
}
