import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/api_client.dart';
import '../../core/providers.dart';
import '../shared/states.dart';
import 'tv_map_view.dart';
import 'tv_models.dart';
import 'tv_providers.dart';

String _tvErrorMessage(Object e) {
  if (e is ApiException && e.message.isNotEmpty) return e.message;
  return e
      .toString()
      .replaceFirst(RegExp(r'^ApiException\(\d+\):\s*'), '')
      .trim();
}

class TvTableScreen extends ConsumerStatefulWidget {
  final int campaignId;
  final VoidCallback onChangeCampaign;

  const TvTableScreen({
    super.key,
    required this.campaignId,
    required this.onChangeCampaign,
  });

  @override
  ConsumerState<TvTableScreen> createState() => _TvTableScreenState();
}

class _TvTableScreenState extends ConsumerState<TvTableScreen> {
  static const double _panStep = 48;
  static const double _zoomStep = 1.2;
  static const double _minZoom = 1;
  static const double _maxZoom = 4;

  double _zoom = 1;
  Offset _pan = Offset.zero;
  Size _viewport = Size.zero;
  bool _viewportReady = false;

  final FocusNode _mapFocusNode = FocusNode(debugLabel: 'tv-map');
  final FocusNode _trayFirstFocusNode = FocusNode(
    debugLabel: 'tv-tray-change-campaign',
  );

  @override
  void dispose() {
    _mapFocusNode.dispose();
    _trayFirstFocusNode.dispose();
    super.dispose();
  }

  Size _logicalMapSize() {
    final data = ref.read(tvTableProvider(widget.campaignId)).value;
    return tvLogicalMapSize(data?.battlemap.map);
  }

  Offset _clampPan(Offset candidate) {
    if (!_viewportReady) return candidate;
    final display = tvMapDisplaySize(_viewport, _logicalMapSize(), _zoom);
    final maxX = math.max(_viewport.width, display.width) * 0.6;
    final maxY = math.max(_viewport.height, display.height) * 0.6;
    return Offset(
      candidate.dx.clamp(-maxX, maxX).toDouble(),
      candidate.dy.clamp(-maxY, maxY).toDouble(),
    );
  }

  void _panBy(double dx, double dy) {
    setState(() {
      _pan = _clampPan(_pan + Offset(dx, dy));
    });
  }

  void _zoomBy(double factor) {
    setState(() {
      _zoom = (_zoom * factor).clamp(_minZoom, _maxZoom).toDouble();
      if (_zoom <= _minZoom) {
        _pan = Offset.zero;
      } else {
        _pan = _clampPan(_pan);
      }
    });
  }

  void _resetView() {
    setState(() {
      _zoom = 1;
      _pan = Offset.zero;
    });
  }

  void _focusMap() {
    if (_mapFocusNode.canRequestFocus) _mapFocusNode.requestFocus();
  }

  /// Android system Back (and remote Back) always returns focus to the map.
  void _returnFocusToMap() {
    if (!_mapFocusNode.hasFocus) _focusMap();
  }

  KeyEventResult _onMapKeyEvent(FocusNode node, KeyEvent event) {
    if (event is! KeyDownEvent && event is! KeyRepeatEvent) {
      return KeyEventResult.ignored;
    }
    final key = event.logicalKey;
    if (key == LogicalKeyboardKey.arrowLeft) {
      _panBy(-_panStep, 0);
      return KeyEventResult.handled;
    }
    if (key == LogicalKeyboardKey.arrowRight) {
      _panBy(_panStep, 0);
      return KeyEventResult.handled;
    }
    if (key == LogicalKeyboardKey.arrowUp) {
      _panBy(0, -_panStep);
      return KeyEventResult.handled;
    }
    if (key == LogicalKeyboardKey.arrowDown) {
      _panBy(0, _panStep);
      return KeyEventResult.handled;
    }
    if (key == LogicalKeyboardKey.select ||
        key == LogicalKeyboardKey.enter ||
        key == LogicalKeyboardKey.numpadEnter ||
        key == LogicalKeyboardKey.gameButtonA) {
      _trayFirstFocusNode.requestFocus();
      return KeyEventResult.handled;
    }
    return KeyEventResult.ignored;
  }

  KeyEventResult _onRootKeyEvent(FocusNode node, KeyEvent event) {
    if (event is! KeyDownEvent && event is! KeyRepeatEvent) {
      return KeyEventResult.ignored;
    }
    final key = event.logicalKey;
    if (key == LogicalKeyboardKey.goBack ||
        key == LogicalKeyboardKey.escape ||
        key == LogicalKeyboardKey.browserBack) {
      // Back always returns focus to the map, including from the tray.
      _returnFocusToMap();
      return KeyEventResult.handled;
    }
    if (key == LogicalKeyboardKey.add ||
        key == LogicalKeyboardKey.equal ||
        key == LogicalKeyboardKey.numpadAdd ||
        key == LogicalKeyboardKey.mediaFastForward) {
      _zoomBy(_zoomStep);
      return KeyEventResult.handled;
    }
    if (key == LogicalKeyboardKey.minus ||
        key == LogicalKeyboardKey.numpadSubtract ||
        key == LogicalKeyboardKey.mediaRewind) {
      _zoomBy(1 / _zoomStep);
      return KeyEventResult.handled;
    }
    return KeyEventResult.ignored;
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final async = ref.watch(tvTableProvider(widget.campaignId));
    final data = async.value;
    final campaignName = data?.table.campaign.name ?? '';
    final serverUrl = ref.watch(serverUrlProvider);

    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (didPop, _) {
        if (didPop) return;
        _returnFocusToMap();
      },
      child: Scaffold(
        backgroundColor: p.background,
        body: SafeArea(
          child: Focus(
            key: const Key('tv-table-root-focus'),
            canRequestFocus: false,
            onKeyEvent: _onRootKeyEvent,
            child: LayoutBuilder(
              builder: (context, constraints) {
                final railWidth = constraints.maxWidth < 720 ? 200.0 : 320.0;
                return Stack(
                  children: [
                    Positioned.fill(
                      child: Padding(
                        padding: EdgeInsets.fromLTRB(8, 8, railWidth + 24, 88),
                        child: async.when(
                          loading: () =>
                              const LoadingState(message: 'Loading table…'),
                          error: (e, _) => ErrorState(
                            message: _tvErrorMessage(e),
                            onRetry: () => ref.invalidate(
                              tvTableProvider(widget.campaignId),
                            ),
                          ),
                          data: (data) {
                            return Focus(
                              key: const Key('tv-map-focus'),
                              focusNode: _mapFocusNode,
                              autofocus: true,
                              onKeyEvent: _onMapKeyEvent,
                              child: LayoutBuilder(
                                builder: (context, mapConstraints) {
                                  _viewport = Size(
                                    mapConstraints.maxWidth,
                                    mapConstraints.maxHeight,
                                  );
                                  _viewportReady = true;
                                  return TvMapView(
                                    battlemap: data.battlemap,
                                    mediaBaseUrl: serverUrl,
                                    zoom: _zoom,
                                    pan: _pan,
                                  );
                                },
                              ),
                            );
                          },
                        ),
                      ),
                    ),
                    if (campaignName.isNotEmpty)
                      Positioned(
                        left: 18,
                        top: 16,
                        child: IgnorePointer(
                          child: Container(
                            key: const Key('tv-campaign-title'),
                            padding: const EdgeInsets.symmetric(
                              horizontal: 12,
                              vertical: 7,
                            ),
                            decoration: BoxDecoration(
                              color: p.imageScrim.withValues(alpha: 0.82),
                              borderRadius: BorderRadius.circular(10),
                              border: Border.all(
                                color: p.gold.withValues(alpha: 0.35),
                              ),
                            ),
                            child: Text(
                              campaignName,
                              style: GoogleFonts.cinzel(
                                fontSize: 15,
                                fontWeight: FontWeight.w700,
                                color: p.textPrimary,
                              ),
                            ),
                          ),
                        ),
                      ),
                    if (data != null)
                      Positioned(
                        top: 16,
                        right: 16,
                        bottom: 92,
                        width: railWidth,
                        child: _InitiativeRail(state: data.table),
                      ),
                    Positioned(
                      left: 0,
                      right: 0,
                      bottom: 12,
                      child: Center(child: _tray(context)),
                    ),
                  ],
                );
              },
            ),
          ),
        ),
      ),
    );
  }

  Widget _tray(BuildContext context) {
    final p = VillumPalette.of(context);
    return Container(
      key: const Key('tv-tray'),
      constraints: const BoxConstraints(maxWidth: 940),
      margin: const EdgeInsets.symmetric(horizontal: 12),
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(
        color: p.card.withValues(alpha: 0.94),
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: p.gold.withValues(alpha: 0.35)),
      ),
      child: Wrap(
        alignment: WrapAlignment.center,
        crossAxisAlignment: WrapCrossAlignment.center,
        spacing: 8,
        runSpacing: 6,
        children: [
          FilledButton.icon(
            key: const Key('tv-tray-change-campaign'),
            focusNode: _trayFirstFocusNode,
            onPressed: widget.onChangeCampaign,
            icon: const Icon(Icons.swap_horiz, size: 18),
            label: const Text('Change campaign'),
          ),
          OutlinedButton.icon(
            key: const Key('tv-tray-zoom-in'),
            onPressed: () => _zoomBy(_zoomStep),
            icon: const Icon(Icons.zoom_in, size: 18),
            label: const Text('Zoom in'),
          ),
          OutlinedButton.icon(
            key: const Key('tv-tray-zoom-out'),
            onPressed: () => _zoomBy(1 / _zoomStep),
            icon: const Icon(Icons.zoom_out, size: 18),
            label: const Text('Zoom out'),
          ),
          OutlinedButton.icon(
            key: const Key('tv-tray-reset'),
            onPressed: _resetView,
            icon: const Icon(Icons.center_focus_strong, size: 18),
            label: const Text('Reset'),
          ),
          OutlinedButton.icon(
            key: const Key('tv-tray-back-to-map'),
            onPressed: _focusMap,
            icon: const Icon(Icons.map_outlined, size: 18),
            label: const Text('Back to map'),
          ),
        ],
      ),
    );
  }
}

class _InitiativeRail extends StatelessWidget {
  final TvTableState state;
  const _InitiativeRail({required this.state});

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final combat = state.combat;
    return ExcludeFocus(
      child: Container(
        key: const Key('tv-initiative-rail'),
        decoration: BoxDecoration(
          color: p.card.withValues(alpha: 0.94),
          borderRadius: BorderRadius.circular(14),
          border: Border.all(color: p.gold.withValues(alpha: 0.35)),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 10, 12, 8),
              child: Row(
                children: [
                  Icon(Icons.format_list_numbered, size: 16, color: p.gold),
                  const SizedBox(width: 6),
                  Expanded(
                    child: Text(
                      'INITIATIVE',
                      style: GoogleFonts.cinzel(
                        fontSize: 11,
                        fontWeight: FontWeight.w800,
                        letterSpacing: 1.1,
                        color: p.goldLight,
                      ),
                    ),
                  ),
                  Text(
                    '${combat.length}',
                    style: GoogleFonts.lora(
                      fontSize: 12,
                      color: p.textSecondary,
                    ),
                  ),
                ],
              ),
            ),
            Divider(height: 1, color: p.border),
            Expanded(
              child: combat.isEmpty
                  ? Center(
                      child: Padding(
                        padding: const EdgeInsets.all(12),
                        child: Text(
                          'No combatants',
                          key: const Key('tv-initiative-empty'),
                          style: GoogleFonts.lora(
                            fontSize: 12,
                            color: p.textSecondary,
                          ),
                        ),
                      ),
                    )
                  : ListView.builder(
                      key: const Key('tv-initiative-list'),
                      padding: const EdgeInsets.fromLTRB(8, 8, 8, 8),
                      itemCount: combat.length,
                      itemBuilder: (context, index) =>
                          _CombatantCard(entry: combat[index]),
                    ),
            ),
          ],
        ),
      ),
    );
  }
}

class _CombatantCard extends StatelessWidget {
  final TvCombatant entry;
  const _CombatantCard({required this.entry});

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final ratio = entry.hpMax > 0
        ? (entry.hpCurrent / entry.hpMax).clamp(0.0, 1.0).toDouble()
        : 0.0;
    final hpColor = p.hpForHp(entry.hpCurrent, entry.hpMax);
    return Container(
      key: Key('tv-combatant-${entry.id}'),
      margin: const EdgeInsets.only(bottom: 6),
      padding: const EdgeInsets.fromLTRB(9, 8, 9, 8),
      decoration: BoxDecoration(
        color: entry.isCurrent ? p.gold.withValues(alpha: 0.16) : p.elevated,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(
          color: entry.isCurrent ? p.gold : p.border,
          width: entry.isCurrent ? 1.6 : 1,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(
                width: 28,
                height: 28,
                alignment: Alignment.center,
                decoration: BoxDecoration(
                  color: entry.isCurrent ? p.goldFill : p.card,
                  shape: BoxShape.circle,
                  border: Border.all(color: p.gold.withValues(alpha: 0.45)),
                ),
                child: Text(
                  '${entry.initiative}',
                  style: GoogleFonts.cinzel(
                    fontSize: 12,
                    fontWeight: FontWeight.w800,
                    color: entry.isCurrent ? p.onGold : p.textPrimary,
                  ),
                ),
              ),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  entry.name.isEmpty ? 'Unnamed' : entry.name,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: GoogleFonts.cinzel(
                    fontSize: 13,
                    fontWeight: FontWeight.w700,
                    color: p.textPrimary,
                  ),
                ),
              ),
              if (entry.isCurrent) ...[
                const SizedBox(width: 6),
                Container(
                  key: Key('tv-current-turn-${entry.id}'),
                  padding: const EdgeInsets.symmetric(
                    horizontal: 6,
                    vertical: 2,
                  ),
                  decoration: BoxDecoration(
                    color: p.goldFill,
                    borderRadius: BorderRadius.circular(6),
                  ),
                  child: Text(
                    'NOW',
                    style: GoogleFonts.cinzel(
                      fontSize: 9,
                      fontWeight: FontWeight.w800,
                      letterSpacing: 0.6,
                      color: p.onGold,
                    ),
                  ),
                ),
              ],
            ],
          ),
          const SizedBox(height: 6),
          Row(
            children: [
              Expanded(
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(3),
                  child: SizedBox(
                    height: 5,
                    child: Stack(
                      fit: StackFit.expand,
                      children: [
                        ColoredBox(color: p.inset),
                        FractionallySizedBox(
                          alignment: Alignment.centerLeft,
                          widthFactor: ratio,
                          child: ColoredBox(color: hpColor),
                        ),
                      ],
                    ),
                  ),
                ),
              ),
              const SizedBox(width: 6),
              Text(
                'HP ${entry.hpCurrent}/${entry.hpMax}',
                style: GoogleFonts.lora(fontSize: 11, color: p.textSecondary),
              ),
              const SizedBox(width: 8),
              Text(
                'AC ${entry.ac}',
                style: GoogleFonts.lora(fontSize: 11, color: p.textSecondary),
              ),
            ],
          ),
          if (entry.conditions.isNotEmpty) ...[
            const SizedBox(height: 5),
            Text(
              entry.conditions.join(', '),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: GoogleFonts.lora(fontSize: 11, color: p.goldLight),
            ),
          ],
        ],
      ),
    );
  }
}
