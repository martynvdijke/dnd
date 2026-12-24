import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/providers.dart';
import '../../core/ws_client.dart';
import '../../data/api/battlemap_api.dart';
import 'table_state_api.dart';
import 'tv_models.dart';

final tableStateApiProvider = Provider<TableStateApi>(
  (ref) => TableStateApi(ref.watch(apiClientProvider)),
);

class TvTableData {
  final TvTableState table;
  final BattlemapState battlemap;
  const TvTableData({required this.table, required this.battlemap});
}

/// Loads the campaign's read-only table snapshot and battlemap together and
/// keeps both fresh from campaign-scoped websocket invalidation events.
class TvTableController extends AsyncNotifier<TvTableData> {
  final int arg;
  TvTableController(this.arg);

  bool _refreshing = false;
  bool _pendingRefresh = false;

  Future<TvTableData> _fetch() async {
    final client = ref.read(apiClientProvider);
    final tableFuture = ref.read(tableStateApiProvider).get(arg);
    final mapFuture = BattlemapApi(client).get(arg);
    return TvTableData(table: await tableFuture, battlemap: await mapFuture);
  }

  @override
  Future<TvTableData> build() async {
    ref.listen(wsEventsProvider, (prev, next) {
      final event = next.value;
      if (event == null) return;
      if (event.type != 'battlemap_update' && event.type != 'combat_update') {
        return;
      }
      if (!_matchesCampaign(event)) return;
      unawaited(_refreshFromEvent());
    });
    return _fetch();
  }

  bool _matchesCampaign(WsEvent event) {
    final raw = event.payload['campaign_id'];
    if (raw is num) return raw.toInt() == arg;
    return int.tryParse('${raw ?? ''}') == arg;
  }

  Future<void> _refreshFromEvent() async {
    if (_refreshing) {
      _pendingRefresh = true;
      return;
    }
    _refreshing = true;
    do {
      _pendingRefresh = false;
      try {
        final next = await _fetch();
        if (!ref.mounted) break;
        state = AsyncData(next);
      } catch (_) {
        // Keep the last good snapshot when a background refetch fails.
      }
    } while (_pendingRefresh && ref.mounted);
    _refreshing = false;
  }

  Future<void> refresh() async {
    state = const AsyncLoading<TvTableData>();
    try {
      final next = await _fetch();
      if (!ref.mounted) return;
      state = AsyncData(next);
    } catch (e, st) {
      if (!ref.mounted) return;
      state = AsyncError(e, st);
    }
  }
}

final tvTableProvider =
    AsyncNotifierProvider.family<TvTableController, TvTableData, int>(
      (arg) => TvTableController(arg),
      retry: (_, _) => null,
    );
