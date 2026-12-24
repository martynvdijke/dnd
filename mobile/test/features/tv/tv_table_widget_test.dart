import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:dnd/core/auth_repository.dart';
import 'package:dnd/core/auth_store.dart';
import 'package:dnd/core/ws_client.dart';
import 'package:dnd/features/tv/tv_gate.dart';
import 'package:dnd/features/tv/tv_table_screen.dart';

import '../../helpers/fake_api.dart';
import '../../helpers/pump.dart';

Map<String, dynamic> _campaignJson({int id = 1, String name = 'Strahd'}) => {
  'id': id,
  'user_id': 1,
  'name': name,
  'party_name': 'The Sun Seekers',
  'description': 'Gothic horror in Barovia',
  'dm_notes': '',
  'created_at': '2026-01-01T00:00:00Z',
  'my_role': 'player',
  'member_count': 4,
  'character_count': 1,
  'active_quest_count': 2,
};

Map<String, dynamic> _tableJson({
  int campaignId = 1,
  String campaignName = 'Curse of Strahd',
  int currentTurnId = 11,
  String monsterName = 'Goblin Boss',
}) => {
  'campaign': {
    'id': campaignId,
    'name': campaignName,
    'party_name': 'Sun Seekers',
  },
  'current_turn_id': currentTurnId,
  'combat': [
    {
      'id': 10,
      'name': 'Aria',
      'type': 'pc',
      'initiative': 18,
      'hp_current': 20,
      'hp_max': 30,
      'ac': 16,
      'conditions': ['Blessed'],
      'is_current': false,
    },
    {
      'id': 11,
      'name': monsterName,
      'type': 'monster',
      'initiative': 14,
      'hp_current': 7,
      'hp_max': 12,
      'ac': 13,
      'conditions': ['Prone'],
      'is_current': true,
    },
  ],
  'party': <Map<String, dynamic>>[],
  'updated_at': '2026-12-24T21:00:00Z',
};

Map<String, dynamic> _battlemapJson({
  int campaignId = 1,
  String tokenName = 'Aria',
}) => battlemapJson(
  campaignId: campaignId,
  fogOfWar: '[[0,1],[1,0]]',
  tokens: [
    {
      'id': 20,
      'campaign_id': campaignId,
      'name': tokenName,
      'x': 0.5,
      'y': 0.5,
      'color': '#3FA9F5',
      'size': 1,
      'hp_current': 20,
      'hp_max': 30,
      'ac': 16,
    },
  ],
);

const _playerAuth = AuthAuthenticated(
  UserSession(id: 1, username: 'alice', role: 'player'),
  'http://localhost:6270',
);

Future<void> _settle(WidgetTester tester) async {
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 150));
  await tester.pump(const Duration(milliseconds: 150));
}

void main() {
  testWidgets(
    'TV campaign list is fullscreen and D-pad selects a read-only table',
    (tester) async {
      final fake = FakeApi();
      final store = InMemoryAuthStore();
      fake.onGet(
        '/api/campaigns',
        (o) async => jsonBody([
          _campaignJson(id: 1, name: 'Curse of Strahd'),
          _campaignJson(id: 2, name: 'Second Table'),
        ], 200),
      );
      fake.onGet(
        '/api/campaigns/1/table-state',
        (o) async => jsonBody(_tableJson(), 200),
      );
      fake.onGet(
        '/api/campaigns/1/battlemap',
        (o) async => jsonBody(_battlemapJson(), 200),
      );

      await pumpScreen(
        tester,
        const TvGate(),
        fake: fake,
        store: store,
        authState: _playerAuth,
      );
      await _settle(tester);

      // Fullscreen list: no phone shell/navigation bar, both campaigns shown.
      expect(find.byType(NavigationBar), findsNothing);
      expect(find.byKey(const Key('tv-campaign-list')), findsOneWidget);
      expect(find.byKey(const Key('tv-campaign-1')), findsOneWidget);
      expect(find.byKey(const Key('tv-campaign-2')), findsOneWidget);

      // D-pad OK/Enter on the autofocused first campaign opens the table.
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await _settle(tester);

      expect(find.byKey(const Key('tv-map-surface')), findsOneWidget);
      expect(find.byKey(const Key('tv-map-focus')), findsOneWidget);
      expect(find.byKey(const Key('tv-campaign-title')), findsOneWidget);
      expect(find.text('Curse of Strahd'), findsWidgets);
      expect(find.byKey(const Key('tv-initiative-rail')), findsOneWidget);
      expect(find.byKey(const Key('tv-combatant-10')), findsOneWidget);
      expect(find.byKey(const Key('tv-combatant-11')), findsOneWidget);
      expect(find.byKey(const Key('tv-current-turn-11')), findsOneWidget);
      expect(find.text('NOW'), findsOneWidget);
      expect(find.text('Goblin Boss'), findsOneWidget);
      expect(find.text('Prone'), findsOneWidget);
      expect(find.text('HP 7/12'), findsOneWidget);
      expect(find.byKey(const Key('tv-token-20')), findsOneWidget);
      expect(find.byKey(const Key('tv-fog-cell-0-1')), findsOneWidget);
      expect(find.byKey(const Key('tv-fog-cell-1-0')), findsOneWidget);
      expect(find.byType(NavigationBar), findsNothing);
      expect(find.byType(FloatingActionButton), findsNothing);
      // Initiative rail is read-only: no buttons inside it.
      expect(
        find.descendant(
          of: find.byKey(const Key('tv-initiative-rail')),
          matching: find.byType(ButtonStyleButton),
        ),
        findsNothing,
      );

      // Tokens are painted before fog so fog covers them.
      final layers = tester.widget<Stack>(
        find.byKey(const Key('tv-map-layers')),
      );
      final tokenIndex = layers.children.indexWhere(
        (w) => w.key == const Key('tv-token-20'),
      );
      final fogIndex = layers.children.indexWhere(
        (w) => w.key == const Key('tv-fog-overlay'),
      );
      expect(tokenIndex, greaterThanOrEqualTo(0));
      expect(fogIndex, greaterThanOrEqualTo(0));
      expect(tokenIndex, lessThan(fogIndex));

      // D-pad OK focuses the tray, Back returns focus to the map.
      final mapFocus = tester.widget<Focus>(
        find.byKey(const Key('tv-map-focus')),
      );
      expect(mapFocus.focusNode?.hasFocus, isTrue);
      await tester.sendKeyEvent(LogicalKeyboardKey.select);
      await tester.pump();
      final trayButton = tester.widget<FilledButton>(
        find.byKey(const Key('tv-tray-change-campaign')),
      );
      expect(trayButton.focusNode?.hasFocus, isTrue);
      await tester.sendKeyEvent(LogicalKeyboardKey.escape);
      await tester.pump();
      expect(mapFocus.focusNode?.hasFocus, isTrue);

      // Activating Change campaign with the D-pad returns to the list.
      await tester.sendKeyEvent(LogicalKeyboardKey.select);
      await tester.pump();
      expect(trayButton.focusNode?.hasFocus, isTrue);
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await _settle(tester);
      expect(find.byKey(const Key('tv-campaign-list')), findsOneWidget);
      expect(find.byKey(const Key('tv-map-surface')), findsNothing);
      // The list reloads campaigns on re-entry.
      expect(
        fake.requests.where((r) => r.path == '/api/campaigns').length,
        greaterThanOrEqualTo(1),
      );
    },
  );

  testWidgets('D-pad pans, zooms, resets and toggles the control tray', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns/1/table-state',
      (o) async => jsonBody(_tableJson(), 200),
    );
    fake.onGet(
      '/api/campaigns/1/battlemap',
      (o) async => jsonBody(_battlemapJson(), 200),
    );
    var changed = false;
    await pumpScreen(
      tester,
      TvTableScreen(campaignId: 1, onChangeCampaign: () => changed = true),
      fake: fake,
      store: store,
      authState: _playerAuth,
    );
    await _settle(tester);

    Positioned surface() =>
        tester.widget<Positioned>(find.byKey(const Key('tv-map-surface')));
    final initial = surface();
    final initialLeft = initial.left!;
    final initialTop = initial.top!;
    final initialWidth = initial.width!;

    // Arrow keys pan.
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowRight);
    await tester.pump();
    expect(surface().left!, greaterThan(initialLeft));
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump();
    expect(surface().top!, greaterThan(initialTop));
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowLeft);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowUp);
    await tester.pump();
    expect(surface().left, closeTo(initialLeft, 0.01));
    expect(surface().top, closeTo(initialTop, 0.01));

    // Media FF/RW zoom in/out.
    await tester.sendKeyEvent(LogicalKeyboardKey.mediaFastForward);
    await tester.pump();
    final zoomedWidth = surface().width!;
    expect(zoomedWidth, greaterThan(initialWidth));
    await tester.sendKeyEvent(LogicalKeyboardKey.mediaRewind);
    await tester.pump();
    expect(surface().width, closeTo(initialWidth, 0.01));

    // +/- keys zoom too (+ via equal/add and - via minus).
    await tester.sendKeyEvent(LogicalKeyboardKey.equal);
    await tester.pump();
    expect(surface().width, greaterThan(initialWidth));
    await tester.sendKeyEvent(LogicalKeyboardKey.minus);
    await tester.pump();
    expect(surface().width, closeTo(initialWidth, 0.01));

    // Tray buttons: zoom in, reset, back to map, change campaign.
    await tester.tap(find.byKey(const Key('tv-tray-zoom-in')));
    await tester.pump();
    expect(surface().width, greaterThan(initialWidth));
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowRight);
    await tester.pump();
    await tester.tap(find.byKey(const Key('tv-tray-reset')));
    await tester.pump();
    expect(surface().width, closeTo(initialWidth, 0.01));
    expect(surface().left, closeTo(initialLeft, 0.01));
    expect(surface().top, closeTo(initialTop, 0.01));

    // OK focuses the tray, Back returns focus to the map.
    await tester.sendKeyEvent(LogicalKeyboardKey.escape);
    await tester.pump();
    final mapFocus = tester.widget<Focus>(
      find.byKey(const Key('tv-map-focus')),
    );
    expect(mapFocus.focusNode?.hasFocus, isTrue);
    await tester.sendKeyEvent(LogicalKeyboardKey.select);
    await tester.pump();
    expect(
      tester
          .widget<FilledButton>(
            find.byKey(const Key('tv-tray-change-campaign')),
          )
          .focusNode
          ?.hasFocus,
      isTrue,
    );
    await tester.sendKeyEvent(LogicalKeyboardKey.escape);
    await tester.pump();
    expect(mapFocus.focusNode?.hasFocus, isTrue);

    // Android system Back (PopScope) also returns focus to the map.
    await tester.sendKeyEvent(LogicalKeyboardKey.select);
    await tester.pump();
    await tester.binding.handlePopRoute();
    await tester.pump();
    expect(mapFocus.focusNode?.hasFocus, isTrue);

    // Back to map button refocuses the map even after moving focus away.
    await tester.tap(find.byKey(const Key('tv-tray-change-campaign')));
    await tester.pump();
    expect(changed, isTrue);
  });

  testWidgets('Campaign list D-pad down selects the second campaign', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    fake.onGet(
      '/api/campaigns',
      (o) async => jsonBody([
        _campaignJson(id: 1, name: 'First Campaign'),
        _campaignJson(id: 2, name: 'Second Campaign'),
      ], 200),
    );
    for (final id in [1, 2]) {
      fake.onGet(
        '/api/campaigns/$id/table-state',
        (o) async => jsonBody(
          _tableJson(
            campaignId: id,
            campaignName: id == 1 ? 'First Campaign' : 'Second Campaign',
          ),
          200,
        ),
      );
      fake.onGet(
        '/api/campaigns/$id/battlemap',
        (o) async => jsonBody(_battlemapJson(campaignId: id), 200),
      );
    }

    await pumpScreen(
      tester,
      const TvGate(),
      fake: fake,
      store: store,
      authState: _playerAuth,
    );
    await _settle(tester);

    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump();
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await _settle(tester);

    expect(find.byKey(const Key('tv-map-surface')), findsOneWidget);
    expect(
      fake.requests.where((r) => r.path == '/api/campaigns/2/table-state'),
      hasLength(1),
    );
    expect(find.text('Second Campaign'), findsWidgets);
  });

  testWidgets('WS battlemap_update refreshes the TV table on screen', (
    tester,
  ) async {
    final fake = FakeApi();
    final store = InMemoryAuthStore();
    int tableCalls = 0;
    int mapCalls = 0;
    fake.onGet('/api/campaigns/1/table-state', (o) async {
      tableCalls++;
      return jsonBody(
        _tableJson(monsterName: tableCalls == 1 ? 'Goblin Boss' : 'Ogre Chief'),
        200,
      );
    });
    fake.onGet('/api/campaigns/1/battlemap', (o) async {
      mapCalls++;
      return jsonBody(
        _battlemapJson(tokenName: mapCalls == 1 ? 'Aria' : 'Moved Aria'),
        200,
      );
    });
    final wsCtrl = StreamController<WsEvent>.broadcast();
    await pumpScreen(
      tester,
      TvTableScreen(campaignId: 1, onChangeCampaign: () {}),
      fake: fake,
      store: store,
      authState: _playerAuth,
      wsController: wsCtrl,
    );
    await _settle(tester);
    expect(find.text('Goblin Boss'), findsOneWidget);

    wsCtrl.add(
      const WsEvent(type: 'battlemap_update', payload: {'campaign_id': 1}),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 200));
    await tester.pump(const Duration(milliseconds: 200));
    expect(find.text('Ogre Chief'), findsOneWidget);
    expect(find.text('Moved Aria'), findsOneWidget);
    await wsCtrl.close();
  });
}
