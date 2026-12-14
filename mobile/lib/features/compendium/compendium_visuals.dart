import 'package:flutter/material.dart';

import '../../app/theme.dart';

/// Icon used for a compendium result type in both the list and detail views.
IconData compendiumTypeIcon(String type) {
  switch (type) {
    case 'spell':
      return Icons.auto_fix_high;
    case 'monster':
      return Icons.pets;
    case 'equipment':
      return Icons.shield_outlined;
    case 'race':
      return Icons.face;
    case 'feat':
      return Icons.emoji_events_outlined;
    default:
      return Icons.article_outlined;
  }
}

/// Palette accent for a compendium result type.
Color compendiumTypeColor(VillumPalette p, String type) {
  switch (type) {
    case 'spell':
      return p.compendiumSpell;
    case 'monster':
      return p.hpDying;
    case 'equipment':
      return p.gold;
    case 'race':
      return p.compendiumRace;
    case 'feat':
      return p.compendiumFeat;
    default:
      return p.textSecondary;
  }
}

/// Rounded tinted icon badge shared by result rows and the detail header.
class CompendiumTypeBadge extends StatelessWidget {
  const CompendiumTypeBadge({super.key, required this.type, this.size = 40});

  final String type;
  final double size;

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final color = compendiumTypeColor(p, type);
    return Container(
      width: size,
      height: size,
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(size * 0.25),
        border: Border.all(color: color.withValues(alpha: 0.28)),
      ),
      child: Icon(compendiumTypeIcon(type), size: size * 0.5, color: color),
    );
  }
}
