import 'package:dnd/core/api_client.dart';
import 'package:dnd/core/auth_repository.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/features/onboarding/oidc_mobile.dart';

class _RecordingAdapter implements HttpClientAdapter {
  _RecordingAdapter(this.handler);
  final Future<ResponseBody> Function(RequestOptions) handler;
  final List<RequestOptions> requests = [];

  @override
  Future<ResponseBody> fetch(
    RequestOptions options,
    Stream<List<int>>? s,
    Future<void>? c,
  ) async {
    requests.add(options);
    return handler(options);
  }

  @override
  void close({bool force = false}) {}
}

void main() {
  group('mobile OIDC login URL', () {
    test('normalizes the server URL and adds mobile=1', () {
      expect(
        buildMobileOidcLoginUrl('https://dnd.example/'),
        'https://dnd.example/api/auth/oidc/login?mobile=1',
      );
    });

    test('appends &mobile=1 when the login path already has a query', () {
      expect(
        buildMobileOidcLoginUrl(
          'https://dnd.example',
          path: '/api/auth/oidc/login?prompt=login',
        ),
        'https://dnd.example/api/auth/oidc/login?prompt=login&mobile=1',
      );
    });
  });

  group('parseOidcCallback', () {
    test('returns the one-time code from dnd://auth', () {
      expect(parseOidcCallback('dnd://auth?code=abc123'), 'abc123');
    });

    test('surfaces a backend error query parameter', () {
      expect(
        () => parseOidcCallback('dnd://auth?error=oidc_expired'),
        throwsA(
          isA<OidcLoginException>().having(
            (e) => e.message,
            'message',
            contains('expired'),
          ),
        ),
      );
      expect(
        () => parseOidcCallback('dnd://auth?error=oidc_email'),
        throwsA(
          isA<OidcLoginException>().having(
            (e) => e.message,
            'message',
            contains('verified email'),
          ),
        ),
      );
    });

    test('rejects wrong scheme or host', () {
      expect(
        () => parseOidcCallback('https://auth?code=abc'),
        throwsA(isA<OidcLoginException>()),
      );
      expect(
        () => parseOidcCallback('dnd://other?code=abc'),
        throwsA(isA<OidcLoginException>()),
      );
    });

    test('requires a non-empty code', () {
      expect(
        () => parseOidcCallback('dnd://auth'),
        throwsA(isA<OidcLoginException>()),
      );
      expect(
        () => parseOidcCallback('dnd://auth?code='),
        throwsA(isA<OidcLoginException>()),
      );
    });
  });

  group('exchangeOidcCode', () {
    test('POSTs JSON code and returns the session from the response', () async {
      final store = InMemoryAuthStore();
      final adapter = _RecordingAdapter((options) async {
        return ResponseBody.fromString(
          '{"session":"new-session"}',
          200,
          headers: {
            Headers.contentTypeHeader: [Headers.jsonContentType],
          },
        );
      });
      final repo = AuthRepository(
        store: store,
        clientFactory: (url) => ApiClient(
          baseUrl: url,
          store: store,
          dio: Dio(BaseOptions(baseUrl: url, validateStatus: (_) => true))
            ..httpClientAdapter = adapter,
        ),
      );

      final session = await repo.exchangeOidcCode(
        serverUrl: 'https://dnd.example',
        code: 'handoff-code',
      );
      expect(session, 'new-session');
      expect(adapter.requests, hasLength(1));
      final req = adapter.requests.single;
      expect(req.method, 'POST');
      expect(req.path, '/api/auth/mobile/exchange');
      expect(req.data, {'code': 'handoff-code'});
      // The exchange is unauthenticated and must not attach a stored cookie.
      expect(req.headers.containsKey('Cookie'), isFalse);
    });

    test('maps an error response to ApiException', () async {
      final store = InMemoryAuthStore();
      final adapter = _RecordingAdapter((options) async {
        return ResponseBody.fromString(
          '{"error":"invalid code"}',
          400,
          headers: {
            Headers.contentTypeHeader: [Headers.jsonContentType],
          },
        );
      });
      final repo = AuthRepository(
        store: store,
        clientFactory: (url) => ApiClient(
          baseUrl: url,
          store: store,
          dio: Dio(BaseOptions(baseUrl: url, validateStatus: (_) => true))
            ..httpClientAdapter = adapter,
        ),
      );
      await expectLater(
        repo.exchangeOidcCode(
          serverUrl: 'https://dnd.example',
          code: 'stale',
        ),
        throwsA(
          isA<ApiException>()
              .having((e) => e.statusCode, 'statusCode', 400)
              .having((e) => e.message, 'message', 'invalid code'),
        ),
      );
    });
  });
}
