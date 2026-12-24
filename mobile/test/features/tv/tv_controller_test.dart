import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/core/api_client.dart';
import 'package:dnd/core/auth_repository.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dnd/core/providers.dart';
import 'package:dnd/core/ws_client.dart';
import 'package:dnd/features/tv/tv_providers.dart';

import '../../helpers/fake_api.dart';

class _FixedAuth extends AuthController {
  @override
  AuthState build() => const AuthAuthenticated(
    UserSession(id: 1, username: 'player', role: 'player'),
    'http://localhost:6270',
  );
}

Map<String, dynamic> _tableJson(int turnId, String name) => {
  'campaign': {'id': 5, 'name': 'Table', 'party_name': 'Party'},
  'current_turn_id': turnId,
  'combat': [
    {
      'id': turnId,
      'name': name,
      'type': 'monster',
      'initiative': 15,
      'hp_current': 10,
      'hp_max': 10,
      'ac': 12,
      'conditions': <String>[],
      'is_current': true,
    },
  ],
  'party': <Map<String, dynamic>>[],
  'updated_at': '2026-12-24T21:00:00Z',
};

Future<void> _waitFor(bool Function() condition) async {
  for (var i = 0; i < 60; i++) {
    if (condition()) return;
    await Future<void>.delayed(const Duration(milliseconds: 25));
  }
}

void main() {
  test(
    'TvTableController loads both APIs and refetches on campaign-scoped events',
    () async {
      final fake = FakeApi();
      final store = InMemoryAuthStore();
      await store.write(
        const StoredAuth(
          serverUrl: 'http://localhost:6270',
          sessionId: 's',
          apiToken: 'vlt',
          userId: 1,
          username: 'player',
          role: 'player',
        ),
      );

      int tableCalls = 0;
      int mapCalls = 0;
      fake.onGet('/api/campaigns/5/table-state', (o) async {
        tableCalls++;
        return jsonBody(
          _tableJson(10 + tableCalls, tableCalls == 1 ? 'Goblin' : 'Ogre'),
          200,
        );
      });
      fake.onGet('/api/campaigns/5/battlemap', (o) async {
        mapCalls++;
        return jsonBody(
          battlemapJson(
            campaignId: 5,
            tokens: [
              {
                'id': 10,
                'campaign_id': 5,
                'name': 'Hero',
                'x': mapCalls == 1 ? 0.3 : 0.7,
                'y': 0.5,
                'color': '#b8963e',
                'size': 1,
              },
            ],
          ),
          200,
        );
      });

      final wsCtrl = StreamController<WsEvent>.broadcast();
      final container = ProviderContainer(
        overrides: [
          authStoreProvider.overrideWithValue(store),
          serverUrlProvider.overrideWithValue('http://localhost:6270'),
          apiClientProvider.overrideWithValue(
            ApiClient(
              baseUrl: 'http://localhost:6270',
              store: store,
              dio: fake.buildDio(),
            ),
          ),
          wsEventsProvider.overrideWith((ref) => wsCtrl.stream),
          authControllerProvider.overrideWith(_FixedAuth.new),
        ],
      );
      addTearDown(() {
        container.dispose();
        wsCtrl.close();
      });

      // Keep the socket stream provider alive for the controller listener.
      container.listen(wsEventsProvider, (_, _) {});
      final first = await container.read(tvTableProvider(5).future);
      expect(first.table.combat.single.name, 'Goblin');
      expect(first.battlemap.tokens.single.x, 0.3);
      expect(tableCalls, 1);
      expect(mapCalls, 1);

      // Wrong campaign id is ignored.
      wsCtrl.add(
        const WsEvent(type: 'combat_update', payload: {'campaign_id': 99}),
      );
      await Future<void>.delayed(const Duration(milliseconds: 80));
      expect(tableCalls, 1);
      expect(mapCalls, 1);

      // Unrelated event type for this campaign is ignored.
      wsCtrl.add(const WsEvent(type: 'dice_roll', payload: {'campaign_id': 5}));
      await Future<void>.delayed(const Duration(milliseconds: 80));
      expect(tableCalls, 1);
      expect(mapCalls, 1);

      // Matching combat_update refetches both snapshot and battlemap.
      wsCtrl.add(
        const WsEvent(type: 'combat_update', payload: {'campaign_id': 5}),
      );
      await _waitFor(() => tableCalls == 2 && mapCalls == 2);
      expect(tableCalls, 2);
      expect(mapCalls, 2);
      expect(
        container.read(tvTableProvider(5)).value!.table.combat.single.name,
        'Ogre',
      );
      expect(
        container.read(tvTableProvider(5)).value!.battlemap.tokens.single.x,
        0.7,
      );

      // Matching battlemap_update refetches both again.
      wsCtrl.add(
        const WsEvent(type: 'battlemap_update', payload: {'campaign_id': 5}),
      );
      await _waitFor(() => tableCalls == 3 && mapCalls == 3);
      expect(tableCalls, 3);
      expect(mapCalls, 3);
    },
  );
}
