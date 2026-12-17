import 'api_client.dart';
import 'auth_store.dart';

class UserSession {
  final int id;
  final String username;
  final String role;
  const UserSession({
    required this.id,
    required this.username,
    required this.role,
  });
  bool get isDm => role == 'dm' || role == 'admin';
  @override
  bool operator ==(Object other) =>
      other is UserSession &&
      other.id == id &&
      other.username == username &&
      other.role == role;
  @override
  int get hashCode => Object.hash(id, username, role);
}

sealed class AuthState {
  const AuthState();
}

class AuthUnauthenticated extends AuthState {
  const AuthUnauthenticated();
}

class AuthNeedsSetup extends AuthState {
  final String serverUrl;
  const AuthNeedsSetup(this.serverUrl);
}

class AuthAuthenticated extends AuthState {
  final UserSession user;
  final String serverUrl;

  /// True when the stored session could not be revalidated because the server
  /// was unreachable (offline, timeout or 5xx). The session is kept and the app
  /// runs on cached identity instead of dropping to onboarding.
  final bool offline;
  const AuthAuthenticated(this.user, this.serverUrl, {this.offline = false});
}

class AuthRepository {
  final AuthStore store;
  final ApiClient Function(String baseUrl) clientFactory;

  AuthRepository({required this.store, required this.clientFactory});

  Future<bool> checkSetup(String serverUrl) async {
    final client = clientFactory(serverUrl);
    final resp = await client.dio.get('/api/check-setup');
    if (resp.statusCode == 200) {
      final data = resp.data;
      if (data is Map) return data['setup'] == true;
      return true;
    }
    throw ApiException(resp.statusCode ?? 0, 'checkSetup failed');
  }

  /// Whether the server offers OIDC login. A failure means "unknown", which is
  /// treated as disabled so the button never dangles.
  Future<bool> oidcEnabled(String serverUrl) async {
    try {
      final client = clientFactory(serverUrl);
      final resp = await client.dio.get('/api/auth/oidc/status');
      if (resp.statusCode == 200 && resp.data is Map) {
        return resp.data['enabled'] == true;
      }
    } catch (_) {
      // Ignore and report disabled.
    }
    return false;
  }

  /// Exchanges a one-time OIDC handoff code from the system-browser callback
  /// for the `session` cookie value created by the backend.
  Future<String> exchangeOidcCode({
    required String serverUrl,
    required String code,
  }) {
    final client = clientFactory(serverUrl);
    return client.exchangeOidcCode(code);
  }

  /// Completes an OIDC login after the system browser returned a handoff code
  /// that was exchanged for a session.
  ///
  /// [sessionId] is the value of the `HttpOnly` `session` cookie issued by the
  /// exchange endpoint. The server-side session already exists, so this only
  /// persists it and resolves the authenticated user from `/api/user/me`.
  Future<UserSession> loginWithSession({
    required String serverUrl,
    required String sessionId,
  }) async {
    await store.write(
      StoredAuth(
        serverUrl: serverUrl,
        sessionId: sessionId,
        apiToken: null,
        userId: 0,
        username: '',
        role: '',
      ),
    );
    final client = clientFactory(serverUrl);
    final resp = await client.dio.get('/api/user/me');
    if (resp.statusCode == null ||
        resp.statusCode! < 200 ||
        resp.statusCode! >= 300) {
      await store.clear();
      String msg = 'OIDC login failed';
      final data = resp.data;
      if (data is Map && data['error'] != null) msg = data['error'].toString();
      throw ApiException(resp.statusCode ?? 0, msg);
    }
    final data = resp.data as Map;
    final userMap = data['user'] is Map ? data['user'] as Map : data;
    final user = UserSession(
      id: (userMap['id'] as num).toInt(),
      username: userMap['username'] as String,
      role: userMap['role'] as String,
    );
    // Mint the bearer token before the final persist so a token failure never
    // leaves a thrown error over an already-stored login.
    String? apiToken;
    try {
      apiToken = await client.mintApiToken(sessionId);
    } catch (_) {
      // Best effort: the stored session stays valid and the first mutation
      // retries token provisioning lazily.
    }
    await store.write(
      StoredAuth(
        serverUrl: serverUrl,
        sessionId: sessionId,
        apiToken: apiToken,
        userId: user.id,
        username: user.username,
        role: user.role,
      ),
    );
    return user;
  }


  Future<UserSession> login({
    required String serverUrl,
    required String username,
    required String password,
    bool setup = false,
  }) async {
    final client = clientFactory(serverUrl);
    final resp = await client.dio.post(
      '/api/login',
      data: {
        'username': username,
        'password': password,
        if (setup) 'setup': true,
      },
    );
    if (resp.statusCode == null ||
        resp.statusCode! < 200 ||
        resp.statusCode! >= 300) {
      String msg = 'Login failed';
      final data = resp.data;
      if (data is Map && data['error'] != null) msg = data['error'].toString();
      throw ApiException(resp.statusCode ?? 0, msg);
    }
    final data = resp.data as Map;
    final session = data['session'] as String;
    final userMap = data['user'] as Map;
    final user = UserSession(
      id: userMap['id'] as int,
      username: userMap['username'] as String,
      role: userMap['role'] as String,
    );
    // Mint the bearer token before persisting, so a failed mint never leaves a
    // half-written login behind: either both land, or the session lands without
    // a token and the first mutation retries provisioning lazily.
    String? apiToken;
    try {
      apiToken = await client.mintApiToken(session);
    } catch (_) {
      apiToken = null;
    }
    await store.write(
      StoredAuth(
        serverUrl: serverUrl,
        sessionId: session,
        apiToken: apiToken,
        userId: user.id,
        username: user.username,
        role: user.role,
      ),
    );
    return user;
  }

  Future<AuthState> restore() async {
    final stored = await store.read();
    if (stored == null) {
      return const AuthUnauthenticated();
    }
    if (stored.serverUrl.isEmpty) {
      return const AuthUnauthenticated();
    }
    final client = clientFactory(stored.serverUrl);
    try {
      final resp = await client.dio.get('/api/user/me');
      final code = resp.statusCode ?? 0;
      if (code >= 200 && code < 300) {
        final user = _userFromResponse(resp.data, stored);
        // A session restored without a bearer token (mint failed at sign-in)
        // gets one now. Failure is not fatal: the first mutation retries it.
        try {
          await client.ensureApiToken();
        } catch (_) {
          // Keep the authenticated session; token minting is best effort.
        }
        return AuthAuthenticated(user, stored.serverUrl);
      }
      if (code == 401 || code == 403) {
        // The server definitively rejected the session: drop it.
        await store.clear();
        return const AuthUnauthenticated();
      }
      // 5xx or any unexpected status is transient from the app's point of view.
      return _offlineFromStored(stored);
    } catch (_) {
      // Network error, timeout or TLS failure: keep the stored session so the
      // app does not flap to onboarding while the server is unreachable.
      return _offlineFromStored(stored);
    }
  }

  UserSession _userFromResponse(dynamic data, StoredAuth stored) {
    if (data is Map && data['user'] != null) {
      final u = data['user'] as Map;
      return UserSession(
        id: (u['id'] as num).toInt(),
        username: u['username'] as String,
        role: u['role'] as String,
      );
    }
    if (data is Map && data['id'] != null) {
      return UserSession(
        id: (data['id'] as num).toInt(),
        username: data['username'] as String,
        role: data['role'] as String,
      );
    }
    return UserSession(
      id: stored.userId,
      username: stored.username,
      role: stored.role,
    );
  }

  AuthAuthenticated _offlineFromStored(StoredAuth stored) {
    return AuthAuthenticated(
      UserSession(
        id: stored.userId,
        username: stored.username,
        role: stored.role,
      ),
      stored.serverUrl,
      offline: true,
    );
  }

  Future<void> logout() async {
    final stored = await store.read();
    if (stored != null) {
      try {
        final client = clientFactory(stored.serverUrl);
        await client.dio.post('/api/logout');
      } catch (_) {}
    }
    await store.clear();
  }
}
