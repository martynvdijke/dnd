import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/api_client.dart';
import '../../core/providers.dart';
import '../../data/api/dice_api.dart';
import '../../data/models/dice.dart';
import '../shared/section_header.dart';

/// A table-side dice tray: quick standard dice, count and modifier controls,
/// free-form expression entry, a full breakdown of the latest roll and the
/// session's roll history.
///
/// Deep-linkable at `/dice` and pushed above the tab shell.
class DiceScreen extends ConsumerStatefulWidget {
  const DiceScreen({super.key});

  @override
  ConsumerState<DiceScreen> createState() => _DiceScreenState();
}

class _HistoryRoll {
  final DiceRollResult result;
  final DateTime at;
  const _HistoryRoll(this.result, this.at);
}

class _DiceScreenState extends ConsumerState<DiceScreen> {
  static const _dieSides = [4, 6, 8, 10, 12, 20, 100];

  final _exprCtrl = TextEditingController(text: '1d20');
  int _count = 1;
  int _modifier = 0;
  int _sides = 20;
  bool _rolling = false;
  DiceRollResult? _result;
  String? _error;
  final List<_HistoryRoll> _history = [];

  @override
  void dispose() {
    _exprCtrl.dispose();
    super.dispose();
  }

  String _buildExpression() {
    final base = '${_count}d$_sides';
    if (_modifier > 0) return '$base+$_modifier';
    if (_modifier < 0) return '$base$_modifier';
    return base;
  }

  void _syncExpression() {
    final expr = _buildExpression();
    _exprCtrl.value = TextEditingValue(
      text: expr,
      selection: TextSelection.collapsed(offset: expr.length),
    );
  }

  void _changeCount(int delta) {
    final next = (_count + delta).clamp(1, 20);
    if (next == _count) return;
    setState(() => _count = next);
    _syncExpression();
  }

  void _changeModifier(int delta) {
    final next = (_modifier + delta).clamp(-30, 30);
    if (next == _modifier) return;
    setState(() => _modifier = next);
    _syncExpression();
  }

  void _rollDie(int sides) {
    if (_rolling) return;
    setState(() => _sides = sides);
    _syncExpression();
    unawaited(_roll());
  }

  Future<void> _roll([String? override]) async {
    final expression = (override ?? _exprCtrl.text).trim();
    if (expression.isEmpty) {
      setState(() => _error = 'Enter a dice expression, like 2d6+3.');
      return;
    }
    if (_rolling) return;
    setState(() {
      _rolling = true;
      _error = null;
    });
    try {
      final result = await DiceApi(ref.read(apiClientProvider))
          .roll(expression: expression);
      if (!mounted) return;
      setState(() {
        _result = result;
        _rolling = false;
        _history.insert(0, _HistoryRoll(result, DateTime.now()));
        if (_history.length > 30) _history.removeLast();
      });
      HapticFeedback.lightImpact();
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = _friendlyError(e);
        _rolling = false;
      });
    }
  }

  String _friendlyError(Object e) {
    if (e is ApiException && e.message.isNotEmpty) {
      final msg = e.message.trim();
      return msg[0].toUpperCase() + msg.substring(1);
    }
    final s = e.toString();
    if (s.contains('SocketException') ||
        s.contains('Failed host lookup') ||
        s.contains('Connection refused')) {
      return 'Cannot reach the server. Check your connection and try again.';
    }
    return s
        .replaceFirst(RegExp(r'^ApiException\(\d+\):\s*'), '')
        .replaceFirst(RegExp(r'^DioException \[[^\]]*\]:\s*'), '')
        .trim();
  }

  void _restoreExpression(String expression) {
    final text = expression.trim();
    if (text.isEmpty) return;
    _exprCtrl.value = TextEditingValue(
      text: text,
      selection: TextSelection.collapsed(offset: text.length),
    );
    // Keep the steppers coherent when the restored roll is a simple NdS+M.
    final match = RegExp(
      r'^(\d*)d(\d+)([+-]\d+)?$',
      caseSensitive: false,
    ).firstMatch(text.replaceAll(' ', ''));
    if (match != null) {
      setState(() {
        _count = int.tryParse(match.group(1) ?? '') ?? 1;
        _sides = int.tryParse(match.group(2) ?? '') ?? _sides;
        _modifier = int.tryParse(match.group(3) ?? '') ?? 0;
      });
    }
  }

  void _clearHistory() {
    setState(_history.clear);
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Scaffold(
      appBar: AppBar(
        title: Text(
          'Dice Roller',
          style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
        ),
      ),
      body: ListView(
        padding: const EdgeInsets.only(bottom: 28),
        children: [
          const SectionHeader(
            title: 'Roll Dice',
            subtitle: 'Tap a die to roll, or write an expression',
            icon: Icons.casino_outlined,
          ),
          _buildTray(context),
          if (_error != null) _buildError(context),
          if (_result != null) _buildResult(context, _result!),
          SectionHeader(
            title: 'History',
            subtitle: _history.isEmpty
                ? 'Rolls from this session'
                : '${_history.length} roll${_history.length == 1 ? '' : 's'} this session',
            icon: Icons.history,
            trailing: _history.isEmpty
                ? null
                : TextButton(
                    key: const Key('dice-clear-history'),
                    onPressed: _clearHistory,
                    child: const Text('Clear'),
                  ),
          ),
          if (_history.isEmpty)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 4, 16, 12),
              child: Text(
                'Your rolls will appear here so you can glance back at them.',
                style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
              ),
            )
          else
            for (var i = 0; i < _history.length; i++)
              _HistoryTile(
                roll: _history[i],
                onTap: () => _restoreExpression(_history[i].result.expression),
              ),
          const SizedBox(height: 12),
        ],
      ),
    );
  }

  Widget _buildTray(BuildContext context) {
    final p = VillumPalette.of(context);
    return Card(
      margin: const EdgeInsets.symmetric(horizontal: 12),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 14, 14, 16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TextField(
              key: const Key('dice-expression'),
              controller: _exprCtrl,
              enabled: !_rolling,
              textAlign: TextAlign.center,
              textInputAction: TextInputAction.done,
              style: GoogleFonts.cinzel(
                fontSize: 20,
                fontWeight: FontWeight.w700,
                color: p.textPrimary,
              ),
              decoration: const InputDecoration(
                labelText: 'Expression',
                hintText: 'e.g. 2d6+3, 4d6kh3',
                prefixIcon: Icon(Icons.functions),
              ),
              onSubmitted: (v) => _roll(v),
            ),
            const SizedBox(height: 14),
            LayoutBuilder(
              builder: (ctx, constraints) {
                const spacing = 8.0;
                final columns = constraints.maxWidth < 300 ? 3 : 4;
                final width =
                    (constraints.maxWidth - spacing * (columns - 1)) / columns;
                return Wrap(
                  spacing: spacing,
                  runSpacing: spacing,
                  children: [
                    for (final sides in _dieSides)
                      SizedBox(
                        width: width,
                        height: 48,
                        child: _DieButton(
                          sides: sides,
                          selected: _sides == sides,
                          enabled: !_rolling,
                          onPressed: () => _rollDie(sides),
                        ),
                      ),
                  ],
                );
              },
            ),
            const SizedBox(height: 14),
            Row(
              children: [
                Expanded(
                  child: _Stepper(
                    label: 'Dice',
                    value: '$_count',
                    semanticsLabel: 'Number of dice, $_count',
                    onDecrease: _count > 1 ? () => _changeCount(-1) : null,
                    onIncrease: _count < 20 ? () => _changeCount(1) : null,
                    decreaseTooltip: 'Fewer dice',
                    increaseTooltip: 'More dice',
                  ),
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: _Stepper(
                    label: 'Modifier',
                    value: _modifier >= 0 ? '+$_modifier' : '$_modifier',
                    semanticsLabel: 'Modifier, $_modifier',
                    onDecrease: _modifier > -30
                        ? () => _changeModifier(-1)
                        : null,
                    onIncrease: _modifier < 30
                        ? () => _changeModifier(1)
                        : null,
                    decreaseTooltip: 'Lower modifier',
                    increaseTooltip: 'Raise modifier',
                  ),
                ),
              ],
            ),
            const SizedBox(height: 14),
            SizedBox(
              height: 50,
              child: FilledButton.icon(
                key: const Key('dice-roll-button'),
                onPressed: _rolling ? null : () => _roll(),
                icon: _rolling
                    ? SizedBox(
                        width: 18,
                        height: 18,
                        child: CircularProgressIndicator(
                          strokeWidth: 2,
                          color: p.onGold,
                        ),
                      )
                    : const Icon(Icons.casino),
                label: Text(_rolling ? 'Rolling…' : 'Roll the Bones'),
              ),
            ),
            const SizedBox(height: 8),
            Text(
              'Modifier and dice count apply to the quick dice above. '
              'Type any expression for advantage (2d20kh1) or keep-highest (4d6kh3).',
              style: GoogleFonts.lora(
                fontSize: 11,
                height: 1.35,
                color: p.textSecondary,
              ),
              textAlign: TextAlign.center,
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildError(BuildContext context) {
    final p = VillumPalette.of(context);
    return Semantics(
      liveRegion: true,
      child: Container(
        margin: const EdgeInsets.fromLTRB(12, 10, 12, 0),
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: p.hpDying.withValues(alpha: 0.12),
          borderRadius: BorderRadius.circular(12),
          border: Border.all(color: p.hpDying.withValues(alpha: 0.32)),
        ),
        child: Row(
          children: [
            Icon(Icons.error_outline, color: p.hpDying, size: 20),
            const SizedBox(width: 8),
            Expanded(
              child: Text(
                _error!,
                key: const Key('dice-error'),
                style: GoogleFonts.lora(fontSize: 13, color: p.textPrimary),
              ),
            ),
            TextButton(
              onPressed: _rolling ? null : () => _roll(),
              child: const Text('Retry'),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildResult(BuildContext context, DiceRollResult result) {
    final p = VillumPalette.of(context);
    final critHit = result.isCriticalHit;
    final critFail = !critHit && result.isCriticalFail;
    return Semantics(
      container: true,
      liveRegion: true,
      label:
          'Roll result: ${result.expression} = ${result.total}'
          '${critHit
              ? ', critical hit'
              : critFail
              ? ', critical fail'
              : ''}',
      child: Card(
        margin: const EdgeInsets.fromLTRB(12, 10, 12, 4),
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 16, 16, 16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          result.expression.toUpperCase(),
                          style: GoogleFonts.cinzel(
                            fontSize: 11,
                            fontWeight: FontWeight.w800,
                            letterSpacing: 1,
                            color: p.gold,
                          ),
                        ),
                        const SizedBox(height: 2),
                        Text(
                          '${result.total}',
                          key: const Key('dice-result-total'),
                          style: GoogleFonts.cinzel(
                            fontSize: 44,
                            fontWeight: FontWeight.w800,
                            height: 1.05,
                            color: p.textPrimary,
                          ),
                        ),
                      ],
                    ),
                  ),
                  if (critHit || critFail)
                    Container(
                      key: const Key('dice-crit-badge'),
                      padding: const EdgeInsets.symmetric(
                        horizontal: 10,
                        vertical: 5,
                      ),
                      decoration: BoxDecoration(
                        color: (critHit ? p.hpHealthy : p.hpDying).withValues(
                          alpha: 0.16,
                        ),
                        borderRadius: BorderRadius.circular(10),
                        border: Border.all(
                          color: (critHit ? p.hpHealthy : p.hpDying).withValues(
                            alpha: 0.4,
                          ),
                        ),
                      ),
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Icon(
                            critHit ? Icons.bolt : Icons.warning_amber_rounded,
                            size: 14,
                            color: critHit ? p.hpHealthy : p.hpDying,
                          ),
                          const SizedBox(width: 5),
                          Text(
                            critHit ? 'CRITICAL HIT' : 'CRITICAL FAIL',
                            style: GoogleFonts.cinzel(
                              fontSize: 10,
                              fontWeight: FontWeight.w800,
                              color: critHit ? p.hpHealthy : p.hpDying,
                            ),
                          ),
                        ],
                      ),
                    ),
                ],
              ),
              if (result.breakdown.isNotEmpty) ...[
                const SizedBox(height: 10),
                Divider(height: 1, color: p.divider),
                const SizedBox(height: 10),
                for (final group in result.breakdown)
                  _BreakdownRow(group: group),
              ],
              if (result.text.trim().isNotEmpty) ...[
                const SizedBox(height: 8),
                SelectableText(
                  result.text.trim(),
                  style: GoogleFonts.lora(
                    fontSize: 12,
                    height: 1.4,
                    color: p.textSecondary,
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

class _DieButton extends StatelessWidget {
  const _DieButton({
    required this.sides,
    required this.selected,
    required this.enabled,
    required this.onPressed,
  });

  final int sides;
  final bool selected;
  final bool enabled;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final foreground = selected ? p.onGold : p.gold;
    return Semantics(
      button: true,
      enabled: enabled,
      selected: selected,
      label: 'Roll d$sides',
      child: Material(
        color: selected ? p.goldFill : p.elevated,
        borderRadius: BorderRadius.circular(10),
        child: InkWell(
          key: Key('dice-quick-d$sides'),
          onTap: enabled ? onPressed : null,
          borderRadius: BorderRadius.circular(10),
          child: Container(
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(10),
              border: Border.all(
                color: selected ? p.goldFill : p.borderStrong,
                width: 1,
              ),
            ),
            alignment: Alignment.center,
            child: Text(
              'd$sides',
              style: GoogleFonts.cinzel(
                fontSize: 14,
                fontWeight: FontWeight.w800,
                color: enabled
                    ? foreground
                    : foreground.withValues(alpha: 0.45),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _Stepper extends StatelessWidget {
  const _Stepper({
    required this.label,
    required this.value,
    required this.semanticsLabel,
    required this.onDecrease,
    required this.onIncrease,
    required this.decreaseTooltip,
    required this.increaseTooltip,
  });

  final String label;
  final String value;
  final String semanticsLabel;
  final VoidCallback? onDecrease;
  final VoidCallback? onIncrease;
  final String decreaseTooltip;
  final String increaseTooltip;

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Container(
      padding: const EdgeInsets.fromLTRB(8, 6, 8, 6),
      decoration: BoxDecoration(
        color: p.elevated,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: p.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: const EdgeInsets.only(left: 4, bottom: 2),
            child: Text(
              label.toUpperCase(),
              style: GoogleFonts.cinzel(
                fontSize: 9,
                fontWeight: FontWeight.w800,
                letterSpacing: 0.8,
                color: p.gold,
              ),
            ),
          ),
          Row(
            children: [
              IconButton(
                onPressed: onDecrease,
                tooltip: decreaseTooltip,
                icon: const Icon(Icons.remove, size: 18),
                visualDensity: VisualDensity.compact,
                constraints: const BoxConstraints(minWidth: 40, minHeight: 40),
                padding: EdgeInsets.zero,
              ),
              Expanded(
                child: Semantics(
                  label: semanticsLabel,
                  liveRegion: true,
                  child: Text(
                    value,
                    textAlign: TextAlign.center,
                    style: GoogleFonts.cinzel(
                      fontSize: 16,
                      fontWeight: FontWeight.w800,
                      color: p.textPrimary,
                    ),
                  ),
                ),
              ),
              IconButton(
                onPressed: onIncrease,
                tooltip: increaseTooltip,
                icon: const Icon(Icons.add, size: 18),
                visualDensity: VisualDensity.compact,
                constraints: const BoxConstraints(minWidth: 40, minHeight: 40),
                padding: EdgeInsets.zero,
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _BreakdownRow extends StatelessWidget {
  const _BreakdownRow({required this.group});

  final DiceBreakdownGroup group;

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    if (group.isModifier) {
      final label = group.die.isNotEmpty
          ? group.die
          : (group.mod != null && group.mod! >= 0
                ? '+${group.mod}'
                : '${group.mod ?? group.total}');
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 3),
        child: Row(
          children: [
            Icon(Icons.add_circle_outline, size: 16, color: p.textSecondary),
            const SizedBox(width: 8),
            Text(
              'Modifier $label',
              style: GoogleFonts.lora(
                fontSize: 13,
                fontWeight: FontWeight.w600,
                color: p.textPrimary,
              ),
            ),
            const Spacer(),
            Text(
              '${group.total >= 0 ? '+' : ''}${group.total}',
              style: GoogleFonts.cinzel(
                fontSize: 13,
                fontWeight: FontWeight.w800,
                color: p.textSecondary,
              ),
            ),
          ],
        ),
      );
    }
    final dieLabel = group.die.isNotEmpty ? group.die : 'dice';
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Text(
                dieLabel.toUpperCase(),
                style: GoogleFonts.cinzel(
                  fontSize: 11,
                  fontWeight: FontWeight.w800,
                  letterSpacing: 0.8,
                  color: p.gold,
                ),
              ),
              const Spacer(),
              Text(
                '= ${group.total}',
                style: GoogleFonts.cinzel(
                  fontSize: 12,
                  fontWeight: FontWeight.w700,
                  color: p.textPrimary,
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final roll in group.rolls)
                Semantics(
                  label:
                      'Die rolled ${roll.value}${roll.useInTotal ? '' : ', dropped'}',
                  child: Container(
                    constraints: const BoxConstraints(
                      minWidth: 34,
                      minHeight: 34,
                    ),
                    padding: const EdgeInsets.symmetric(horizontal: 7),
                    alignment: Alignment.center,
                    decoration: BoxDecoration(
                      color: roll.useInTotal
                          ? p.gold.withValues(alpha: 0.14)
                          : p.inset,
                      borderRadius: BorderRadius.circular(8),
                      border: Border.all(
                        color: roll.useInTotal
                            ? p.gold.withValues(alpha: 0.45)
                            : p.border,
                        width: roll.useInTotal ? 1.2 : 0.8,
                      ),
                    ),
                    child: Text(
                      '${roll.value}',
                      style: GoogleFonts.lora(
                        fontSize: 13,
                        fontWeight: FontWeight.w700,
                        color: roll.useInTotal
                            ? p.textPrimary
                            : p.textSecondary.withValues(alpha: 0.65),
                        decoration: roll.useInTotal
                            ? null
                            : TextDecoration.lineThrough,
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

class _HistoryTile extends StatelessWidget {
  const _HistoryTile({required this.roll, required this.onTap});

  final _HistoryRoll roll;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final result = roll.result;
    final time =
        '${roll.at.hour.toString().padLeft(2, '0')}:'
        '${roll.at.minute.toString().padLeft(2, '0')}';
    return Padding(
      padding: const EdgeInsets.fromLTRB(12, 3, 12, 3),
      child: Material(
        color: p.card,
        borderRadius: BorderRadius.circular(12),
        child: InkWell(
          onTap: onTap,
          borderRadius: BorderRadius.circular(12),
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(12),
              border: Border.all(color: p.border, width: 0.8),
            ),
            child: Row(
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        result.expression,
                        style: GoogleFonts.lora(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                          color: p.textPrimary,
                        ),
                      ),
                      if (result.text.trim().isNotEmpty)
                        Padding(
                          padding: const EdgeInsets.only(top: 2),
                          child: Text(
                            result.text.trim(),
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: GoogleFonts.lora(
                              fontSize: 11,
                              color: p.textSecondary,
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
                const SizedBox(width: 10),
                Column(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    Text(
                      '${result.total}',
                      style: GoogleFonts.cinzel(
                        fontSize: 18,
                        fontWeight: FontWeight.w800,
                        color: p.goldLight,
                      ),
                    ),
                    Text(
                      time,
                      style: GoogleFonts.lora(
                        fontSize: 10,
                        color: p.textSecondary,
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
