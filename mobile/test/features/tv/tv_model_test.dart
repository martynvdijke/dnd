import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dnd/features/tv/table_state_api.dart';
import 'package:dnd/features/tv/tv_models.dart';

import '../../helpers/fake_api.dart';
import '../../helpers/pump.dart';

Map<String, dynamic> _tableStateJson({
  int id = 3,
  int? currentTurnId = 11,
  String firstName = 'Goblin Boss',
}) => {
  'campaign': {
    'id': id,
    'name': 'Curse of Strahd',
    'party_name': 'Sun Seekers',
  },
  'current_turn_id': currentTurnId,
  'combat': [
    {
      'id': 10,
      'name': 'Aria',
      'type': 'pc',
      'initiative': 18,
      'hp_current': 20,
      'hp_max': 30,
      'ac': 16,
      'conditions': ['Blessed'],
      'is_current': false,
    },
    {
      'id': 11,
      'name': firstName,
      'type': 'monster',
      'initiative': 14,
      'hp_current': 7,
      'hp_max': 12,
      'ac': 13,
      'conditions': 'Prone, Stunned',
      'is_current': false,
    },
  ],
  'party': [
    {
      'id': 10,
      'name': 'Aria',
      'class': 'Fighter',
      'level': 3,
      'hp_current': 20,
      'hp_max': 30,
      'ac': 16,
      'conditions': ['Blessed'],
    },
  ],
  'updated_at': '2026-12-24T21:00:00Z',
};

void main() {
  test('TvTableState parses combat, current turn and conditions', () {
    final state = TvTableState.fromJson(_tableStateJson());
    expect(state.campaign.id, 3);
    expect(state.campaign.name, 'Curse of Strahd');
    expect(state.campaign.partyName, 'Sun Seekers');
    expect(state.currentTurnId, 11);
    expect(state.combat, hasLength(2));
    expect(state.combat[0].name, 'Aria');
    expect(state.combat[0].isCurrent, isFalse);
    expect(state.combat[0].conditions, ['Blessed']);
    // current_turn_id marks the second combatant current even when is_current
    // is omitted/false.
    expect(state.combat[1].isCurrent, isTrue);
    expect(state.combat[1].conditions, ['Prone', 'Stunned']);
    expect(state.combat[1].initiative, 14);
    expect(state.combat[1].hpCurrent, 7);
    expect(state.party.single.className, 'Fighter');
    expect(state.party.single.level, 3);
    expect(state.updatedAt, '2026-12-24T21:00:00Z');
  });

  test('TvTableState tolerates missing collections and bad current id', () {
    final state = TvTableState.fromJson({
      'campaign': {'id': 5, 'name': 'Sparse'},
      'current_turn_id': null,
      'combat': null,
    });
    expect(state.campaign.id, 5);
    expect(state.currentTurnId, isNull);
    expect(state.combat, isEmpty);
    expect(state.party, isEmpty);
    expect(state.updatedAt, '');
  });

  test(
    'resolveTvMediaUrl resolves public /media paths and keeps absolutes',
    () {
      expect(
        resolveTvMediaUrl('/media/maps/crypt.png', 'https://dnd.example/'),
        'https://dnd.example/media/maps/crypt.png',
      );
      expect(
        resolveTvMediaUrl('crypt.png', 'https://dnd.example'),
        'https://dnd.example/media/crypt.png',
      );
      expect(
        resolveTvMediaUrl('https://cdn.example/map.png', 'https://dnd.example'),
        'https://cdn.example/map.png',
      );
      expect(resolveTvMediaUrl('   ', 'https://dnd.example'), '');
    },
  );

  test('TableStateApi GETs /api/campaigns/{id}/table-state', () async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/3/table-state',
      (o) async => jsonBody(_tableStateJson(), 200),
    );
    final api = TableStateApi(makeApiClient(fake, store));
    final state = await api.get(3);
    expect(state.campaign.name, 'Curse of Strahd');
    expect(state.combat.last.isCurrent, isTrue);
    expect(
      fake.requests.where((r) => r.path == '/api/campaigns/3/table-state'),
      hasLength(1),
    );
  });
}
