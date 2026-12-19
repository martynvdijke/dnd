import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:dnd/core/auth_store.dart';
import 'package:dnd/core/providers.dart';

import '../helpers/fake_api.dart';
import '../helpers/pump.dart';

/// A store that fails on every operation, as a device without a platform
/// channel would.
class _ThrowingSelectionStore implements SelectionStore {
  @override
  Future<PersistedSelection> load() async => throw StateError('no channel');

  @override
  Future<void> save(PersistedSelection selection) async =>
      throw StateError('no channel');

  @override
  Future<void> clear() async => throw StateError('no channel');
}

Future<void> _settle() async {
  for (var i = 0; i < 10; i++) {
    await Future<void>.delayed(Duration.zero);
  }
}

Map<String, dynamic> _campaignJson(int id, String name) => {
  'id': id,
  'user_id': 1,
  'name': name,
  'party_name': 'Party $id',
  'description': '',
  'dm_notes': '',
  'created_at': '',
  'my_role': 'player',
  'member_count': 2,
  'character_count': 1,
  'active_quest_count': 0,
};

Map<String, dynamic> _characterSummaryJson(int id, String name) => {
  'id': id,
  'user_id': 1,
  'name': name,
  'race': 'Human',
  'class': 'Fighter',
  'level': 3,
  'hp_max': 30,
  'hp_current': 20,
  'portrait_url': '',
  'race_color': '',
  'character_type': 'pc',
  'can_edit': true,
  'campaigns': [],
};

ProviderContainer _container(
  SelectionStore store, {
  List<Map<String, dynamic>> campaigns = const [],
  List<Map<String, dynamic>> characters = const [],
}) {
  final fake = FakeApi();
  final authStore = InMemoryAuthStore();
  fake.onGet('/api/campaigns', (o) async => jsonBody(campaigns, 200));
  fake.onGet('/api/characters', (o) async => jsonBody(characters, 200));
  final container = ProviderContainer(
    overrides: baseOverrides(
      fake: fake,
      store: authStore,
      selectionStore: store,
    ),
  );
  addTearDown(container.dispose);
  return container;
}

void main() {
  group('PersistedSelection', () {
    test('compares ids and copies only supplied fields', () {
      const base = PersistedSelection(campaignId: 7, characterId: 3);
      expect(base.isEmpty, isFalse);
      expect(const PersistedSelection().isEmpty, isTrue);
      expect(base.copyWith(campaignId: 9).campaignId, 9);
      expect(base.copyWith(campaignId: 9).characterId, 3);
      expect(base.copyWith(characterId: 4).campaignId, 7);
      expect(base, const PersistedSelection(campaignId: 7, characterId: 3));
      expect(
        base.hashCode,
        const PersistedSelection(campaignId: 7, characterId: 3).hashCode,
      );
    });
  });

  group('InMemorySelectionStore', () {
    test('loads empty, saves both ids and clears', () async {
      final store = InMemorySelectionStore();
      expect(await store.load(), const PersistedSelection());

      await store.save(const PersistedSelection(campaignId: 7, characterId: 3));
      expect(
        store.value,
        const PersistedSelection(campaignId: 7, characterId: 3),
      );
      expect(await store.load(), store.value);

      await store.clear();
      expect(store.value, const PersistedSelection());
      expect(await store.load(), const PersistedSelection());
    });
  });

  group('SelectionController', () {
    test('loads a stored selection asynchronously', () async {
      final store = InMemorySelectionStore(
        const PersistedSelection(campaignId: 7, characterId: 3),
      );
      final container = ProviderContainer(
        overrides: [selectionStoreProvider.overrideWithValue(store)],
      );
      addTearDown(container.dispose);

      expect(container.read(selectionProvider), const PersistedSelection());
      container.listen(selectionProvider, (_, _) {});
      await _settle();

      expect(
        container.read(selectionProvider),
        const PersistedSelection(campaignId: 7, characterId: 3),
      );
    });

    test('selecting campaign and character persists both', () async {
      final store = InMemorySelectionStore();
      final container = ProviderContainer(
        overrides: [selectionStoreProvider.overrideWithValue(store)],
      );
      addTearDown(container.dispose);
      container.listen(selectionProvider, (_, _) {});
      await _settle();

      await container.read(selectionProvider.notifier).selectCampaign(7);
      expect(container.read(selectionProvider).campaignId, 7);
      expect(store.value.campaignId, 7);

      await container.read(selectionProvider.notifier).selectCharacter(3);
      expect(container.read(selectionProvider).characterId, 3);
      expect(
        store.value,
        const PersistedSelection(campaignId: 7, characterId: 3),
      );
    });

    test('a user pick wins over a slower stored load', () async {
      final store = InMemorySelectionStore(
        const PersistedSelection(campaignId: 1, characterId: 1),
      );
      final container = ProviderContainer(
        overrides: [selectionStoreProvider.overrideWithValue(store)],
      );
      addTearDown(container.dispose);
      container.listen(selectionProvider, (_, _) {});

      // Pick before the load microtask settles.
      await container.read(selectionProvider.notifier).selectCampaign(9);
      await _settle();

      expect(container.read(selectionProvider).campaignId, 9);
      expect(store.value.campaignId, 9);
    });

    test('clear empties state and storage', () async {
      final store = InMemorySelectionStore(
        const PersistedSelection(campaignId: 7, characterId: 3),
      );
      final container = ProviderContainer(
        overrides: [selectionStoreProvider.overrideWithValue(store)],
      );
      addTearDown(container.dispose);
      container.listen(selectionProvider, (_, _) {});
      await _settle();

      await container.read(selectionProvider.notifier).clear();

      expect(container.read(selectionProvider), const PersistedSelection());
      expect(store.value, const PersistedSelection());
    });

    test('throwing store is swallowed on load, save and clear', () async {
      final container = ProviderContainer(
        overrides: [
          selectionStoreProvider.overrideWithValue(_ThrowingSelectionStore()),
        ],
      );
      addTearDown(container.dispose);
      container.listen(selectionProvider, (_, _) {});
      await _settle();
      expect(container.read(selectionProvider), const PersistedSelection());

      await container.read(selectionProvider.notifier).selectCampaign(7);
      expect(container.read(selectionProvider).campaignId, 7);

      await container.read(selectionProvider.notifier).clear();
      expect(container.read(selectionProvider), const PersistedSelection());
    });
  });

  group('resolved selection providers', () {
    test('stale stored ids fall back to the first available item', () async {
      final store = InMemorySelectionStore(
        const PersistedSelection(campaignId: 999, characterId: 999),
      );
      final container = _container(
        store,
        campaigns: [
          _campaignJson(7, 'Curse of Strahd'),
          _campaignJson(9, 'Other'),
        ],
        characters: [
          _characterSummaryJson(1, 'Hero'),
          _characterSummaryJson(2, 'Second'),
        ],
      );
      container.listen(selectionProvider, (_, _) {});
      container.listen(selectedCampaignIdProvider, (_, _) {});
      container.listen(selectedCharacterIdProvider, (_, _) {});
      await _settle();

      expect(container.read(selectedCampaignIdProvider).value, 7);
      expect(container.read(selectedCharacterIdProvider).value, 1);
      expect(container.read(selectedCampaignIdProvider).hasError, isFalse);
      expect(container.read(selectedCharacterIdProvider).hasError, isFalse);
    });

    test('valid stored ids resolve to the stored selection', () async {
      final store = InMemorySelectionStore(
        const PersistedSelection(campaignId: 9, characterId: 2),
      );
      final container = _container(
        store,
        campaigns: [
          _campaignJson(7, 'Curse of Strahd'),
          _campaignJson(9, 'Other'),
        ],
        characters: [
          _characterSummaryJson(1, 'Hero'),
          _characterSummaryJson(2, 'Second'),
        ],
      );
      container.listen(selectionProvider, (_, _) {});
      container.listen(selectedCampaignIdProvider, (_, _) {});
      container.listen(selectedCharacterIdProvider, (_, _) {});
      await _settle();

      expect(container.read(selectedCampaignIdProvider).value, 9);
      expect(container.read(selectedCharacterIdProvider).value, 2);
    });

    test(
      'selecting updates the resolved ids, clear returns to first',
      () async {
        final store = InMemorySelectionStore();
        final container = _container(
          store,
          campaigns: [
            _campaignJson(7, 'Curse of Strahd'),
            _campaignJson(9, 'Other'),
          ],
          characters: [
            _characterSummaryJson(1, 'Hero'),
            _characterSummaryJson(2, 'Second'),
          ],
        );
        container.listen(selectionProvider, (_, _) {});
        container.listen(selectedCampaignIdProvider, (_, _) {});
        container.listen(selectedCharacterIdProvider, (_, _) {});
        await _settle();

        await container.read(selectionProvider.notifier).selectCampaign(9);
        await container.read(selectionProvider.notifier).selectCharacter(2);
        expect(container.read(selectedCampaignIdProvider).value, 9);
        expect(container.read(selectedCharacterIdProvider).value, 2);

        await container.read(selectionProvider.notifier).clear();
        expect(container.read(selectedCampaignIdProvider).value, 7);
        expect(container.read(selectedCharacterIdProvider).value, 1);
      },
    );

    test('empty lists resolve to null without error', () async {
      final container = _container(InMemorySelectionStore());
      container.listen(selectedCampaignIdProvider, (_, _) {});
      container.listen(selectedCharacterIdProvider, (_, _) {});
      await _settle();

      expect(container.read(selectedCampaignIdProvider).value, isNull);
      expect(container.read(selectedCharacterIdProvider).value, isNull);
      expect(container.read(selectedCampaignIdProvider).hasError, isFalse);
      expect(container.read(selectedCharacterIdProvider).hasError, isFalse);
    });
  });

  group('resolveSelectionId', () {
    test('honours chosen, then persisted, then fallback policy', () {
      const ids = [1, 2, 3];
      expect(
        resolveSelectionId(
          chosen: 3,
          availableIds: ids,
          persisted: 2,
          fallbackToFirst: false,
        ),
        3,
      );
      expect(
        resolveSelectionId(
          chosen: 99,
          availableIds: ids,
          persisted: 2,
          fallbackToFirst: false,
        ),
        2,
      );
      expect(
        resolveSelectionId(
          chosen: null,
          availableIds: ids,
          persisted: 99,
          fallbackToFirst: true,
        ),
        1,
      );
      expect(
        resolveSelectionId(
          chosen: null,
          availableIds: ids,
          persisted: 99,
          fallbackToFirst: false,
        ),
        isNull,
      );
      expect(
        resolveSelectionId(
          chosen: 50,
          availableIds: null,
          persisted: 2,
          fallbackToFirst: true,
        ),
        50,
      );
    });
  });

  test('logout clears the persisted selection', () async {
    final fake = FakeApi();
    final authStore = InMemoryAuthStore();
    final selectionStore = InMemorySelectionStore(
      const PersistedSelection(campaignId: 7, characterId: 3),
    );
    final container = ProviderContainer(
      overrides: baseOverrides(
        fake: fake,
        store: authStore,
        selectionStore: selectionStore,
      ),
    );
    addTearDown(container.dispose);
    container.listen(selectionProvider, (_, _) {});
    await _settle();
    expect(container.read(selectionProvider).campaignId, 7);
    expect(container.read(selectionProvider).characterId, 3);

    await container.read(authControllerProvider.notifier).logout();
    await _settle();

    expect(container.read(selectionProvider), const PersistedSelection());
    expect(selectionStore.value, const PersistedSelection());
  });
}
