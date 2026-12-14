import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dnd/features/dice/dice_screen.dart';

import '../helpers/fake_api.dart';
import '../helpers/pump.dart';

void main() {
  testWidgets('quick die rolls its expression and records history', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onPost('/api/roll', (o) async {
      final body = Map<String, dynamic>.from(o.data as Map);
      return jsonBody({
        'expression': body['expression'],
        'total': 4,
        'breakdown': [
          {
            'die': 'd6',
            'rolls': [
              {'value': 4, 'useInTotal': true},
            ],
            'total': 4,
          },
        ],
        'text': '1d6 = 4  (d6: [4] = 4)',
      }, 200);
    });
    await pumpScreen(tester, const DiceScreen(), fake: fake, store: store);
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('dice-quick-d6')));
    await tester.pumpAndSettle();

    final req = fake.requests.lastWhere((r) => r.path == '/api/roll');
    expect((req.body as Map)['expression'], '1d6');
    final total = tester.widget<Text>(
      find.byKey(const Key('dice-result-total')),
    );
    expect(total.data, '4');
    // Expression field now shows 1d6.
    expect(find.text('1d6'), findsWidgets);
  });

  testWidgets('modifier updates the expression and server errors are shown', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onPost(
      '/api/roll',
      (o) async => jsonBody({'error': 'invalid expression'}, 400),
    );
    await pumpScreen(tester, const DiceScreen(), fake: fake, store: store);
    await tester.pumpAndSettle();

    await tester.tap(find.byTooltip('Raise modifier'));
    await tester.pump();
    expect(find.text('+1'), findsOneWidget);

    await tester.tap(find.byKey(const Key('dice-roll-button')));
    await tester.pumpAndSettle();

    final req = fake.requests.lastWhere((r) => r.path == '/api/roll');
    expect((req.body as Map)['expression'], '1d20+1');
    expect(find.byKey(const Key('dice-error')), findsOneWidget);
    expect(find.textContaining('Invalid expression'), findsOneWidget);
  });
}
