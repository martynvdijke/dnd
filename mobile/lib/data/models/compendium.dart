class CompendiumSearchResult {
  final String type;
  final int id;
  final String name;
  final String? subtype;
  final String? cr;
  final int? level;
  final String? hitDie;
  final String? primaryAbility;
  const CompendiumSearchResult({
    required this.type,
    required this.id,
    required this.name,
    this.subtype,
    this.cr,
    this.level,
    this.hitDie,
    this.primaryAbility,
  });
  factory CompendiumSearchResult.fromJson(Map<String, dynamic> j) =>
      CompendiumSearchResult(
        type: j['type'] as String? ?? '',
        // The server sends int64 ids (handlers/compendium.go SearchResult.ID);
        // tolerate a numeric string too so a proxy rewrite cannot crash search.
        id: _parseId(j['id']),
        name: j['name'] as String? ?? '',
        subtype: j['subtype'] as String?,
        cr: j['cr'] as String?,
        level: (j['level'] as num?)?.toInt(),
        hitDie: switch (j['hit_die'] ?? j['hitDie']) {
          final num n => '$n',
          final String s => s,
          _ => null,
        },
        primaryAbility:
            j['primary_ability'] as String? ?? j['primaryAbility'] as String?,
      );
  static int _parseId(dynamic raw) {
    if (raw is num) return raw.toInt();
    if (raw is String) return int.tryParse(raw) ?? 0;
    return 0;
  }

  Map<String, dynamic> toJson() => {
    'type': type,
    'id': id,
    'name': name,
    if (subtype != null) 'subtype': subtype,
    if (cr != null) 'cr': cr,
    if (level != null) 'level': level,
    if (hitDie != null) 'hit_die': hitDie,
    if (primaryAbility != null) 'primary_ability': primaryAbility,
  };
  @override
  bool operator ==(Object other) =>
      other is CompendiumSearchResult &&
      other.type == type &&
      other.id == id &&
      other.name == name &&
      other.subtype == subtype &&
      other.cr == cr &&
      other.level == level &&
      other.hitDie == hitDie &&
      other.primaryAbility == primaryAbility;
  @override
  int get hashCode => Object.hashAll([
    type,
    id,
    name,
    subtype,
    cr,
    level,
    hitDie,
    primaryAbility,
  ]);
}

/// A short label/value pair shown in the detail header grid (AC, School,
/// Duration, ability scores, ...).
class CompendiumDetailStat {
  final String label;
  final String value;
  const CompendiumDetailStat({required this.label, required this.value});
  @override
  bool operator ==(Object other) =>
      other is CompendiumDetailStat &&
      other.label == label &&
      other.value == value;
  @override
  int get hashCode => Object.hash(label, value);
}

/// A titled block of long-form detail text.
class CompendiumDetailSection {
  final String title;
  final String body;
  const CompendiumDetailSection({required this.title, required this.body});
  @override
  bool operator ==(Object other) =>
      other is CompendiumDetailSection &&
      other.title == title &&
      other.body == body;
  @override
  int get hashCode => Object.hash(title, body);
}

/// Full detail for one compendium hit, regardless of which server table or
/// dynamic schema it came from.
class CompendiumDetail {
  final String type;
  final int id;
  final String name;
  final String subtitle;
  final String source;
  final List<CompendiumDetailStat> stats;
  final List<CompendiumDetailSection> sections;

  const CompendiumDetail({
    required this.type,
    required this.id,
    required this.name,
    this.subtitle = '',
    this.source = '',
    this.stats = const [],
    this.sections = const [],
  });

  bool get isEmpty => name.isEmpty && stats.isEmpty && sections.isEmpty;
}
