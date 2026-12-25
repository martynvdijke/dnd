/// Models for the campaign hub payload returned by
/// `GET /api/campaigns/:id/hub` and its related quest/location/note endpoints.
///
/// Every model parses defensively: missing fields fall back to empty strings,
/// zero, or empty lists so an older server cannot crash the screen.
library;

import 'dart:convert';

const int defaultFogRows = 8;
const int defaultFogCols = 12;

String _str(dynamic v, [String fallback = '']) => v is String ? v : fallback;

String _jsonStringField(dynamic v, [String fallback = '[]']) {
  if (v is String) return v.trim().isEmpty ? fallback : v;
  if (v is List) return jsonEncode(v);
  return fallback;
}

List<dynamic> _decodeJsonArray(dynamic raw) {
  dynamic value = raw;
  if (value is String) {
    final trimmed = value.trim();
    if (trimmed.isEmpty) return const [];
    try {
      value = jsonDecode(trimmed);
    } catch (_) {
      return const [];
    }
  }
  return value is List ? value : const [];
}

/// One checklist item on a shared campaign quest.
class QuestObjective {
  final String text;
  final bool done;

  const QuestObjective({this.text = '', this.done = false});

  factory QuestObjective.fromJson(Map<String, dynamic> j) => QuestObjective(
    text: _str(j['text']),
    done: j['done'] == true || j['done'] == 1,
  );

  Map<String, dynamic> toJson() => {'text': text, 'done': done};

  @override
  bool operator ==(Object other) =>
      other is QuestObjective && other.text == text && other.done == done;

  @override
  int get hashCode => Object.hash(text, done);
}

/// Parses a stored quest objectives value (JSON string or list) defensively.
List<QuestObjective> parseObjectives(dynamic raw) {
  final out = <QuestObjective>[];
  for (final item in _decodeJsonArray(raw)) {
    if (item is Map) {
      out.add(QuestObjective.fromJson(Map<String, dynamic>.from(item)));
    } else if (item is String) {
      out.add(QuestObjective(text: item));
    }
  }
  return out;
}

/// Parses a stored integer-id list (JSON string or list) defensively.
List<int> parseIdList(dynamic raw) {
  final out = <int>[];
  for (final item in _decodeJsonArray(raw)) {
    final n = item is num ? item.toInt() : int.tryParse('${item ?? ''}');
    if (n != null) out.add(n);
  }
  return out;
}

String encodeObjectives(List<QuestObjective> items) =>
    jsonEncode(items.map((e) => e.toJson()).toList());

String encodeIdList(Iterable<int> ids) => jsonEncode(ids.toList());

/// Parses a fog-of-war grid stored as a JSON string or nested list.
List<List<int>> parseFogGrid(dynamic raw) {
  final value = _decodeJsonArray(raw);
  if (value.isEmpty) return const [];
  return value
      .map((row) {
        if (row is! List) return const <int>[];
        return row.map((cell) {
          final n = cell is num
              ? cell.toInt()
              : cell is bool
              ? (cell ? 1 : 0)
              : int.tryParse('${cell ?? ''}');
          return n == 1 ? 1 : 0;
        }).toList();
      })
      .where((row) => row.isNotEmpty)
      .toList();
}

/// Normalizes a fog grid into a fixed [rows] × [cols] 0/1 grid.
List<List<int>> normalizeFogGrid(
  dynamic raw, {
  int rows = defaultFogRows,
  int cols = defaultFogCols,
}) {
  final parsed = parseFogGrid(raw);
  final grid = List.generate(rows, (_) => List<int>.filled(cols, 0));
  for (var r = 0; r < rows && r < parsed.length; r++) {
    final row = parsed[r];
    for (var c = 0; c < cols && c < row.length; c++) {
      grid[r][c] = row[c] == 1 ? 1 : 0;
    }
  }
  return grid;
}

int _int(dynamic v, [int fallback = 0]) {
  if (v is num) return v.toInt();
  if (v is String) return int.tryParse(v) ?? fallback;
  return fallback;
}

int? _intOrNull(dynamic v) {
  if (v is num) return v.toInt();
  if (v is String) return int.tryParse(v);
  return null;
}

double? _doubleOrNull(dynamic v) {
  if (v is num) return v.toDouble();
  if (v is String) return double.tryParse(v);
  return null;
}

String? _strOrNull(dynamic v) => v is String ? v : null;

List<T> _parseList<T>(dynamic raw, T Function(Map<String, dynamic>) parse) {
  if (raw is! List) return <T>[];
  return raw
      .whereType<Map>()
      .map((e) => parse(Map<String, dynamic>.from(e)))
      .toList();
}

class CampaignHubCampaign {
  final int id;
  final String name;
  final String partyName;
  final String description;
  final String myRole;

  const CampaignHubCampaign({
    this.id = 0,
    this.name = '',
    this.partyName = '',
    this.description = '',
    this.myRole = 'player',
  });

  factory CampaignHubCampaign.fromJson(Map<String, dynamic> j) =>
      CampaignHubCampaign(
        id: _int(j['id']),
        name: _str(j['name']),
        partyName: _str(j['party_name'], _str(j['partyName'])),
        description: _str(j['description']),
        myRole: _str(j['my_role'], _str(j['myRole'], 'player')),
      );

  Map<String, dynamic> toJson() => {
    'id': id,
    'name': name,
    'party_name': partyName,
    'description': description,
    'my_role': myRole,
  };

  @override
  bool operator ==(Object other) =>
      other is CampaignHubCampaign &&
      other.id == id &&
      other.name == name &&
      other.partyName == partyName &&
      other.description == description &&
      other.myRole == myRole;

  @override
  int get hashCode => Object.hash(id, name, partyName, description, myRole);
}

class CampaignHubStats {
  final int members;
  final int characters;
  final int openQuests;
  final int visitedLocations;
  final int openNotes;

  const CampaignHubStats({
    this.members = 0,
    this.characters = 0,
    this.openQuests = 0,
    this.visitedLocations = 0,
    this.openNotes = 0,
  });

  factory CampaignHubStats.fromJson(Map<String, dynamic> j) => CampaignHubStats(
    members: _int(j['members']),
    characters: _int(j['characters']),
    openQuests: _int(j['open_quests'], _int(j['openQuests'])),
    visitedLocations: _int(j['visited_locations'], _int(j['visitedLocations'])),
    openNotes: _int(j['open_notes'], _int(j['openNotes'])),
  );

  Map<String, dynamic> toJson() => {
    'members': members,
    'characters': characters,
    'open_quests': openQuests,
    'visited_locations': visitedLocations,
    'open_notes': openNotes,
  };

  @override
  bool operator ==(Object other) =>
      other is CampaignHubStats &&
      other.members == members &&
      other.characters == characters &&
      other.openQuests == openQuests &&
      other.visitedLocations == visitedLocations &&
      other.openNotes == openNotes;

  @override
  int get hashCode =>
      Object.hash(members, characters, openQuests, visitedLocations, openNotes);
}

class CampaignHistoryItem {
  final String type;
  final int id;
  final String title;
  final String detail;
  final String date;

  const CampaignHistoryItem({
    this.type = '',
    this.id = 0,
    this.title = '',
    this.detail = '',
    this.date = '',
  });

  factory CampaignHistoryItem.fromJson(Map<String, dynamic> j) =>
      CampaignHistoryItem(
        type: _str(j['type']),
        id: _int(j['id']),
        title: _str(j['title']),
        detail: _str(j['detail']),
        date: _str(j['date']),
      );

  Map<String, dynamic> toJson() => {
    'type': type,
    'id': id,
    'title': title,
    'detail': detail,
    'date': date,
  };

  @override
  bool operator ==(Object other) =>
      other is CampaignHistoryItem &&
      other.type == type &&
      other.id == id &&
      other.title == title &&
      other.detail == detail &&
      other.date == date;

  @override
  int get hashCode => Object.hash(type, id, title, detail, date);
}

class CampaignLocation {
  final int id;
  final int campaignId;
  final int locationId;
  final String relationship;
  final String notes;
  final String? visitedAt;
  final String createdAt;
  final String updatedAt;
  final String locationName;
  final String locationType;
  final double? latitude;
  final double? longitude;
  final String description;

  const CampaignLocation({
    this.id = 0,
    this.campaignId = 0,
    this.locationId = 0,
    this.relationship = 'visited',
    this.notes = '',
    this.visitedAt,
    this.createdAt = '',
    this.updatedAt = '',
    this.locationName = '',
    this.locationType = '',
    this.latitude,
    this.longitude,
    this.description = '',
  });

  factory CampaignLocation.fromJson(Map<String, dynamic> j) => CampaignLocation(
    id: _int(j['id']),
    campaignId: _int(j['campaign_id'], _int(j['campaignId'])),
    locationId: _int(j['location_id'], _int(j['locationId'])),
    relationship: _str(j['relationship'], 'visited'),
    notes: _str(j['notes']),
    visitedAt: _strOrNull(j['visited_at']) ?? _strOrNull(j['visitedAt']),
    createdAt: _str(j['created_at'], _str(j['createdAt'])),
    updatedAt: _str(j['updated_at'], _str(j['updatedAt'])),
    locationName: _str(j['location_name'], _str(j['locationName'])),
    locationType: _str(j['location_type'], _str(j['locationType'])),
    latitude: _doubleOrNull(j['latitude']),
    longitude: _doubleOrNull(j['longitude']),
    description: _str(j['description']),
  );

  Map<String, dynamic> toJson() => {
    'id': id,
    'campaign_id': campaignId,
    'location_id': locationId,
    'relationship': relationship,
    'notes': notes,
    'visited_at': visitedAt,
    'created_at': createdAt,
    'updated_at': updatedAt,
    'location_name': locationName,
    'location_type': locationType,
    'latitude': latitude,
    'longitude': longitude,
    'description': description,
  };

  @override
  bool operator ==(Object other) =>
      other is CampaignLocation &&
      other.id == id &&
      other.campaignId == campaignId &&
      other.locationId == locationId &&
      other.relationship == relationship &&
      other.notes == notes &&
      other.visitedAt == visitedAt &&
      other.createdAt == createdAt &&
      other.updatedAt == updatedAt &&
      other.locationName == locationName &&
      other.locationType == locationType &&
      other.latitude == latitude &&
      other.longitude == longitude &&
      other.description == description;

  @override
  int get hashCode => Object.hashAll([
    id,
    campaignId,
    locationId,
    relationship,
    notes,
    visitedAt,
    createdAt,
    updatedAt,
    locationName,
    locationType,
    latitude,
    longitude,
    description,
  ]);
}

class CampaignNpc {
  final int id;
  final int campaignId;
  final int npcId;
  final String role;
  final String notes;
  final String createdAt;
  final String npcName;
  final String npcRace;
  final String npcRaceColor;
  final String npcClass;

  const CampaignNpc({
    this.id = 0,
    this.campaignId = 0,
    this.npcId = 0,
    this.role = '',
    this.notes = '',
    this.createdAt = '',
    this.npcName = '',
    this.npcRace = '',
    this.npcRaceColor = '',
    this.npcClass = '',
  });

  factory CampaignNpc.fromJson(Map<String, dynamic> j) => CampaignNpc(
    id: _int(j['id']),
    campaignId: _int(j['campaign_id'], _int(j['campaignId'])),
    npcId: _int(j['npc_id'], _int(j['npcId'])),
    role: _str(j['role']),
    notes: _str(j['notes']),
    createdAt: _str(j['created_at'], _str(j['createdAt'])),
    npcName: _str(j['npc_name'], _str(j['npcName'])),
    npcRace: _str(j['npc_race'], _str(j['npcRace'])),
    npcRaceColor: _str(j['npc_race_color'], _str(j['npcRaceColor'])),
    npcClass: _str(j['npc_class'], _str(j['npcClass'])),
  );

  Map<String, dynamic> toJson() => {
    'id': id,
    'campaign_id': campaignId,
    'npc_id': npcId,
    'role': role,
    'notes': notes,
    'created_at': createdAt,
    'npc_name': npcName,
    'npc_race': npcRace,
    'npc_race_color': npcRaceColor,
    'npc_class': npcClass,
  };

  String get displayName => npcName.isNotEmpty ? npcName : 'NPC #$npcId';

  @override
  bool operator ==(Object other) =>
      other is CampaignNpc &&
      other.id == id &&
      other.campaignId == campaignId &&
      other.npcId == npcId &&
      other.role == role &&
      other.notes == notes &&
      other.createdAt == createdAt &&
      other.npcName == npcName &&
      other.npcRace == npcRace &&
      other.npcRaceColor == npcRaceColor &&
      other.npcClass == npcClass;

  @override
  int get hashCode => Object.hash(
    id,
    campaignId,
    npcId,
    role,
    notes,
    createdAt,
    npcName,
    npcRace,
    npcRaceColor,
    npcClass,
  );
}

class CampaignQuest {
  final int id;
  final int campaignId;
  final String name;
  final String description;
  final String status;
  final String notes;
  final String objectives;
  final String rewards;
  final String dueDate;
  final String linkedNpcIds;
  final String linkedLocationIds;
  final String createdAt;
  final String updatedAt;

  const CampaignQuest({
    this.id = 0,
    this.campaignId = 0,
    this.name = '',
    this.description = '',
    this.status = 'open',
    this.notes = '',
    this.objectives = '[]',
    this.rewards = '',
    this.dueDate = '',
    this.linkedNpcIds = '[]',
    this.linkedLocationIds = '[]',
    this.createdAt = '',
    this.updatedAt = '',
  });

  factory CampaignQuest.fromJson(Map<String, dynamic> j) => CampaignQuest(
    id: _int(j['id']),
    campaignId: _int(j['campaign_id'], _int(j['campaignId'])),
    name: _str(j['name']),
    description: _str(j['description']),
    status: _str(j['status'], 'open'),
    notes: _str(j['notes']),
    objectives: _jsonStringField(j['objectives']),
    rewards: _str(j['rewards']),
    dueDate: _str(j['due_date'], _str(j['dueDate'])),
    linkedNpcIds: _jsonStringField(j['linked_npc_ids'] ?? j['linkedNpcIds']),
    linkedLocationIds: _jsonStringField(
      j['linked_location_ids'] ?? j['linkedLocationIds'],
    ),
    createdAt: _str(j['created_at'], _str(j['createdAt'])),
    updatedAt: _str(j['updated_at'], _str(j['updatedAt'])),
  );

  List<QuestObjective> get objectiveItems => parseObjectives(objectives);
  List<int> get linkedNpcIdList => parseIdList(linkedNpcIds);
  List<int> get linkedLocationIdList => parseIdList(linkedLocationIds);

  int get objectivesDone =>
      objectiveItems.where((o) => o.done && o.text.trim().isNotEmpty).length;

  int get objectivesTotal =>
      objectiveItems.where((o) => o.text.trim().isNotEmpty).length;

  Map<String, dynamic> toJson() => {
    'id': id,
    'campaign_id': campaignId,
    'name': name,
    'description': description,
    'status': status,
    'notes': notes,
    'objectives': objectives,
    'rewards': rewards,
    'due_date': dueDate,
    'linked_npc_ids': linkedNpcIds,
    'linked_location_ids': linkedLocationIds,
    'created_at': createdAt,
    'updated_at': updatedAt,
  };

  @override
  bool operator ==(Object other) =>
      other is CampaignQuest &&
      other.id == id &&
      other.campaignId == campaignId &&
      other.name == name &&
      other.description == description &&
      other.status == status &&
      other.notes == notes &&
      other.objectives == objectives &&
      other.rewards == rewards &&
      other.dueDate == dueDate &&
      other.linkedNpcIds == linkedNpcIds &&
      other.linkedLocationIds == linkedLocationIds &&
      other.createdAt == createdAt &&
      other.updatedAt == updatedAt;

  @override
  int get hashCode => Object.hash(
    id,
    campaignId,
    name,
    description,
    status,
    notes,
    objectives,
    rewards,
    dueDate,
    linkedNpcIds,
    linkedLocationIds,
    createdAt,
    updatedAt,
  );
}

class CampaignNote {
  final int id;
  final int campaignId;
  final String title;
  final String content;
  final String visibility;
  final String status;
  final String linkedType;
  final int? linkedId;
  final int createdBy;
  final String createdAt;
  final String updatedAt;

  const CampaignNote({
    this.id = 0,
    this.campaignId = 0,
    this.title = '',
    this.content = '',
    this.visibility = 'party',
    this.status = 'open',
    this.linkedType = '',
    this.linkedId,
    this.createdBy = 0,
    this.createdAt = '',
    this.updatedAt = '',
  });

  factory CampaignNote.fromJson(Map<String, dynamic> j) => CampaignNote(
    id: _int(j['id']),
    campaignId: _int(j['campaign_id'], _int(j['campaignId'])),
    title: _str(j['title']),
    content: _str(j['content']),
    visibility: _str(j['visibility'], 'party'),
    status: _str(j['status'], 'open'),
    linkedType: _str(j['linked_type'], _str(j['linkedType'])),
    linkedId: _intOrNull(j['linked_id']) ?? _intOrNull(j['linkedId']),
    createdBy: _int(j['created_by'], _int(j['createdBy'])),
    createdAt: _str(j['created_at'], _str(j['createdAt'])),
    updatedAt: _str(j['updated_at'], _str(j['updatedAt'])),
  );

  Map<String, dynamic> toJson() => {
    'id': id,
    'campaign_id': campaignId,
    'title': title,
    'content': content,
    'visibility': visibility,
    'status': status,
    'linked_type': linkedType,
    'linked_id': linkedId,
    'created_by': createdBy,
    'created_at': createdAt,
    'updated_at': updatedAt,
  };

  @override
  bool operator ==(Object other) =>
      other is CampaignNote &&
      other.id == id &&
      other.campaignId == campaignId &&
      other.title == title &&
      other.content == content &&
      other.visibility == visibility &&
      other.status == status &&
      other.linkedType == linkedType &&
      other.linkedId == linkedId &&
      other.createdBy == createdBy &&
      other.createdAt == createdAt &&
      other.updatedAt == updatedAt;

  @override
  int get hashCode => Object.hash(
    id,
    campaignId,
    title,
    content,
    visibility,
    status,
    linkedType,
    linkedId,
    createdBy,
    createdAt,
    updatedAt,
  );
}

class CampaignTodo {
  final int id;
  final int campaignId;
  final String title;
  final String notes;
  final bool isDone;
  final String dueDate;
  final int sortOrder;
  final String createdAt;
  final String updatedAt;

  const CampaignTodo({
    this.id = 0,
    this.campaignId = 0,
    this.title = '',
    this.notes = '',
    this.isDone = false,
    this.dueDate = '',
    this.sortOrder = 0,
    this.createdAt = '',
    this.updatedAt = '',
  });

  factory CampaignTodo.fromJson(Map<String, dynamic> j) => CampaignTodo(
    id: _int(j['id']),
    campaignId: _int(j['campaign_id'], _int(j['campaignId'])),
    title: _str(j['title']),
    notes: _str(j['notes']),
    isDone:
        j['is_done'] == true ||
        j['is_done'] == 1 ||
        j['is_done'] == '1' ||
        j['isDone'] == true,
    dueDate: _str(j['due_date'], _str(j['dueDate'])),
    sortOrder: _int(j['sort_order'], _int(j['sortOrder'])),
    createdAt: _str(j['created_at'], _str(j['createdAt'])),
    updatedAt: _str(j['updated_at'], _str(j['updatedAt'])),
  );

  Map<String, dynamic> toJson() => {
    'id': id,
    'campaign_id': campaignId,
    'title': title,
    'notes': notes,
    'is_done': isDone,
    'due_date': dueDate,
    'sort_order': sortOrder,
    'created_at': createdAt,
    'updated_at': updatedAt,
  };

  @override
  bool operator ==(Object other) =>
      other is CampaignTodo &&
      other.id == id &&
      other.campaignId == campaignId &&
      other.title == title &&
      other.notes == notes &&
      other.isDone == isDone &&
      other.dueDate == dueDate &&
      other.sortOrder == sortOrder &&
      other.createdAt == createdAt &&
      other.updatedAt == updatedAt;

  @override
  int get hashCode => Object.hash(
    id,
    campaignId,
    title,
    notes,
    isDone,
    dueDate,
    sortOrder,
    createdAt,
    updatedAt,
  );
}

String _tagsString(dynamic v) {
  if (v is String) return v;
  if (v is List) return jsonEncode(v);
  return '';
}

class WikiPage {
  final int id;
  final int campaignId;
  final int userId;
  final int? parentId;
  final String title;
  final String content;
  final String visibility;
  final String tags;
  final int sortOrder;
  final String createdAt;
  final String updatedAt;

  const WikiPage({
    this.id = 0,
    this.campaignId = 0,
    this.userId = 0,
    this.parentId,
    this.title = '',
    this.content = '',
    this.visibility = 'public',
    this.tags = '',
    this.sortOrder = 0,
    this.createdAt = '',
    this.updatedAt = '',
  });

  factory WikiPage.fromJson(Map<String, dynamic> j) => WikiPage(
    id: _int(j['id']),
    campaignId: _int(j['campaign_id'], _int(j['campaignId'])),
    userId: _int(j['user_id'], _int(j['userId'])),
    parentId: _intOrNull(j['parent_id']) ?? _intOrNull(j['parentId']),
    title: _str(j['title']),
    content: _str(j['content']),
    visibility: _str(j['visibility'], 'public'),
    tags: _tagsString(j['tags']),
    sortOrder: _int(j['sort_order'], _int(j['sortOrder'])),
    createdAt: _str(j['created_at'], _str(j['createdAt'])),
    updatedAt: _str(j['updated_at'], _str(j['updatedAt'])),
  );

  Map<String, dynamic> toJson() => {
    'id': id,
    'campaign_id': campaignId,
    'user_id': userId,
    'parent_id': parentId,
    'title': title,
    'content': content,
    'visibility': visibility,
    'tags': tags,
    'sort_order': sortOrder,
    'created_at': createdAt,
    'updated_at': updatedAt,
  };

  bool get isDmOnly => visibility.trim().toLowerCase() == 'dm-only';

  @override
  bool operator ==(Object other) =>
      other is WikiPage &&
      other.id == id &&
      other.campaignId == campaignId &&
      other.userId == userId &&
      other.parentId == parentId &&
      other.title == title &&
      other.content == content &&
      other.visibility == visibility &&
      other.tags == tags &&
      other.sortOrder == sortOrder &&
      other.createdAt == createdAt &&
      other.updatedAt == updatedAt;

  @override
  int get hashCode => Object.hash(
    id,
    campaignId,
    userId,
    parentId,
    title,
    content,
    visibility,
    tags,
    sortOrder,
    createdAt,
    updatedAt,
  );
}

class CampaignMap {
  final int id;
  final int campaignId;
  final String name;
  final String imageUrl;
  final int width;
  final int height;
  final int gridSize;
  final String gridUnits;
  final bool isActive;
  final String fogOfWar;

  const CampaignMap({
    this.id = 0,
    this.campaignId = 0,
    this.name = '',
    this.imageUrl = '',
    this.width = 800,
    this.height = 600,
    this.gridSize = 50,
    this.gridUnits = 'ft',
    this.isActive = false,
    this.fogOfWar = '[]',
  });

  factory CampaignMap.fromJson(Map<String, dynamic> j) => CampaignMap(
    id: _int(j['id']),
    campaignId: _int(j['campaign_id'], _int(j['campaignId'])),
    name: _str(j['name']),
    imageUrl: _str(j['image_url'], _str(j['imageUrl'])),
    width: _int(j['width'], 800),
    height: _int(j['height'], 600),
    gridSize: _int(j['grid_size'], _int(j['gridSize'], 50)),
    gridUnits: _str(j['grid_units'], _str(j['gridUnits'], 'ft')),
    isActive: j['is_active'] == true || j['isActive'] == true,
    fogOfWar: _jsonStringField(j['fog_of_war'] ?? j['fogOfWar']),
  );

  List<List<int>> get fogGrid => parseFogGrid(fogOfWar);

  Map<String, dynamic> toJson() => {
    'id': id,
    'campaign_id': campaignId,
    'name': name,
    'image_url': imageUrl,
    'width': width,
    'height': height,
    'grid_size': gridSize,
    'grid_units': gridUnits,
    'is_active': isActive,
    'fog_of_war': fogOfWar,
  };

  @override
  bool operator ==(Object other) =>
      other is CampaignMap &&
      other.id == id &&
      other.campaignId == campaignId &&
      other.name == name &&
      other.imageUrl == imageUrl &&
      other.width == width &&
      other.height == height &&
      other.gridSize == gridSize &&
      other.gridUnits == gridUnits &&
      other.isActive == isActive &&
      other.fogOfWar == fogOfWar;

  @override
  int get hashCode => Object.hash(
    id,
    campaignId,
    name,
    imageUrl,
    width,
    height,
    gridSize,
    gridUnits,
    isActive,
    fogOfWar,
  );
}

class MapPin {
  final int id;
  final int mapId;
  final String name;
  final String type;
  final double x;
  final double y;
  final String icon;
  final String color;
  final String description;
  final String linkedEntityType;
  final int? linkedEntityId;
  final bool isHidden;
  final int sortOrder;
  final bool snapToGrid;

  const MapPin({
    this.id = 0,
    this.mapId = 0,
    this.name = '',
    this.type = '',
    this.x = 0,
    this.y = 0,
    this.icon = '',
    this.color = '',
    this.description = '',
    this.linkedEntityType = '',
    this.linkedEntityId,
    this.isHidden = false,
    this.sortOrder = 0,
    this.snapToGrid = false,
  });

  factory MapPin.fromJson(Map<String, dynamic> j) => MapPin(
    id: _int(j['id']),
    mapId: _int(j['map_id'], _int(j['mapId'])),
    name: _str(j['name']),
    type: _str(j['type']),
    x: _doubleOrNull(j['x']) ?? 0,
    y: _doubleOrNull(j['y']) ?? 0,
    icon: _str(j['icon']),
    color: _str(j['color']),
    description: _str(j['description']),
    linkedEntityType: _str(
      j['linked_entity_type'],
      _str(j['linkedEntityType']),
    ),
    linkedEntityId:
        _intOrNull(j['linked_entity_id']) ?? _intOrNull(j['linkedEntityId']),
    isHidden: j['is_hidden'] == true || j['isHidden'] == true,
    sortOrder: _int(j['sort_order'], _int(j['sortOrder'])),
    snapToGrid: j['snap_to_grid'] == true || j['snapToGrid'] == true,
  );

  Map<String, dynamic> toJson() => {
    'id': id,
    'map_id': mapId,
    'name': name,
    'type': type,
    'x': x,
    'y': y,
    'icon': icon,
    'color': color,
    'description': description,
    'linked_entity_type': linkedEntityType,
    if (linkedEntityId != null) 'linked_entity_id': linkedEntityId,
    'is_hidden': isHidden,
    'sort_order': sortOrder,
    'snap_to_grid': snapToGrid,
  };

  @override
  bool operator ==(Object other) =>
      other is MapPin &&
      other.id == id &&
      other.mapId == mapId &&
      other.name == name &&
      other.type == type &&
      other.x == x &&
      other.y == y &&
      other.icon == icon &&
      other.color == color &&
      other.description == description &&
      other.linkedEntityType == linkedEntityType &&
      other.linkedEntityId == linkedEntityId &&
      other.isHidden == isHidden &&
      other.sortOrder == sortOrder &&
      other.snapToGrid == snapToGrid;

  @override
  int get hashCode => Object.hashAll([
    id,
    mapId,
    name,
    type,
    x,
    y,
    icon,
    color,
    description,
    linkedEntityType,
    linkedEntityId,
    isHidden,
    sortOrder,
    snapToGrid,
  ]);
}

class ActiveCampaignMap {
  final CampaignMap? map;
  final List<List<int>> fog;
  final List<MapPin> pins;

  const ActiveCampaignMap({
    this.map,
    this.fog = const [],
    this.pins = const [],
  });

  factory ActiveCampaignMap.fromJson(Map<String, dynamic> j) {
    final rawMap = j['map'];
    final rawFog = j['fog'];
    return ActiveCampaignMap(
      map: rawMap is Map
          ? CampaignMap.fromJson(Map<String, dynamic>.from(rawMap))
          : null,
      fog: parseFogGrid(rawFog),
      pins: _parseList(j['pins'], MapPin.fromJson),
    );
  }

  Map<String, dynamic> toJson() => {
    'map': map?.toJson(),
    'fog': fog,
    'pins': pins.map((e) => e.toJson()).toList(),
  };
}

class CampaignHub {
  final CampaignHubCampaign campaign;
  final CampaignLocation? currentLocation;
  final List<CampaignLocation> locations;
  final List<CampaignQuest> sharedQuests;
  final List<CampaignNote> notes;
  final List<CampaignHistoryItem> recentHistory;
  final CampaignHubStats stats;

  const CampaignHub({
    this.campaign = const CampaignHubCampaign(),
    this.currentLocation,
    this.locations = const [],
    this.sharedQuests = const [],
    this.notes = const [],
    this.recentHistory = const [],
    this.stats = const CampaignHubStats(),
  });

  factory CampaignHub.fromJson(Map<String, dynamic> j) {
    final rawCampaign = j['campaign'];
    final rawCurrent = j['current_location'] ?? j['currentLocation'];
    return CampaignHub(
      campaign: CampaignHubCampaign.fromJson(
        rawCampaign is Map ? Map<String, dynamic>.from(rawCampaign) : const {},
      ),
      currentLocation: rawCurrent is Map
          ? CampaignLocation.fromJson(Map<String, dynamic>.from(rawCurrent))
          : null,
      locations: _parseList(j['locations'], CampaignLocation.fromJson),
      sharedQuests: _parseList(
        j['shared_quests'] ?? j['sharedQuests'],
        CampaignQuest.fromJson,
      ),
      notes: _parseList(j['notes'], CampaignNote.fromJson),
      recentHistory: _parseList(
        j['recent_history'] ?? j['recentHistory'],
        CampaignHistoryItem.fromJson,
      ),
      stats: CampaignHubStats.fromJson(
        j['stats'] is Map
            ? Map<String, dynamic>.from(j['stats'] as Map)
            : const {},
      ),
    );
  }

  Map<String, dynamic> toJson() => {
    'campaign': campaign.toJson(),
    'current_location': currentLocation?.toJson(),
    'locations': locations.map((e) => e.toJson()).toList(),
    'shared_quests': sharedQuests.map((e) => e.toJson()).toList(),
    'notes': notes.map((e) => e.toJson()).toList(),
    'recent_history': recentHistory.map((e) => e.toJson()).toList(),
    'stats': stats.toJson(),
  };

  @override
  bool operator ==(Object other) =>
      other is CampaignHub &&
      other.campaign == campaign &&
      other.currentLocation == currentLocation &&
      _listEquals(other.locations, locations) &&
      _listEquals(other.sharedQuests, sharedQuests) &&
      _listEquals(other.notes, notes) &&
      _listEquals(other.recentHistory, recentHistory) &&
      other.stats == stats;

  @override
  int get hashCode => Object.hash(
    campaign,
    currentLocation,
    Object.hashAll(locations),
    Object.hashAll(sharedQuests),
    Object.hashAll(notes),
    Object.hashAll(recentHistory),
    stats,
  );
}

bool _listEquals<T>(List<T> a, List<T> b) {
  if (identical(a, b)) return true;
  if (a.length != b.length) return false;
  for (var i = 0; i < a.length; i++) {
    if (a[i] != b[i]) return false;
  }
  return true;
}
