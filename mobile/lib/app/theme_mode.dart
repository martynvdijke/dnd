import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

/// The user's theme preference, as persisted and shown in settings.
///
/// Kept separate from [ThemeMode] so the persisted representation is stable
/// and independent of Flutter's enum names.
enum VillumThemeChoice {
  system,
  light,
  dark;

  /// The Flutter mode this choice maps to.
  ThemeMode get mode => switch (this) {
    VillumThemeChoice.system => ThemeMode.system,
    VillumThemeChoice.light => ThemeMode.light,
    VillumThemeChoice.dark => ThemeMode.dark,
  };

  /// The stable string written to storage.
  String get id => switch (this) {
    VillumThemeChoice.system => 'system',
    VillumThemeChoice.light => 'light',
    VillumThemeChoice.dark => 'dark',
  };

  /// Parses a persisted id, falling back to [system] for null/unknown values.
  static VillumThemeChoice fromId(String? id) => switch (id) {
    'light' => VillumThemeChoice.light,
    'dark' => VillumThemeChoice.dark,
    _ => VillumThemeChoice.system,
  };
}

/// Persistence for the theme choice. Mirrors the [AuthStore] idiom.
abstract class ThemeModeStore {
  /// Reads the persisted choice. Never throws: a missing, corrupt or
  /// unreadable value resolves to [VillumThemeChoice.system].
  Future<VillumThemeChoice> load();

  /// Persists the choice.
  Future<void> save(VillumThemeChoice choice);
}

/// [ThemeModeStore] backed by [FlutterSecureStorage], the storage already used
/// for auth. No new dependency is introduced.
class SecureThemeModeStore implements ThemeModeStore {
  final FlutterSecureStorage _storage;
  static const _kThemeMode = 'villum.theme_mode';

  SecureThemeModeStore({FlutterSecureStorage? storage})
    : _storage =
          storage ??
          const FlutterSecureStorage(
            aOptions: AndroidOptions(storageNamespace: 'villum'),
          );

  @override
  Future<VillumThemeChoice> load() async {
    try {
      final raw = await _storage.read(key: _kThemeMode);
      return VillumThemeChoice.fromId(raw);
    } catch (_) {
      // Corrupt storage or a missing platform channel must not break start.
      return VillumThemeChoice.system;
    }
  }

  @override
  Future<void> save(VillumThemeChoice choice) =>
      _storage.write(key: _kThemeMode, value: choice.id);
}

/// Non-persistent store for tests and previews.
class InMemoryThemeModeStore implements ThemeModeStore {
  InMemoryThemeModeStore([this._value = VillumThemeChoice.system]);

  VillumThemeChoice _value;

  /// The value last saved, for assertions.
  VillumThemeChoice get value => _value;

  @override
  Future<VillumThemeChoice> load() async => _value;

  @override
  Future<void> save(VillumThemeChoice choice) async {
    _value = choice;
  }
}

/// Overridable so widget tests can inject [InMemoryThemeModeStore].
final themeModeStoreProvider = Provider<ThemeModeStore>(
  (ref) => SecureThemeModeStore(),
);

/// The app-wide theme choice. Starts synchronously at [VillumThemeChoice.system]
/// and publishes the persisted value once it resolves, so the first frame is
/// never blocked on storage.
class ThemeModeController extends Notifier<VillumThemeChoice> {
  /// True once the user has picked a value, so a slow load cannot clobber it.
  bool _userChanged = false;

  @override
  VillumThemeChoice build() {
    _loadPersisted();
    return VillumThemeChoice.system;
  }

  Future<void> _loadPersisted() async {
    try {
      final loaded = await ref.read(themeModeStoreProvider).load();
      if (!ref.mounted || _userChanged) return;
      state = loaded;
    } catch (e) {
      // A broken store must not break start; stay on the default.
      debugPrint('theme mode load failed: $e');
    }
  }

  /// Applies [choice] immediately and persists it in the background.
  Future<void> set(VillumThemeChoice choice) async {
    _userChanged = true;
    state = choice;
    try {
      await ref.read(themeModeStoreProvider).save(choice);
    } catch (e) {
      // The UI already flipped; a failed write is not worth surfacing.
      debugPrint('theme mode save failed: $e');
    }
  }
}

final themeModeProvider =
    NotifierProvider<ThemeModeController, VillumThemeChoice>(
      ThemeModeController.new,
    );
