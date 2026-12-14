import 'dart:convert';

import '../../core/api_client.dart';
import '../models/compendium.dart';

/// Typed access to the compendium read endpoints.
///
/// Search and detail both go through here so screens never touch raw Dio
/// responses or dynamic casts. Legacy tables (spells, monsters, races, ...)
/// have list endpoints rather than per-id detail routes; [detail] fetches the
/// matching list and selects the hit's id, and falls back to dynamic schema
/// entries when the server's search result came from the generic compendium.
class CompendiumApi {
  CompendiumApi(this.client);

  final ApiClient client;

  Future<List<CompendiumSearchResult>> search({
    required String q,
    String? type,
  }) async {
    final r = await client.get(
      '/api/compendium/search',
      queryParameters: {'q': q, 'type': ?type},
    );
    final data = r.data;
    final List<dynamic> raw;
    if (data is List) {
      raw = data;
    } else if (data is Map && data['results'] is List) {
      raw = data['results'] as List;
    } else {
      raw = const [];
    }
    return raw
        .whereType<Map>()
        .map(
          (e) => CompendiumSearchResult.fromJson(Map<String, dynamic>.from(e)),
        )
        .toList(growable: false);
  }

  /// Loads the full detail for [result].
  Future<CompendiumDetail> detail(CompendiumSearchResult result) async {
    switch (result.type) {
      case 'spell':
        return _legacyOrGeneric(result, _fetchSpellDetail);
      case 'equipment':
        return _legacyOrGeneric(result, _fetchEquipmentDetail);
      case 'monster':
        return _legacyOrGeneric(result, _fetchMonsterDetail);
      case 'race':
        return _legacyOrGeneric(result, _fetchRaceDetail);
      case 'class':
        return _legacyOrGeneric(result, _fetchClassDetail);
      case 'feat':
        return _legacyOrGeneric(result, _fetchFeatDetail);
      case 'background':
        return _legacyOrGeneric(result, _fetchBackgroundDetail);
      default:
        return _fetchGenericDetail(result);
    }
  }

  Future<CompendiumDetail> _legacyOrGeneric(
    CompendiumSearchResult result,
    Future<CompendiumDetail> Function(CompendiumSearchResult) legacy,
  ) async {
    try {
      return await legacy(result);
    } on ApiException catch (e) {
      // The generic schema compendium can reuse a legacy type name (for
      // example a homebrew "monster" schema), so a miss in the legacy table
      // falls through to the dynamic entries instead of dead-ending.
      if (e.statusCode != 404) rethrow;
      return _fetchGenericDetail(result);
    }
  }

  Future<Map<String, dynamic>> _findInList(
    String path,
    CompendiumSearchResult result, {
    Map<String, dynamic>? query,
  }) async {
    final r = await client.get(path, queryParameters: query);
    final items = _mapList(r.data);
    for (final item in items) {
      if (_asInt(item['id']) == result.id) {
        // Guard against an id collision between an unrelated legacy row and a
        // generic entry of a different type.
        final name = (item['name'] ?? '').toString();
        if (name.isEmpty || name.toLowerCase() == result.name.toLowerCase()) {
          return item;
        }
      }
    }
    throw ApiException(404, 'That compendium entry could not be found.');
  }

  Future<CompendiumDetail> _fetchSpellDetail(
    CompendiumSearchResult result,
  ) async {
    final j = await _findInList(
      '/api/compendium/spells',
      result,
      query: {'q': result.name},
    );
    final level = _asInt(j['level']);
    final school = _text(j['school']);
    final stats = <CompendiumDetailStat>[
      CompendiumDetailStat(
        label: 'Level',
        value: level <= 0 ? 'Cantrip' : '$level',
      ),
      if (school.isNotEmpty)
        CompendiumDetailStat(label: 'School', value: school),
      if (_text(j['casting_time']).isNotEmpty)
        CompendiumDetailStat(
          label: 'Casting Time',
          value: _text(j['casting_time']),
        ),
      if (_text(j['range']).isNotEmpty)
        CompendiumDetailStat(label: 'Range', value: _text(j['range'])),
      if (_text(j['components']).isNotEmpty)
        CompendiumDetailStat(
          label: 'Components',
          value: _text(j['components']),
        ),
      if (_text(j['duration']).isNotEmpty)
        CompendiumDetailStat(label: 'Duration', value: _text(j['duration'])),
      if (_formatList(j['classes']).isNotEmpty)
        CompendiumDetailStat(
          label: 'Classes',
          value: _formatList(j['classes']),
        ),
    ];
    final sections = <CompendiumDetailSection>[
      if (_text(j['description']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Description',
          body: _text(j['description']),
        ),
      if (_text(j['higher_levels']).isNotEmpty)
        CompendiumDetailSection(
          title: 'At Higher Levels',
          body: _text(j['higher_levels']),
        ),
    ];
    return CompendiumDetail(
      type: result.type,
      id: result.id,
      name: _text(j['name'], fallback: result.name),
      subtitle: [
        level <= 0 ? 'Cantrip' : 'Level $level',
        school,
      ].where((s) => s.isNotEmpty).join(' · '),
      source: _sourceLine(j),
      stats: stats,
      sections: sections,
    );
  }

  Future<CompendiumDetail> _fetchEquipmentDetail(
    CompendiumSearchResult result,
  ) async {
    final j = await _findInList(
      '/api/compendium/equipment',
      result,
      query: {'q': result.name},
    );
    final category = _text(j['category']);
    final cost = _text(j['cost']);
    final weight = _number(j['weight']);
    final rarity = _text(j['item_rarity']);
    final itemType = _text(j['item_type']);
    final stats = <CompendiumDetailStat>[
      if (category.isNotEmpty)
        CompendiumDetailStat(label: 'Category', value: _titleCase(category)),
      if (cost.isNotEmpty) CompendiumDetailStat(label: 'Cost', value: cost),
      if (weight != null && weight > 0)
        CompendiumDetailStat(
          label: 'Weight',
          value: '${_trimNumber(weight)} lb',
        ),
      if (rarity.isNotEmpty)
        CompendiumDetailStat(label: 'Rarity', value: _titleCase(rarity)),
      if (itemType.isNotEmpty)
        CompendiumDetailStat(label: 'Type', value: _titleCase(itemType)),
    ];
    final sections = <CompendiumDetailSection>[
      if (_text(j['description']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Description',
          body: _formatRichText(j['description']),
        ),
    ];
    return CompendiumDetail(
      type: result.type,
      id: result.id,
      name: _text(j['name'], fallback: result.name),
      subtitle: category.isNotEmpty
          ? _titleCase(category)
          : (result.subtype ?? 'Equipment'),
      source: _sourceLine(j),
      stats: stats,
      sections: sections,
    );
  }

  Future<CompendiumDetail> _fetchMonsterDetail(
    CompendiumSearchResult result,
  ) async {
    final j = await _findInList(
      '/api/compendium/monsters',
      result,
      query: {'q': result.name},
    );
    final size = _text(j['size']);
    final type = _text(j['type']);
    final alignment = _text(j['alignment']);
    final stats = <CompendiumDetailStat>[
      if (_text(j['ac']).isNotEmpty)
        CompendiumDetailStat(label: 'AC', value: _text(j['ac'])),
      if (_text(j['hp']).isNotEmpty)
        CompendiumDetailStat(label: 'HP', value: _text(j['hp'])),
      if (_text(j['cr']).isNotEmpty)
        CompendiumDetailStat(label: 'CR', value: _text(j['cr'])),
      if (size.isNotEmpty)
        CompendiumDetailStat(label: 'Size', value: _titleCase(size)),
      if (type.isNotEmpty)
        CompendiumDetailStat(label: 'Type', value: _titleCase(type)),
      if (alignment.isNotEmpty)
        CompendiumDetailStat(label: 'Alignment', value: alignment),
      for (final entry in const [
        ('STR', 'str'),
        ('DEX', 'dex'),
        ('CON', 'con'),
        ('INT', 'int'),
        ('WIS', 'wis'),
        ('CHA', 'cha'),
      ])
        if (_asInt(j[entry.$2]) != 0)
          CompendiumDetailStat(
            label: entry.$1,
            value:
                '${_asInt(j[entry.$2])} (${_signed(_abilityModifier(_asInt(j[entry.$2])))})',
          ),
    ];
    final defenseLines = <String>[
      _labelled('Saves', j['saves']),
      _labelled('Skills', j['skills']),
      _labelled('Damage Vulnerabilities', j['damage_vulnerabilities']),
      _labelled('Damage Resistances', j['damage_resistances']),
      _labelled('Damage Immunities', j['damage_immunities']),
      _labelled('Condition Immunities', j['condition_immunities']),
      _labelled('Senses', j['senses']),
      _labelled('Languages', j['languages']),
    ].where((s) => s.isNotEmpty).toList();
    final sections = <CompendiumDetailSection>[
      if (defenseLines.isNotEmpty)
        CompendiumDetailSection(
          title: 'Traits & Defenses',
          body: defenseLines.join('\n'),
        ),
      if (_formatRichText(j['special_abilities']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Special Abilities',
          body: _formatRichText(j['special_abilities']),
        ),
      if (_formatRichText(j['actions']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Actions',
          body: _formatRichText(j['actions']),
        ),
      if (_formatRichText(j['legendary_actions']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Legendary Actions',
          body: _formatRichText(j['legendary_actions']),
        ),
      if (_formatRichText(j['description']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Description',
          body: _formatRichText(j['description']),
        ),
    ];
    return CompendiumDetail(
      type: result.type,
      id: result.id,
      name: _text(j['name'], fallback: result.name),
      subtitle: [size, type].where((s) => s.isNotEmpty).join(' '),
      source: _sourceLine(j),
      stats: stats,
      sections: sections,
    );
  }

  Future<CompendiumDetail> _fetchRaceDetail(
    CompendiumSearchResult result,
  ) async {
    final j = await _findInList('/api/compendium/races', result);
    final speed = _asInt(j['speed']);
    final stats = <CompendiumDetailStat>[
      if (speed > 0) CompendiumDetailStat(label: 'Speed', value: '$speed ft'),
      if (_text(j['size']).isNotEmpty)
        CompendiumDetailStat(
          label: 'Size',
          value: _titleCase(_text(j['size'])),
        ),
      if (_formatList(j['ability_bonuses']).isNotEmpty)
        CompendiumDetailStat(
          label: 'Ability Bonuses',
          value: _formatList(j['ability_bonuses']),
        ),
      if (_formatList(j['languages']).isNotEmpty)
        CompendiumDetailStat(
          label: 'Languages',
          value: _formatList(j['languages']),
        ),
    ];
    final sections = <CompendiumDetailSection>[
      if (_text(j['description']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Description',
          body: _formatRichText(j['description']),
        ),
      if (_formatRichText(j['traits']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Traits',
          body: _formatRichText(j['traits']),
        ),
    ];
    return CompendiumDetail(
      type: result.type,
      id: result.id,
      name: _text(j['name'], fallback: result.name),
      subtitle: result.subtype ?? 'Race',
      source: _sourceLine(j),
      stats: stats,
      sections: sections,
    );
  }

  Future<CompendiumDetail> _fetchClassDetail(
    CompendiumSearchResult result,
  ) async {
    final j = await _findInList('/api/compendium/classes', result);
    final hitDie = _asInt(j['hit_die']);
    final stats = <CompendiumDetailStat>[
      if (hitDie > 0) CompendiumDetailStat(label: 'Hit Die', value: 'd$hitDie'),
      if (_text(j['primary_ability']).isNotEmpty)
        CompendiumDetailStat(
          label: 'Primary Ability',
          value: _text(j['primary_ability']),
        ),
      if (_formatList(j['saving_throws']).isNotEmpty)
        CompendiumDetailStat(
          label: 'Saving Throws',
          value: _formatList(j['saving_throws']),
        ),
      if (_formatList(j['proficiencies']).isNotEmpty)
        CompendiumDetailStat(
          label: 'Proficiencies',
          value: _formatList(j['proficiencies']),
        ),
      if (_text(j['spellcasting_ability']).isNotEmpty)
        CompendiumDetailStat(
          label: 'Spellcasting',
          value: _text(j['spellcasting_ability']),
        ),
    ];
    final sections = <CompendiumDetailSection>[
      if (_text(j['description']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Description',
          body: _formatRichText(j['description']),
        ),
    ];
    return CompendiumDetail(
      type: result.type,
      id: result.id,
      name: _text(j['name'], fallback: result.name),
      subtitle: result.subtype ?? 'Class',
      source: _sourceLine(j),
      stats: stats,
      sections: sections,
    );
  }

  Future<CompendiumDetail> _fetchFeatDetail(
    CompendiumSearchResult result,
  ) async {
    final j = await _findInList('/api/compendium/feats', result);
    final prereq = _text(j['prerequisites']);
    final stats = <CompendiumDetailStat>[
      if (prereq.isNotEmpty)
        CompendiumDetailStat(label: 'Prerequisites', value: prereq),
    ];
    final sections = <CompendiumDetailSection>[
      if (_text(j['description']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Description',
          body: _formatRichText(j['description']),
        ),
    ];
    return CompendiumDetail(
      type: result.type,
      id: result.id,
      name: _text(j['name'], fallback: result.name),
      subtitle: result.subtype ?? 'Feat',
      source: _sourceLine(j),
      stats: stats,
      sections: sections,
    );
  }

  Future<CompendiumDetail> _fetchBackgroundDetail(
    CompendiumSearchResult result,
  ) async {
    final j = await _findInList('/api/compendium/backgrounds', result);
    final featureName = _text(j['feature_name']);
    final featureDescription = _formatRichText(j['feature_description']);
    final proficiencies = _formatList(j['proficiencies']);
    final stats = <CompendiumDetailStat>[
      if (proficiencies.isNotEmpty)
        CompendiumDetailStat(label: 'Proficiencies', value: proficiencies),
    ];
    final sections = <CompendiumDetailSection>[
      if (_text(j['description']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Description',
          body: _formatRichText(j['description']),
        ),
      if (featureDescription.isNotEmpty)
        CompendiumDetailSection(
          title: featureName.isEmpty ? 'Feature' : featureName,
          body: featureDescription,
        ),
      if (_text(j['data_personality_traits']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Personality Traits',
          body: _formatRichText(j['data_personality_traits']),
        ),
      if (_text(j['data_ideals']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Ideals',
          body: _formatRichText(j['data_ideals']),
        ),
      if (_text(j['data_bonds']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Bonds',
          body: _formatRichText(j['data_bonds']),
        ),
      if (_text(j['data_flaws']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Flaws',
          body: _formatRichText(j['data_flaws']),
        ),
      if (_text(j['data_equipment']).isNotEmpty)
        CompendiumDetailSection(
          title: 'Equipment',
          body: _formatRichText(j['data_equipment']),
        ),
    ];
    return CompendiumDetail(
      type: result.type,
      id: result.id,
      name: _text(j['name'], fallback: result.name),
      subtitle: result.subtype ?? 'Background',
      source: _sourceLine(j),
      stats: stats,
      sections: sections,
    );
  }

  Future<CompendiumDetail> _fetchGenericDetail(
    CompendiumSearchResult result,
  ) async {
    // Find the schema whose type_name the search result carries, then load
    // the entry through the user-facing schema route.
    try {
      final schemas = _mapList(
        (await client.get('/api/compendium/schemas')).data,
      );
      for (final schema in schemas) {
        if (_text(schema['type_name']) != result.type) continue;
        final schemaId = _asInt(schema['id']);
        if (schemaId <= 0) continue;
        try {
          final r = await client.get(
            '/api/compendium/schemas/$schemaId/entries/${result.id}',
          );
          final entry = _fromMap(r.data);
          final data = _fromMap(entry['data']);
          if (data.isNotEmpty) {
            return _detailFromGenericEntry(
              result,
              data,
              subtitle: _text(schema['display_name'], fallback: result.type),
              schemaName: _text(schema['display_name'], fallback: result.type),
            );
          }
        } catch (_) {
          // Try the next schema/fallback.
        }
      }
    } catch (_) {
      // Fall through to entries-by-schema.
    }

    try {
      final r = await client.get('/api/compendium/entries-by-schema');
      final payload = _fromMap(r.data);
      final schemas = payload['schemas'] is List
          ? (payload['schemas'] as List)
          : const [];
      for (final rawSchema in schemas) {
        final schema = _fromMap(rawSchema);
        if (_text(schema['type_name']) != result.type) continue;
        final entries = schema['entries'] is List
            ? schema['entries'] as List
            : const [];
        for (final rawEntry in entries) {
          final entry = _fromMap(rawEntry);
          if (_asInt(entry['id']) != result.id) continue;
          final data = _fromMap(entry['data']);
          return _detailFromGenericEntry(
            result,
            data,
            subtitle: _text(schema['display_name'], fallback: result.type),
            schemaName: _text(schema['display_name'], fallback: result.type),
          );
        }
      }
    } catch (_) {
      // Report the common 404 below.
    }
    throw ApiException(404, 'That compendium entry could not be found.');
  }

  CompendiumDetail _detailFromGenericEntry(
    CompendiumSearchResult result,
    Map<String, dynamic> data, {
    String subtitle = '',
    String schemaName = '',
  }) {
    final stats = <CompendiumDetailStat>[];
    final sections = <CompendiumDetailSection>[];
    for (final entry in data.entries) {
      final key = entry.key;
      if (key.toLowerCase() == 'name') continue;
      final value = entry.value;
      if (value == null) continue;
      final label = _humanise(key);
      final isLongText =
          value is Map ||
          (value is List && value.any((e) => e is Map)) ||
          (value is String && (value.length > 70 || value.contains('\n')));
      if (isLongText) {
        final body = _formatRichText(value);
        if (body.isNotEmpty) {
          sections.add(CompendiumDetailSection(title: label, body: body));
        }
      } else {
        final text = value is List ? _formatList(value) : _text(value);
        if (text.isNotEmpty) {
          stats.add(CompendiumDetailStat(label: label, value: text));
        }
      }
    }
    return CompendiumDetail(
      type: result.type,
      id: result.id,
      name: _text(data['name'], fallback: result.name),
      subtitle: subtitle,
      source: schemaName,
      stats: stats,
      sections: sections,
    );
  }

  // ─── Shaping helpers ───

  static Map<String, dynamic> _fromMap(dynamic value) => value is Map
      ? Map<String, dynamic>.from(value)
      : const <String, dynamic>{};

  static List<Map<String, dynamic>> _mapList(dynamic value) {
    if (value is! List) return const [];
    return value
        .whereType<Map>()
        .map((e) => Map<String, dynamic>.from(e))
        .toList(growable: false);
  }

  static int _asInt(dynamic value) {
    if (value is num) return value.toInt();
    return int.tryParse('${value ?? ''}') ?? 0;
  }

  static num? _number(dynamic value) {
    if (value is num) return value;
    return num.tryParse('${value ?? ''}');
  }

  static String _trimNumber(num n) =>
      n == n.roundToDouble() ? n.toInt().toString() : n.toString();

  static String _text(dynamic value, {String fallback = ''}) {
    if (value == null) return fallback;
    if (value is String) {
      final trimmed = value.trim();
      return trimmed.isEmpty ? fallback : trimmed;
    }
    if (value is bool) return value ? 'Yes' : 'No';
    if (value is num) return _trimNumber(value);
    final s = value.toString().trim();
    return s.isEmpty ? fallback : s;
  }

  static String _formatList(dynamic value) {
    if (value == null) return '';
    if (value is List) {
      return value.map((e) => _text(e)).where((e) => e.isNotEmpty).join(', ');
    }
    if (value is Map) {
      return value.entries
          .map((e) => '${_humanise(e.key.toString())}: ${_text(e.value)}')
          .where((s) => !s.endsWith(': '))
          .join(', ');
    }
    final raw = value.toString().trim();
    if (raw.isEmpty) return '';
    if ((raw.startsWith('[') && raw.endsWith(']')) ||
        (raw.startsWith('{') && raw.endsWith('}'))) {
      try {
        final decoded = jsonDecode(raw);
        if (decoded is List || decoded is Map) return _formatList(decoded);
      } catch (_) {
        // Not JSON — show it as typed.
      }
    }
    return raw;
  }

  static String _formatRichText(dynamic value) {
    if (value == null) return '';
    if (value is List) {
      return value
          .map((e) => _formatRichItem(e))
          .where((e) => e.isNotEmpty)
          .join('\n\n');
    }
    if (value is Map) {
      final name = _text(value['name'] ?? value['title']);
      final desc = _formatRichText(
        value['description'] ?? value['desc'] ?? value['text'] ?? value['body'],
      );
      if (name.isNotEmpty && desc.isNotEmpty) return '$name. $desc';
      if (desc.isNotEmpty) return desc;
      return value.entries
          .map(
            (e) =>
                '${_humanise(e.key.toString())}: ${_formatRichItem(e.value)}',
          )
          .where((s) => !s.endsWith(': '))
          .join('\n');
    }
    final raw = value.toString().trim();
    if (raw.isEmpty) return '';
    if ((raw.startsWith('[') && raw.endsWith(']')) ||
        (raw.startsWith('{') && raw.endsWith('}'))) {
      try {
        return _formatRichText(jsonDecode(raw));
      } catch (_) {
        // Plain text that happens to start with a bracket.
      }
    }
    return raw;
  }

  static String _formatRichItem(dynamic item) {
    if (item is Map) return _formatRichText(item);
    if (item is List) return _formatList(item);
    return _text(item);
  }

  static String _labelled(String label, dynamic value) {
    final text = _formatList(value);
    if (text.isEmpty) return '';
    return '$label: $text';
  }

  static int _abilityModifier(int score) => ((score - 10) / 2).floor();

  static String _signed(int value) => value >= 0 ? '+$value' : '$value';

  static String _humanise(String key) {
    final spaced = key
        .replaceAll('_', ' ')
        .replaceAllMapped(
          RegExp(r'([a-z0-9])([A-Z])'),
          (m) => '${m.group(1)} ${m.group(2)}',
        )
        .trim();
    if (spaced.isEmpty) return key;
    return spaced
        .split(RegExp(r'\s+'))
        .map((w) => w.isEmpty ? w : w[0].toUpperCase() + w.substring(1))
        .join(' ');
  }

  static String _titleCase(String value) {
    final trimmed = value.trim();
    if (trimmed.isEmpty) return '';
    return trimmed
        .split(RegExp(r'\s+'))
        .map((w) => w.isEmpty ? w : w[0].toUpperCase() + w.substring(1))
        .join(' ');
  }

  static String _sourceLine(Map<String, dynamic> j) {
    final parts = <String>[];
    for (final key in const ['source_page', 'source', 'system', 'publisher']) {
      final value = _text(j[key]);
      // The equipment list wraps rows with a synthetic `source` kind
      // ("equipment" / "entry"); it is not a citation.
      if (key == 'source' && (value == 'equipment' || value == 'entry')) {
        continue;
      }
      if (value.isNotEmpty && !parts.contains(value)) parts.add(value);
    }
    return parts.join(' · ');
  }
}
