import 'dart:convert';

/// Resolves a media reference from the table-state or battlemap APIs against
/// the signed-in server. `/media` is served publicly, so images can be loaded
/// without extra auth headers.
String resolveTvMediaUrl(String raw, String baseUrl) {
  final value = raw.trim();
  if (value.isEmpty) return '';
  if (value.startsWith('http://') ||
      value.startsWith('https://') ||
      value.startsWith('data:')) {
    return value;
  }
  var base = baseUrl.trim();
  while (base.endsWith('/')) {
    base = base.substring(0, base.length - 1);
  }
  if (base.isEmpty) return value;
  if (value.startsWith('/')) return '$base$value';
  return '$base/media/$value';
}

class TvCampaignInfo {
  final int id;
  final String name;
  final String partyName;
  const TvCampaignInfo({
    required this.id,
    required this.name,
    required this.partyName,
  });

  factory TvCampaignInfo.fromJson(Map<String, dynamic> j) => TvCampaignInfo(
    id: (j['id'] as num?)?.toInt() ?? 0,
    name: j['name'] as String? ?? '',
    partyName: j['party_name'] as String? ?? j['partyName'] as String? ?? '',
  );
}

class TvCombatant {
  final int id;
  final String name;
  final String type;
  final int initiative;
  final int hpCurrent;
  final int hpMax;
  final int ac;
  final List<String> conditions;
  final bool isCurrent;

  const TvCombatant({
    required this.id,
    required this.name,
    required this.type,
    required this.initiative,
    required this.hpCurrent,
    required this.hpMax,
    required this.ac,
    required this.conditions,
    required this.isCurrent,
  });

  factory TvCombatant.fromJson(Map<String, dynamic> j, {int? currentTurnId}) {
    final id = (j['id'] as num?)?.toInt() ?? 0;
    final rawCurrent = j['is_current'] ?? j['isCurrent'];
    final marked =
        rawCurrent == true ||
        (rawCurrent is num && rawCurrent != 0) ||
        (currentTurnId != null && id == currentTurnId);
    return TvCombatant(
      id: id,
      name: j['name'] as String? ?? '',
      type: j['type'] as String? ?? '',
      initiative:
          (j['initiative'] as num?)?.toInt() ??
          ((j['initiative_roll'] as num?)?.toInt() ?? 0) +
              ((j['initiative_mod'] as num?)?.toInt() ?? 0),
      hpCurrent: (j['hp_current'] as num?)?.toInt() ?? 0,
      hpMax: (j['hp_max'] as num?)?.toInt() ?? 0,
      ac: (j['ac'] as num?)?.toInt() ?? 0,
      conditions: _parseConditions(j['conditions'] ?? j['condition_ids']),
      isCurrent: marked,
    );
  }
}

class TvPartyMember {
  final int id;
  final String name;
  final String className;
  final int level;
  final int hpCurrent;
  final int hpMax;
  final int ac;
  final List<String> conditions;

  const TvPartyMember({
    required this.id,
    required this.name,
    required this.className,
    required this.level,
    required this.hpCurrent,
    required this.hpMax,
    required this.ac,
    required this.conditions,
  });

  factory TvPartyMember.fromJson(Map<String, dynamic> j) => TvPartyMember(
    id: (j['id'] as num?)?.toInt() ?? 0,
    name: j['name'] as String? ?? '',
    className: j['class'] as String? ?? j['className'] as String? ?? '',
    level: (j['level'] as num?)?.toInt() ?? 0,
    hpCurrent: (j['hp_current'] as num?)?.toInt() ?? 0,
    hpMax: (j['hp_max'] as num?)?.toInt() ?? 0,
    ac: (j['ac'] as num?)?.toInt() ?? 0,
    conditions: _parseConditions(j['conditions']),
  );
}

class TvTableState {
  final TvCampaignInfo campaign;
  final int? currentTurnId;
  final List<TvCombatant> combat;
  final List<TvPartyMember> party;
  final String updatedAt;

  const TvTableState({
    required this.campaign,
    required this.currentTurnId,
    required this.combat,
    required this.party,
    required this.updatedAt,
  });

  factory TvTableState.fromJson(Map<String, dynamic> j) {
    final campaignRaw = j['campaign'];
    final campaign = campaignRaw is Map
        ? TvCampaignInfo.fromJson(Map<String, dynamic>.from(campaignRaw))
        : const TvCampaignInfo(id: 0, name: '', partyName: '');
    final currentRaw = j['current_turn_id'] ?? j['currentTurnId'];
    final currentId = currentRaw is num
        ? currentRaw.toInt()
        : int.tryParse('${currentRaw ?? ''}');
    final combatRaw = j['combat'];
    final combat = <TvCombatant>[];
    if (combatRaw is List) {
      for (final entry in combatRaw.whereType<Map>()) {
        combat.add(
          TvCombatant.fromJson(
            Map<String, dynamic>.from(entry),
            currentTurnId: currentId,
          ),
        );
      }
    }
    final partyRaw = j['party'];
    final party = <TvPartyMember>[];
    if (partyRaw is List) {
      for (final entry in partyRaw.whereType<Map>()) {
        party.add(TvPartyMember.fromJson(Map<String, dynamic>.from(entry)));
      }
    }
    return TvTableState(
      campaign: campaign,
      currentTurnId: currentId,
      combat: combat,
      party: party,
      updatedAt: j['updated_at'] as String? ?? '',
    );
  }
}

List<String> _parseConditions(dynamic raw) {
  if (raw == null) return const [];
  if (raw is List) {
    return [
      for (final c in raw)
        if (c != null && c.toString().trim().isNotEmpty) c.toString().trim(),
    ];
  }
  if (raw is String) {
    final trimmed = raw.trim();
    if (trimmed.isEmpty || trimmed == '[]') return const [];
    if (trimmed.startsWith('[')) {
      try {
        final decoded = jsonDecode(trimmed);
        if (decoded is List) {
          return [
            for (final c in decoded)
              if (c != null && c.toString().trim().isNotEmpty)
                c.toString().trim(),
          ];
        }
      } catch (_) {
        // Fall back to comma splitting below.
      }
    }
    return [
      for (final part in trimmed.split(','))
        if (part.trim().isNotEmpty) part.trim(),
    ];
  }
  return const [];
}
