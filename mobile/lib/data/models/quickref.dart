/// One entry in a rules quick-reference section (`GET /api/quickref`).
class QuickRefEntry {
  final String name;
  final String description;

  /// Book/page citation such as `PHB p.290`, when the server supplies one.
  final String source;

  const QuickRefEntry({
    required this.name,
    required this.description,
    this.source = '',
  });

  factory QuickRefEntry.fromJson(Map<String, dynamic> json) => QuickRefEntry(
    name: (json['name'] ?? '').toString().trim(),
    description: (json['description'] ?? json['desc'] ?? '').toString(),
    source: (json['source'] ?? '').toString().trim(),
  );

  Map<String, dynamic> toJson() => {
    'name': name,
    'description': description,
    if (source.isNotEmpty) 'source': source,
  };

  @override
  bool operator ==(Object other) =>
      other is QuickRefEntry &&
      other.name == name &&
      other.description == description &&
      other.source == source;

  @override
  int get hashCode => Object.hash(name, description, source);
}

/// A titled group of quick-reference entries.
class QuickRefSection {
  final String title;
  final String icon;
  final List<QuickRefEntry> entries;

  const QuickRefSection({
    required this.title,
    required this.icon,
    required this.entries,
  });

  factory QuickRefSection.fromJson(Map<String, dynamic> json) {
    final rawEntries = json['entries'];
    final entries = rawEntries is List
        ? rawEntries
              .whereType<Map>()
              .map((e) => QuickRefEntry.fromJson(Map<String, dynamic>.from(e)))
              .where((e) => e.name.isNotEmpty)
              .toList(growable: false)
        : const <QuickRefEntry>[];
    return QuickRefSection(
      title: (json['title'] ?? '').toString().trim(),
      icon: (json['icon'] ?? '').toString().trim(),
      entries: entries,
    );
  }

  Map<String, dynamic> toJson() => {
    'title': title,
    'icon': icon,
    'entries': entries.map((e) => e.toJson()).toList(),
  };

  @override
  bool operator ==(Object other) =>
      other is QuickRefSection &&
      other.title == title &&
      other.icon == icon &&
      _quickRefListEquals(other.entries, entries);

  @override
  int get hashCode => Object.hash(title, icon, Object.hashAll(entries));
}

/// Local list equality helper so the model stays free of Flutter imports.
bool _quickRefListEquals<T>(List<T> a, List<T> b) {
  if (identical(a, b)) return true;
  if (a.length != b.length) return false;
  for (var i = 0; i < a.length; i++) {
    if (a[i] != b[i]) return false;
  }
  return true;
}
