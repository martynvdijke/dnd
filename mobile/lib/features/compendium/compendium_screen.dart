import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/providers.dart';
import '../../data/api/compendium_api.dart';
import '../shared/states.dart';
import 'compendium_detail_screen.dart';
import 'compendium_visuals.dart';

class CompendiumScreen extends ConsumerStatefulWidget {
  const CompendiumScreen({super.key});

  @override
  ConsumerState<CompendiumScreen> createState() => _CompendiumScreenState();
}

class _CompendiumScreenState extends ConsumerState<CompendiumScreen> {
  final _searchCtrl = TextEditingController();
  String? _selectedType;
  Timer? _debounce;
  String _query = '';
  List<CompendiumSearchResult> _results = [];
  bool _loading = false;
  String? _error;
  int _searchEpoch = 0;

  static const _types = [
    'spell',
    'equipment',
    'monster',
    'race',
    'feat',
    'background',
    'class',
  ];

  @override
  void dispose() {
    _debounce?.cancel();
    _searchCtrl.dispose();
    super.dispose();
  }

  void _onChanged(String v) {
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 250), () {
      setState(() => _query = v.trim());
      _search();
    });
  }

  Future<void> _search() async {
    final epoch = ++_searchEpoch;
    if (_query.isEmpty) {
      setState(() {
        _results = [];
        _loading = false;
        _error = null;
      });
      return;
    }
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final out = await CompendiumApi(ref.read(apiClientProvider))
          .search(q: _query, type: _selectedType);
      if (!mounted || epoch != _searchEpoch) return;
      setState(() {
        _results = out;
        _loading = false;
      });
    } catch (e) {
      if (!mounted || epoch != _searchEpoch) return;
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

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Scaffold(
      appBar: AppBar(
        title: Text(
          'Compendium',
          style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.auto_stories_outlined),
            tooltip: 'Rules & Quick Reference',
            onPressed: () => context.push('/rules'),
          ),
        ],
      ),
      body: Column(
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 12, 12, 8),
            child: TextField(
              controller: _searchCtrl,
              onChanged: _onChanged,
              textInputAction: TextInputAction.search,
              decoration: InputDecoration(
                hintText: 'Search spells, monsters, items…',
                prefixIcon: const Icon(Icons.search),
                suffixIcon: _query.isNotEmpty
                    ? IconButton(
                        icon: const Icon(Icons.clear),
                        onPressed: () {
                          _searchCtrl.clear();
                          _onChanged('');
                        },
                        tooltip: 'Clear',
                      )
                    : null,
              ),
            ),
          ),
          SizedBox(
            height: 44,
            child: ListView.separated(
              scrollDirection: Axis.horizontal,
              padding: const EdgeInsets.symmetric(horizontal: 12),
              itemCount: _types.length + 1,
              separatorBuilder: (_, _) => const SizedBox(width: 8),
              itemBuilder: (ctx, i) {
                if (i == 0) {
                  final sel = _selectedType == null;
                  return FilterChip(
                    label: const Text('All'),
                    selected: sel,
                    onSelected: (_) {
                      setState(() => _selectedType = null);
                      _search();
                    },
                    selectedColor: p.gold.withValues(alpha: 0.22),
                    checkmarkColor: p.gold,
                  );
                }
                final t = _types[i - 1];
                final sel = _selectedType == t;
                return FilterChip(
                  label: Text(t[0].toUpperCase() + t.substring(1)),
                  selected: sel,
                  onSelected: (_) {
                    setState(() => _selectedType = sel ? null : t);
                    _search();
                  },
                  selectedColor: p.gold.withValues(alpha: 0.22),
                  checkmarkColor: p.gold,
                );
              },
            ),
          ),
          const Divider(height: 1),
          Expanded(child: _body(context)),
        ],
      ),
    );
  }

  Widget _body(BuildContext context) {
    final p = VillumPalette.of(context);
    if (_error != null) {
      return ErrorState(message: _error!, onRetry: _search);
    }
    if (_loading) {
      return const LoadingState(message: 'Searching…');
    }
    if (_query.isEmpty) {
      return EmptyState(
        icon: Icons.menu_book_outlined,
        title: 'Search the compendium',
        subtitle: 'Type a name — e.g. "fireball", "goblin", or "longsword". Results appear instantly.',
        action: Wrap(
          spacing: 8,
          children: _types
              .take(4)
              .map(
                (t) => ActionChip(
                  label: Text(t),
                  onPressed: () {
                    setState(() => _selectedType = t);
                    _searchCtrl.text = t == 'spell'
                        ? 'fire'
                        : t == 'monster'
                        ? 'gob'
                        : 'sword';
                    _onChanged(_searchCtrl.text);
                  },
                ),
              )
              .toList(),
        ),
      );
    }
    if (_results.isEmpty) {
      return EmptyState(
        icon: Icons.search_off,
        title: 'No results',
        subtitle:
            'No matches for "$_query"${_selectedType != null ? ' in ${_selectedType}s' : ''}. Try a broader term.',
      );
    }
    return ListView.separated(
      padding: const EdgeInsets.symmetric(vertical: 8),
      itemCount: _results.length,
      separatorBuilder: (_, _) =>
          const Divider(height: 1, indent: 16, endIndent: 16),
      itemBuilder: (ctx, i) {
        final r = _results[i];
        return ListTile(
          leading: CompendiumTypeBadge(type: r.type),
          title: Text(
            r.name,
            style: GoogleFonts.lora(fontWeight: FontWeight.w600),
          ),
          subtitle: Text(
            _subtitle(r),
            style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
          ),
          trailing: Container(
            padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
            decoration: BoxDecoration(
              color: p.elevated,
              borderRadius: BorderRadius.circular(8),
              border: Border.all(color: p.border),
            ),
            child: Text(
              r.type.toUpperCase(),
              style: GoogleFonts.cinzel(
                fontSize: 9,
                fontWeight: FontWeight.w800,
                color: p.gold,
              ),
            ),
          ),
          onTap: () => _openDetail(context, r),
        );
      },
    );
  }

  String _subtitle(CompendiumSearchResult r) {
    if (r.type == 'spell' && r.level != null) {
      final lvl = r.level == 0 ? 'Cantrip' : 'Level ${r.level}';
      return '$lvl · ${r.subtype ?? '—'}';
    }
    if (r.type == 'monster' && r.cr != null) {
      return 'CR ${r.cr} · ${r.subtype ?? ''}';
    }
    if (r.type == 'equipment') return r.subtype ?? 'Equipment';
    if (r.subtype != null && r.subtype!.isNotEmpty) return r.subtype!;
    return r.type;
  }

  void _openDetail(BuildContext context, CompendiumSearchResult r) {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => CompendiumDetailScreen(result: r),
      ),
    );
  }
}
