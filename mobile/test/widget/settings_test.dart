import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';

import 'package:dnd/app/theme.dart';
import 'package:dnd/app/theme_mode.dart';
import 'package:dnd/features/settings/settings_screen.dart';

/// The app's real theme wiring: the provider drives `themeMode`, so a change
/// repaints the whole tree the way it does in production.
class _App extends ConsumerWidget {
  const _App();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    return MaterialApp(
      theme: VillumTheme.light,
      darkTheme: VillumTheme.dark,
      themeMode: ref.watch(themeModeProvider).mode,
      home: const Scaffold(body: SizedBox.shrink()),
    );
  }
}

Future<InMemoryThemeModeStore> _pumpSettings(
  WidgetTester tester, {
  required VillumThemeChoice stored,
}) async {
  final store = InMemoryThemeModeStore(stored);
  await tester.pumpWidget(
    ProviderScope(
      overrides: [themeModeStoreProvider.overrideWithValue(store)],
      child: const _App(),
    ),
  );
  await tester.pumpAndSettle();
  // Pushed, as it is from the AppBar, so the back affordance is part of the
  // frame under test.
  tester
      .state<NavigatorState>(find.byType(Navigator).first)
      .push(MaterialPageRoute<void>(builder: (_) => const SettingsScreen()));
  await tester.pumpAndSettle();
  return store;
}

SegmentedButton<VillumThemeChoice> _control(WidgetTester tester) =>
    tester.widget<SegmentedButton<VillumThemeChoice>>(
      find.byKey(const Key('settings-theme-choice')),
    );

String? _effectiveMode(WidgetTester tester) =>
    tester.widget<Text>(find.byKey(const Key('settings-effective-mode'))).data;

void main() {
  setUp(() {
    // Hermetic: no font downloads in tests.
    GoogleFonts.config.allowRuntimeFetching = false;
  });

  testWidgets('opens on the saved choice and names the mode in force', (
    tester,
  ) async {
    tester.platformDispatcher.platformBrightnessTestValue = Brightness.light;
    addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);

    await _pumpSettings(tester, stored: VillumThemeChoice.dark);

    expect(_control(tester).selected, {VillumThemeChoice.dark});
    expect(_effectiveMode(tester), 'Dark');
    expect(find.byType(BackButton), findsOneWidget);
  });

  testWidgets('picking Light flips the app and persists the choice', (
    tester,
  ) async {
    tester.platformDispatcher.platformBrightnessTestValue = Brightness.light;
    addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);

    final store = await _pumpSettings(tester, stored: VillumThemeChoice.dark);
    expect(
      Theme.of(tester.element(find.byType(SettingsScreen))).brightness,
      Brightness.dark,
    );

    await tester.tap(find.text('Light'));
    await tester.pumpAndSettle();

    expect(_control(tester).selected, {VillumThemeChoice.light});
    expect(_effectiveMode(tester), 'Light');
    expect(
      Theme.of(tester.element(find.byType(SettingsScreen))).brightness,
      Brightness.light,
    );
    expect(store.value, VillumThemeChoice.light);
  });

  testWidgets('system follows the device brightness', (tester) async {
    tester.platformDispatcher.platformBrightnessTestValue = Brightness.dark;
    addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);

    await _pumpSettings(tester, stored: VillumThemeChoice.system);

    expect(_control(tester).selected, {VillumThemeChoice.system});
    expect(_effectiveMode(tester), 'Dark');
    expect(
      Theme.of(tester.element(find.byType(SettingsScreen))).brightness,
      Brightness.dark,
    );
    expect(find.textContaining('Follows this device'), findsOneWidget);
  });
}
