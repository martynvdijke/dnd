import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/providers.dart';
import '../../data/api/campaign_api.dart';
import '../../data/models/campaign_hub.dart';
import '../shared/badge.dart';
import '../shared/states.dart';
import 'campaign_feedback.dart';
import 'wiki_page_view.dart';

class _WikiEntry {
  final WikiPage page;
  final int depth;
  const _WikiEntry(this.page, this.depth);
}

/// Flattens the wiki page tree into display order, nesting children under their
/// parent and keeping orphaned pages (missing parent or cycle) visible.
List<_WikiEntry> _flattenWikiPages(List<WikiPage> pages) {
  final byId = {for (final p in pages) p.id: p};
  final children = <int?, List<WikiPage>>{};
  for (final page in pages) {
    final parentId = page.parentId;
    final key = parentId != null && byId.containsKey(parentId)
        ? parentId
        : null;
    children.putIfAbsent(key, () => []).add(page);
  }
  for (final list in children.values) {
    list.sort((a, b) {
      final byOrder = a.sortOrder.compareTo(b.sortOrder);
      if (byOrder != 0) return byOrder;
      final byTitle = a.title.toLowerCase().compareTo(b.title.toLowerCase());
      if (byTitle != 0) return byTitle;
      return a.id.compareTo(b.id);
    });
  }
  final out = <_WikiEntry>[];
  final visited = <int>{};

  void walk(int? parentId, int depth) {
    final list = children[parentId] ?? const <WikiPage>[];
    for (final page in list) {
      if (!visited.add(page.id)) continue;
      out.add(_WikiEntry(page, depth));
      walk(page.id, depth + 1);
    }
  }

  walk(null, 0);
  for (final page in pages) {
    if (visited.add(page.id)) {
      out.add(_WikiEntry(page, 0));
      walk(page.id, 1);
    }
  }
  return out;
}

class CampaignWikiTab extends ConsumerStatefulWidget {
  final int campaignId;
  final bool isDm;
  const CampaignWikiTab({
    super.key,
    required this.campaignId,
    required this.isDm,
  });

  @override
  ConsumerState<CampaignWikiTab> createState() => _CampaignWikiTabState();
}

class _CampaignWikiTabState extends ConsumerState<CampaignWikiTab> {
  CampaignApi get _api => CampaignApi(ref.read(apiClientProvider));

  List<WikiPage> _pages = const [];
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load({bool showLoading = true}) async {
    if (showLoading) {
      setState(() {
        _loading = true;
        _error = null;
      });
    }
    try {
      final list = await _api.wikiPages(widget.campaignId);
      if (!mounted) return;
      setState(() {
        _pages = list;
        _loading = false;
        _error = null;
      });
    } catch (e) {
      if (!mounted) return;
      if (showLoading) {
        setState(() {
          _error = campaignErrorMessage(e);
          _loading = false;
        });
      } else {
        showCampaignError(context, e);
      }
    }
  }

  Future<void> _addPage() async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => WikiPageDialog(isDm: widget.isDm),
    );
    if (body == null) return;
    try {
      // The wiki create handler binds campaign_id from the body as well as the
      // path, so send both to stay compatible with older and newer servers.
      await _api.createWikiPage(widget.campaignId, {
        ...body,
        'campaign_id': widget.campaignId,
      });
      if (!mounted) return;
      await _load(showLoading: false);
    } catch (e) {
      if (mounted) showCampaignError(context, e);
    }
  }

  Future<void> _openPage(WikiPage page) async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => WikiPageViewScreen(
          campaignId: widget.campaignId,
          page: page,
          isDm: widget.isDm,
          onChanged: () => _load(showLoading: false),
        ),
      ),
    );
    if (mounted) await _load(showLoading: false);
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    // Defense in depth: never render a DM-only page to a player even if a
    // misbehaving server includes it.
    final pages = _pages
        .where((page) => widget.isDm || !page.isDmOnly)
        .toList();
    final entries = _flattenWikiPages(pages);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
          child: Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Campaign wiki',
                      style: GoogleFonts.cinzel(
                        fontSize: 15,
                        fontWeight: FontWeight.w700,
                        color: p.textPrimary,
                      ),
                    ),
                    if (entries.isNotEmpty)
                      Padding(
                        padding: const EdgeInsets.only(top: 2),
                        child: Text(
                          '${entries.length} page${entries.length == 1 ? '' : 's'}',
                          style: GoogleFonts.lora(
                            fontSize: 12,
                            color: p.textSecondary,
                          ),
                        ),
                      ),
                  ],
                ),
              ),
              FilledButton.icon(
                key: const Key('add-wiki-page-button'),
                onPressed: _addPage,
                icon: const Icon(Icons.add, size: 18),
                label: const Text('New page'),
                style: FilledButton.styleFrom(
                  minimumSize: const Size(48, 40),
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 8,
                  ),
                ),
              ),
            ],
          ),
        ),
        Expanded(
          child: _loading
              ? const LoadingState(message: 'Loading wiki pages…')
              : _error != null
              ? ErrorState(message: _error!, onRetry: _load)
              : entries.isEmpty
              ? const EmptyState(
                  icon: Icons.menu_book_outlined,
                  title: 'No wiki pages',
                  subtitle: 'Write campaign lore, factions and session prep in markdown.',
                )
              : ListView.builder(
                  padding: const EdgeInsets.only(top: 4, bottom: 28),
                  itemCount: entries.length,
                  itemBuilder: (context, i) {
                    final entry = entries[i];
                    return _WikiCard(
                      key: Key('wiki-card-${entry.page.id}'),
                      page: entry.page,
                      depth: entry.depth,
                      onTap: () => _openPage(entry.page),
                    );
                  },
                ),
        ),
      ],
    );
  }
}

class _WikiCard extends StatelessWidget {
  final WikiPage page;
  final int depth;
  final VoidCallback onTap;
  const _WikiCard({
    super.key,
    required this.page,
    required this.depth,
    required this.onTap,
  });

  String get _preview {
    final flat = page.content
        .replaceAll(RegExp(r'```[a-zA-Z0-9_-]*'), ' ')
        .replaceAll(RegExp(r'\s+'), ' ')
        .trim();
    if (flat.isEmpty) return 'Empty page';
    return flat;
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final dmOnly = page.isDmOnly;
    return Card(
      margin: EdgeInsets.fromLTRB(12 + depth * 18, 4, 12, 4),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 10, 12),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (depth > 0) ...[
                Padding(
                  padding: const EdgeInsets.only(top: 2),
                  child: Icon(
                    Icons.subdirectory_arrow_right,
                    size: 16,
                    color: p.textSecondary,
                  ),
                ),
                const SizedBox(width: 6),
              ] else ...[
                Padding(
                  padding: const EdgeInsets.only(top: 1),
                  child: Icon(
                    Icons.article_outlined,
                    size: 18,
                    color: p.goldLight,
                  ),
                ),
                const SizedBox(width: 8),
              ],
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Expanded(
                          child: Text(
                            page.title,
                            style: GoogleFonts.cinzel(
                              fontSize: 15,
                              fontWeight: FontWeight.w700,
                              color: p.textPrimary,
                            ),
                          ),
                        ),
                        const SizedBox(width: 6),
                        StatusBadge(
                          label: dmOnly ? 'DM only' : 'Public',
                          color: dmOnly ? p.hpBloodied : p.goldLight,
                        ),
                      ],
                    ),
                    const SizedBox(height: 4),
                    Text(
                      _preview,
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: GoogleFonts.lora(
                        fontSize: 12.5,
                        height: 1.35,
                        color: p.textSecondary,
                      ),
                    ),
                  ],
                ),
              ),
              Padding(
                padding: const EdgeInsets.only(left: 4, top: 2),
                child: Icon(Icons.chevron_right, size: 20, color: p.outline),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
