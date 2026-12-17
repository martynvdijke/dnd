class Campaign {
  final int id;
  final int userId;
  final String name;
  final String partyName;
  final String description;
  final String dmNotes;
  final String createdAt;
  final String myRole;
  final int memberCount;
  final int characterCount;
  final int activeQuestCount;
  final String? lastActivityAt;
  final String? currentLocation;

  const Campaign({
    required this.id,
    required this.userId,
    required this.name,
    required this.partyName,
    required this.description,
    required this.dmNotes,
    required this.createdAt,
    this.myRole = 'dm',
    this.memberCount = 0,
    this.characterCount = 0,
    this.activeQuestCount = 0,
    this.lastActivityAt,
    this.currentLocation,
  });

  factory Campaign.fromJson(Map<String, dynamic> j) => Campaign(
    id: (j['id'] as num).toInt(),
    userId:
        (j['user_id'] as num?)?.toInt() ?? (j['userId'] as num?)?.toInt() ?? 0,
    name: j['name'] as String? ?? '',
    partyName: j['party_name'] as String? ?? j['partyName'] as String? ?? '',
    description: j['description'] as String? ?? '',
    dmNotes: j['dm_notes'] as String? ?? j['dmNotes'] as String? ?? '',
    createdAt: j['created_at'] as String? ?? j['createdAt'] as String? ?? '',
    myRole: j['my_role'] as String? ?? j['myRole'] as String? ?? 'dm',
    memberCount:
        (j['member_count'] as num?)?.toInt() ??
        (j['memberCount'] as num?)?.toInt() ??
        0,
    characterCount:
        (j['character_count'] as num?)?.toInt() ??
        (j['characterCount'] as num?)?.toInt() ??
        0,
    activeQuestCount:
        (j['active_quest_count'] as num?)?.toInt() ??
        (j['activeQuestCount'] as num?)?.toInt() ??
        0,
    lastActivityAt:
        j['last_activity_at'] as String? ?? j['lastActivityAt'] as String?,
    currentLocation:
        j['current_location'] as String? ?? j['currentLocation'] as String?,
  );

  Map<String, dynamic> toJson() => {
    'id': id,
    'user_id': userId,
    'name': name,
    'party_name': partyName,
    'description': description,
    'dm_notes': dmNotes,
    'created_at': createdAt,
    'my_role': myRole,
    'member_count': memberCount,
    'character_count': characterCount,
    'active_quest_count': activeQuestCount,
    'last_activity_at': lastActivityAt,
    'current_location': currentLocation,
  };

  Campaign copyWith({
    int? id,
    int? userId,
    String? name,
    String? partyName,
    String? description,
    String? dmNotes,
    String? createdAt,
    String? myRole,
    int? memberCount,
    int? characterCount,
    int? activeQuestCount,
    String? lastActivityAt,
    String? currentLocation,
  }) => Campaign(
    id: id ?? this.id,
    userId: userId ?? this.userId,
    name: name ?? this.name,
    partyName: partyName ?? this.partyName,
    description: description ?? this.description,
    dmNotes: dmNotes ?? this.dmNotes,
    createdAt: createdAt ?? this.createdAt,
    myRole: myRole ?? this.myRole,
    memberCount: memberCount ?? this.memberCount,
    characterCount: characterCount ?? this.characterCount,
    activeQuestCount: activeQuestCount ?? this.activeQuestCount,
    lastActivityAt: lastActivityAt ?? this.lastActivityAt,
    currentLocation: currentLocation ?? this.currentLocation,
  );

  @override
  bool operator ==(Object other) =>
      other is Campaign &&
      other.id == id &&
      other.userId == userId &&
      other.name == name &&
      other.partyName == partyName &&
      other.description == description &&
      other.dmNotes == dmNotes &&
      other.createdAt == createdAt &&
      other.myRole == myRole &&
      other.memberCount == memberCount &&
      other.characterCount == characterCount &&
      other.activeQuestCount == activeQuestCount &&
      other.lastActivityAt == lastActivityAt &&
      other.currentLocation == currentLocation;

  @override
  int get hashCode => Object.hashAll([
    id,
    userId,
    name,
    partyName,
    description,
    dmNotes,
    createdAt,
    myRole,
    memberCount,
    characterCount,
    activeQuestCount,
    lastActivityAt,
    currentLocation,
  ]);
}
