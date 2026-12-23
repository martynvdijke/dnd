import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:dnd/features/shared/confirm_dialog.dart';

const _primary = Color(0xFF1F6FEB);
const _onPrimary = Color(0xFFFFFFFF);
const _error = Color(0xFFB3261E);
const _onError = Color(0xFFFFFBFE);

ThemeData _theme() => ThemeData(
  useMaterial3: true,
  colorScheme: const ColorScheme.dark(
    primary: _primary,
    onPrimary: _onPrimary,
    error: _error,
    onError: _onError,
  ),
  filledButtonTheme: FilledButtonThemeData(
    style: FilledButton.styleFrom(
      backgroundColor: _primary,
      foregroundColor: _onPrimary,
      minimumSize: const Size(48, 48),
    ),
  ),
);

class _ConfirmHost extends StatelessWidget {
  const _ConfirmHost({required this.show, required this.onResult});

  final Future<bool> Function(BuildContext context) show;
  final ValueChanged<bool> onResult;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Center(
        child: ElevatedButton(
          key: const Key('open-dialog'),
          onPressed: () async {
            final result = await show(context);
            onResult(result);
          },
          child: const Text('Open'),
        ),
      ),
    );
  }
}

Future<void> _open(
  WidgetTester tester,
  Future<bool> Function(BuildContext context) show,
  ValueChanged<bool> onResult,
) async {
  await tester.pumpWidget(
    MaterialApp(
      theme: _theme(),
      home: _ConfirmHost(show: show, onResult: onResult),
    ),
  );
  await tester.tap(find.byKey(const Key('open-dialog')));
  await tester.pumpAndSettle();
}

Material _confirmMaterial(WidgetTester tester, Key key) {
  final material = tester.widget<Material>(
    find.descendant(of: find.byKey(key), matching: find.byType(Material)).first,
  );
  return material;
}

void main() {
  testWidgets('confirm returns true and cancel returns false', (tester) async {
    bool? result;
    await _open(
      tester,
      (ctx) => showVillumConfirmDialog(
        ctx,
        title: 'Delete item?',
        message: 'This cannot be undone.',
        confirmLabel: 'Delete',
        confirmKey: const Key('confirm-key'),
        cancelKey: const Key('cancel-key'),
      ),
      (value) => result = value,
    );

    expect(find.byKey(const Key('confirm-key')), findsOneWidget);
    expect(find.byKey(const Key('cancel-key')), findsOneWidget);
    await tester.tap(find.byKey(const Key('cancel-key')));
    await tester.pumpAndSettle();
    expect(result, isFalse);
    expect(find.byType(AlertDialog), findsNothing);

    result = null;
    await tester.tap(find.byKey(const Key('open-dialog')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('confirm-key')));
    await tester.pumpAndSettle();
    expect(result, isTrue);
    expect(find.byType(AlertDialog), findsNothing);
  });

  testWidgets('renders custom title, message and button labels', (
    tester,
  ) async {
    await _open(
      tester,
      (ctx) => showVillumConfirmDialog(
        ctx,
        title: 'Discard draft?',
        message: 'Your changes will be lost.',
        confirmLabel: 'Discard',
        cancelLabel: 'Keep editing',
        confirmKey: const Key('confirm-custom'),
        cancelKey: const Key('cancel-custom'),
      ),
      (_) {},
    );

    expect(find.text('Discard draft?'), findsOneWidget);
    expect(find.text('Your changes will be lost.'), findsOneWidget);
    expect(find.text('Discard'), findsOneWidget);
    expect(find.text('Keep editing'), findsOneWidget);
    expect(find.byKey(const Key('confirm-custom')), findsOneWidget);
    expect(find.byKey(const Key('cancel-custom')), findsOneWidget);
  });

  testWidgets('destructive accept uses the theme error colour', (tester) async {
    bool? result;
    await _open(
      tester,
      (ctx) => showVillumConfirmDialog(
        ctx,
        title: 'Delete item?',
        message: 'This cannot be undone.',
        confirmLabel: 'Delete',
        confirmKey: const Key('confirm-key'),
      ),
      (value) => result = value,
    );

    final button = tester.widget<FilledButton>(
      find.byKey(const Key('confirm-key')),
    );
    expect(button.style?.backgroundColor?.resolve(<WidgetState>{}), _error);
    expect(button.style?.foregroundColor?.resolve(<WidgetState>{}), _onError);
    expect(_confirmMaterial(tester, const Key('confirm-key')).color, _error);
    expect(
      tester.getSize(find.byKey(const Key('confirm-key'))).height,
      greaterThanOrEqualTo(48),
    );

    await tester.tap(find.byKey(const Key('confirm-key')));
    await tester.pumpAndSettle();
    expect(result, isTrue);
  });

  testWidgets('non-destructive accept uses the normal primary filled style', (
    tester,
  ) async {
    await _open(
      tester,
      (ctx) => showVillumConfirmDialog(
        ctx,
        title: 'Continue?',
        message: 'This action can be undone later.',
        destructive: false,
        confirmKey: const Key('confirm-key'),
        cancelKey: const Key('cancel-key'),
      ),
      (_) {},
    );

    expect(find.text('Cancel'), findsOneWidget);
    expect(find.text('Confirm'), findsOneWidget);
    final material = _confirmMaterial(tester, const Key('confirm-key'));
    expect(material.color, _primary);
    expect(material.color, isNot(_error));
  });

  testWidgets('barrier dismissal and back both resolve false', (tester) async {
    bool? result;
    await _open(
      tester,
      (ctx) => showVillumConfirmDialog(
        ctx,
        title: 'Delete item?',
        message: 'This cannot be undone.',
        confirmKey: const Key('confirm-key'),
      ),
      (value) => result = value,
    );

    await tester.tapAt(const Offset(4, 4));
    await tester.pumpAndSettle();
    expect(result, isFalse);
    expect(find.byType(AlertDialog), findsNothing);

    result = null;
    await tester.tap(find.byKey(const Key('open-dialog')));
    await tester.pumpAndSettle();
    await tester.state<NavigatorState>(find.byType(Navigator)).maybePop();
    await tester.pumpAndSettle();
    expect(result, isFalse);
    expect(find.byType(AlertDialog), findsNothing);
  });
}
