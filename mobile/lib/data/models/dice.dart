/// One die result inside a [DiceBreakdownGroup].
class DiceRollDetail {
  final int value;
  final int? initialValue;
  final bool useInTotal;
  final String modifierFlags;
  final List<String> modifiers;

  const DiceRollDetail({
    required this.value,
    this.initialValue,
    this.useInTotal = true,
    this.modifierFlags = '',
    this.modifiers = const [],
  });

  factory DiceRollDetail.fromJson(Map<String, dynamic> json) {
    final rawValue = json['value'] ?? 0;
    final value = rawValue is num
        ? rawValue.toInt()
        : int.tryParse(rawValue.toString()) ?? 0;
    return DiceRollDetail(
      value: value,
      initialValue: (json['initialValue'] as num?)?.toInt(),
      useInTotal: json['useInTotal'] != false,
      modifierFlags: (json['modifierFlags'] ?? '').toString(),
      modifiers: (json['modifiers'] as List? ?? const [])
          .map((e) => e.toString())
          .toList(growable: false),
    );
  }

  Map<String, dynamic> toJson() => {
    'value': value,
    if (initialValue != null) 'initialValue': initialValue,
    'useInTotal': useInTotal,
    if (modifierFlags.isNotEmpty) 'modifierFlags': modifierFlags,
    if (modifiers.isNotEmpty) 'modifiers': modifiers,
  };

  @override
  bool operator ==(Object other) =>
      other is DiceRollDetail &&
      other.value == value &&
      other.initialValue == initialValue &&
      other.useInTotal == useInTotal &&
      other.modifierFlags == modifierFlags;

  @override
  int get hashCode =>
      Object.hash(value, initialValue, useInTotal, modifierFlags);
}

/// A group of dice of the same kind (or a flat modifier) in a roll result.
class DiceBreakdownGroup {
  /// Die label such as `d20`, or a signed modifier label such as `+3`.
  final String die;
  final List<DiceRollDetail> rolls;
  final int total;
  final int? mod;

  const DiceBreakdownGroup({
    required this.die,
    required this.rolls,
    required this.total,
    this.mod,
  });

  bool get isModifier => rolls.isEmpty;

  factory DiceBreakdownGroup.fromJson(Map<String, dynamic> json) {
    final rawRolls = json['rolls'];
    return DiceBreakdownGroup(
      die: (json['die'] ?? '').toString(),
      rolls: rawRolls is List
          ? rawRolls
                .whereType<Map>()
                .map(
                  (e) => DiceRollDetail.fromJson(Map<String, dynamic>.from(e)),
                )
                .toList(growable: false)
          : const [],
      total:
          (json['total'] as num?)?.toInt() ??
          int.tryParse('${json['total'] ?? ''}') ??
          0,
      mod: (json['mod'] as num?)?.toInt(),
    );
  }

  Map<String, dynamic> toJson() => {
    'die': die,
    'rolls': rolls.map((r) => r.toJson()).toList(),
    'total': total,
    if (mod != null) 'mod': mod,
  };

  @override
  bool operator ==(Object other) =>
      other is DiceBreakdownGroup &&
      other.die == die &&
      other.total == total &&
      other.mod == mod &&
      other.rolls.length == rolls.length;

  @override
  int get hashCode => Object.hash(die, total, mod, rolls.length);
}

/// Server answer to `POST /api/roll`.
class DiceRollResult {
  final String expression;
  final int total;
  final List<DiceBreakdownGroup> breakdown;
  final String text;

  const DiceRollResult({
    required this.expression,
    required this.total,
    this.breakdown = const [],
    this.text = '',
  });

  factory DiceRollResult.fromJson(Map<String, dynamic> json) {
    final rawBreakdown = json['breakdown'];
    return DiceRollResult(
      expression: (json['expression'] ?? '').toString(),
      total:
          (json['total'] as num?)?.toInt() ??
          int.tryParse('${json['total'] ?? ''}') ??
          0,
      breakdown: rawBreakdown is List
          ? rawBreakdown
                .whereType<Map>()
                .map(
                  (e) =>
                      DiceBreakdownGroup.fromJson(Map<String, dynamic>.from(e)),
                )
                .toList(growable: false)
          : const [],
      text: (json['text'] ?? '').toString(),
    );
  }

  Map<String, dynamic> toJson() => {
    'expression': expression,
    'total': total,
    'breakdown': breakdown.map((b) => b.toJson()).toList(),
    'text': text,
  };

  /// True when a kept d20 shows a natural 20.
  bool get isCriticalHit => breakdown.any(
    (g) =>
        g.die.toLowerCase() == 'd20' &&
        g.rolls.any((r) => r.useInTotal && r.value == 20),
  );

  /// True when a kept d20 shows a natural 1.
  bool get isCriticalFail => breakdown.any(
    (g) =>
        g.die.toLowerCase() == 'd20' &&
        g.rolls.any((r) => r.useInTotal && r.value == 1),
  );
}
