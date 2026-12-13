import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

/// Semantic colours for one theme mode.
///
/// Every widget that needs a colour takes it from here — via
/// `VillumPalette.of(context)` — instead of from a `VillumTheme` constant, so
/// the same widget works on dark leather and on light paper.
///
/// Names describe the *role*, not the pigment: `textSecondary` is a muted body
/// colour in both modes, even though it is pale parchment in the dark theme and
/// a warm brown in the light one.
@immutable
class VillumPalette extends ThemeExtension<VillumPalette> {
  const VillumPalette({
    required this.brightness,
    required this.background,
    required this.surface,
    required this.card,
    required this.elevated,
    required this.inset,
    required this.border,
    required this.borderStrong,
    required this.outline,
    required this.divider,
    required this.textPrimary,
    required this.textSecondary,
    required this.gold,
    required this.goldLight,
    required this.goldDark,
    required this.goldFill,
    required this.onGold,
    required this.hpHealthy,
    required this.hpBloodied,
    required this.hpDying,
    required this.hpTemp,
    required this.onSemanticFill,
    required this.conditionBg,
    required this.conditionFg,
    required this.coinCopper,
    required this.coinSilver,
    required this.coinElectrum,
    required this.coinPlatinum,
    required this.compendiumSpell,
    required this.compendiumRace,
    required this.compendiumFeat,
    required this.neutralEmphasis,
    required this.imageScrim,
  });

  /// Which mode these colours belong to.
  final Brightness brightness;

  /// The page behind everything. `scaffoldBackgroundColor`.
  final Color background;

  /// Structural chrome: app bar, navigation bar, full-width panels.
  final Color surface;

  /// Cards and sheets that sit on [background].
  final Color card;

  /// Nested boxes and chips *inside* a card or sheet.
  final Color elevated;

  /// Wells: text-field fills, progress tracks, inset strips.
  final Color inset;

  /// Hairline around cards, chips and controls.
  final Color border;

  /// Stronger hairline: input borders, selected outlines.
  final Color borderStrong;

  /// Border-ish accent for dividers between major regions.
  final Color outline;

  /// Rules between list rows.
  final Color divider;

  /// Headings and body copy.
  final Color textPrimary;

  /// Secondary copy, captions, unselected navigation labels.
  final Color textSecondary;

  /// Accent for text, icons and borders. Contrast-checked against every
  /// surface in this palette: never use a raw brand gold for text.
  final Color gold;

  /// A slightly brighter accent than [gold], for large or label-sized text.
  final Color goldLight;

  /// The deepest accent: pressed states, strong outlines.
  final Color goldDark;

  /// Solid accent fill (primary buttons, FAB, slider track). Pair with
  /// [onGold].
  final Color goldFill;

  /// Foreground on [goldFill] and on [gold].
  final Color onGold;

  /// Hit points, healthy.
  final Color hpHealthy;

  /// Hit points, bloodied.
  final Color hpBloodied;

  /// Hit points, dying / errors.
  final Color hpDying;

  /// Temporary hit points.
  final Color hpTemp;

  /// Foreground on any of the semantic HP fills (a tick mark on a green pip).
  final Color onSemanticFill;

  /// Condition chip background.
  final Color conditionBg;

  /// Condition chip label.
  final Color conditionFg;

  /// The copper coin marker on the character sheet. Read as text and as a
  /// hairline on an 18% tint of itself, so it has to carry its own weight.
  final Color coinCopper;

  /// The silver coin marker. Metals are hue, not brightness: on paper silver
  /// and platinum land at nearly the same lightness and are told apart by cast.
  final Color coinSilver;

  /// The electrum coin marker.
  final Color coinElectrum;

  /// The platinum coin marker. Its gold sibling is [gold], which already
  /// carries the right contrast in both modes.
  final Color coinPlatinum;

  /// Compendium type accents, used as an icon colour on a 14% tint of itself.
  /// They label a content type, so they sit next to [textSecondary], not in
  /// place of it: each clears graphical contrast (3:1) with room to spare.
  final Color compendiumSpell;

  /// Compendium type accent: race.
  final Color compendiumRace;

  /// Compendium type accent: feat.
  final Color compendiumFeat;

  /// A mode-independent dim accent, for "nothing happened" states that stay
  /// quiet on a card.
  final Color neutralEmphasis;

  /// Scrim drawn *over a map image* (battlemap labels and legends). Stays dark
  /// in both modes so text remains readable over whatever artwork is beneath.
  final Color imageScrim;

  /// The dark theme: warm ink on leather. Unchanged from the original design.
  static const VillumPalette dark = VillumPalette(
    brightness: Brightness.dark,
    background: Color(0xFF1A1410),
    surface: Color(0xFF211C17),
    card: Color(0xFF2E281F),
    elevated: Color(0xFF3A3328),
    inset: Color(0xFF2A2520),
    border: Color(0xFF3D352D),
    borderStrong: Color(0xFF4A4237),
    outline: Color(0xFF6B5E4F),
    divider: Color(0xFF3D352D),
    textPrimary: Color(0xFFF5ECD7),
    textSecondary: Color(0xFFE8DDC8),
    gold: Color(0xFFB8963E),
    goldLight: Color(0xFFD4B86A),
    goldDark: Color(0xFF8A6E2A),
    goldFill: Color(0xFFB8963E),
    onGold: Color(0xFF1A1410),
    hpHealthy: Color(0xFF5CB85C),
    hpBloodied: Color(0xFFE8A838),
    hpDying: Color(0xFFE53935),
    hpTemp: Color(0xFF64B5F6),
    onSemanticFill: Color(0xFF1A1410),
    conditionBg: Color(0xFF3A3328),
    conditionFg: Color(0xFFF5ECD7),
    coinCopper: Color(0xFFB87333),
    coinSilver: Color(0xFFC0C0C0),
    coinElectrum: Color(0xFF8CA68E),
    coinPlatinum: Color(0xFFE5E4E2),
    compendiumSpell: Color(0xFF7E57C2),
    compendiumRace: Color(0xFF4FC3F7),
    compendiumFeat: Color(0xFFFFB74D),
    neutralEmphasis: Color(0xFF3D352D),
    imageScrim: Color(0xFF1A1410),
  );

  /// The light theme: ink on warm parchment stock.
  ///
  /// Pigments are deliberately not the dark ones lightened. Paper has no
  /// headroom above it, so every accent moves *down* in lightness: body text is
  /// a brown-black, and the gold becomes a deep bronze that still reads as gold.
  /// Contrast against the worst surface (`elevated` 1.18:1 and `inset` 1.36:1
  /// away from `card`): textPrimary 11.1:1, textSecondary 6.2:1, gold 4.9:1,
  /// goldDark 6.3:1 — AA for body text everywhere, and the gold never appears
  /// as the raw #B8963E, which is only 2.4:1 on paper.
  ///
  /// The metal and type accents are in the same position, and are measured
  /// against the tint they are actually drawn on (their own colour at 18% or
  /// 14% over the surface), not against the bare surface: copper 4.8:1,
  /// silver 5.0:1, electrum 4.9:1, platinum 4.7:1 on `card`, and the
  /// compendium accents 4.7–5.1:1 on `background`, the worst surface they sit
  /// on. Their raw dark-mode values would land between 1.2:1 (platinum on
  /// `card`) and 4.1:1 (spell violet on `background`) instead.
  static const VillumPalette light = VillumPalette(
    brightness: Brightness.light,
    background: Color(0xFFEDE2C8),
    surface: Color(0xFFF5EBD4),
    card: Color(0xFFFEFAF1),
    elevated: Color(0xFFF2E7CD),
    inset: Color(0xFFE6D8B6),
    border: Color(0xFFE0D2B2),
    borderStrong: Color(0xFFCDBB97),
    outline: Color(0xFFB9A57E),
    divider: Color(0xFFE4D6B6),
    textPrimary: Color(0xFF2B2118),
    textSecondary: Color(0xFF574935),
    gold: Color(0xFF6F5719),
    goldLight: Color(0xFF755A1C),
    goldDark: Color(0xFF5C4713),
    goldFill: Color(0xFFB8963E),
    onGold: Color(0xFF2B2118),
    hpHealthy: Color(0xFF357F35),
    hpBloodied: Color(0xFF8C5E0A),
    hpDying: Color(0xFFB3261E),
    hpTemp: Color(0xFF1565C0),
    onSemanticFill: Color(0xFFFBF4E6),
    conditionBg: Color(0xFFE9DBB8),
    conditionFg: Color(0xFF2B2118),
    coinCopper: Color(0xFF8A4F16),
    coinSilver: Color(0xFF585C60),
    coinElectrum: Color(0xFF47644C),
    coinPlatinum: Color(0xFF57626D),
    compendiumSpell: Color(0xFF5B3AA6),
    compendiumRace: Color(0xFF135D75),
    compendiumFeat: Color(0xFF7A4800),
    neutralEmphasis: Color(0xFF3D352D),
    imageScrim: Color(0xFF1A1410),
  );

  /// The active palette.
  ///
  /// Falls back to the palette matching the ambient brightness, so a widget
  /// pumped inside a bare `MaterialApp` (tests, previews) still renders.
  static VillumPalette of(BuildContext context) {
    final theme = Theme.of(context);
    return theme.extension<VillumPalette>() ??
        (theme.brightness == Brightness.dark ? dark : light);
  }

  /// The active palette, or null when the theme carries none.
  static VillumPalette? maybeOf(BuildContext context) =>
      Theme.of(context).extension<VillumPalette>();

  /// HP colour for a 0..1 ratio.
  Color hpFor(double ratio) {
    if (ratio <= 0) return hpDying;
    if (ratio < 0.5) return hpBloodied;
    return hpHealthy;
  }

  /// HP colour for a current/max pair; dying when there is no maximum.
  Color hpForHp(int current, int max) {
    if (max <= 0) return hpDying;
    return hpFor((current / max).clamp(0.0, 1.0));
  }

  @override
  VillumPalette copyWith({
    Brightness? brightness,
    Color? background,
    Color? surface,
    Color? card,
    Color? elevated,
    Color? inset,
    Color? border,
    Color? borderStrong,
    Color? outline,
    Color? divider,
    Color? textPrimary,
    Color? textSecondary,
    Color? gold,
    Color? goldLight,
    Color? goldDark,
    Color? goldFill,
    Color? onGold,
    Color? hpHealthy,
    Color? hpBloodied,
    Color? hpDying,
    Color? hpTemp,
    Color? onSemanticFill,
    Color? conditionBg,
    Color? conditionFg,
    Color? coinCopper,
    Color? coinSilver,
    Color? coinElectrum,
    Color? coinPlatinum,
    Color? compendiumSpell,
    Color? compendiumRace,
    Color? compendiumFeat,
    Color? neutralEmphasis,
    Color? imageScrim,
  }) => VillumPalette(
    brightness: brightness ?? this.brightness,
    background: background ?? this.background,
    surface: surface ?? this.surface,
    card: card ?? this.card,
    elevated: elevated ?? this.elevated,
    inset: inset ?? this.inset,
    border: border ?? this.border,
    borderStrong: borderStrong ?? this.borderStrong,
    outline: outline ?? this.outline,
    divider: divider ?? this.divider,
    textPrimary: textPrimary ?? this.textPrimary,
    textSecondary: textSecondary ?? this.textSecondary,
    gold: gold ?? this.gold,
    goldLight: goldLight ?? this.goldLight,
    goldDark: goldDark ?? this.goldDark,
    goldFill: goldFill ?? this.goldFill,
    onGold: onGold ?? this.onGold,
    hpHealthy: hpHealthy ?? this.hpHealthy,
    hpBloodied: hpBloodied ?? this.hpBloodied,
    hpDying: hpDying ?? this.hpDying,
    hpTemp: hpTemp ?? this.hpTemp,
    onSemanticFill: onSemanticFill ?? this.onSemanticFill,
    conditionBg: conditionBg ?? this.conditionBg,
    conditionFg: conditionFg ?? this.conditionFg,
    coinCopper: coinCopper ?? this.coinCopper,
    coinSilver: coinSilver ?? this.coinSilver,
    coinElectrum: coinElectrum ?? this.coinElectrum,
    coinPlatinum: coinPlatinum ?? this.coinPlatinum,
    compendiumSpell: compendiumSpell ?? this.compendiumSpell,
    compendiumRace: compendiumRace ?? this.compendiumRace,
    compendiumFeat: compendiumFeat ?? this.compendiumFeat,
    neutralEmphasis: neutralEmphasis ?? this.neutralEmphasis,
    imageScrim: imageScrim ?? this.imageScrim,
  );

  @override
  VillumPalette lerp(ThemeExtension<VillumPalette>? other, double t) {
    if (other is! VillumPalette) return this;
    // There is no meaningful midpoint between ink and paper, so brightness
    // snaps rather than blurs.
    return VillumPalette(
      brightness: t < 0.5 ? brightness : other.brightness,
      background: Color.lerp(background, other.background, t)!,
      surface: Color.lerp(surface, other.surface, t)!,
      card: Color.lerp(card, other.card, t)!,
      elevated: Color.lerp(elevated, other.elevated, t)!,
      inset: Color.lerp(inset, other.inset, t)!,
      border: Color.lerp(border, other.border, t)!,
      borderStrong: Color.lerp(borderStrong, other.borderStrong, t)!,
      outline: Color.lerp(outline, other.outline, t)!,
      divider: Color.lerp(divider, other.divider, t)!,
      textPrimary: Color.lerp(textPrimary, other.textPrimary, t)!,
      textSecondary: Color.lerp(textSecondary, other.textSecondary, t)!,
      gold: Color.lerp(gold, other.gold, t)!,
      goldLight: Color.lerp(goldLight, other.goldLight, t)!,
      goldDark: Color.lerp(goldDark, other.goldDark, t)!,
      goldFill: Color.lerp(goldFill, other.goldFill, t)!,
      onGold: Color.lerp(onGold, other.onGold, t)!,
      hpHealthy: Color.lerp(hpHealthy, other.hpHealthy, t)!,
      hpBloodied: Color.lerp(hpBloodied, other.hpBloodied, t)!,
      hpDying: Color.lerp(hpDying, other.hpDying, t)!,
      hpTemp: Color.lerp(hpTemp, other.hpTemp, t)!,
      onSemanticFill: Color.lerp(onSemanticFill, other.onSemanticFill, t)!,
      conditionBg: Color.lerp(conditionBg, other.conditionBg, t)!,
      conditionFg: Color.lerp(conditionFg, other.conditionFg, t)!,
      coinCopper: Color.lerp(coinCopper, other.coinCopper, t)!,
      coinSilver: Color.lerp(coinSilver, other.coinSilver, t)!,
      coinElectrum: Color.lerp(coinElectrum, other.coinElectrum, t)!,
      coinPlatinum: Color.lerp(coinPlatinum, other.coinPlatinum, t)!,
      compendiumSpell: Color.lerp(compendiumSpell, other.compendiumSpell, t)!,
      compendiumRace: Color.lerp(compendiumRace, other.compendiumRace, t)!,
      compendiumFeat: Color.lerp(compendiumFeat, other.compendiumFeat, t)!,
      neutralEmphasis: Color.lerp(neutralEmphasis, other.neutralEmphasis, t)!,
      imageScrim: Color.lerp(imageScrim, other.imageScrim, t)!,
    );
  }
}

/// Villum's two themes: warm ink on leather, or ink on parchment.
///
/// The `VillumTheme.*` colour constants below are the **dark** palette and are
/// kept for code that has not migrated yet (and for genuinely mode-independent
/// uses such as the backend battlemap token default). New and migrated code
/// reads colours from [VillumPalette.of] instead.
class VillumTheme {
  // Palette — warm ink on leather. Dark-mode constants.
  static const Color gold = Color(0xFFB8963E);
  static const Color goldLight = Color(0xFFD4B86A);
  static const Color goldDark = Color(0xFF8A6E2A);
  static const Color ink = Color(0xFF1A1410);
  static const Color inkMid = Color(0xFF2A2520);
  static const Color inkLight = Color(0xFF3D352D);
  static const Color parchment = Color(0xFFF5ECD7);
  static const Color parchmentMuted = Color(0xFFE8DDC8);
  static const Color parchmentDark = Color(0xFFD5C9A8);
  static const Color surfaceDark = Color(0xFF211C17);
  static const Color surfaceCard = Color(0xFF2E281F);
  static const Color surfaceElevated = Color(0xFF3A3328);

  // Semantic HP
  static const Color hpHealthy = Color(0xFF5CB85C);
  static const Color hpBloodied = Color(0xFFE8A838);
  static const Color hpDying = Color(0xFFE53935);
  static const Color hpTemp = Color(0xFF64B5F6);

  // Conditions
  static const Color conditionBg = Color(0xFF3A3328);
  static const Color conditionFg = Color(0xFFF5ECD7);

  /// HP colour for a 0..1 ratio, dark-mode values.
  ///
  /// Mode-aware code uses `VillumPalette.of(context).hpFor(ratio)`.
  static Color hpColor(double ratio) {
    if (ratio <= 0) return hpDying;
    if (ratio < 0.5) return hpBloodied;
    return hpHealthy;
  }

  /// The palette for [brightness], without a [BuildContext].
  static VillumPalette paletteOf(Brightness brightness) =>
      brightness == Brightness.dark ? VillumPalette.dark : VillumPalette.light;

  /// Warm ink on leather. The literals below are the original design and are
  /// mirrored value-for-value in [VillumPalette.dark], which widgets read.
  static ThemeData get dark {
    final base = ThemeData.dark();

    const colorScheme = ColorScheme.dark(
      primary: gold,
      onPrimary: ink,
      primaryContainer: goldDark,
      onPrimaryContainer: parchment,
      secondary: parchmentMuted,
      onSecondary: ink,
      secondaryContainer: inkLight,
      onSecondaryContainer: parchment,
      tertiary: goldLight,
      onTertiary: ink,
      surface: surfaceDark,
      onSurface: parchment,
      surfaceContainerHighest: surfaceElevated,
      onSurfaceVariant: parchmentMuted,
      outline: Color(0xFF6B5E4F),
      outlineVariant: Color(0xFF4A4237),
      error: hpDying,
      onError: parchment,
      scrim: Color(0x99000000),
    );

    final textTheme = base.textTheme.copyWith(
      displayLarge: GoogleFonts.cinzel(
        fontSize: 32,
        fontWeight: FontWeight.w800,
        letterSpacing: -0.5,
        color: parchment,
      ),
      displayMedium: GoogleFonts.cinzel(
        fontSize: 26,
        fontWeight: FontWeight.w700,
        letterSpacing: -0.3,
        color: parchment,
      ),
      displaySmall: GoogleFonts.cinzel(
        fontSize: 20,
        fontWeight: FontWeight.w600,
        letterSpacing: 0.2,
        color: parchment,
      ),
      headlineLarge: GoogleFonts.cinzel(
        fontSize: 22,
        fontWeight: FontWeight.w700,
        color: parchment,
      ),
      headlineMedium: GoogleFonts.cinzel(
        fontSize: 18,
        fontWeight: FontWeight.w600,
        color: parchment,
      ),
      headlineSmall: GoogleFonts.cinzel(
        fontSize: 16,
        fontWeight: FontWeight.w600,
        color: parchment,
      ),
      titleLarge: GoogleFonts.lora(
        fontSize: 18,
        fontWeight: FontWeight.w600,
        color: parchment,
      ),
      titleMedium: GoogleFonts.lora(
        fontSize: 16,
        fontWeight: FontWeight.w600,
        color: parchmentMuted,
      ),
      titleSmall: GoogleFonts.lora(
        fontSize: 14,
        fontWeight: FontWeight.w500,
        color: parchmentMuted,
      ),
      bodyLarge: GoogleFonts.lora(fontSize: 15, height: 1.45, color: parchment),
      bodyMedium: GoogleFonts.lora(
        fontSize: 14,
        height: 1.4,
        color: parchmentMuted,
      ),
      bodySmall: GoogleFonts.lora(
        fontSize: 12,
        height: 1.35,
        color: parchmentMuted,
      ),
      labelLarge: GoogleFonts.lora(
        fontSize: 14,
        fontWeight: FontWeight.w600,
        letterSpacing: 0.4,
        color: parchment,
      ),
      labelMedium: GoogleFonts.lora(
        fontSize: 12,
        letterSpacing: 0.3,
        color: parchmentMuted,
      ),
      labelSmall: GoogleFonts.lora(
        fontSize: 11,
        letterSpacing: 0.4,
        color: parchmentMuted,
      ),
    );

    // Attach font families to base so widgets without explicit style inherit.
    return base.copyWith(
      colorScheme: colorScheme,
      scaffoldBackgroundColor: ink,
      textTheme: textTheme,
      primaryTextTheme: textTheme,
      extensions: const <ThemeExtension<dynamic>>[VillumPalette.dark],
      appBarTheme: AppBarTheme(
        backgroundColor: surfaceDark,
        foregroundColor: parchment,
        elevation: 0,
        scrolledUnderElevation: 2,
        centerTitle: false,
        titleTextStyle: GoogleFonts.cinzel(
          fontSize: 20,
          fontWeight: FontWeight.w700,
          color: parchment,
          letterSpacing: 0.3,
        ),
        iconTheme: const IconThemeData(color: parchment, size: 24),
      ),
      cardTheme: CardThemeData(
        color: surfaceCard,
        elevation: 2,
        shadowColor: Colors.black54,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
          side: const BorderSide(color: Color(0xFF3D352D), width: 0.8),
        ),
        margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
      ),
      filledButtonTheme: FilledButtonThemeData(
        style: FilledButton.styleFrom(
          backgroundColor: gold,
          foregroundColor: ink,
          minimumSize: const Size(48, 48),
          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 12),
          textStyle: GoogleFonts.lora(
            fontSize: 15,
            fontWeight: FontWeight.w700,
          ),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(12),
          ),
        ),
      ),
      outlinedButtonTheme: OutlinedButtonThemeData(
        style: OutlinedButton.styleFrom(
          foregroundColor: gold,
          side: const BorderSide(color: gold, width: 1.2),
          minimumSize: const Size(48, 48),
          padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 12),
          textStyle: GoogleFonts.lora(
            fontSize: 14,
            fontWeight: FontWeight.w600,
          ),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(12),
          ),
        ),
      ),
      textButtonTheme: TextButtonThemeData(
        style: TextButton.styleFrom(
          foregroundColor: goldLight,
          minimumSize: const Size(48, 40),
          textStyle: GoogleFonts.lora(
            fontSize: 14,
            fontWeight: FontWeight.w600,
          ),
        ),
      ),
      navigationBarTheme: NavigationBarThemeData(
        backgroundColor: surfaceDark,
        indicatorColor: gold.withValues(alpha: 0.22),
        indicatorShape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
        ),
        labelTextStyle: WidgetStateProperty.resolveWith((s) {
          if (s.contains(WidgetState.selected)) {
            return GoogleFonts.lora(
              fontSize: 11,
              fontWeight: FontWeight.w700,
              color: gold,
            );
          }
          return GoogleFonts.lora(
            fontSize: 11,
            fontWeight: FontWeight.w500,
            color: parchmentMuted,
          );
        }),
        iconTheme: WidgetStateProperty.resolveWith((s) {
          if (s.contains(WidgetState.selected)) {
            return const IconThemeData(color: gold, size: 24);
          }
          return const IconThemeData(color: parchmentMuted, size: 22);
        }),
        height: 72,
        elevation: 6,
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: inkMid,
        hintStyle: GoogleFonts.lora(
          color: parchmentMuted.withValues(alpha: 0.6),
          fontSize: 14,
        ),
        labelStyle: GoogleFonts.lora(color: parchmentMuted, fontSize: 13),
        contentPadding: const EdgeInsets.symmetric(
          horizontal: 16,
          vertical: 14,
        ),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: const BorderSide(color: Color(0xFF4A4237)),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: const BorderSide(color: Color(0xFF4A4237)),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: const BorderSide(color: gold, width: 1.6),
        ),
        errorBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: const BorderSide(color: hpDying),
        ),
        prefixIconColor: parchmentMuted,
        suffixIconColor: parchmentMuted,
      ),
      chipTheme: ChipThemeData(
        backgroundColor: conditionBg,
        selectedColor: gold.withValues(alpha: 0.2),
        disabledColor: inkMid,
        labelStyle: GoogleFonts.lora(fontSize: 12, color: parchment),
        secondaryLabelStyle: GoogleFonts.lora(fontSize: 12, color: parchment),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(20),
          side: const BorderSide(color: Color(0xFF4A4237)),
        ),
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
      ),
      sliderTheme: SliderThemeData(
        activeTrackColor: gold,
        inactiveTrackColor: inkLight,
        thumbColor: gold,
        overlayColor: gold.withValues(alpha: 0.18),
        valueIndicatorColor: gold,
        valueIndicatorTextStyle: GoogleFonts.lora(
          color: ink,
          fontSize: 12,
          fontWeight: FontWeight.w700,
        ),
      ),
      snackBarTheme: SnackBarThemeData(
        backgroundColor: surfaceElevated,
        contentTextStyle: GoogleFonts.lora(color: parchment, fontSize: 14),
        actionTextColor: gold,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
        behavior: SnackBarBehavior.floating,
        elevation: 6,
      ),
      dialogTheme: DialogThemeData(
        backgroundColor: surfaceCard,
        surfaceTintColor: Colors.transparent,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        titleTextStyle: GoogleFonts.cinzel(
          fontSize: 18,
          fontWeight: FontWeight.w700,
          color: parchment,
        ),
        contentTextStyle: GoogleFonts.lora(fontSize: 14, color: parchmentMuted),
      ),
      listTileTheme: ListTileThemeData(
        contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
        titleTextStyle: GoogleFonts.lora(
          fontSize: 15,
          fontWeight: FontWeight.w600,
          color: parchment,
        ),
        subtitleTextStyle: GoogleFonts.lora(
          fontSize: 12,
          color: parchmentMuted,
        ),
        iconColor: parchmentMuted,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
      ),
      dividerTheme: const DividerThemeData(
        color: Color(0xFF3D352D),
        thickness: 0.8,
        space: 1,
      ),
      progressIndicatorTheme: const ProgressIndicatorThemeData(color: gold),
      iconTheme: const IconThemeData(color: parchmentMuted),
    );
  }

  /// Ink on warm parchment paper.
  ///
  /// Mirrors [dark] component for component, with the same type ramp, radii,
  /// borders and spacing, so the two modes feel like one app. The surfaces are
  /// a paper stack — a deeper page, a brighter sheet, an inset well — and every
  /// accent is darkened until it clears 4.5:1 on the darkest surface it can
  /// land on.
  static ThemeData get light {
    const p = VillumPalette.light;
    final base = ThemeData.light();

    // Derived from the palette so scheme and widget colours cannot drift.
    final colorScheme = ColorScheme.light(
      primary: p.gold,
      onPrimary: p.card,
      primaryContainer: const Color(0xFFF3E3BB),
      onPrimaryContainer: p.textPrimary,
      secondary: p.textSecondary,
      onSecondary: p.card,
      secondaryContainer: p.elevated,
      onSecondaryContainer: p.textPrimary,
      tertiary: p.goldFill,
      onTertiary: p.onGold,
      surface: p.surface,
      onSurface: p.textPrimary,
      surfaceContainerHighest: p.elevated,
      onSurfaceVariant: p.textSecondary,
      outline: p.outline,
      outlineVariant: p.border,
      error: p.hpDying,
      onError: p.onSemanticFill,
      scrim: const Color(0x99000000),
    );
    final textTheme = base.textTheme.copyWith(
      displayLarge: GoogleFonts.cinzel(
        fontSize: 32,
        fontWeight: FontWeight.w800,
        letterSpacing: -0.5,
        color: p.textPrimary,
      ),
      displayMedium: GoogleFonts.cinzel(
        fontSize: 26,
        fontWeight: FontWeight.w700,
        letterSpacing: -0.3,
        color: p.textPrimary,
      ),
      displaySmall: GoogleFonts.cinzel(
        fontSize: 20,
        fontWeight: FontWeight.w600,
        letterSpacing: 0.2,
        color: p.textPrimary,
      ),
      headlineLarge: GoogleFonts.cinzel(
        fontSize: 22,
        fontWeight: FontWeight.w700,
        color: p.textPrimary,
      ),
      headlineMedium: GoogleFonts.cinzel(
        fontSize: 18,
        fontWeight: FontWeight.w600,
        color: p.textPrimary,
      ),
      headlineSmall: GoogleFonts.cinzel(
        fontSize: 16,
        fontWeight: FontWeight.w600,
        color: p.textPrimary,
      ),
      titleLarge: GoogleFonts.lora(
        fontSize: 18,
        fontWeight: FontWeight.w600,
        color: p.textPrimary,
      ),
      titleMedium: GoogleFonts.lora(
        fontSize: 16,
        fontWeight: FontWeight.w600,
        color: p.textSecondary,
      ),
      titleSmall: GoogleFonts.lora(
        fontSize: 14,
        fontWeight: FontWeight.w500,
        color: p.textSecondary,
      ),
      bodyLarge: GoogleFonts.lora(
        fontSize: 15,
        height: 1.45,
        color: p.textPrimary,
      ),
      bodyMedium: GoogleFonts.lora(
        fontSize: 14,
        height: 1.4,
        color: p.textSecondary,
      ),
      bodySmall: GoogleFonts.lora(
        fontSize: 12,
        height: 1.35,
        color: p.textSecondary,
      ),
      labelLarge: GoogleFonts.lora(
        fontSize: 14,
        fontWeight: FontWeight.w600,
        letterSpacing: 0.4,
        color: p.textPrimary,
      ),
      labelMedium: GoogleFonts.lora(
        fontSize: 12,
        letterSpacing: 0.3,
        color: p.textSecondary,
      ),
      labelSmall: GoogleFonts.lora(
        fontSize: 11,
        letterSpacing: 0.4,
        color: p.textSecondary,
      ),
    );

    return base.copyWith(
      colorScheme: colorScheme,
      scaffoldBackgroundColor: p.background,
      textTheme: textTheme,
      primaryTextTheme: textTheme,
      extensions: const <ThemeExtension<dynamic>>[p],
      appBarTheme: AppBarTheme(
        backgroundColor: p.surface,
        foregroundColor: p.textPrimary,
        elevation: 0,
        scrolledUnderElevation: 2,
        centerTitle: false,
        // A hairline keeps the bar from dissolving into the page.
        shape: Border(bottom: BorderSide(color: p.border, width: 0.8)),
        titleTextStyle: GoogleFonts.cinzel(
          fontSize: 20,
          fontWeight: FontWeight.w700,
          color: p.textPrimary,
          letterSpacing: 0.3,
        ),
        iconTheme: IconThemeData(color: p.textPrimary, size: 24),
      ),
      cardTheme: CardThemeData(
        color: p.card,
        elevation: 1,
        shadowColor: const Color(0x332B2118),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
          side: BorderSide(color: p.border, width: 0.8),
        ),
        margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
      ),
      filledButtonTheme: FilledButtonThemeData(
        style: FilledButton.styleFrom(
          backgroundColor: p.goldFill,
          foregroundColor: p.onGold,
          minimumSize: const Size(48, 48),
          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 12),
          textStyle: GoogleFonts.lora(
            fontSize: 15,
            fontWeight: FontWeight.w700,
          ),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(12),
          ),
        ),
      ),
      outlinedButtonTheme: OutlinedButtonThemeData(
        style: OutlinedButton.styleFrom(
          foregroundColor: p.gold,
          side: BorderSide(color: p.gold, width: 1.2),
          minimumSize: const Size(48, 48),
          padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 12),
          textStyle: GoogleFonts.lora(
            fontSize: 14,
            fontWeight: FontWeight.w600,
          ),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(12),
          ),
        ),
      ),
      textButtonTheme: TextButtonThemeData(
        style: TextButton.styleFrom(
          foregroundColor: p.gold,
          minimumSize: const Size(48, 40),
          textStyle: GoogleFonts.lora(
            fontSize: 14,
            fontWeight: FontWeight.w600,
          ),
        ),
      ),
      navigationBarTheme: NavigationBarThemeData(
        backgroundColor: p.surface,
        indicatorColor: p.gold.withValues(alpha: 0.24),
        indicatorShape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
        ),
        labelTextStyle: WidgetStateProperty.resolveWith((s) {
          if (s.contains(WidgetState.selected)) {
            return GoogleFonts.lora(
              fontSize: 11,
              fontWeight: FontWeight.w700,
              color: p.gold,
            );
          }
          return GoogleFonts.lora(
            fontSize: 11,
            fontWeight: FontWeight.w500,
            color: p.textSecondary,
          );
        }),
        iconTheme: WidgetStateProperty.resolveWith((s) {
          if (s.contains(WidgetState.selected)) {
            return IconThemeData(color: p.gold, size: 24);
          }
          return IconThemeData(color: p.textSecondary, size: 22);
        }),
        height: 72,
        elevation: 8,
        shadowColor: const Color(0x262B2118),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: p.inset,
        hintStyle: GoogleFonts.lora(
          color: p.textSecondary.withValues(alpha: 0.7),
          fontSize: 14,
        ),
        labelStyle: GoogleFonts.lora(color: p.textSecondary, fontSize: 13),
        contentPadding: const EdgeInsets.symmetric(
          horizontal: 16,
          vertical: 14,
        ),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: BorderSide(color: p.borderStrong),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: BorderSide(color: p.borderStrong),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: BorderSide(color: p.gold, width: 1.6),
        ),
        errorBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: BorderSide(color: p.hpDying),
        ),
        prefixIconColor: p.textSecondary,
        suffixIconColor: p.textSecondary,
      ),
      chipTheme: ChipThemeData(
        backgroundColor: p.conditionBg,
        selectedColor: p.gold.withValues(alpha: 0.14),
        disabledColor: p.inset,
        labelStyle: GoogleFonts.lora(fontSize: 12, color: p.conditionFg),
        secondaryLabelStyle: GoogleFonts.lora(
          fontSize: 12,
          color: p.conditionFg,
        ),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(20),
          side: BorderSide(color: p.borderStrong),
        ),
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
      ),
      sliderTheme: SliderThemeData(
        activeTrackColor: p.gold,
        inactiveTrackColor: p.inset,
        thumbColor: p.gold,
        overlayColor: p.gold.withValues(alpha: 0.12),
        valueIndicatorColor: p.gold,
        valueIndicatorTextStyle: GoogleFonts.lora(
          color: p.card,
          fontSize: 12,
          fontWeight: FontWeight.w700,
        ),
      ),
      snackBarTheme: SnackBarThemeData(
        backgroundColor: p.elevated,
        contentTextStyle: GoogleFonts.lora(color: p.textPrimary, fontSize: 14),
        actionTextColor: p.gold,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(10),
          side: BorderSide(color: p.borderStrong),
        ),
        behavior: SnackBarBehavior.floating,
        elevation: 6,
      ),
      dialogTheme: DialogThemeData(
        backgroundColor: p.card,
        surfaceTintColor: Colors.transparent,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(16),
          side: BorderSide(color: p.border, width: 0.8),
        ),
        titleTextStyle: GoogleFonts.cinzel(
          fontSize: 18,
          fontWeight: FontWeight.w700,
          color: p.textPrimary,
        ),
        contentTextStyle: GoogleFonts.lora(
          fontSize: 14,
          color: p.textSecondary,
        ),
      ),
      listTileTheme: ListTileThemeData(
        contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
        titleTextStyle: GoogleFonts.lora(
          fontSize: 15,
          fontWeight: FontWeight.w600,
          color: p.textPrimary,
        ),
        subtitleTextStyle: GoogleFonts.lora(
          fontSize: 12,
          color: p.textSecondary,
        ),
        iconColor: p.textSecondary,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
      ),
      dividerTheme: DividerThemeData(
        color: p.divider,
        thickness: 0.8,
        space: 1,
      ),
      progressIndicatorTheme: ProgressIndicatorThemeData(color: p.gold),
      iconTheme: IconThemeData(color: p.textSecondary),
    );
  }
}

/// Extension for HP semantic helpers on [BuildContext].
extension VillumHpContext on BuildContext {
  /// Mode-aware HP colour for a current/max pair.
  Color hpColorFor(int current, int max) =>
      VillumPalette.of(this).hpForHp(current, max);
}
