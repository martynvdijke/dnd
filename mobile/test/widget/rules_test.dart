import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dnd/features/rules/rules_screen.dart';

import '../helpers/fake_api.dart';
import '../helpers/pump.dart';

void main() {
  testWidgets('loads sections, expands the first, and filters client-side', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    int calls = 0;
    fake.onGet('/api/quickref', (o) async {
      calls++;
      return jsonBody([
        {
          'title': 'Conditions',
          'icon': 'fa-face-dizzy',
          'entries': [
            {
              'name': 'Blinded',
              'description': 'A blinded creature cannot see.',
              'source': 'PHB p.290',
            },
            {
              'name': 'Charmed',
              'description': 'A charmed creature cannot attack.',
              'source': 'PHB p.290',
            },
          ],
        },
        {
          'title': 'Skills',
          'icon': 'fa-star',
          'entries': [
            {
              'name': 'Stealth (DEX)',
              'description': 'Move silently and hide.',
              'source': 'PHB p.177',
            },
          ],
        },
      ], 200);
    });
    await pumpScreen(tester, const RulesScreen(), fake: fake, store: store);
    await tester.pumpAndSettle();

    expect(calls, 1);
    expect(find.text('Conditions'), findsOneWidget);
    expect(find.text('Blinded'), findsOneWidget);
    // The second section starts collapsed.
    expect(find.text('Stealth (DEX)'), findsNothing);

    await tester.enterText(find.byKey(const Key('rules-search')), 'stealth');
    await tester.pumpAndSettle();
    expect(calls, 1, reason: 'search is filtered client-side');
    expect(find.text('Stealth (DEX)'), findsOneWidget);
    expect(find.text('Blinded'), findsNothing);

    await tester.enterText(find.byKey(const Key('rules-search')), 'zzzz');
    await tester.pumpAndSettle();
    expect(find.text('No rules match'), findsOneWidget);
  });

  testWidgets('error state retries the request', (tester) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    int calls = 0;
    fake.onGet('/api/quickref', (o) async {
      calls++;
      if (calls == 1) return jsonBody({'error': 'boom'}, 500);
      return jsonBody([
        {
          'title': 'Cover',
          'icon': 'fa-shield',
          'entries': [
            {'name': 'Half Cover', 'description': '+2 AC.', 'source': ''},
          ],
        },
      ], 200);
    });
    await pumpScreen(tester, const RulesScreen(), fake: fake, store: store);
    await tester.pumpAndSettle();
    expect(find.text('Something went wrong'), findsOneWidget);
    await tester.tap(find.text('Retry'));
    await tester.pumpAndSettle();
    expect(find.text('Cover'), findsOneWidget);
    expect(find.text('Half Cover'), findsOneWidget);
  });
}
