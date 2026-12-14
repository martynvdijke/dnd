import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dnd/features/compendium/compendium_screen.dart';

import '../helpers/fake_api.dart';
import '../helpers/pump.dart';

void main() {
  testWidgets('opening a result loads the full detail from the server', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet('/api/compendium/search', (o) async {
      return jsonBody([
        {
          'type': 'spell',
          'id': 1,
          'name': 'Fireball',
          'subtype': 'Evocation',
          'level': 3,
        },
      ], 200);
    });
    fake.onGet('/api/compendium/spells', (o) async {
      return jsonBody([
        {
          'id': 1,
          'name': 'Fireball',
          'level': 3,
          'school': 'Evocation',
          'casting_time': '1 action',
          'range': '150 feet',
          'components': 'V, S, M',
          'duration': 'Instantaneous',
          'description': 'A bright streak flashes from your pointing finger.',
          'higher_levels': 'Damage increases by 1d6 per slot level above 3rd.',
          'classes': '["Sorcerer","Wizard"]',
          'source_page': 'PHB p.241',
        },
      ], 200);
    });
    await pumpScreen(
      tester,
      const CompendiumScreen(),
      fake: fake,
      store: store,
    );
    await tester.enterText(find.byType(TextField), 'fire');
    await tester.pump(const Duration(milliseconds: 300));
    await tester.pump(const Duration(milliseconds: 50));
    expect(find.text('Fireball'), findsOneWidget);

    await tester.tap(find.text('Fireball'));
    await tester.pumpAndSettle();

    final detailReq = fake.requests.firstWhere(
      (r) => r.path == '/api/compendium/spells',
    );
    expect(detailReq.queryParams?['q'], 'Fireball');
    expect(find.textContaining('A bright streak flashes'), findsOneWidget);
    expect(find.textContaining('Damage increases by 1d6'), findsOneWidget);
    expect(find.text('PHB p.241'), findsOneWidget);
    expect(find.text('CASTING TIME'), findsOneWidget);
  });
}
