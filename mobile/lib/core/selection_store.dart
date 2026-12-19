import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// The campaign and character the user last chose, as persisted and shown.
///
/// Kept separate from the models so a stored id survives even while the
/// matching campaign or character is temporarily missing from a list; the
/// selection providers resolve stale ids instead of failing.
@immutable
class PersistedSelection {
  final int? campaignId;
  final int? characterId;
  const PersistedSelection({this.campaignId, this.characterId});

  bool get isEmpty => campaignId == null && characterId == null;

  PersistedSelection copyWith({int? campaignId, int? characterId}) =>
      PersistedSelection(
        campaignId: campaignId ?? this.campaignId,
        characterId: characterId ?? this.characterId,
      );

  @override
  bool operator ==(Object other) =>
      other is PersistedSelection &&
      other.campaignId == campaignId &&
      other.characterId == characterId;

  @override
  int get hashCode => Object.hash(campaignId, characterId);

  @override
  String toString() =>
      'PersistedSelection(campaignId: $campaignId, '
      'characterId: $characterId)';
}

/// Persistence for the campaign/character selection. Mirrors the theme-mode
/// store idiom: read, write and clear.
abstract class SelectionStore {
  /// Reads the persisted selection. Never throws: a missing, corrupt or
  /// unreadable value resolves to an empty selection.
  Future<PersistedSelection> load();

  /// Persists both ids, removing a key whose id is null.
  Future<void> save(PersistedSelection selection);

  /// Forgets the persisted selection (sign-out).
  Future<void> clear();
}

/// [SelectionStore] backed by [FlutterSecureStorage], the storage already used
/// for auth and theme. No new dependency is introduced.
class SecureSelectionStore implements SelectionStore {
  final FlutterSecureStorage _storage;
  static const _kCampaignId = 'villum.selected_campaign_id';
  static const _kCharacterId = 'villum.selected_character_id';

  SecureSelectionStore({FlutterSecureStorage? storage})
    : _storage =
          storage ??
          const FlutterSecureStorage(
            aOptions: AndroidOptions(storageNamespace: 'villum'),
          );

  int? _parseId(String? raw) {
    final id = int.tryParse(raw ?? '');
    return id != null && id > 0 ? id : null;
  }

  @override
  Future<PersistedSelection> load() async {
    try {
      final campaign = _parseId(await _storage.read(key: _kCampaignId));
      final character = _parseId(await _storage.read(key: _kCharacterId));
      return PersistedSelection(campaignId: campaign, characterId: character);
    } catch (_) {
      // Corrupt storage or a missing platform channel must not break start.
      return const PersistedSelection();
    }
  }

  @override
  Future<void> save(PersistedSelection selection) async {
    if (selection.campaignId != null) {
      await _storage.write(key: _kCampaignId, value: '${selection.campaignId}');
    } else {
      await _storage.delete(key: _kCampaignId);
    }
    if (selection.characterId != null) {
      await _storage.write(
        key: _kCharacterId,
        value: '${selection.characterId}',
      );
    } else {
      await _storage.delete(key: _kCharacterId);
    }
  }

  @override
  Future<void> clear() async {
    try {
      await _storage.delete(key: _kCampaignId);
      await _storage.delete(key: _kCharacterId);
    } catch (_) {
      // Signing out must not fail because the platform channel is unavailable.
    }
  }
}

/// Non-persistent store for tests and previews.
class InMemorySelectionStore implements SelectionStore {
  InMemorySelectionStore([this._value = const PersistedSelection()]);

  PersistedSelection _value;

  /// The value last saved, for assertions.
  PersistedSelection get value => _value;

  @override
  Future<PersistedSelection> load() async => _value;

  @override
  Future<void> save(PersistedSelection selection) async {
    _value = selection;
  }

  @override
  Future<void> clear() async {
    _value = const PersistedSelection();
  }
}

/// Overridable so widget tests can inject [InMemorySelectionStore].
final selectionStoreProvider = Provider<SelectionStore>(
  (ref) => SecureSelectionStore(),
);
