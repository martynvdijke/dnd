import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'auth_store.dart';
import 'api_client.dart';
import 'auth_repository.dart';
import 'selection_store.dart';
import 'ws_client.dart';
import '../data/models/character_summary.dart';
import '../data/models/campaign.dart';
import '../data/models/campaign_hub.dart';
import '../data/api/character_api.dart';
import '../data/api/campaign_api.dart';
import '../src/notifications/push_api.dart';
import '../src/notifications/push_service.dart';
export '../data/controllers/character_controller.dart' show characterProvider;
export '../data/controllers/combat_controller.dart' show combatProvider;
export '../data/controllers/battlemap_controller.dart' show battlemapProvider;
export '../data/controllers/dm_screen_controller.dart' show dmScreenProvider;
export '../data/models/battlemap.dart'
    show BattlemapState, BattlemapToken, BattlemapMeta;
export '../data/models/compendium.dart' show CompendiumSearchResult;
export '../data/models/dm_screen.dart' show DmScreen;
export '../data/models/draft.dart' show DraftSession;
export 'selection_store.dart';

final authStoreProvider = Provider<AuthStore>((ref) => SecureAuthStore());

/// The server the app is signed in to, or `''` before one is chosen.
///
/// The onboarding screen offers a hosted default, but the value here is only
/// ever the server the user has chosen and signed in to.
final serverUrlProvider = Provider<String>((ref) {
  return switch (ref.watch(authControllerProvider)) {
    AuthAuthenticated(:final serverUrl) => serverUrl,
    AuthNeedsSetup(:final serverUrl) => serverUrl,
    AuthUnauthenticated() => '',
  };
});
final apiClientProvider = Provider<ApiClient>((ref) {
  final store = ref.watch(authStoreProvider);
  final url = ref.watch(serverUrlProvider);
  return ApiClient(baseUrl: url, store: store);
});

/// Android push for the signed-in server. Rebuilt when the API client changes
/// (sign-in, sign-out or a different server), which also drops stale Firebase
/// listeners through [PushService.dispose].
final pushServiceProvider = Provider<PushService>((ref) {
  final service = PushService(PushApi(ref.watch(apiClientProvider)));
  ref.onDispose(service.dispose);
  return service;
});
final authRepositoryProvider = Provider<AuthRepository>((ref) {
  final store = ref.watch(authStoreProvider);
  return AuthRepository(
    store: store,
    clientFactory: (url) => ApiClient(baseUrl: url, store: store),
  );
});

class AuthController extends Notifier<AuthState> {
  Timer? _offlineRetryTimer;
  int _offlineRetryAttempt = 0;

  @override
  AuthState build() {
    // Cold start restores the persisted session instead of always landing on
    // onboarding. The provider stays synchronous: an authenticated state is
    // published as soon as validation finishes; a transient server problem
    // restores an offline-but-authenticated state instead of onboarding.
    ref.onDispose(() => _offlineRetryTimer?.cancel());
    _restoreFromStorage();
    return const AuthUnauthenticated();
  }

  Future<void> _restoreFromStorage() async {
    try {
      final stored = await ref.read(authStoreProvider).read();
      if (stored == null || stored.serverUrl.isEmpty) return;
      final restored = await ref.read(authRepositoryProvider).restore();
      if (!ref.mounted) return;
      _applyRestored(restored);
    } catch (_) {
      // Corrupt storage: keep the sign-in fallback.
    }
  }

  /// Publishes a resolved auth state, (re)starting push and the offline retry
  /// loop as appropriate.
  void _applyRestored(AuthState restored) {
    state = restored;
    if (restored is! AuthAuthenticated) {
      _offlineRetryTimer?.cancel();
      return;
    }
    if (restored.offline) {
      _scheduleOfflineRetry();
      return;
    }
    _offlineRetryAttempt = 0;
    _offlineRetryTimer?.cancel();
    _startPush();
  }

  /// Retries session validation with a bounded backoff while the server is
  /// unreachable, so an offline launch recovers without a restart.
  void _scheduleOfflineRetry() {
    _offlineRetryTimer?.cancel();
    const delays = [
      Duration(seconds: 3),
      Duration(seconds: 8),
      Duration(seconds: 20),
      Duration(seconds: 45),
      Duration(seconds: 90),
    ];
    final index = _offlineRetryAttempt < delays.length
        ? _offlineRetryAttempt
        : delays.length - 1;
    final delay = delays[index];
    _offlineRetryAttempt++;
    _offlineRetryTimer = Timer(delay, () async {
      if (!ref.mounted) return;
      final current = state;
      if (current is! AuthAuthenticated || !current.offline) return;
      try {
        final restored = await ref.read(authRepositoryProvider).restore();
        if (!ref.mounted) return;
        _applyRestored(restored);
      } catch (_) {
        if (!ref.mounted) return;
        _scheduleOfflineRetry();
      }
    });
  }

  /// Starts Android push after a session exists. Push never blocks sign-in:
  /// an unconfigured server or a denied permission leaves it quietly off.
  void _startPush() {
    unawaited(() async {
      try {
        await ref.read(pushServiceProvider).start();
      } catch (_) {
        // Push is a best-effort companion to the authenticated session.
      }
    }());
  }

  Future<void> checkSetup(String serverUrl) async {
    final repo = ref.read(authRepositoryProvider);
    final ok = await repo.checkSetup(serverUrl);
    if (!ref.mounted) return;
    if (!ok) {
      state = AuthNeedsSetup(serverUrl);
    } else {
      state = const AuthUnauthenticated();
    }
  }

  Future<void> login({
    required String serverUrl,
    required String username,
    required String password,
    bool setup = false,
  }) async {
    final repo = ref.read(authRepositoryProvider);
    final user = await repo.login(
      serverUrl: serverUrl,
      username: username,
      password: password,
      setup: setup,
    );
    if (!ref.mounted) return;
    state = AuthAuthenticated(user, serverUrl);
    _startPush();
  }

  Future<void> restore() async {
    final repo = ref.read(authRepositoryProvider);
    final s = await repo.restore();
    if (!ref.mounted) return;
    _applyRestored(s);
  }

  Future<void> loginWithSession({
    required String serverUrl,
    required String sessionId,
  }) async {
    final repo = ref.read(authRepositoryProvider);
    final user = await repo.loginWithSession(
      serverUrl: serverUrl,
      sessionId: sessionId,
    );
    if (!ref.mounted) return;
    state = AuthAuthenticated(user, serverUrl);
    _startPush();
  }

  Future<void> logout() async {
    // Unregister this device while the session is still valid, then clear it.
    try {
      await ref.read(pushServiceProvider).stop();
    } catch (_) {
      // A missing token or an offline server must not block sign-out.
    }
    await ref.read(authRepositoryProvider).logout();
    // The next account starts without the previous user's campaign/character.
    await ref.read(selectionProvider.notifier).clear();
    if (!ref.mounted) return;
    state = const AuthUnauthenticated();
  }
}

final authControllerProvider = NotifierProvider<AuthController, AuthState>(
  AuthController.new,
);

final wsClientProvider = Provider<WsClient>((ref) {
  final store = ref.watch(authStoreProvider);
  final url = ref.watch(serverUrlProvider);
  final c = WsClient(baseUrl: url, store: store);
  ref.onDispose(() => c.dispose());
  return c;
});

final wsEventsProvider = StreamProvider<WsEvent>((ref) {
  final ws = ref.watch(wsClientProvider);
  ws.connect();
  return ws.events;
});

class CharactersListController extends AsyncNotifier<List<CharacterSummary>> {
  @override
  Future<List<CharacterSummary>> build() async {
    final api = CharacterApi(ref.read(apiClientProvider));
    return api.list();
  }

  Future<void> refresh() async {
    state = const AsyncLoading();
    final api = CharacterApi(ref.read(apiClientProvider));
    final l = await api.list();
    if (!ref.mounted) return;
    state = AsyncData(l);
  }
}

final charactersListProvider =
    AsyncNotifierProvider<CharactersListController, List<CharacterSummary>>(
      CharactersListController.new,
      retry: (_, _) => null,
    );

class CampaignsListController extends AsyncNotifier<List<Campaign>> {
  @override
  Future<List<Campaign>> build() async {
    final api = CampaignApi(ref.read(apiClientProvider));
    return api.list();
  }

  Future<void> refresh() async {
    state = const AsyncLoading();
    final api = CampaignApi(ref.read(apiClientProvider));
    try {
      final l = await api.list();
      if (!ref.mounted) return;
      state = AsyncData(l);
    } catch (e, st) {
      if (!ref.mounted) return;
      state = AsyncError(e, st);
    }
  }
}

final campaignsListProvider =
    AsyncNotifierProvider<CampaignsListController, List<Campaign>>(
      CampaignsListController.new,
      retry: (_, _) => null,
    );

/// Campaign hub keyed by campaign id. Mutations call [refresh] (or invalidate
/// this provider) so the whole hub reloads with fresh stats and lists.
class CampaignHubController extends AsyncNotifier<CampaignHub> {
  final int arg;
  CampaignHubController(this.arg);

  CampaignApi get _api => CampaignApi(ref.read(apiClientProvider));

  @override
  Future<CampaignHub> build() => _api.hub(arg);

  Future<void> refresh() async {
    state = const AsyncLoading();
    try {
      final hub = await _api.hub(arg);
      if (!ref.mounted) return;
      state = AsyncData(hub);
    } catch (e, st) {
      if (!ref.mounted) return;
      state = AsyncError(e, st);
    }
  }
}

final campaignHubProvider =
    AsyncNotifierProvider.family<CampaignHubController, CampaignHub, int>(
      (arg) => CampaignHubController(arg),
      retry: (_, _) => null,
    );

// ---------------------------------------------------------------------------
// Persisted campaign / character selection
// ---------------------------------------------------------------------------

/// Reads and writes the user's selected campaign and character ids.
///
/// Starts synchronously empty and publishes the persisted value once storage
/// resolves, so the first frame never waits on storage. User picks win over a
/// slow load; [clear] bumps a generation so an in-flight load cannot restore
/// a signed-out selection.
class SelectionController extends Notifier<PersistedSelection> {
  Future<void> _writes = Future<void>.value();
  int _generation = 0;
  bool _userChanged = false;

  @override
  PersistedSelection build() {
    _loadPersisted();
    return const PersistedSelection();
  }

  Future<void> _loadPersisted() async {
    final generation = _generation;
    try {
      final stored = await ref.read(selectionStoreProvider).load();
      if (!ref.mounted || _userChanged || generation != _generation) return;
      state = stored;
    } catch (_) {
      // A broken store must not break start; stay on the empty selection.
    }
  }

  Future<void> selectCampaign(int campaignId) {
    return _apply(state.copyWith(campaignId: campaignId));
  }

  Future<void> selectCharacter(int characterId) {
    return _apply(state.copyWith(characterId: characterId));
  }

  Future<void> _apply(PersistedSelection next) {
    _userChanged = true;
    _generation++;
    state = next;
    return _enqueue((store) => store.save(next));
  }

  /// Forgets the persisted selection. Called on sign-out.
  Future<void> clear() {
    _userChanged = true;
    _generation++;
    state = const PersistedSelection();
    return _enqueue((store) => store.clear());
  }

  Future<void> _enqueue(Future<void> Function(SelectionStore) op) {
    final store = ref.read(selectionStoreProvider);
    _writes = _writes.then((_) async {
      try {
        await op(store);
      } catch (_) {
        // Persistence is best effort; the in-memory selection already changed.
      }
    });
    return _writes;
  }
}

final selectionProvider =
    NotifierProvider<SelectionController, PersistedSelection>(
      SelectionController.new,
    );

/// Picks the stored id when it is still in [items], otherwise falls back.
///
/// [chosen] wins when valid (an explicit route query or a picker choice),
/// then [persisted] when it exists in the list, then the first item when
/// [fallbackToFirst] is true (Overview, Combat) or null (Map, DM tools keep
/// their "choose a campaign" start). A loaded list that is empty yields
/// [chosen] so a valid explicit route id still resolves.
int? resolveSelectionId({
  required int? chosen,
  required List<int>? availableIds,
  required int? persisted,
  required bool fallbackToFirst,
}) {
  if (availableIds == null) return chosen;
  if (availableIds.isEmpty) return chosen;
  if (chosen != null && availableIds.contains(chosen)) return chosen;
  if (persisted != null && availableIds.contains(persisted)) return persisted;
  return fallbackToFirst ? availableIds.first : null;
}

/// Resolves the campaign id the Overview and campaign pickers should show.
int? resolveCampaignId({
  required int? chosen,
  required List<Campaign>? campaigns,
  required int? persisted,
  required bool fallbackToFirst,
}) {
  return resolveSelectionId(
    chosen: chosen,
    availableIds: campaigns?.map((c) => c.id).toList(growable: false),
    persisted: persisted,
    fallbackToFirst: fallbackToFirst,
  );
}

/// Resolves the character id the Overview and sheet should show.
int? resolveCharacterId({
  required int? chosen,
  required List<CharacterSummary>? characters,
  required int? persisted,
  required bool fallbackToFirst,
}) {
  return resolveSelectionId(
    chosen: chosen,
    availableIds: characters?.map((c) => c.id).toList(growable: false),
    persisted: persisted,
    fallbackToFirst: fallbackToFirst,
  );
}

/// The persisted campaign resolved against the loaded campaign list, falling
/// back to the first available campaign when the stored id is stale or unset.
final selectedCampaignIdProvider = Provider<AsyncValue<int?>>((ref) {
  final persisted = ref.watch(selectionProvider).campaignId;
  return ref.watch(campaignsListProvider).whenData((campaigns) {
    return resolveCampaignId(
      chosen: null,
      campaigns: campaigns,
      persisted: persisted,
      fallbackToFirst: true,
    );
  });
});

/// The persisted character resolved against the loaded character list, falling
/// back to the first available character when the stored id is stale or unset.
final selectedCharacterIdProvider = Provider<AsyncValue<int?>>((ref) {
  final persisted = ref.watch(selectionProvider).characterId;
  return ref.watch(charactersListProvider).whenData((characters) {
    return resolveCharacterId(
      chosen: null,
      characters: characters,
      persisted: persisted,
      fallbackToFirst: true,
    );
  });
});
