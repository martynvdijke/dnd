/// Models for the campaign hub payload returned by
/// `GET /api/campaigns/:id/hub` and its related quest/location/note endpoints.
///
/// Every model parses defensively: missing fields fall back to empty strings,
/// zero, or empty lists so an older server cannot crash the screen.
library;

String _str(dynamic v, [String fallback = '']) =>
    v is String ? v : fallback;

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
    visitedLocations: _int(
      j['visited_locations'],
      _int(j['visitedLocations']),
    ),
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

class CampaignQuest {
  final int id;
  final int campaignId;
  final String name;
  final String description;
  final String status;
  final String notes;
  final String createdAt;
  final String updatedAt;

  const CampaignQuest({
    this.id = 0,
    this.campaignId = 0,
    this.name = '',
    this.description = '',
    this.status = 'open',
    this.notes = '',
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
    createdAt: _str(j['created_at'], _str(j['createdAt'])),
    updatedAt: _str(j['updated_at'], _str(j['updatedAt'])),
  );

  Map<String, dynamic> toJson() => {
    'id': id,
    'campaign_id': campaignId,
    'name': name,
    'description': description,
    'status': status,
    'notes': notes,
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
