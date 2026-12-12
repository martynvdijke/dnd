import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/app/theme.dart';

void main() {
  testWidgets('dark scheme is dark and gold accent present', (tester) async {
    final theme = VillumTheme.dark;
    expect(theme.colorScheme.brightness, Brightness.dark);
    expect(theme.colorScheme.primary, VillumTheme.gold);
    // Not material default blue
    expect(theme.colorScheme.primary, isNot(const Color(0xFF2196F3)));
    // Verify scaffold background is ink
    expect(theme.scaffoldBackgroundColor, VillumTheme.ink);
    // Smoke: Theme.of returns dark
    await tester.pumpWidget(
      MaterialApp(
        theme: theme,
        home: Builder(
          builder: (c) {
            final cs = Theme.of(c).colorScheme;
            expect(cs.brightness, Brightness.dark);
            return const SizedBox();
          },
        ),
      ),
    );
  });

  testWidgets('light scheme is light and uses a paper background', (
    tester,
  ) async {
    final theme = VillumTheme.light;
    expect(theme.colorScheme.brightness, Brightness.light);
    // Light mode cannot reuse dark brass for text; it uses the deep bronze.
    expect(theme.colorScheme.primary, isNot(VillumTheme.gold));
    expect(theme.scaffoldBackgroundColor, isNot(VillumTheme.ink));

    await tester.pumpWidget(
      MaterialApp(
        theme: theme,
        home: Builder(
          builder: (c) {
            final cs = Theme.of(c).colorScheme;
            expect(cs.brightness, Brightness.light);
            return const SizedBox();
          },
        ),
      ),
    );
  });

  testWidgets('both themes expose a complete VillumPalette', (tester) async {
    for (final theme in [VillumTheme.dark, VillumTheme.light]) {
      final palette = theme.extension<VillumPalette>();
      expect(palette, isNotNull, reason: '${theme.brightness} palette missing');
      expect(palette!.brightness, theme.brightness);
      expect(palette.hpFor(1.0), palette.hpHealthy);
      expect(palette.hpFor(0.3), palette.hpBloodied);
      expect(palette.hpFor(0.0), palette.hpDying);
    }
    // The dark palette must still mirror the legacy constants call sites use.
    final dark = VillumTheme.dark.extension<VillumPalette>()!;
    expect(dark.gold, VillumTheme.gold);
    expect(dark.background, VillumTheme.ink);
    expect(dark.textPrimary, VillumTheme.parchment);
  });
}
