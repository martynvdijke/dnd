import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/providers.dart';
import '../../data/api/quickref_api.dart';
import '../../data/models/quickref.dart';
import '../shared/states.dart';

/// Rules & Quick Reference: conditions, combat actions, damage types, skills
/// and the rest of the table reference, searchable in one screen.
///
/// Pushed above the five-tab shell (deep-linkable at `/rules`), so the AppBar
/// owns the way back while the bottom navigation stays where it is.
class RulesScreen extends ConsumerStatefulWidget {
  const RulesScreen({super.key});

  @override
  ConsumerState<RulesScreen> createState() => _RulesScreenState();
}

class _RulesScreenState extends ConsumerState<RulesScreen> {
  final _searchCtrl = TextEditingController();
  final Set<String> _expanded = {};
  List<QuickRefSection> _sections = const [];
  bool _loading = true;
  String? _error;
  String _query = '';
  String? _selectedSection;
  int _loadEpoch = 0;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _searchCtrl.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final epoch = ++_loadEpoch;
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final sections = await QuickRefApi(ref.read(apiClientProvider)).fetch();
      if (!mounted || epoch != _loadEpoch) return;
      setState(() {
        _sections = sections;
        _loading = false;
        // Open the first section so the screen never lands on a wall of
        // collapsed rows with nothing readable.
        if (sections.isNotEmpty) {
          _expanded.add(_sectionKey(sections.first));
        }
      });
    } catch (e) {
      if (!mounted || epoch != _loadEpoch) return;
      setState(() {
        _error = _friendlyError(e);
        _loading = false;
      });
    }
  }

  String _sectionKey(QuickRefSection section) =>
      '${section.title.toLowerCase().replaceAll(RegExp(r'[^a-z0-9]+'), '-')}'
      '-${section.icon}';

  String _friendlyError(Object e) {
    final s = e.toString();
    return s
        .replaceFirst(RegExp(r'^ApiException\(\d+\):\s*'), '')
        .replaceFirst(RegExp(r'^DioException \[[^\]]*\]:\s*'), '')
        .trim();
  }

  List<QuickRefSection> _filteredSections() {
    final needle = _query.trim().toLowerCase();
    final out = <QuickRefSection>[];
    for (final section in _sections) {
      if (_selectedSection != null && section.title != _selectedSection) {
        continue;
      }
      final entries = needle.isEmpty
          ? section.entries
          : section.entries
                .where(
                  (e) =>
                      e.name.toLowerCase().contains(needle) ||
                      e.description.toLowerCase().contains(needle) ||
                      e.source.toLowerCase().contains(needle),
                )
                .toList(growable: false);
      if (entries.isEmpty) continue;
      out.add(
        QuickRefSection(
          title: section.title,
          icon: section.icon,
          entries: entries,
        ),
      );
    }
    return out;
  }

  int _matchedCountFor(String title) {
    final needle = _query.trim().toLowerCase();
    final section = _sections.where((s) => s.title == title).firstOrNull;
    if (section == null) return 0;
    if (needle.isEmpty) return section.entries.length;
    return section.entries
        .where(
          (e) =>
              e.name.toLowerCase().contains(needle) ||
              e.description.toLowerCase().contains(needle) ||
              e.source.toLowerCase().contains(needle),
        )
        .length;
  }

  void _onQueryChanged(String value) {
    setState(() {
      _query = value;
      if (value.trim().isEmpty) {
        _selectedSection = null;
      }
    });
  }

  void _clearSearch() {
    _searchCtrl.clear();
    _onQueryChanged('');
  }

  void _toggleSection(QuickRefSection section) {
    final key = _sectionKey(section);
    setState(() {
      if (_expanded.contains(key)) {
        _expanded.remove(key);
      } else {
        _expanded.add(key);
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final filtered = _filteredSections();
    final hasQuery = _query.trim().isNotEmpty;

    return Scaffold(
      appBar: AppBar(
        title: Text(
          'Rules & Quick Reference',
          style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
        ),
      ),
      body: Column(
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 12, 12, 8),
            child: TextField(
              key: const Key('rules-search'),
              controller: _searchCtrl,
              onChanged: _onQueryChanged,
              textInputAction: TextInputAction.search,
              decoration: InputDecoration(
                hintText: 'Search conditions, skills, actions…',
                prefixIcon: const Icon(Icons.search),
                suffixIcon: hasQuery
                    ? IconButton(
                        key: const Key('rules-clear'),
                        icon: const Icon(Icons.clear),
                        onPressed: _clearSearch,
                        tooltip: 'Clear search',
                      )
                    : null,
              ),
            ),
          ),
          if (!_loading && _error == null && _sections.isNotEmpty)
            SizedBox(
              height: 44,
              child: ListView.separated(
                padding: const EdgeInsets.symmetric(horizontal: 12),
                scrollDirection: Axis.horizontal,
                itemCount: _sections.length + 1,
                separatorBuilder: (_, _) => const SizedBox(width: 8),
                itemBuilder: (ctx, i) {
                  if (i == 0) {
                    final selected = _selectedSection == null;
                    return FilterChip(
                      label: const Text('All'),
                      selected: selected,
                      onSelected: (_) =>
                          setState(() => _selectedSection = null),
                      selectedColor: p.gold.withValues(alpha: 0.22),
                      checkmarkColor: p.gold,
                    );
                  }
                  final section = _sections[i - 1];
                  final count = _matchedCountFor(section.title);
                  final selected = _selectedSection == section.title;
                  return FilterChip(
                    label: Text('${section.title} · $count'),
                    selected: selected,
                    onSelected: (_) {
                      setState(() {
                        if (selected) {
                          _selectedSection = null;
                        } else {
                          _selectedSection = section.title;
                          _expanded.add(_sectionKey(section));
                        }
                      });
                    },
                    selectedColor: p.gold.withValues(alpha: 0.22),
                    checkmarkColor: p.gold,
                  );
                },
              ),
            ),
          const Divider(height: 1),
          Expanded(child: _body(context, filtered, hasQuery)),
        ],
      ),
    );
  }

  Widget _body(
    BuildContext context,
    List<QuickRefSection> filtered,
    bool hasQuery,
  ) {
    if (_loading) {
      return const LoadingState(message: 'Loading the table reference…');
    }
    if (_error != null) {
      return ErrorState(message: _error!, onRetry: _load);
    }
    if (_sections.isEmpty) {
      return const EmptyState(
        icon: Icons.menu_book_outlined,
        title: 'No reference entries',
        subtitle: 'The server returned an empty quick reference.',
      );
    }
    if (filtered.isEmpty) {
      return EmptyState(
        icon: Icons.search_off,
        title: 'No rules match',
        subtitle:
            'Nothing matches "$_query"${_selectedSection != null ? ' in $_selectedSection' : ''}. Try a broader term.',
        action: OutlinedButton.icon(
          onPressed: _clearSearch,
          icon: const Icon(Icons.clear, size: 18),
          label: const Text('Clear search'),
        ),
      );
    }
    return ListView.builder(
      padding: const EdgeInsets.only(top: 6, bottom: 28),
      itemCount: filtered.length,
      itemBuilder: (ctx, i) {
        final section = filtered[i];
        final key = _sectionKey(section);
        // A search always reveals its matches; browsing the full list is an
        // accordion with the first section open.
        final expanded =
            hasQuery || _expanded.contains(key) || filtered.length == 1;
        return _RuleSectionCard(
          section: section,
          expanded: expanded,
          onToggle: hasQuery ? null : () => _toggleSection(section),
        );
      },
    );
  }
}

class _RuleSectionCard extends StatelessWidget {
  const _RuleSectionCard({
    required this.section,
    required this.expanded,
    required this.onToggle,
  });

  final QuickRefSection section;
  final bool expanded;
  final VoidCallback? onToggle;

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final icon = _iconForSection(section.icon);
    final key = section.title.toLowerCase().replaceAll(
      RegExp(r'[^a-z0-9]+'),
      '-',
    );
    return Padding(
      padding: const EdgeInsets.fromLTRB(12, 4, 12, 4),
      child: Container(
        decoration: BoxDecoration(
          color: p.card,
          borderRadius: BorderRadius.circular(14),
          border: Border.all(color: p.border, width: 0.8),
        ),
        clipBehavior: Clip.antiAlias,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Semantics(
              button: onToggle != null,
              expanded: expanded,
              label:
                  '${section.title}, ${section.entries.length} entries, '
                  '${expanded ? 'expanded' : 'collapsed'}',
              child: InkWell(
                key: Key('rules-section-header-$key'),
                onTap: onToggle,
                child: Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 12,
                  ),
                  child: Row(
                    children: [
                      Container(
                        width: 36,
                        height: 36,
                        decoration: BoxDecoration(
                          color: p.gold.withValues(alpha: 0.14),
                          borderRadius: BorderRadius.circular(10),
                          border: Border.all(
                            color: p.gold.withValues(alpha: 0.28),
                          ),
                        ),
                        child: Icon(icon, size: 18, color: p.gold),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Text(
                          section.title,
                          style: GoogleFonts.cinzel(
                            fontSize: 15,
                            fontWeight: FontWeight.w700,
                            color: p.textPrimary,
                          ),
                        ),
                      ),
                      Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 8,
                          vertical: 3,
                        ),
                        decoration: BoxDecoration(
                          color: p.elevated,
                          borderRadius: BorderRadius.circular(8),
                          border: Border.all(color: p.border),
                        ),
                        child: Text(
                          '${section.entries.length}',
                          style: GoogleFonts.cinzel(
                            fontSize: 10,
                            fontWeight: FontWeight.w800,
                            color: p.gold,
                          ),
                        ),
                      ),
                      if (onToggle != null) ...[
                        const SizedBox(width: 6),
                        AnimatedRotation(
                          turns: expanded ? 0.5 : 0,
                          duration: const Duration(milliseconds: 180),
                          child: Icon(
                            Icons.expand_more,
                            size: 20,
                            color: p.textSecondary,
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
              ),
            ),
            if (expanded) ...[
              Divider(height: 1, color: p.divider),
              for (var i = 0; i < section.entries.length; i++) ...[
                _RuleEntryTile(entry: section.entries[i]),
                if (i < section.entries.length - 1)
                  Divider(
                    height: 1,
                    indent: 14,
                    endIndent: 14,
                    color: p.divider,
                  ),
              ],
            ],
          ],
        ),
      ),
    );
  }

  IconData _iconForSection(String raw) {
    final name = raw.toLowerCase();
    if (name.contains('dizzy') || name.contains('face')) {
      return Icons.sick_outlined;
    }
    if (name.contains('crosshair')) return Icons.gps_fixed;
    if (name.contains('bolt')) return Icons.bolt_outlined;
    if (name.contains('star')) return Icons.star_outline;
    if (name.contains('shield')) return Icons.shield_outlined;
    if (name.contains('eye') || name.contains('vision')) {
      return Icons.visibility_outlined;
    }
    if (name.contains('map') || name.contains('travel')) {
      return Icons.map_outlined;
    }
    if (name.contains('bed') || name.contains('rest')) {
      return Icons.hotel_outlined;
    }
    if (name.contains('dice') || name.contains('d20')) {
      return Icons.casino_outlined;
    }
    if (name.contains('sword') || name.contains('combat')) {
      return Icons.sports_kabaddi_outlined;
    }
    return Icons.menu_book_outlined;
  }
}

class _RuleEntryTile extends StatelessWidget {
  const _RuleEntryTile({required this.entry});

  final QuickRefEntry entry;

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Semantics(
      container: true,
      label: [
        entry.name,
        if (entry.source.isNotEmpty) entry.source,
        entry.description,
      ].join('. '),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 10, 14, 12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Text(
                    entry.name,
                    style: GoogleFonts.lora(
                      fontSize: 14,
                      fontWeight: FontWeight.w700,
                      color: p.textPrimary,
                    ),
                  ),
                ),
                if (entry.source.isNotEmpty) ...[
                  const SizedBox(width: 8),
                  Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 7,
                      vertical: 2,
                    ),
                    decoration: BoxDecoration(
                      color: p.gold.withValues(alpha: 0.12),
                      borderRadius: BorderRadius.circular(6),
                      border: Border.all(color: p.gold.withValues(alpha: 0.24)),
                    ),
                    child: Text(
                      entry.source,
                      style: GoogleFonts.lora(
                        fontSize: 10,
                        fontWeight: FontWeight.w600,
                        color: p.goldLight,
                      ),
                    ),
                  ),
                ],
              ],
            ),
            const SizedBox(height: 4),
            Text(
              entry.description,
              style: GoogleFonts.lora(
                fontSize: 13,
                height: 1.4,
                color: p.textSecondary,
              ),
            ),
          ],
        ),
      ),
    );
  }
}
