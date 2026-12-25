import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/data/models/campaign_hub.dart';

Map<String, dynamic> _fullHubJson() => {
  'campaign': {
    'id': 7,
    'name': 'Curse of Strahd',
    'party_name': 'The Sun Seekers',
    'description': 'Gothic horror in Barovia',
    'my_role': 'dm',
  },
  'current_location': {
    'id': 11,
    'campaign_id': 7,
    'location_id': 2,
    'relationship': 'current',
    'notes': 'The party is here now',
    'visited_at': '2026-02-01T10:00:00Z',
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-02-01T10:00:00Z',
    'location_name': 'Vallaki',
    'location_type': 'Town',
    'latitude': 45.5,
    'longitude': -12.25,
    'description': 'A walled town',
  },
  'locations': [
    {
      'id': 10,
      'campaign_id': 7,
      'location_id': 1,
      'relationship': 'visited',
      'notes': 'Old mill',
      'visited_at': null,
      'created_at': '2026-01-01T00:00:00Z',
      'updated_at': '2026-01-02T00:00:00Z',
      'location_name': 'Old Mill',
      'location_type': 'Landmark',
      'latitude': null,
      'longitude': null,
      'description': 'A creaky mill',
    },
  ],
  'shared_quests': [
    {
      'id': 21,
      'campaign_id': 7,
      'name': 'Find the relic',
      'description': 'Search the abbey',
      'status': 'open',
      'notes': 'Ask the abbot',
      'created_at': '2026-01-03T00:00:00Z',
      'updated_at': '2026-01-04T00:00:00Z',
    },
  ],
  'notes': [
    {
      'id': 31,
      'campaign_id': 7,
      'title': 'Session zero',
      'content': 'Agreed on tone',
      'visibility': 'party',
      'status': 'open',
      'linked_type': 'session',
      'linked_id': 5,
      'created_by': 9,
      'created_at': '2026-01-05T00:00:00Z',
      'updated_at': '2026-01-06T00:00:00Z',
    },
  ],
  'recent_history': [
    {
      'type': 'recap',
      'id': 41,
      'title': 'Session 3 recap',
      'detail': 'The party met Strahd',
      'date': '2026-02-02T00:00:00Z',
    },
  ],
  'stats': {
    'members': 4,
    'characters': 5,
    'open_quests': 2,
    'visited_locations': 3,
    'open_notes': 1,
  },
};

void main() {
  group('CampaignHub models', () {
    test('parses the full hub payload', () {
      final hub = CampaignHub.fromJson(_fullHubJson());

      expect(hub.campaign.id, 7);
      expect(hub.campaign.name, 'Curse of Strahd');
      expect(hub.campaign.partyName, 'The Sun Seekers');
      expect(hub.campaign.myRole, 'dm');

      expect(hub.currentLocation, isNotNull);
      expect(hub.currentLocation!.locationName, 'Vallaki');
      expect(hub.currentLocation!.relationship, 'current');
      expect(hub.currentLocation!.latitude, 45.5);
      expect(hub.currentLocation!.longitude, -12.25);

      expect(hub.locations, hasLength(1));
      expect(hub.locations.single.id, 10);
      expect(hub.locations.single.locationId, 1);
      expect(hub.locations.single.description, 'A creaky mill');
      expect(hub.locations.single.visitedAt, isNull);

      expect(hub.sharedQuests, hasLength(1));
      expect(hub.sharedQuests.single.name, 'Find the relic');
      expect(hub.sharedQuests.single.status, 'open');

      expect(hub.notes, hasLength(1));
      expect(hub.notes.single.title, 'Session zero');
      expect(hub.notes.single.visibility, 'party');
      expect(hub.notes.single.linkedType, 'session');
      expect(hub.notes.single.linkedId, 5);
      expect(hub.notes.single.createdBy, 9);

      expect(hub.recentHistory, hasLength(1));
      expect(hub.recentHistory.single.type, 'recap');
      expect(hub.recentHistory.single.title, 'Session 3 recap');

      expect(hub.stats.members, 4);
      expect(hub.stats.characters, 5);
      expect(hub.stats.openQuests, 2);
      expect(hub.stats.visitedLocations, 3);
      expect(hub.stats.openNotes, 1);
    });

    test('tolerates missing and malformed fields', () {
      final hub = CampaignHub.fromJson({
        'campaign': {'name': 'Sparse'},
        'notes': 'not a list',
        'stats': {'members': '3'},
      });

      expect(hub.campaign.name, 'Sparse');
      expect(hub.campaign.id, 0);
      expect(hub.campaign.myRole, 'player');
      expect(hub.currentLocation, isNull);
      expect(hub.locations, isEmpty);
      expect(hub.sharedQuests, isEmpty);
      expect(hub.notes, isEmpty);
      expect(hub.recentHistory, isEmpty);
      expect(hub.stats.members, 3);
      expect(hub.stats.characters, 0);

      final empty = CampaignHub.fromJson(const {});
      expect(empty.campaign.name, '');
      expect(empty.stats.openQuests, 0);
    });

    test('toJson round-trips and equality compares nested lists', () {
      final hub = CampaignHub.fromJson(_fullHubJson());
      final copy = CampaignHub.fromJson(hub.toJson());

      expect(copy, hub);
      expect(copy.hashCode, hub.hashCode);
      expect(copy.toJson()['current_location']['location_name'], 'Vallaki');
      expect(copy.toJson()['stats']['open_quests'], 2);

      final changed = CampaignHub.fromJson({
        ..._fullHubJson(),
        'stats': {
          'members': 99,
          'characters': 5,
          'open_quests': 2,
          'visited_locations': 3,
          'open_notes': 1,
        },
      });
      expect(changed == hub, isFalse);
    });

    test('quest, location and note toJson preserve server keys', () {
      const quest = CampaignQuest(
        id: 1,
        campaignId: 7,
        name: 'Q',
        description: 'D',
        status: 'in_progress',
        notes: 'N',
        createdAt: 'c',
        updatedAt: 'u',
      );
      expect(quest.toJson(), {
        'id': 1,
        'campaign_id': 7,
        'name': 'Q',
        'description': 'D',
        'status': 'in_progress',
        'notes': 'N',
        'objectives': '[]',
        'rewards': '',
        'due_date': '',
        'linked_npc_ids': '[]',
        'linked_location_ids': '[]',
        'created_at': 'c',
        'updated_at': 'u',
      });

      const location = CampaignLocation(
        id: 2,
        campaignId: 7,
        locationId: 5,
        relationship: 'plan',
        notes: 'Later',
        visitedAt: null,
        createdAt: 'c',
        updatedAt: 'u',
        locationName: 'Castle',
        locationType: 'Fortress',
        latitude: 1.5,
        longitude: 2.5,
        description: 'Spooky',
      );
      final locJson = location.toJson();
      expect(locJson['campaign_id'], 7);
      expect(locJson['location_id'], 5);
      expect(locJson['relationship'], 'plan');
      expect(CampaignLocation.fromJson(locJson), location);

      const note = CampaignNote(
        id: 3,
        campaignId: 7,
        title: 'T',
        content: 'C',
        visibility: 'dm',
        status: 'resolved',
        linkedType: 'quest',
        linkedId: 9,
        createdBy: 1,
        createdAt: 'c',
        updatedAt: 'u',
      );
      final noteJson = note.toJson();
      expect(noteJson['visibility'], 'dm');
      expect(noteJson['status'], 'resolved');
      expect(noteJson['linked_id'], 9);
      expect(CampaignNote.fromJson(noteJson), note);
    });

    test('parses campaign todos with defaults and server keys', () {
      final todo = CampaignTodo.fromJson({
        'id': 51,
        'campaign_id': 7,
        'title': 'Buy rations',
        'notes': 'Ten days',
        'is_done': 1,
        'due_date': '2026-03-01',
        'sort_order': 4,
        'created_at': 'c',
        'updated_at': 'u',
      });
      expect(todo.id, 51);
      expect(todo.campaignId, 7);
      expect(todo.title, 'Buy rations');
      expect(todo.notes, 'Ten days');
      expect(todo.isDone, isTrue);
      expect(todo.dueDate, '2026-03-01');
      expect(todo.sortOrder, 4);
      expect(todo.createdAt, 'c');
      expect(todo.updatedAt, 'u');

      final sparse = CampaignTodo.fromJson(const {'title': 'Loose'});
      expect(sparse.id, 0);
      expect(sparse.campaignId, 0);
      expect(sparse.notes, '');
      expect(sparse.isDone, isFalse);
      expect(sparse.dueDate, '');
      expect(sparse.sortOrder, 0);
      expect(CampaignTodo.fromJson(todo.toJson()), todo);
    });

    test('parses wiki pages, dm-only flag and tags', () {
      final page = WikiPage.fromJson({
        'id': 61,
        'campaign_id': 7,
        'user_id': 3,
        'parent_id': 60,
        'title': 'Barovia',
        'content': '# Barovia',
        'visibility': 'dm-only',
        'tags': '["lore","place"]',
        'sort_order': 2,
        'created_at': 'c',
        'updated_at': 'u',
      });
      expect(page.id, 61);
      expect(page.campaignId, 7);
      expect(page.userId, 3);
      expect(page.parentId, 60);
      expect(page.title, 'Barovia');
      expect(page.content, '# Barovia');
      expect(page.visibility, 'dm-only');
      expect(page.isDmOnly, isTrue);
      expect(page.tags, '["lore","place"]');
      expect(page.sortOrder, 2);
      expect(WikiPage.fromJson(page.toJson()), page);

      final sparse = WikiPage.fromJson(const {'title': 'Loose'});
      expect(sparse.id, 0);
      expect(sparse.parentId, isNull);
      expect(sparse.visibility, 'public');
      expect(sparse.isDmOnly, isFalse);
      expect(sparse.tags, '');
      expect(
        WikiPage.fromJson(const {
          'id': 2,
          'tags': ['a', 'b'],
        }).tags,
        '["a","b"]',
      );
    });
  });
}
