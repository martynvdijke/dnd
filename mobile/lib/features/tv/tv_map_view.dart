import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../app/theme.dart';
import '../../data/models/battlemap.dart';
import 'tv_models.dart';

Size tvLogicalMapSize(BattlemapMeta? meta) {
  final w = (meta?.width ?? 0) > 0 ? meta!.width.toDouble() : 800.0;
  final h = (meta?.height ?? 0) > 0 ? meta!.height.toDouble() : 600.0;
  return Size(w, h);
}

Size tvMapDisplaySize(Size viewport, Size logical, double zoom) {
  if (viewport.width <= 0 ||
      viewport.height <= 0 ||
      logical.width <= 0 ||
      logical.height <= 0) {
    return Size(logical.width * zoom, logical.height * zoom);
  }
  final fit = math.min(
    viewport.width / logical.width,
    viewport.height / logical.height,
  );
  final scale = (fit.isFinite && fit > 0 ? fit : 1.0) * zoom;
  return Size(logical.width * scale, logical.height * scale);
}

/// Read-only, fit-transformed battlemap for Android TV.
///
/// The map is fitted into the available viewport and panned/zoomed explicitly
/// by the D-pad handlers in the table screen (no gesture recognisers). Tokens
/// are painted before the fog overlay so hidden cells cover them, which is the
/// opposite of the phone battlemap's paint order.
class TvMapView extends StatelessWidget {
  final BattlemapState battlemap;
  final String mediaBaseUrl;
  final double zoom;
  final Offset pan;

  const TvMapView({
    super.key,
    required this.battlemap,
    required this.mediaBaseUrl,
    required this.zoom,
    required this.pan,
  });

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return LayoutBuilder(
      builder: (context, constraints) {
        final viewport = Size(constraints.maxWidth, constraints.maxHeight);
        final meta = battlemap.map;
        final logical = tvLogicalMapSize(meta);
        final display = tvMapDisplaySize(viewport, logical, zoom);
        final left = (viewport.width - display.width) / 2 + pan.dx;
        final top = (viewport.height - display.height) / 2 + pan.dy;

        final cols = meta != null && meta.gridSize > 0
            ? math.max(1, (logical.width / meta.gridSize).round())
            : 16;
        final rows = meta != null && meta.gridSize > 0
            ? math.max(1, (logical.height / meta.gridSize).round())
            : 12;
        final imageUrl = resolveTvMediaUrl(meta?.imageUrl ?? '', mediaBaseUrl);
        final fogGrid = meta?.fogGrid ?? const <List<int>>[];

        return SizedBox(
          width: viewport.width,
          height: viewport.height,
          child: ClipRect(
            key: const Key('tv-map-canvas'),
            child: Stack(
              children: [
                Positioned(
                  key: const Key('tv-map-surface'),
                  left: left,
                  top: top,
                  width: display.width,
                  height: display.height,
                  child: DecoratedBox(
                    position: DecorationPosition.foreground,
                    decoration: BoxDecoration(
                      border: Border.all(
                        color: p.gold.withValues(alpha: 0.45),
                        width: 2,
                      ),
                    ),
                    child: ClipRect(
                      child: Stack(
                        key: const Key('tv-map-layers'),
                        fit: StackFit.expand,
                        children: [
                          _mapBackground(
                            context,
                            imageUrl: imageUrl,
                            cols: cols,
                            rows: rows,
                          ),
                          // Tokens first, fog second: fog cells hide tokens.
                          ...battlemap.tokens.map(
                            (t) => _token(t, display, zoom, p),
                          ),
                          if (fogGrid.isNotEmpty)
                            Positioned.fill(
                              key: const Key('tv-fog-overlay'),
                              child: IgnorePointer(child: _fog(fogGrid)),
                            ),
                        ],
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }

  Widget _mapBackground(
    BuildContext context, {
    required String imageUrl,
    required int cols,
    required int rows,
  }) {
    final p = VillumPalette.of(context);
    final fallback = ColoredBox(
      color: const Color(0xFF2A2520),
      child: CustomPaint(
        painter: _TvGridPainter(
          cols: cols,
          rows: rows,
          color: p.gold.withValues(alpha: 0.16),
        ),
        child: const SizedBox.expand(),
      ),
    );
    if (imageUrl.isEmpty) return fallback;
    return Image.network(
      imageUrl,
      fit: BoxFit.fill,
      gaplessPlayback: true,
      errorBuilder: (_, _, _) => fallback,
    );
  }

  Widget _token(
    BattlemapToken token,
    Size display,
    double zoom,
    VillumPalette p,
  ) {
    final marker = 40.0 * zoom.clamp(1.0, 1.8);
    final cx = token.x.clamp(0.0, 1.0) * display.width;
    final cy = token.y.clamp(0.0, 1.0) * display.height;
    final color = _parseTokenColor(token.color, p.gold);
    return Positioned(
      key: Key('tv-token-${token.id}'),
      left: cx - marker / 2,
      top: cy - marker / 2,
      child: Semantics(
        label:
            'Token ${token.name} at ${(token.x * 100).round()}% '
            '${(token.y * 100).round()}%',
        child: SizedBox(
          width: marker,
          height: marker,
          child: Stack(
            clipBehavior: Clip.none,
            alignment: Alignment.center,
            children: [
              Container(
                width: marker,
                height: marker,
                decoration: BoxDecoration(
                  color: color,
                  shape: BoxShape.circle,
                  border: Border.all(
                    color: const Color(0xFF1A1410),
                    width: marker >= 34 ? 2.5 : 1.5,
                  ),
                ),
                alignment: Alignment.center,
                child: Text(
                  token.name.isNotEmpty
                      ? token.name.substring(0, 1).toUpperCase()
                      : '?',
                  style: TextStyle(
                    color: const Color(0xFF1A1410),
                    fontSize: marker * 0.42,
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ),
              if (token.name.isNotEmpty)
                Positioned(
                  top: marker + 2,
                  child: Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 5,
                      vertical: 1,
                    ),
                    decoration: BoxDecoration(
                      color: const Color(0xCC1A1410),
                      borderRadius: BorderRadius.circular(5),
                    ),
                    child: Text(
                      token.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: const TextStyle(
                        fontSize: 10,
                        height: 1.1,
                        color: Color(0xFFF5ECD7),
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _fog(List<List<int>> grid) {
    var cols = 0;
    for (final row in grid) {
      if (row.length > cols) cols = row.length;
    }
    if (cols == 0) return const SizedBox.shrink();
    final rows = grid.length;
    return LayoutBuilder(
      builder: (context, constraints) {
        return Stack(
          key: const Key('tv-fog-grid'),
          fit: StackFit.expand,
          children: [
            for (var r = 0; r < rows; r++)
              for (var c = 0; c < grid[r].length; c++)
                if (grid[r][c] == 1)
                  Positioned(
                    key: Key('tv-fog-cell-$r-$c'),
                    left: c * constraints.maxWidth / cols,
                    top: r * constraints.maxHeight / rows,
                    width: constraints.maxWidth / cols,
                    height: constraints.maxHeight / rows,
                    child: const ColoredBox(color: Color(0xD90A0805)),
                  ),
          ],
        );
      },
    );
  }
}

Color _parseTokenColor(String raw, Color fallback) {
  try {
    var hex = raw.trim().replaceFirst('#', '');
    if (hex.length == 6) hex = 'FF$hex';
    if (hex.length == 8) return Color(int.parse(hex, radix: 16));
  } catch (_) {
    // Fall through to the palette accent.
  }
  return fallback;
}

class _TvGridPainter extends CustomPainter {
  final int cols;
  final int rows;
  final Color color;

  const _TvGridPainter({
    required this.cols,
    required this.rows,
    required this.color,
  });

  @override
  void paint(Canvas canvas, Size size) {
    final paint = Paint()
      ..color = color
      ..strokeWidth = 1;
    for (var i = 1; i < cols; i++) {
      final x = size.width * i / cols;
      canvas.drawLine(Offset(x, 0), Offset(x, size.height), paint);
    }
    for (var i = 1; i < rows; i++) {
      final y = size.height * i / rows;
      canvas.drawLine(Offset(0, y), Offset(size.width, y), paint);
    }
  }

  @override
  bool shouldRepaint(covariant _TvGridPainter oldDelegate) =>
      oldDelegate.cols != cols ||
      oldDelegate.rows != rows ||
      oldDelegate.color != color;
}
