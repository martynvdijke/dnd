import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/providers.dart';
import '../../data/api/compendium_api.dart';
import '../../data/models/compendium.dart';
import '../shared/section_header.dart';
import '../shared/states.dart';
import 'compendium_visuals.dart';

/// Full compendium entry detail, loaded from the server when opened.
///
/// Replaces the old dead-end bottom sheet: every type gets its key stats and
/// long-form sections (description, traits, actions, ...) with loading,
/// error+retry and empty handling.
class CompendiumDetailScreen extends ConsumerStatefulWidget {
  const CompendiumDetailScreen({super.key, required this.result});

  final CompendiumSearchResult result;

  @override
  ConsumerState<CompendiumDetailScreen> createState() =>
      _CompendiumDetailScreenState();
}

class _CompendiumDetailScreenState
    extends ConsumerState<CompendiumDetailScreen> {
  CompendiumDetail? _detail;
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final detail = await CompendiumApi(ref.read(apiClientProvider))
          .detail(widget.result);
      if (!mounted) return;
      setState(() {
        _detail = detail;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = _friendlyError(e);
        _loading = false;
      });
    }
  }

  String _friendlyError(Object e) {
    final s = e.toString();
    return s
        .replaceFirst(RegExp(r'^ApiException\(\d+\):\s*'), '')
        .replaceFirst(RegExp(r'^DioException \[[^\]]*\]:\s*'), '')
        .trim();
  }

  String _typeLabel(String type) {
    if (type.isEmpty) return '';
    return type[0].toUpperCase() + type.substring(1);
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final r = widget.result;
    return Scaffold(
      appBar: AppBar(
        title: Text(
          r.name.isNotEmpty ? r.name : 'Compendium',
          style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
        ),
      ),
      body: _body(context, p, r),
    );
  }

  Widget _body(
    BuildContext context,
    VillumPalette p,
    CompendiumSearchResult r,
  ) {
    if (_loading) {
      return const LoadingState(message: 'Loading entry…');
    }
    if (_error != null) {
      return ErrorState(message: _error!, onRetry: _load);
    }
    final detail = _detail;
    if (detail == null || detail.isEmpty) {
      return EmptyState(
        icon: compendiumTypeIcon(r.type),
        title: 'No details available',
        subtitle: 'The server returned no detail for this entry.',
        action: OutlinedButton.icon(
          onPressed: _load,
          icon: const Icon(Icons.refresh, size: 18),
          label: const Text('Retry'),
        ),
      );
    }
    return ListView(
      padding: const EdgeInsets.only(top: 12, bottom: 28),
      children: [
        _header(context, detail, r),
        if (detail.stats.isNotEmpty) ...[
          const SectionHeader(
            title: 'At a Glance',
            icon: Icons.insights_outlined,
          ),
          _statsGrid(context, detail.stats),
        ],
        for (final section in detail.sections) ...[
          SectionHeader(title: section.title, icon: Icons.notes_outlined),
          _sectionCard(context, section),
        ],
        if (detail.stats.isEmpty && detail.sections.isEmpty)
          Padding(
            padding: const EdgeInsets.all(20),
            child: Text(
              'No further details are available for this entry.',
              style: GoogleFonts.lora(fontSize: 13, color: p.textSecondary),
              textAlign: TextAlign.center,
            ),
          ),
      ],
    );
  }

  Widget _header(
    BuildContext context,
    CompendiumDetail detail,
    CompendiumSearchResult fallback,
  ) {
    final p = VillumPalette.of(context);
    final subtitle = detail.subtitle.isNotEmpty
        ? detail.subtitle
        : _typeLabel(fallback.type);
    return Card(
      margin: const EdgeInsets.symmetric(horizontal: 12),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            CompendiumTypeBadge(type: fallback.type, size: 48),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Semantics(
                    header: true,
                    child: Text(
                      detail.name.isNotEmpty ? detail.name : fallback.name,
                      style: GoogleFonts.cinzel(
                        fontSize: 20,
                        fontWeight: FontWeight.w700,
                        color: p.textPrimary,
                      ),
                    ),
                  ),
                  if (subtitle.isNotEmpty) ...[
                    const SizedBox(height: 4),
                    Text(
                      subtitle,
                      style: GoogleFonts.lora(
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                        color: p.goldLight,
                      ),
                    ),
                  ],
                  if (detail.source.isNotEmpty) ...[
                    const SizedBox(height: 4),
                    Text(
                      detail.source,
                      style: GoogleFonts.lora(
                        fontSize: 11,
                        color: p.textSecondary,
                      ),
                    ),
                  ],
                ],
              ),
            ),
            const SizedBox(width: 8),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
              decoration: BoxDecoration(
                color: p.elevated,
                borderRadius: BorderRadius.circular(8),
                border: Border.all(color: p.border),
              ),
              child: Text(
                _typeLabel(fallback.type).toUpperCase(),
                style: GoogleFonts.cinzel(
                  fontSize: 9,
                  fontWeight: FontWeight.w800,
                  color: p.gold,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _statsGrid(BuildContext context, List<CompendiumDetailStat> stats) {
    final p = VillumPalette.of(context);
    return LayoutBuilder(
      builder: (ctx, constraints) {
        const spacing = 8.0;
        final columns = constraints.maxWidth >= 520 ? 3 : 2;
        final width =
            (constraints.maxWidth - 24 - spacing * (columns - 1)) / columns;
        return Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12),
          child: Wrap(
            spacing: spacing,
            runSpacing: spacing,
            children: [
              for (final stat in stats)
                SizedBox(
                  width: width,
                  child: Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 10,
                      vertical: 9,
                    ),
                    decoration: BoxDecoration(
                      color: p.card,
                      borderRadius: BorderRadius.circular(10),
                      border: Border.all(color: p.border, width: 0.8),
                    ),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          stat.label.toUpperCase(),
                          style: GoogleFonts.cinzel(
                            fontSize: 9,
                            fontWeight: FontWeight.w800,
                            letterSpacing: 0.7,
                            color: p.gold,
                          ),
                        ),
                        const SizedBox(height: 3),
                        Text(
                          stat.value,
                          style: GoogleFonts.lora(
                            fontSize: 13,
                            fontWeight: FontWeight.w600,
                            height: 1.3,
                            color: p.textPrimary,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
            ],
          ),
        );
      },
    );
  }

  Widget _sectionCard(BuildContext context, CompendiumDetailSection section) {
    final p = VillumPalette.of(context);
    return Card(
      margin: const EdgeInsets.symmetric(horizontal: 12),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 14),
        child: SelectableText(
          section.body,
          style: GoogleFonts.lora(
            fontSize: 14,
            height: 1.45,
            color: p.textPrimary,
          ),
        ),
      ),
    );
  }
}
