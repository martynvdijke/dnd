import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/data/models/campaign_hub.dart';
import 'package:dnd/data/models/battlemap.dart';

void main() {
  group('CampaignQuest metadata', () {
    test('round-trips objectives, rewards, due date and linked ids', () {
      const quest = CampaignQuest(
        id: 5,
        campaignId: 7,
        name: 'Find the relic',
        objectives: '[{"text":"Find key","done":true},{"text":"Open gate","done":false}]',
        rewards: '100 gold',
        dueDate: '2026-12-31',
        linkedNpcIds: '[9,7]',
        linkedLocationIds: '[8]',
      );
      final copy = CampaignQuest.fromJson(quest.toJson());
      expect(copy, quest);
      expect(copy.objectiveItems, hasLength(2));
      expect(copy.objectiveItems.first.text, 'Find key');
      expect(copy.objectiveItems.first.done, isTrue);
      expect(copy.objectiveItems.last.done, isFalse);
      expect(copy.objectivesDone, 1);
      expect(copy.objectivesTotal, 2);
      expect(copy.linkedNpcIdList, [9, 7]);
      expect(copy.linkedLocationIdList, [8]);
      expect(jsonDecode(copy.toJson()['objectives'] as String), isA<List>());
    });

    test('falls back safely for missing or malformed metadata', () {
      final quest = CampaignQuest.fromJson({
        'id': 6,
        'name': 'Sparse',
        'objectives': 'not-json',
        'linked_npc_ids': '{"a":1}',
        'linked_location_ids': '[1,"x",null]',
        'rewards': null,
        'due_date': null,
      });
      expect(quest.objectives, 'not-json');
      expect(quest.objectiveItems, isEmpty);
      expect(quest.rewards, '');
      expect(quest.dueDate, '');
      expect(quest.linkedNpcIdList, isEmpty);
      expect(quest.linkedLocationIdList, [1]);

      final empty = CampaignQuest.fromJson(const {});
      expect(empty.objectives, '[]');
      expect(empty.linkedNpcIds, '[]');
      expect(empty.linkedLocationIds, '[]');
      expect(empty.objectiveItems, isEmpty);
    });

    test('encodes objectives and ids as JSON strings', () {
      final encoded = encodeObjectives(const [
        QuestObjective(text: 'A', done: true),
        QuestObjective(text: 'B'),
      ]);
      expect(jsonDecode(encoded), [
        {'text': 'A', 'done': true},
        {'text': 'B', 'done': false},
      ]);
      expect(encodeIdList([3, 1]), '[3,1]');
    });
  });

  group('CampaignNpc', () {
    test('parses and round-trips the server payload', () {
      final npc = CampaignNpc.fromJson({
        'id': 10,
        'campaign_id': 7,
        'npc_id': 5,
        'role': 'ally',
        'notes': 'Knows the pass',
        'created_at': '2026-01-02T00:00:00Z',
        'npc_name': 'Mordenkainen',
        'npc_race': 'Human',
        'npc_race_color': '#b8963e',
        'npc_class': 'Wizard',
      });
      expect(npc.id, 10);
      expect(npc.campaignId, 7);
      expect(npc.npcId, 5);
      expect(npc.role, 'ally');
      expect(npc.notes, 'Knows the pass');
      expect(npc.npcName, 'Mordenkainen');
      expect(npc.npcRace, 'Human');
      expect(npc.npcRaceColor, '#b8963e');
      expect(npc.npcClass, 'Wizard');
      expect(CampaignNpc.fromJson(npc.toJson()), npc);

      final sparse = CampaignNpc.fromJson(const {});
      expect(sparse.displayName, 'NPC #0');
      expect(sparse.role, '');
    });
  });

  group('CampaignMap and MapPin', () {
    test('parses maps, pins and active map payloads safely', () {
      final map = CampaignMap.fromJson({
        'id': 1,
        'campaign_id': 7,
        'name': 'Barovia',
        'image_url': 'https://example.com/map.png',
        'width': 1000,
        'height': 800,
        'grid_size': 50,
        'grid_units': 'ft',
        'is_active': true,
        'fog_of_war': '[[1,0],[0,1]]',
      });
      expect(map.name, 'Barovia');
      expect(map.isActive, isTrue);
      expect(map.fogGrid, [
        [1, 0],
        [0, 1],
      ]);
      expect(CampaignMap.fromJson(map.toJson()), map);

      final sparseMap = CampaignMap.fromJson({'id': 2, 'fog_of_war': 'bad'});
      expect(sparseMap.gridUnits, 'ft');
      expect(sparseMap.fogGrid, isEmpty);

      final pin = MapPin.fromJson({
        'id': 3,
        'map_id': 1,
        'name': 'Vallaki',
        'type': 'city',
        'x': 120.5,
        'y': 80,
        'icon': 'pin',
        'color': '#b8963e',
        'description': 'Walled town',
        'linked_entity_type': 'location',
        'linked_entity_id': 8,
        'is_hidden': true,
        'sort_order': 2,
        'snap_to_grid': true,
      });
      expect(pin.name, 'Vallaki');
      expect(pin.x, 120.5);
      expect(pin.y, 80);
      expect(pin.linkedEntityId, 8);
      expect(pin.isHidden, isTrue);
      expect(pin.snapToGrid, isTrue);
      expect(MapPin.fromJson(pin.toJson()), pin);

      final active = ActiveCampaignMap.fromJson({
        'map': map.toJson(),
        'fog': [
          [1, 0],
          [0, 1],
        ],
        'pins': [pin.toJson()],
      });
      expect(active.map?.id, 1);
      expect(active.fog, [
        [1, 0],
        [0, 1],
      ]);
      expect(active.pins, hasLength(1));
    });

    test('parses fog grids from strings, arrays and invalid data', () {
      expect(parseFogGrid('[[1,0],[0,1]]'), [
        [1, 0],
        [0, 1],
      ]);
      expect(
        parseFogGrid([
          [true, false],
          [0, 1],
        ]),
        [
          [1, 0],
          [0, 1],
        ],
      );
      expect(parseFogGrid(''), isEmpty);
      expect(parseFogGrid('not-json'), isEmpty);
      final grid = normalizeFogGrid('[[1]]');
      expect(grid, hasLength(defaultFogRows));
      expect(grid.first, hasLength(defaultFogCols));
      expect(grid[0][0], 1);
      expect(grid[1][1], 0);
    });
  });

  group('BattlemapMeta', () {
    test('parses is_active and fog_of_war string or array safely', () {
      final fromString = BattlemapMeta.fromJson({
        'id': 1,
        'name': 'Map',
        'width': 800,
        'height': 600,
        'grid_size': 50,
        'is_active': true,
        'fog_of_war': '[[1,0],[0,1]]',
      });
      expect(fromString.isActive, isTrue);
      expect(fromString.fogGrid, [
        [1, 0],
        [0, 1],
      ]);

      final fromArray = BattlemapMeta.fromJson({
        'id': 2,
        'name': 'Map2',
        'fog_of_war': [
          [0, 1],
        ],
      });
      expect(fromArray.fogGrid, [
        [0, 1],
      ]);
      expect(fromArray.toJson()['is_active'], isFalse);

      final invalid = BattlemapMeta.fromJson({
        'id': 3,
        'name': 'Bad',
        'fog_of_war': 'not-json',
      });
      expect(invalid.fogGrid, isEmpty);
      expect(invalid.fogOfWar, isNull);
    });
  });
}
