import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../app/theme_mode.dart';

/// App-wide preferences, pushed above the five-tab shell so the bottom
/// navigation stays where it is and the AppBar gives the way back.
///
/// Every colour here comes from [VillumPalette] rather than the dark-only
/// `VillumTheme` constants, so the screen is correct in both modes — and,
/// because the palette is ambient, it repaints the instant the choice changes.
class SettingsScreen extends ConsumerWidget {
  const SettingsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = VillumPalette.of(context);
    final choice = ref.watch(themeModeProvider);
    // The mode that is actually on screen right now, which is what a "system"
    // choice resolves to.
    final isDarkNow = Theme.of(context).brightness == Brightness.dark;

    return Scaffold(
      appBar: AppBar(
        title: Text(
          'Settings',
          style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
        ),
      ),
      body: ListView(
        padding: const EdgeInsets.only(top: 2, bottom: 28),
        children: [
          _SectionHeader(
            icon: Icons.palette_outlined,
            title: 'Appearance',
            subtitle: 'Parchment or leather',
          ),
          Card(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(16, 14, 16, 16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          'Theme',
                          style: GoogleFonts.cinzel(
                            fontSize: 16,
                            fontWeight: FontWeight.w700,
                            color: p.textPrimary,
                          ),
                        ),
                      ),
                      _ModePill(
                        palette: p,
                        label: isDarkNow ? 'Dark' : 'Light',
                        icon: isDarkNow
                            ? Icons.dark_mode_outlined
                            : Icons.light_mode_outlined,
                      ),
                    ],
                  ),
                  const SizedBox(height: 14),
                  // A brass three-way switch: the same "selected = gold fill,
                  // ink glyph" vocabulary as the active-turn chip, so it needs
                  // no dark-only fill to read.
                  SegmentedButton<VillumThemeChoice>(
                    key: const Key('settings-theme-choice'),
                    segments: const [
                      ButtonSegment(
                        value: VillumThemeChoice.light,
                        label: Text('Light'),
                      ),
                      ButtonSegment(
                        value: VillumThemeChoice.dark,
                        label: Text('Dark'),
                      ),
                      ButtonSegment(
                        value: VillumThemeChoice.system,
                        label: Text('System'),
                      ),
                    ],
                    selected: {choice},
                    showSelectedIcon: false,
                    expandedInsets: EdgeInsets.zero,
                    onSelectionChanged: (selection) {
                      final picked = selection.first;
                      if (picked == choice) return;
                      unawaited(
                        ref.read(themeModeProvider.notifier).set(picked),
                      );
                    },
                    style: ButtonStyle(
                      backgroundColor: WidgetStateProperty.resolveWith(
                        (states) => states.contains(WidgetState.selected)
                            ? p.goldFill
                            : Colors.transparent,
                      ),
                      foregroundColor: WidgetStateProperty.resolveWith(
                        (states) => states.contains(WidgetState.selected)
                            ? p.onGold
                            : p.textSecondary,
                      ),
                      side: WidgetStateProperty.resolveWith(
                        (states) => BorderSide(
                          color: states.contains(WidgetState.selected)
                              ? p.goldFill
                              : p.borderStrong,
                          width: 1,
                        ),
                      ),
                      textStyle: WidgetStatePropertyAll(
                        GoogleFonts.lora(
                          fontSize: 13,
                          fontWeight: FontWeight.w700,
                          letterSpacing: 0.2,
                        ),
                      ),
                      padding: const WidgetStatePropertyAll(
                        EdgeInsets.symmetric(horizontal: 4, vertical: 12),
                      ),
                      shape: WidgetStatePropertyAll(
                        RoundedRectangleBorder(
                          borderRadius: BorderRadius.circular(10),
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(height: 10),
                  Text(
                    switch (choice) {
                      VillumThemeChoice.system =>
                        'Follows this device'
                            ' (${isDarkNow ? 'dark' : 'light'} right now).',
                      VillumThemeChoice.light =>
                        'Parchment, whatever the device does.',
                      VillumThemeChoice.dark =>
                        'Leather, whatever the device does.',
                    },
                    style: GoogleFonts.lora(
                      fontSize: 12,
                      height: 1.35,
                      color: p.textSecondary,
                    ),
                  ),
                  const SizedBox(height: 14),
                  const Divider(height: 1, thickness: 0.8),
                  const SizedBox(height: 12),
                  Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(
                        child: _PaletteSheet(
                          // Both palettes are shown at once, so this is the one
                          // place that reads them by name instead of from the
                          // ambient theme.
                          palette: VillumPalette.light,
                          name: 'Parchment',
                          active: !isDarkNow,
                          accent: p.gold,
                          inactiveLabel: p.textSecondary,
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: _PaletteSheet(
                          palette: VillumPalette.dark,
                          name: 'Leather',
                          active: isDarkNow,
                          accent: p.gold,
                          inactiveLabel: p.textSecondary,
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Uppercase gilt section title with an icon, matching the app's other
/// headers but driven by the palette.
class _SectionHeader extends StatelessWidget {
  const _SectionHeader({
    required this.icon,
    required this.title,
    this.subtitle,
  });

  final IconData icon;
  final String title;
  final String? subtitle;

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 18, 16, 8),
      child: Row(
        children: [
          Container(
            width: 32,
            height: 32,
            decoration: BoxDecoration(
              color: p.gold.withValues(alpha: 0.14),
              borderRadius: BorderRadius.circular(8),
              border: Border.all(color: p.gold.withValues(alpha: 0.28)),
            ),
            child: Icon(icon, size: 16, color: p.gold),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title.toUpperCase(),
                  style: GoogleFonts.cinzel(
                    fontSize: 12,
                    fontWeight: FontWeight.w800,
                    letterSpacing: 1.2,
                    color: p.gold,
                  ),
                ),
                if (subtitle != null)
                  Padding(
                    padding: const EdgeInsets.only(top: 2),
                    child: Text(
                      subtitle!,
                      style: GoogleFonts.lora(
                        fontSize: 12,
                        color: p.textSecondary,
                      ),
                    ),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Small gilt pill naming the mode currently in force.
class _ModePill extends StatelessWidget {
  const _ModePill({
    required this.palette,
    required this.label,
    required this.icon,
  });

  final VillumPalette palette;
  final String label;
  final IconData icon;

  @override
  Widget build(BuildContext context) {
    final p = palette;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
      decoration: BoxDecoration(
        color: p.gold.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: p.gold.withValues(alpha: 0.3)),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: 12, color: p.gold),
          const SizedBox(width: 5),
          Text(
            label,
            key: const Key('settings-effective-mode'),
            style: GoogleFonts.lora(
              fontSize: 11,
              fontWeight: FontWeight.w700,
              letterSpacing: 0.2,
              color: p.gold,
            ),
          ),
        ],
      ),
    );
  }
}

/// A miniature of one look: page, sheet, two lines of type, a line of gilt
/// text and the brass accent. Drawn from the palette it represents, not from
/// the ambient theme, so both can be compared side by side.
class _PaletteSheet extends StatelessWidget {
  const _PaletteSheet({
    required this.palette,
    required this.name,
    required this.active,
    required this.accent,
    required this.inactiveLabel,
  });

  final VillumPalette palette;
  final String name;
  final bool active;
  final Color accent;
  final Color inactiveLabel;

  @override
  Widget build(BuildContext context) {
    final s = palette;
    // The picture is decorative: the selection is carried by the segmented
    // control above, so the swatch only needs to name what it shows.
    return Semantics(
      container: true,
      label: active ? '$name palette, in use' : '$name palette',
      child: ExcludeSemantics(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Container(
              height: 66,
              decoration: BoxDecoration(
                color: s.background,
                borderRadius: BorderRadius.circular(10),
                border: Border.all(
                  color: active ? accent : s.outline,
                  width: active ? 1.6 : 1,
                ),
              ),
              child: Stack(
                children: [
                  Positioned(
                    left: 7,
                    top: 7,
                    right: 7,
                    bottom: 22,
                    child: Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 6,
                        vertical: 6,
                      ),
                      decoration: BoxDecoration(
                        color: s.card,
                        borderRadius: BorderRadius.circular(6),
                        border: Border.all(color: s.border, width: 0.8),
                      ),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          _bar(s.textPrimary, 24),
                          const SizedBox(height: 5),
                          _bar(s.textSecondary, 36),
                        ],
                      ),
                    ),
                  ),
                  Positioned(left: 9, bottom: 9, child: _bar(s.gold, 20)),
                  Positioned(
                    right: 9,
                    bottom: 9,
                    child: Container(
                      width: 10,
                      height: 10,
                      decoration: BoxDecoration(
                        color: s.goldFill,
                        shape: BoxShape.circle,
                      ),
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 6),
            Text(
              name.toUpperCase(),
              style: GoogleFonts.cinzel(
                fontSize: 10,
                fontWeight: FontWeight.w800,
                letterSpacing: 1,
                color: active ? accent : inactiveLabel,
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _bar(Color color, double width) => Container(
    width: width,
    height: 3,
    decoration: BoxDecoration(
      color: color,
      borderRadius: BorderRadius.circular(2),
    ),
  );
}
