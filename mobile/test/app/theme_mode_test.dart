import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/app/theme_mode.dart';

/// A store that fails on every operation, as a device without a platform
/// channel would.
class _ThrowingStore implements ThemeModeStore {
  @override
  Future<VillumThemeChoice> load() async => throw StateError('no channel');

  @override
  Future<void> save(VillumThemeChoice choice) async =>
      throw StateError('no channel');
}

/// Lets the controller's asynchronous load settle. The store completes on a
/// microtask, so yielding to the event loop a few times is enough.
Future<void> _settle() async {
  for (var i = 0; i < 10; i++) {
    await Future<void>.delayed(Duration.zero);
  }
}

ProviderContainer _container(ThemeModeStore store) => ProviderContainer(
  overrides: [themeModeStoreProvider.overrideWithValue(store)],
);

void main() {
  group('VillumThemeChoice', () {
    test('maps to ThemeMode', () {
      expect(VillumThemeChoice.system.mode, ThemeMode.system);
      expect(VillumThemeChoice.light.mode, ThemeMode.light);
      expect(VillumThemeChoice.dark.mode, ThemeMode.dark);
    });

    test('fromId round-trips and falls back to system', () {
      for (final choice in VillumThemeChoice.values) {
        expect(VillumThemeChoice.fromId(choice.id), choice);
      }
      expect(VillumThemeChoice.fromId('nonsense'), VillumThemeChoice.system);
      expect(VillumThemeChoice.fromId(null), VillumThemeChoice.system);
    });
  });

  group('themeModeProvider', () {
    test('defaults to system before storage resolves', () {
      final container = _container(InMemoryThemeModeStore());
      addTearDown(container.dispose);
      expect(container.read(themeModeProvider), VillumThemeChoice.system);
    });

    test('exposes a persisted dark value once loaded', () async {
      final container = _container(
        InMemoryThemeModeStore(VillumThemeChoice.dark),
      );
      addTearDown(container.dispose);

      // Keep the provider alive while the async load runs.
      container.listen(themeModeProvider, (_, _) {});
      await _settle();

      expect(container.read(themeModeProvider), VillumThemeChoice.dark);
    });

    test('set updates state immediately and persists', () async {
      final store = InMemoryThemeModeStore();
      final container = _container(store);
      addTearDown(container.dispose);

      container.listen(themeModeProvider, (_, _) {});
      await _settle();
      expect(container.read(themeModeProvider), VillumThemeChoice.system);

      await container
          .read(themeModeProvider.notifier)
          .set(VillumThemeChoice.light);

      expect(container.read(themeModeProvider), VillumThemeChoice.light);
      expect(store.value, VillumThemeChoice.light);
    });

    test('a throwing store is swallowed and state stays system', () async {
      final container = _container(_ThrowingStore());
      addTearDown(container.dispose);

      container.listen(themeModeProvider, (_, _) {});
      await _settle();
      expect(container.read(themeModeProvider), VillumThemeChoice.system);

      // A failed save must neither throw nor change the chosen state.
      await container
          .read(themeModeProvider.notifier)
          .set(VillumThemeChoice.dark);
      await _settle();
      expect(container.read(themeModeProvider), VillumThemeChoice.dark);
    });
  });
}
