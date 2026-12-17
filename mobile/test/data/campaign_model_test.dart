import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/data/models/campaign.dart';

void main() {
  group('Campaign metadata', () {
    test('parses hub metadata from the campaigns list payload', () {
      final c = Campaign.fromJson({
        'id': 7,
        'user_id': 3,
        'name': 'Curse of Strahd',
        'party_name': 'The Sun Seekers',
        'description': 'Gothic horror in Barovia',
        'dm_notes': 'Secret notes',
        'created_at': '2026-01-01T10:00:00Z',
        'my_role': 'player',
        'member_count': 4,
        'character_count': 5,
        'active_quest_count': 2,
        'last_activity_at': '2026-02-03T18:30:00Z',
        'current_location': 'Vallaki',
      });

      expect(c.id, 7);
      expect(c.userId, 3);
      expect(c.name, 'Curse of Strahd');
      expect(c.partyName, 'The Sun Seekers');
      expect(c.myRole, 'player');
      expect(c.memberCount, 4);
      expect(c.characterCount, 5);
      expect(c.activeQuestCount, 2);
      expect(c.lastActivityAt, '2026-02-03T18:30:00Z');
      expect(c.currentLocation, 'Vallaki');
    });

    test('tolerant defaults when metadata fields are absent', () {
      final c = Campaign.fromJson({
        'id': 1,
        'user_id': 1,
        'name': 'Old Campaign',
        'party_name': '',
        'description': '',
        'dm_notes': '',
        'created_at': '',
      });

      expect(c.myRole, 'dm');
      expect(c.memberCount, 0);
      expect(c.characterCount, 0);
      expect(c.activeQuestCount, 0);
      expect(c.lastActivityAt, isNull);
      expect(c.currentLocation, isNull);
    });

    test('camelCase fallbacks are accepted', () {
      final c = Campaign.fromJson({
        'id': 2,
        'name': 'Camel',
        'myRole': 'player',
        'memberCount': 2,
        'characterCount': 3,
        'activeQuestCount': 1,
        'lastActivityAt': '2026-01-02',
        'currentLocation': 'Neverwinter',
      });

      expect(c.myRole, 'player');
      expect(c.memberCount, 2);
      expect(c.characterCount, 3);
      expect(c.activeQuestCount, 1);
      expect(c.lastActivityAt, '2026-01-02');
      expect(c.currentLocation, 'Neverwinter');
    });

    test('toJson round-trips with snake_case keys', () {
      final c = Campaign(
        id: 5,
        userId: 1,
        name: 'Roundtrip',
        partyName: 'Party',
        description: 'Desc',
        dmNotes: '',
        createdAt: '2026-01-01T00:00:00Z',
        myRole: 'player',
        memberCount: 2,
        characterCount: 1,
        activeQuestCount: 3,
        lastActivityAt: '2026-01-05T00:00:00Z',
        currentLocation: 'Waterdeep',
      );
      final json = c.toJson();

      expect(json['my_role'], 'player');
      expect(json['member_count'], 2);
      expect(json['character_count'], 1);
      expect(json['active_quest_count'], 3);
      expect(json['last_activity_at'], '2026-01-05T00:00:00Z');
      expect(json['current_location'], 'Waterdeep');
      expect(Campaign.fromJson(json), c);
    });

    test('copyWith updates metadata, equality and hashCode follow', () {
      const base = Campaign(
        id: 1,
        userId: 1,
        name: 'Base',
        partyName: '',
        description: '',
        dmNotes: '',
        createdAt: '',
      );
      final updated = base.copyWith(
        myRole: 'player',
        memberCount: 3,
        currentLocation: 'Phandalin',
      );

      expect(updated.id, 1);
      expect(updated.myRole, 'player');
      expect(updated.memberCount, 3);
      expect(updated.currentLocation, 'Phandalin');
      expect(updated == base, isFalse);
      expect(updated, equals(base.copyWith(
        myRole: 'player',
        memberCount: 3,
        currentLocation: 'Phandalin',
      )));
      expect(updated.hashCode, equals(base.copyWith(
        myRole: 'player',
        memberCount: 3,
        currentLocation: 'Phandalin',
      ).hashCode));
    });
  });
}
