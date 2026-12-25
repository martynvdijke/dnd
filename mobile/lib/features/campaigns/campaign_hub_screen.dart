import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/api_client.dart';
import '../../core/providers.dart';
import '../../data/api/campaign_api.dart';
import '../../data/models/campaign_hub.dart';
import '../shared/badge.dart';
import '../shared/confirm_dialog.dart';
import '../shared/metric_tile.dart';
import '../shared/section_header.dart';
import '../shared/states.dart';
import 'campaign_todos_tab.dart';
import 'wiki_tab.dart';

String _errorMessage(Object e) {
  if (e is ApiException && e.message.isNotEmpty) return e.message;
  return e
      .toString()
      .replaceFirst(RegExp(r'^ApiException\(\d+\):\s*'), '')
      .trim();
}

void _snackError(BuildContext context, Object e) {
  ScaffoldMessenger.of(context)
      .showSnackBar(SnackBar(content: Text(_errorMessage(e))));
}

String _roleLabel(String role) {
  final lower = role.trim().toLowerCase();
  if (lower == 'dm') return 'DM';
  if (lower == 'player') return 'Player';
  if (role.trim().isEmpty) return 'Member';
  return role.trim()[0].toUpperCase() + role.trim().substring(1);
}

String _questStatusLabel(String status) => switch (status) {
  'open' => 'Open',
  'in_progress' => 'In Progress',
  'done' => 'Done',
  'failed' => 'Failed',
  _ => status,
};

String _relationshipLabel(String relationship) => switch (relationship) {
  'current' => 'Current',
  'visited' => 'Visited',
  'plan' => 'Planned',
  'quest' => 'Quest',
  'other' => 'Other',
  _ => relationship,
};

String _noteStatusLabel(String status) => switch (status) {
  'open' => 'Open',
  'resolved' => 'Resolved',
  _ => status,
};

String _shortDate(String? raw) {
  if (raw == null || raw.isEmpty) return '';
  final t = raw.indexOf('T');
  return t > 0 ? raw.substring(0, t) : raw;
}

class CampaignHubScreen extends ConsumerStatefulWidget {
  final int campaignId;
  const CampaignHubScreen({super.key, required this.campaignId});

  @override
  ConsumerState<CampaignHubScreen> createState() => _CampaignHubScreenState();
}

class _CampaignHubScreenState extends ConsumerState<CampaignHubScreen>
    with SingleTickerProviderStateMixin {
  late TabController _tab;

  @override
  void initState() {
    super.initState();
    _tab = TabController(length: 7, vsync: this);
  }

  @override
  void dispose() {
    _tab.dispose();
    super.dispose();
  }

  Future<void> _refresh() async {
    try {
      await ref.read(campaignHubProvider(widget.campaignId).notifier).refresh();
    } catch (e) {
      if (mounted) _snackError(context, e);
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final async = ref.watch(campaignHubProvider(widget.campaignId));

    return Scaffold(
      backgroundColor: p.background,
      appBar: AppBar(
        title: Text(
          async.value?.campaign.name.isNotEmpty == true
              ? async.value!.campaign.name
              : 'Campaign Hub',
          style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh),
            tooltip: 'Refresh',
            onPressed: _refresh,
          ),
        ],
        bottom: TabBar(
          controller: _tab,
          isScrollable: true,
          labelColor: p.gold,
          unselectedLabelColor: p.textSecondary,
          indicatorColor: p.gold,
          labelStyle: GoogleFonts.cinzel(
            fontSize: 11,
            fontWeight: FontWeight.w800,
            letterSpacing: 0.6,
          ),
          tabs: const [
            Tab(text: 'OVERVIEW'),
            Tab(text: 'QUESTS'),
            Tab(text: 'LOCATIONS'),
            Tab(text: 'NPCS'),
            Tab(text: 'NOTES'),
            Tab(text: 'WIKI'),
            Tab(text: 'TODO'),
          ],
        ),
      ),
      body: async.when(
        loading: () => const LoadingState(message: 'Loading campaign hub…'),
        error: (e, _) =>
            ErrorState(message: _errorMessage(e), onRetry: _refresh),
        data: (hub) => TabBarView(
          controller: _tab,
          children: [
            _OverviewTab(hub: hub),
            _QuestsTab(campaignId: widget.campaignId, hub: hub),
            _LocationsTab(campaignId: widget.campaignId, hub: hub),
            _NpcsTab(campaignId: widget.campaignId, hub: hub),
            _NotesTab(campaignId: widget.campaignId, hub: hub),
            CampaignWikiTab(
              campaignId: widget.campaignId,
              isDm: hub.campaign.myRole.trim().toLowerCase() == 'dm',
            ),
            CampaignTodosTab(campaignId: widget.campaignId),
          ],
        ),
      ),
    );
  }
}

// ---------------------------------------------------------------------------
// Overview
// ---------------------------------------------------------------------------

class _OverviewTab extends StatelessWidget {
  final CampaignHub hub;
  const _OverviewTab({required this.hub});

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final c = hub.campaign;
    final current = hub.currentLocation;
    return SingleChildScrollView(
      padding: const EdgeInsets.only(bottom: 28),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Card(
            margin: const EdgeInsets.fromLTRB(12, 12, 12, 6),
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          c.name,
                          style: GoogleFonts.cinzel(
                            fontSize: 18,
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
                          color: p.gold.withValues(alpha: 0.14),
                          borderRadius: BorderRadius.circular(20),
                          border: Border.all(
                            color: p.gold.withValues(alpha: 0.35),
                          ),
                        ),
                        child: Text(
                          _roleLabel(c.myRole),
                          style: GoogleFonts.lora(
                            fontSize: 11,
                            fontWeight: FontWeight.w700,
                            color: p.goldLight,
                          ),
                        ),
                      ),
                    ],
                  ),
                  if (c.partyName.isNotEmpty) ...[
                    const SizedBox(height: 3),
                    Text(
                      c.partyName,
                      style: GoogleFonts.lora(
                        fontSize: 13,
                        color: p.textSecondary,
                      ),
                    ),
                  ],
                  if (c.description.isNotEmpty) ...[
                    const SizedBox(height: 10),
                    Text(
                      c.description,
                      style: GoogleFonts.lora(
                        fontSize: 14,
                        height: 1.4,
                        color: p.textSecondary,
                      ),
                    ),
                  ],
                ],
              ),
            ),
          ),
          const SectionHeader(
            icon: Icons.insights_outlined,
            title: 'Campaign stats',
          ),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 12),
            child: Wrap(
              spacing: 10,
              runSpacing: 10,
              children: [
                MetricTile(
                  label: 'Members',
                  value: '${hub.stats.members}',
                  icon: Icons.groups_outlined,
                ),
                MetricTile(
                  label: 'Characters',
                  value: '${hub.stats.characters}',
                  icon: Icons.person_outline,
                ),
                MetricTile(
                  label: 'Open quests',
                  value: '${hub.stats.openQuests}',
                  icon: Icons.auto_stories_outlined,
                ),
                MetricTile(
                  label: 'Visited locations',
                  value: '${hub.stats.visitedLocations}',
                  icon: Icons.place_outlined,
                ),
                MetricTile(
                  label: 'Open notes',
                  value: '${hub.stats.openNotes}',
                  icon: Icons.sticky_note_2_outlined,
                ),
              ],
            ),
          ),
          const SectionHeader(
            icon: Icons.place_outlined,
            title: 'Current location',
          ),
          if (current == null)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 4, 16, 8),
              child: Text(
                'No current location tracked.',
                style: GoogleFonts.lora(fontSize: 13, color: p.textSecondary),
              ),
            )
          else
            Card(
              margin: const EdgeInsets.fromLTRB(12, 4, 12, 6),
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Icon(Icons.place, size: 18, color: p.gold),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            current.locationName.isNotEmpty
                                ? current.locationName
                                : 'Location #${current.locationId}',
                            style: GoogleFonts.cinzel(
                              fontSize: 15,
                              fontWeight: FontWeight.w700,
                              color: p.textPrimary,
                            ),
                          ),
                        ),
                        StatusBadge(
                          label: _relationshipLabel(current.relationship),
                          color: p.gold,
                        ),
                      ],
                    ),
                    if (current.locationType.isNotEmpty) ...[
                      const SizedBox(height: 6),
                      Text(
                        current.locationType,
                        style: GoogleFonts.lora(
                          fontSize: 12,
                          color: p.textSecondary,
                        ),
                      ),
                    ],
                    if (current.description.isNotEmpty) ...[
                      const SizedBox(height: 8),
                      Text(
                        current.description,
                        style: GoogleFonts.lora(
                          fontSize: 13,
                          height: 1.35,
                          color: p.textSecondary,
                        ),
                      ),
                    ],
                    if (current.notes.isNotEmpty) ...[
                      const SizedBox(height: 8),
                      Text(
                        current.notes,
                        style: GoogleFonts.lora(
                          fontSize: 13,
                          color: p.textPrimary,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
            ),
          const SectionHeader(icon: Icons.history, title: 'Recent history'),
          if (hub.recentHistory.isEmpty)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 4, 16, 8),
              child: Text(
                'No recent history yet.',
                style: GoogleFonts.lora(fontSize: 13, color: p.textSecondary),
              ),
            )
          else
            ...hub.recentHistory.map(
              (item) => Card(
                margin: const EdgeInsets.fromLTRB(12, 4, 12, 4),
                child: Padding(
                  padding: const EdgeInsets.all(14),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          StatusBadge(
                            label: item.type.toUpperCase(),
                            color: p.textSecondary,
                          ),
                          const SizedBox(width: 8),
                          Expanded(
                            child: Text(
                              item.title,
                              style: GoogleFonts.lora(
                                fontSize: 14,
                                fontWeight: FontWeight.w600,
                                color: p.textPrimary,
                              ),
                            ),
                          ),
                        ],
                      ),
                      if (item.detail.isNotEmpty) ...[
                        const SizedBox(height: 6),
                        Text(
                          item.detail,
                          maxLines: 3,
                          overflow: TextOverflow.ellipsis,
                          style: GoogleFonts.lora(
                            fontSize: 13,
                            color: p.textSecondary,
                          ),
                        ),
                      ],
                      if (_shortDate(item.date).isNotEmpty) ...[
                        const SizedBox(height: 6),
                        Text(
                          _shortDate(item.date),
                          style: GoogleFonts.lora(
                            fontSize: 11,
                            color: p.textSecondary,
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}

// ---------------------------------------------------------------------------
// Quests
// ---------------------------------------------------------------------------

const _questStatuses = ['open', 'in_progress', 'done', 'failed'];

class _QuestsTab extends ConsumerStatefulWidget {
  final int campaignId;
  final CampaignHub hub;
  const _QuestsTab({required this.campaignId, required this.hub});

  @override
  ConsumerState<_QuestsTab> createState() => _QuestsTabState();
}

class _QuestsTabState extends ConsumerState<_QuestsTab> {
  String? _filter;
  String _textFilter = '';
  List<CampaignNpc> _npcs = const [];
  final TextEditingController _textFilterCtrl = TextEditingController();

  CampaignApi get _api => CampaignApi(ref.read(apiClientProvider));

  @override
  void initState() {
    super.initState();
    _loadNpcs();
  }

  @override
  void dispose() {
    _textFilterCtrl.dispose();
    super.dispose();
  }

  Future<void> _loadNpcs() async {
    try {
      final list = await _api.npcs(widget.campaignId);
      if (!mounted) return;
      setState(() => _npcs = list);
    } catch (_) {
      // Older servers or non-member responses: quests still render.
    }
  }

  Future<void> _mutate(Future<void> Function() action) async {
    try {
      await action();
      if (!mounted) return;
      await _loadNpcs();
      if (!mounted) return;
      await ref.read(campaignHubProvider(widget.campaignId).notifier).refresh();
    } catch (e) {
      if (mounted) _snackError(context, e);
    }
  }

  Future<void> _addQuest() async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) =>
          _QuestDialog(npcs: _npcs, locations: widget.hub.locations),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.createQuest(widget.campaignId, body);
    });
  }

  Future<void> _editQuest(CampaignQuest quest) async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => _QuestDialog(
        initial: quest,
        npcs: _npcs,
        locations: widget.hub.locations,
      ),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.updateQuest(quest.id, body);
    });
  }

  Future<void> _deleteQuest(CampaignQuest quest) async {
    final ok = await showVillumConfirmDialog(
      context,
      title: 'Delete quest?',
      message: 'Delete "${quest.name}"? This cannot be undone.',
      confirmLabel: 'Delete',
      confirmKey: const Key('confirm-delete'),
    );
    if (!ok) return;
    await _mutate(() async {
      await _api.deleteQuest(quest.id);
    });
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final hub = widget.hub;
    final role = hub.campaign.myRole.trim().toLowerCase();
    final canManage =
        role == 'dm' || role == 'player' || role == 'member' || role == 'co-dm';

    final query = _textFilter.trim().toLowerCase();
    final quests = hub.sharedQuests.where((q) {
      if (_filter != null && q.status != _filter) return false;
      if (query.isEmpty) return true;
      final haystack = [
        q.name,
        q.description,
        q.notes,
        q.rewards,
        q.dueDate,
        ...q.objectiveItems.map((o) => o.text),
        ...q.linkedNpcIdList.map((id) => _npcName(_npcs, id)),
        ...q.linkedLocationIdList.map((id) => _locationName(hub.locations, id)),
      ].join(' ').toLowerCase();
      return haystack.contains(query);
    }).toList();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
          child: Row(
            children: [
              Expanded(
                child: Text(
                  'Shared quests',
                  style: GoogleFonts.cinzel(
                    fontSize: 15,
                    fontWeight: FontWeight.w700,
                    color: p.textPrimary,
                  ),
                ),
              ),
              if (canManage)
                FilledButton.icon(
                  key: const Key('add-quest-button'),
                  onPressed: _addQuest,
                  icon: const Icon(Icons.add, size: 18),
                  label: const Text('Add quest'),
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
        SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          padding: const EdgeInsets.symmetric(horizontal: 12),
          child: Row(
            children: [
              Padding(
                padding: const EdgeInsets.only(right: 6),
                child: ChoiceChip(
                  key: const Key('quest-filter-all'),
                  label: const Text('All'),
                  selected: _filter == null,
                  onSelected: (_) => setState(() => _filter = null),
                ),
              ),
              for (final status in _questStatuses)
                Padding(
                  padding: const EdgeInsets.only(right: 6),
                  child: ChoiceChip(
                    key: Key('quest-filter-$status'),
                    label: Text(_questStatusLabel(status)),
                    selected: _filter == status,
                    onSelected: (_) => setState(() => _filter = status),
                  ),
                ),
            ],
          ),
        ),
        Padding(
          padding: const EdgeInsets.fromLTRB(12, 6, 12, 2),
          child: TextField(
            key: const Key('quest-text-filter'),
            controller: _textFilterCtrl,
            decoration: InputDecoration(
              isDense: true,
              hintText: 'Filter quests',
              prefixIcon: const Icon(Icons.search, size: 18),
              suffixIcon: _textFilter.isEmpty
                  ? null
                  : IconButton(
                      icon: const Icon(Icons.clear, size: 18),
                      onPressed: () {
                        _textFilterCtrl.clear();
                        setState(() => _textFilter = '');
                      },
                    ),
            ),
            onChanged: (v) => setState(() => _textFilter = v),
          ),
        ),
        Expanded(
          child: hub.sharedQuests.isEmpty
              ? const EmptyState(
                  icon: Icons.auto_stories_outlined,
                  title: 'No shared quests',
                  subtitle: 'Add a quest to track it for the whole table.',
                )
              : quests.isEmpty
              ? const EmptyState(
                  icon: Icons.filter_alt_outlined,
                  title: 'No quests here',
                  subtitle: 'No shared quests have this status.',
                )
              : ListView(
                  padding: const EdgeInsets.only(top: 4, bottom: 28),
                  children: [
                    for (final status in _questStatuses)
                      if (_filter == null || _filter == status)
                        ..._buildGroup(
                          context,
                          status,
                          quests.where((q) => q.status == status).toList(),
                          canManage,
                          _npcs,
                          hub.locations,
                        ),
                  ],
                ),
        ),
      ],
    );
  }

  List<Widget> _buildGroup(
    BuildContext context,
    String status,
    List<CampaignQuest> items,
    bool canManage,
    List<CampaignNpc> npcs,
    List<CampaignLocation> locations,
  ) {
    if (items.isEmpty) return const [];
    return [
      SectionHeader(
        icon: Icons.flag_outlined,
        title: _questStatusLabel(status),
        subtitle: '${items.length} quest${items.length == 1 ? '' : 's'}',
        padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
      ),
      for (final quest in items)
        _QuestCard(
          key: Key('quest-card-${quest.id}'),
          quest: quest,
          canManage: canManage,
          npcs: npcs,
          locations: locations,
          onEdit: () => _editQuest(quest),
          onDelete: () => _deleteQuest(quest),
        ),
    ];
  }
}

String _npcName(List<CampaignNpc> npcs, int id) {
  for (final n in npcs) {
    if (n.npcId == id || n.id == id) {
      return n.npcName.isNotEmpty ? n.npcName : 'NPC #$id';
    }
  }
  return 'NPC #$id';
}

String _locationName(List<CampaignLocation> locations, int id) {
  for (final l in locations) {
    if (l.locationId == id || l.id == id) {
      return l.locationName.isNotEmpty ? l.locationName : 'Location #$id';
    }
  }
  return 'Location #$id';
}

bool _isOverdue(CampaignQuest quest) {
  if (quest.dueDate.isEmpty) return false;
  if (quest.status == 'done' || quest.status == 'failed') return false;
  final parsed = DateTime.tryParse(quest.dueDate);
  if (parsed == null) return false;
  final now = DateTime.now();
  final today = DateTime(now.year, now.month, now.day);
  return parsed.isBefore(today);
}

class _QuestCard extends StatelessWidget {
  final CampaignQuest quest;
  final bool canManage;
  final List<CampaignNpc> npcs;
  final List<CampaignLocation> locations;
  final VoidCallback onEdit;
  final VoidCallback onDelete;
  const _QuestCard({
    super.key,
    required this.quest,
    required this.canManage,
    required this.npcs,
    required this.locations,
    required this.onEdit,
    required this.onDelete,
  });

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final total = quest.objectivesTotal;
    final done = quest.objectivesDone;
    final overdue = _isOverdue(quest);
    final npcNames = quest.linkedNpcIdList.map((id) => _npcName(npcs, id));
    final locationNames = quest.linkedLocationIdList.map(
      (id) => _locationName(locations, id),
    );
    return Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 12, 8, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Text(
                    quest.name,
                    style: GoogleFonts.cinzel(
                      fontSize: 15,
                      fontWeight: FontWeight.w700,
                      color: p.textPrimary,
                    ),
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: StatusBadge(
                    label: _questStatusLabel(quest.status),
                    color: _questStatusColor(p, quest.status),
                  ),
                ),
              ],
            ),
            if (quest.description.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(right: 8),
                child: Text(
                  quest.description,
                  style: GoogleFonts.lora(
                    fontSize: 13,
                    height: 1.35,
                    color: p.textSecondary,
                  ),
                ),
              ),
            ],
            if (quest.notes.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(right: 8),
                child: Text(
                  quest.notes,
                  style: GoogleFonts.lora(fontSize: 13, color: p.textPrimary),
                ),
              ),
            ],
            if (total > 0) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(right: 8),
                child: Row(
                  key: Key('quest-objectives-${quest.id}'),
                  children: [
                    Icon(Icons.checklist, size: 14, color: p.goldLight),
                    const SizedBox(width: 6),
                    Text(
                      'Objectives $done/$total',
                      style: GoogleFonts.lora(
                        fontSize: 12,
                        color: p.textSecondary,
                      ),
                    ),
                  ],
                ),
              ),
            ],
            if (quest.rewards.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(right: 8),
                child: Text(
                  'Rewards: ${quest.rewards}',
                  key: Key('quest-rewards-${quest.id}'),
                  style: GoogleFonts.lora(fontSize: 12, color: p.goldLight),
                ),
              ),
            ],
            if (quest.dueDate.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(right: 8),
                child: Text(
                  overdue
                      ? 'Due ${quest.dueDate} · Overdue'
                      : 'Due ${quest.dueDate}',
                  key: Key('quest-due-${quest.id}'),
                  style: GoogleFonts.lora(
                    fontSize: 12,
                    fontWeight: overdue ? FontWeight.w700 : FontWeight.w400,
                    color: overdue ? p.hpDying : p.textSecondary,
                  ),
                ),
              ),
            ],
            if (npcNames.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(right: 8),
                child: Text(
                  'NPCs: ${npcNames.join(', ')}',
                  key: Key('quest-linked-npcs-${quest.id}'),
                  style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
                ),
              ),
            ],
            if (locationNames.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(right: 8),
                child: Text(
                  'Locations: ${locationNames.join(', ')}',
                  key: Key('quest-linked-locations-${quest.id}'),
                  style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
                ),
              ),
            ],
            if (canManage)
              Row(
                mainAxisAlignment: MainAxisAlignment.end,
                children: [
                  IconButton(
                    key: Key('quest-edit-${quest.id}'),
                    tooltip: 'Edit quest',
                    icon: const Icon(Icons.edit_outlined, size: 20),
                    onPressed: onEdit,
                  ),
                  IconButton(
                    key: Key('quest-delete-${quest.id}'),
                    tooltip: 'Delete quest',
                    icon: Icon(
                      Icons.delete_outline,
                      size: 20,
                      color: p.hpDying,
                    ),
                    onPressed: onDelete,
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

Color _questStatusColor(VillumPalette p, String status) => switch (status) {
  'open' => p.goldLight,
  'in_progress' => p.hpTemp,
  'done' => p.hpHealthy,
  'failed' => p.hpDying,
  _ => p.textSecondary,
};

class _ObjectiveDraft {
  final TextEditingController text;
  bool done;
  _ObjectiveDraft(String initial, {this.done = false})
    : text = TextEditingController(text: initial);
  void dispose() => text.dispose();
}

class _QuestDialog extends StatefulWidget {
  final CampaignQuest? initial;
  final List<CampaignNpc> npcs;
  final List<CampaignLocation> locations;
  const _QuestDialog({
    this.initial,
    this.npcs = const [],
    this.locations = const [],
  });

  @override
  State<_QuestDialog> createState() => _QuestDialogState();
}

class _QuestDialogState extends State<_QuestDialog> {
  late final TextEditingController _name;
  late final TextEditingController _description;
  late final TextEditingController _notes;
  late final TextEditingController _rewards;
  late final TextEditingController _dueDate;
  final TextEditingController _newObjective = TextEditingController();
  late String _status;
  String? _nameError;
  final List<_ObjectiveDraft> _objectives = [];
  final Set<int> _selectedNpcIds = {};
  final Set<int> _selectedLocationIds = {};

  @override
  void initState() {
    super.initState();
    final i = widget.initial;
    _name = TextEditingController(text: i?.name ?? '');
    _description = TextEditingController(text: i?.description ?? '');
    _notes = TextEditingController(text: i?.notes ?? '');
    _rewards = TextEditingController(text: i?.rewards ?? '');
    _dueDate = TextEditingController(text: i?.dueDate ?? '');
    _status = i?.status.isNotEmpty == true ? i!.status : 'open';
    if (i != null) {
      for (final o in i.objectiveItems) {
        _objectives.add(_ObjectiveDraft(o.text, done: o.done));
      }
      _selectedNpcIds.addAll(i.linkedNpcIdList);
      _selectedLocationIds.addAll(i.linkedLocationIdList);
    }
  }

  @override
  void dispose() {
    _name.dispose();
    _description.dispose();
    _notes.dispose();
    _rewards.dispose();
    _dueDate.dispose();
    _newObjective.dispose();
    for (final o in _objectives) {
      o.dispose();
    }
    super.dispose();
  }

  void _addObjective() {
    final text = _newObjective.text.trim();
    if (text.isEmpty) return;
    setState(() {
      _objectives.add(_ObjectiveDraft(text));
      _newObjective.clear();
    });
  }

  void _removeObjective(int index) {
    setState(() {
      _objectives.removeAt(index).dispose();
    });
  }

  void _save() {
    final name = _name.text.trim();
    if (name.isEmpty) {
      setState(() => _nameError = 'Name is required');
      return;
    }
    final objectives = _objectives
        .map((o) => QuestObjective(text: o.text.text.trim(), done: o.done))
        .where((o) => o.text.isNotEmpty)
        .toList();
    final npcIds = _selectedNpcIds.toList()..sort();
    final locationIds = _selectedLocationIds.toList()..sort();
    Navigator.of(context).pop(<String, dynamic>{
      'name': name,
      'description': _description.text.trim(),
      'status': _status,
      'notes': _notes.text.trim(),
      'objectives': encodeObjectives(objectives),
      'rewards': _rewards.text.trim(),
      'due_date': _dueDate.text.trim(),
      'linked_npc_ids': encodeIdList(npcIds),
      'linked_location_ids': encodeIdList(locationIds),
    });
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return AlertDialog(
      title: Text(widget.initial == null ? 'Add quest' : 'Edit quest'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TextField(
              key: const Key('quest-name-field'),
              controller: _name,
              textInputAction: TextInputAction.next,
              decoration: InputDecoration(
                labelText: 'Name',
                errorText: _nameError,
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('quest-description-field'),
              controller: _description,
              maxLines: 3,
              decoration: const InputDecoration(labelText: 'Description'),
            ),
            const SizedBox(height: 12),
            Text(
              'Status',
              style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: [
                for (final status in _questStatuses)
                  ChoiceChip(
                    key: Key('quest-status-$status'),
                    label: Text(_questStatusLabel(status)),
                    selected: _status == status,
                    onSelected: (_) => setState(() => _status = status),
                  ),
              ],
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('quest-notes-field'),
              controller: _notes,
              maxLines: 2,
              decoration: const InputDecoration(labelText: 'Notes'),
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('quest-rewards-field'),
              controller: _rewards,
              maxLines: 2,
              decoration: const InputDecoration(labelText: 'Rewards'),
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('quest-due-date-field'),
              controller: _dueDate,
              decoration: const InputDecoration(
                labelText: 'Due date (YYYY-MM-DD)',
              ),
            ),
            const SizedBox(height: 12),
            Text(
              'Objectives',
              style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
            ),
            const SizedBox(height: 6),
            for (var i = 0; i < _objectives.length; i++)
              Row(
                key: Key('quest-objective-row-$i'),
                children: [
                  Checkbox(
                    key: Key('quest-objective-check-$i'),
                    value: _objectives[i].done,
                    onChanged: (v) =>
                        setState(() => _objectives[i].done = v ?? false),
                  ),
                  Expanded(
                    child: TextField(
                      key: Key('quest-objective-text-$i'),
                      controller: _objectives[i].text,
                      decoration: const InputDecoration(
                        isDense: true,
                        labelText: 'Objective',
                      ),
                    ),
                  ),
                  IconButton(
                    key: Key('quest-objective-remove-$i'),
                    tooltip: 'Remove objective',
                    icon: const Icon(Icons.close, size: 18),
                    onPressed: () => _removeObjective(i),
                  ),
                ],
              ),
            Row(
              children: [
                Expanded(
                  child: TextField(
                    key: const Key('quest-objective-new-field'),
                    controller: _newObjective,
                    decoration: const InputDecoration(
                      isDense: true,
                      labelText: 'Add objective',
                    ),
                    onSubmitted: (_) => _addObjective(),
                  ),
                ),
                IconButton(
                  key: const Key('quest-objective-add'),
                  tooltip: 'Add objective',
                  icon: const Icon(Icons.add),
                  onPressed: _addObjective,
                ),
              ],
            ),
            if (widget.npcs.isNotEmpty) ...[
              const SizedBox(height: 12),
              Text(
                'Linked NPCs',
                style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
              ),
              const SizedBox(height: 6),
              Wrap(
                spacing: 6,
                runSpacing: 6,
                children: [
                  for (final npc in widget.npcs)
                    Builder(
                      builder: (_) {
                        final id = npc.npcId != 0 ? npc.npcId : npc.id;
                        return FilterChip(
                          key: Key('quest-link-npc-$id'),
                          label: Text(
                            npc.npcName.isNotEmpty ? npc.npcName : 'NPC #$id',
                          ),
                          selected: _selectedNpcIds.contains(id),
                          onSelected: (sel) => setState(() {
                            if (sel) {
                              _selectedNpcIds.add(id);
                            } else {
                              _selectedNpcIds.remove(id);
                            }
                          }),
                        );
                      },
                    ),
                ],
              ),
            ],
            if (widget.locations.isNotEmpty) ...[
              const SizedBox(height: 12),
              Text(
                'Linked Locations',
                style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
              ),
              const SizedBox(height: 6),
              Wrap(
                spacing: 6,
                runSpacing: 6,
                children: [
                  for (final loc in widget.locations)
                    Builder(
                      builder: (_) {
                        final id = loc.locationId != 0
                            ? loc.locationId
                            : loc.id;
                        return FilterChip(
                          key: Key('quest-link-location-$id'),
                          label: Text(
                            loc.locationName.isNotEmpty
                                ? loc.locationName
                                : 'Location #$id',
                          ),
                          selected: _selectedLocationIds.contains(id),
                          onSelected: (sel) => setState(() {
                            if (sel) {
                              _selectedLocationIds.add(id);
                            } else {
                              _selectedLocationIds.remove(id);
                            }
                          }),
                        );
                      },
                    ),
                ],
              ),
            ],
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('quest-save'),
          onPressed: _save,
          child: const Text('Save'),
        ),
      ],
    );
  }
}

// ---------------------------------------------------------------------------
// Locations
// ---------------------------------------------------------------------------

const _relationships = ['current', 'visited', 'plan', 'quest', 'other'];

class _LocationsTab extends ConsumerStatefulWidget {
  final int campaignId;
  final CampaignHub hub;
  const _LocationsTab({required this.campaignId, required this.hub});

  @override
  ConsumerState<_LocationsTab> createState() => _LocationsTabState();
}

class _LocationsTabState extends ConsumerState<_LocationsTab> {
  CampaignApi get _api => CampaignApi(ref.read(apiClientProvider));
  List<CampaignMap> _maps = const [];

  @override
  void initState() {
    super.initState();
    _loadMaps();
  }

  Future<void> _loadMaps() async {
    try {
      final list = await _api.maps(widget.campaignId);
      if (!mounted) return;
      setState(() => _maps = list);
    } catch (_) {
      // A missing or forbidden map endpoint leaves the map library empty.
    }
  }

  Future<void> _mutate(Future<void> Function() action) async {
    try {
      await action();
      if (!mounted) return;
      await _loadMaps();
      if (!mounted) return;
      await ref.read(campaignHubProvider(widget.campaignId).notifier).refresh();
    } catch (e) {
      if (mounted) _snackError(context, e);
    }
  }

  Future<void> _addLocation() async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => const _LocationDialog(),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.createLocation(widget.campaignId, body);
    });
  }

  Future<void> _editLocation(CampaignLocation location) async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => _LocationDialog(initial: location),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.updateLocation(location.id, body);
    });
  }

  Future<void> _markCurrent(CampaignLocation location) async {
    await _mutate(() async {
      await _api.updateLocation(location.id, {'relationship': 'current'});
    });
  }

  Future<void> _deleteLocation(CampaignLocation location) async {
    final name = location.locationName.isNotEmpty
        ? location.locationName
        : 'Location #${location.locationId}';
    final ok = await showVillumConfirmDialog(
      context,
      title: 'Remove location?',
      message: 'Remove "$name" from this campaign? This cannot be undone.',
      confirmLabel: 'Remove',
      confirmKey: const Key('confirm-delete'),
    );
    if (!ok) return;
    await _mutate(() async {
      await _api.deleteLocation(location.id);
    });
  }

  Future<void> _addMap() async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => const _MapDialog(),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.createMap(widget.campaignId, body);
    });
  }

  Future<void> _editMap(CampaignMap map) async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => _MapDialog(initial: map),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.updateMap(map.id, {
        ...body,
        'is_active': map.isActive,
        'fog_of_war': map.fogOfWar,
      });
    });
  }

  Future<void> _activateMap(CampaignMap map) async {
    await _mutate(() async {
      await _api.activateMap(widget.campaignId, map.id);
    });
  }

  Future<void> _deleteMap(CampaignMap map) async {
    final ok = await showVillumConfirmDialog(
      context,
      title: 'Delete map?',
      message: 'Delete "${map.name}"? This cannot be undone.',
      confirmLabel: 'Delete',
      confirmKey: const Key('confirm-delete'),
    );
    if (!ok) return;
    await _mutate(() async {
      await _api.deleteMap(map.id);
    });
  }

  Future<void> _manageMap(CampaignMap map) async {
    await showDialog<void>(
      context: context,
      builder: (_) =>
          _MapManagerDialog(map: map, api: _api, onChanged: _loadMaps),
    );
    if (mounted) await _loadMaps();
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final hub = widget.hub;
    final role = hub.campaign.myRole.trim().toLowerCase();
    final canManage =
        role == 'dm' || role == 'player' || role == 'member' || role == 'co-dm';
    final isDm = role == 'dm';

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Expanded(
          child: ListView(
            padding: const EdgeInsets.only(top: 4, bottom: 28),
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 8, 16, 4),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(
                        'Map library',
                        style: GoogleFonts.cinzel(
                          fontSize: 15,
                          fontWeight: FontWeight.w700,
                          color: p.textPrimary,
                        ),
                      ),
                    ),
                    if (isDm)
                      FilledButton.icon(
                        key: const Key('add-map-button'),
                        onPressed: _addMap,
                        icon: const Icon(Icons.add, size: 18),
                        label: const Text('Add map'),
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
              if (_maps.isEmpty)
                Padding(
                  padding: const EdgeInsets.fromLTRB(16, 4, 16, 8),
                  child: Text(
                    'No campaign maps yet.',
                    style: GoogleFonts.lora(
                      fontSize: 13,
                      color: p.textSecondary,
                    ),
                  ),
                )
              else
                for (final map in _maps)
                  _MapCard(
                    key: Key('map-card-${map.id}'),
                    map: map,
                    canManage: isDm,
                    onActivate: () => _activateMap(map),
                    onEdit: () => _editMap(map),
                    onDelete: () => _deleteMap(map),
                    onManage: () => _manageMap(map),
                  ),
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 16, 16, 4),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(
                        'Travel locations',
                        style: GoogleFonts.cinzel(
                          fontSize: 15,
                          fontWeight: FontWeight.w700,
                          color: p.textPrimary,
                        ),
                      ),
                    ),
                    if (canManage)
                      FilledButton.icon(
                        key: const Key('add-location-button'),
                        onPressed: _addLocation,
                        icon: const Icon(
                          Icons.add_location_alt_outlined,
                          size: 18,
                        ),
                        label: const Text('Add location'),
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
              if (hub.locations.isEmpty)
                Padding(
                  padding: const EdgeInsets.fromLTRB(16, 4, 16, 8),
                  child: Text(
                    'No travel locations yet.',
                    style: GoogleFonts.lora(
                      fontSize: 13,
                      color: p.textSecondary,
                    ),
                  ),
                )
              else
                for (final loc in hub.locations)
                  _LocationCard(
                    key: Key('location-card-${loc.id}'),
                    location: loc,
                    canManage: canManage,
                    onMarkCurrent: () => _markCurrent(loc),
                    onEdit: () => _editLocation(loc),
                    onDelete: () => _deleteLocation(loc),
                  ),
            ],
          ),
        ),
      ],
    );
  }
}

class _MapCard extends StatelessWidget {
  final CampaignMap map;
  final bool canManage;
  final VoidCallback onActivate;
  final VoidCallback onEdit;
  final VoidCallback onDelete;
  final VoidCallback onManage;
  const _MapCard({
    super.key,
    required this.map,
    required this.canManage,
    required this.onActivate,
    required this.onEdit,
    required this.onDelete,
    required this.onManage,
  });

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 12, 8, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(
                  Icons.map_outlined,
                  size: 18,
                  color: map.isActive ? p.gold : p.textSecondary,
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    map.name.isNotEmpty ? map.name : 'Map #${map.id}',
                    style: GoogleFonts.cinzel(
                      fontSize: 15,
                      fontWeight: FontWeight.w700,
                      color: p.textPrimary,
                    ),
                  ),
                ),
                if (map.isActive)
                  Padding(
                    padding: const EdgeInsets.only(right: 8),
                    child: StatusBadge(label: 'Active', color: p.gold),
                  ),
              ],
            ),
            const SizedBox(height: 4),
            Padding(
              padding: const EdgeInsets.only(left: 26),
              child: Text(
                '${map.width}×${map.height} · grid ${map.gridSize} ${map.gridUnits}',
                style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
              ),
            ),
            if (canManage)
              Wrap(
                alignment: WrapAlignment.end,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  if (!map.isActive)
                    TextButton.icon(
                      key: Key('map-activate-${map.id}'),
                      onPressed: onActivate,
                      icon: const Icon(Icons.star_outline, size: 16),
                      label: const Text('Activate'),
                    ),
                  TextButton.icon(
                    key: Key('map-manage-${map.id}'),
                    onPressed: onManage,
                    icon: const Icon(Icons.tune, size: 16),
                    label: const Text('Manage'),
                  ),
                  IconButton(
                    key: Key('map-edit-${map.id}'),
                    tooltip: 'Edit map',
                    icon: const Icon(Icons.edit_outlined, size: 20),
                    onPressed: onEdit,
                  ),
                  IconButton(
                    key: Key('map-delete-${map.id}'),
                    tooltip: 'Delete map',
                    icon: Icon(
                      Icons.delete_outline,
                      size: 20,
                      color: p.hpDying,
                    ),
                    onPressed: onDelete,
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

class _MapDialog extends StatefulWidget {
  final CampaignMap? initial;
  const _MapDialog({this.initial});

  @override
  State<_MapDialog> createState() => _MapDialogState();
}

class _MapDialogState extends State<_MapDialog> {
  late final TextEditingController _name;
  late final TextEditingController _imageUrl;
  late final TextEditingController _width;
  late final TextEditingController _height;
  late final TextEditingController _gridSize;
  late final TextEditingController _gridUnits;
  String? _nameError;

  @override
  void initState() {
    super.initState();
    final i = widget.initial;
    _name = TextEditingController(text: i?.name ?? '');
    _imageUrl = TextEditingController(text: i?.imageUrl ?? '');
    _width = TextEditingController(text: '${i?.width ?? 800}');
    _height = TextEditingController(text: '${i?.height ?? 600}');
    _gridSize = TextEditingController(text: '${i?.gridSize ?? 50}');
    _gridUnits = TextEditingController(text: i?.gridUnits ?? 'ft');
  }

  @override
  void dispose() {
    _name.dispose();
    _imageUrl.dispose();
    _width.dispose();
    _height.dispose();
    _gridSize.dispose();
    _gridUnits.dispose();
    super.dispose();
  }

  void _save() {
    final name = _name.text.trim();
    if (name.isEmpty) {
      setState(() => _nameError = 'Name is required');
      return;
    }
    final units = _gridUnits.text.trim();
    Navigator.of(context).pop(<String, dynamic>{
      'name': name,
      'image_url': _imageUrl.text.trim(),
      'width': int.tryParse(_width.text.trim()) ?? 800,
      'height': int.tryParse(_height.text.trim()) ?? 600,
      'grid_size': int.tryParse(_gridSize.text.trim()) ?? 50,
      'grid_units': units.isEmpty ? 'ft' : units,
    });
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text(widget.initial == null ? 'Add map' : 'Edit map'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TextField(
              key: const Key('map-name-field'),
              controller: _name,
              decoration: InputDecoration(
                labelText: 'Name',
                errorText: _nameError,
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('map-image-url-field'),
              controller: _imageUrl,
              decoration: const InputDecoration(labelText: 'Image URL'),
            ),
            const SizedBox(height: 12),
            Row(
              children: [
                Expanded(
                  child: TextField(
                    key: const Key('map-width-field'),
                    controller: _width,
                    keyboardType: TextInputType.number,
                    decoration: const InputDecoration(labelText: 'Width'),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: TextField(
                    key: const Key('map-height-field'),
                    controller: _height,
                    keyboardType: TextInputType.number,
                    decoration: const InputDecoration(labelText: 'Height'),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 12),
            Row(
              children: [
                Expanded(
                  child: TextField(
                    key: const Key('map-grid-size-field'),
                    controller: _gridSize,
                    keyboardType: TextInputType.number,
                    decoration: const InputDecoration(labelText: 'Grid size'),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: TextField(
                    key: const Key('map-grid-units-field'),
                    controller: _gridUnits,
                    decoration: const InputDecoration(labelText: 'Grid units'),
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('map-save'),
          onPressed: _save,
          child: const Text('Save'),
        ),
      ],
    );
  }
}

class _MapManagerDialog extends StatefulWidget {
  final CampaignMap map;
  final CampaignApi api;
  final Future<void> Function()? onChanged;
  const _MapManagerDialog({
    required this.map,
    required this.api,
    this.onChanged,
  });

  @override
  State<_MapManagerDialog> createState() => _MapManagerDialogState();
}

class _MapManagerDialogState extends State<_MapManagerDialog> {
  List<MapPin> _pins = const [];
  late List<List<int>> _fog;
  Offset? _pick;
  bool _loadingPins = true;
  final TextEditingController _pinName = TextEditingController();
  final TextEditingController _pinType = TextEditingController();
  final TextEditingController _pinIcon = TextEditingController(text: 'pin');
  final TextEditingController _pinColor = TextEditingController(
    text: '#b8963e',
  );
  bool _pinHidden = false;

  @override
  void initState() {
    super.initState();
    _fog = normalizeFogGrid(widget.map.fogOfWar);
    _loadPins();
  }

  @override
  void dispose() {
    _pinName.dispose();
    _pinType.dispose();
    _pinIcon.dispose();
    _pinColor.dispose();
    super.dispose();
  }

  Future<void> _loadPins() async {
    try {
      final pins = await widget.api.mapPins(widget.map.id);
      if (!mounted) return;
      setState(() {
        _pins = pins;
        _loadingPins = false;
      });
    } catch (_) {
      if (!mounted) return;
      setState(() {
        _pins = const [];
        _loadingPins = false;
      });
    }
  }

  Future<void> _addPin() async {
    final name = _pinName.text.trim();
    if (name.isEmpty) return;
    final width = widget.map.width;
    final height = widget.map.height;
    final pos = _pick ?? Offset(width / 2, height / 2);
    try {
      await widget.api.createMapPin(widget.map.id, {
        'name': name,
        'type': _pinType.text.trim(),
        'x': pos.dx.roundToDouble(),
        'y': pos.dy.roundToDouble(),
        'icon': _pinIcon.text.trim().isEmpty ? 'pin' : _pinIcon.text.trim(),
        'color': _pinColor.text.trim().isEmpty
            ? '#b8963e'
            : _pinColor.text.trim(),
        'description': '',
        'linked_entity_type': '',
        'is_hidden': _pinHidden,
        'sort_order': 0,
        'snap_to_grid': false,
      });
      _pinName.clear();
      _pinType.clear();
      _pinHidden = false;
      _pick = null;
      await _loadPins();
      await widget.onChanged?.call();
    } catch (e) {
      if (mounted) _snackError(context, e);
    }
  }

  Future<void> _togglePinHidden(MapPin pin) async {
    try {
      await widget.api.updateMapPin(pin.id, {
        'name': pin.name,
        'type': pin.type,
        'x': pin.x,
        'y': pin.y,
        'icon': pin.icon,
        'color': pin.color,
        'description': pin.description,
        'linked_entity_type': pin.linkedEntityType,
        if (pin.linkedEntityId != null) 'linked_entity_id': pin.linkedEntityId,
        'is_hidden': !pin.isHidden,
        'sort_order': pin.sortOrder,
        'snap_to_grid': pin.snapToGrid,
      });
      await _loadPins();
    } catch (e) {
      if (mounted) _snackError(context, e);
    }
  }

  Future<void> _deletePin(MapPin pin) async {
    try {
      await widget.api.deleteMapPin(pin.id);
      await _loadPins();
    } catch (e) {
      if (mounted) _snackError(context, e);
    }
  }

  Future<void> _saveFog() async {
    final json = encodeFogGrid(_fog);
    try {
      await widget.api.updateFog(widget.map.id, json);
      await widget.onChanged?.call();
      if (mounted) {
        ScaffoldMessenger.of(context)
            .showSnackBar(const SnackBar(content: Text('Fog of war saved')));
      }
    } catch (e) {
      if (mounted) _snackError(context, e);
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final map = widget.map;
    final width = map.width > 0 ? map.width : 800;
    final height = map.height > 0 ? map.height : 600;
    final rows = _fog.length;
    final cols = rows == 0 ? 0 : _fog.first.length;
    return Dialog(
      insetPadding: const EdgeInsets.all(12),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 560, maxHeight: 720),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 12, 8, 8),
              child: Row(
                children: [
                  Expanded(
                    child: Text(
                      'Map manager — ${map.name}',
                      style: GoogleFonts.cinzel(
                        fontSize: 16,
                        fontWeight: FontWeight.w700,
                        color: p.textPrimary,
                      ),
                    ),
                  ),
                  IconButton(
                    icon: const Icon(Icons.close),
                    onPressed: () => Navigator.of(context).pop(),
                  ),
                ],
              ),
            ),
            Flexible(
              child: SingleChildScrollView(
                padding: const EdgeInsets.fromLTRB(16, 0, 16, 12),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    LayoutBuilder(
                      builder: (ctx, constraints) {
                        final previewWidth = constraints.maxWidth;
                        final previewHeight = previewWidth * (height / width);
                        return GestureDetector(
                          key: const Key('map-manager-preview'),
                          onTapDown: (d) => _handlePreviewTap(
                            d.localPosition,
                            previewWidth,
                            previewHeight,
                          ),
                          child: _MapPreview(
                            map: map,
                            width: previewWidth,
                            height: previewHeight,
                            pick: _pick,
                            fog: _fog,
                          ),
                        );
                      },
                    ),
                    const SizedBox(height: 6),
                    Text(
                      _pick == null
                          ? 'Tap the map to choose a pin position (defaults to centre).'
                          : 'Selected: (${_pick!.dx.round()}, ${_pick!.dy.round()})',
                      key: const Key('map-pin-pick-coords'),
                      style: GoogleFonts.lora(
                        fontSize: 12,
                        color: p.textSecondary,
                      ),
                    ),
                    const SizedBox(height: 12),
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            'Fog of war',
                            style: GoogleFonts.cinzel(
                              fontSize: 14,
                              fontWeight: FontWeight.w700,
                              color: p.textPrimary,
                            ),
                          ),
                        ),
                        FilledButton.icon(
                          key: const Key('fog-save'),
                          onPressed: _saveFog,
                          icon: const Icon(Icons.save_outlined, size: 16),
                          label: const Text('Save fog'),
                        ),
                      ],
                    ),
                    const SizedBox(height: 6),
                    if (rows > 0 && cols > 0)
                      GridView.builder(
                        shrinkWrap: true,
                        physics: const NeverScrollableScrollPhysics(),
                        gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
                          crossAxisCount: cols,
                          childAspectRatio: 1.2,
                        ),
                        itemCount: rows * cols,
                        itemBuilder: (context, index) {
                          final r = index ~/ cols;
                          final c = index % cols;
                          final fogged = _fog[r][c] == 1;
                          return GestureDetector(
                            key: Key('fog-cell-$r-$c'),
                            onTap: () => setState(() {
                              _fog[r][c] = fogged ? 0 : 1;
                            }),
                            child: Container(
                              decoration: BoxDecoration(
                                color: fogged
                                    ? const Color(0xD90F0C08)
                                    : Colors.transparent,
                                border: Border.all(
                                  color: p.border.withValues(alpha: 0.5),
                                  width: 0.5,
                                ),
                              ),
                            ),
                          );
                        },
                      ),
                    const SizedBox(height: 16),
                    Text(
                      'Pins',
                      style: GoogleFonts.cinzel(
                        fontSize: 14,
                        fontWeight: FontWeight.w700,
                        color: p.textPrimary,
                      ),
                    ),
                    const SizedBox(height: 6),
                    if (_loadingPins)
                      const LinearProgressIndicator(minHeight: 2)
                    else if (_pins.isEmpty)
                      Text(
                        'No pins on this map yet.',
                        style: GoogleFonts.lora(
                          fontSize: 12,
                          color: p.textSecondary,
                        ),
                      )
                    else
                      for (final pin in _pins)
                        Container(
                          key: Key('map-pin-${pin.id}'),
                          margin: const EdgeInsets.only(bottom: 6),
                          padding: const EdgeInsets.symmetric(
                            horizontal: 10,
                            vertical: 6,
                          ),
                          decoration: BoxDecoration(
                            border: Border.all(color: p.border),
                            borderRadius: BorderRadius.circular(8),
                          ),
                          child: Row(
                            children: [
                              Expanded(
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    Text(
                                      '${pin.name}${pin.type.isNotEmpty ? ' · ${pin.type}' : ''}${pin.isHidden ? ' (hidden)' : ''}',
                                      style: GoogleFonts.lora(
                                        fontSize: 13,
                                        fontWeight: FontWeight.w600,
                                        color: p.textPrimary,
                                      ),
                                    ),
                                    Text(
                                      '(${pin.x.round()}, ${pin.y.round()})',
                                      style: GoogleFonts.lora(
                                        fontSize: 11,
                                        color: p.textSecondary,
                                      ),
                                    ),
                                  ],
                                ),
                              ),
                              TextButton(
                                key: Key('map-pin-toggle-${pin.id}'),
                                onPressed: () => _togglePinHidden(pin),
                                child: Text(pin.isHidden ? 'Show' : 'Hide'),
                              ),
                              IconButton(
                                key: Key('map-pin-delete-${pin.id}'),
                                tooltip: 'Delete pin',
                                icon: Icon(
                                  Icons.delete_outline,
                                  size: 18,
                                  color: p.hpDying,
                                ),
                                onPressed: () => _deletePin(pin),
                              ),
                            ],
                          ),
                        ),
                    const SizedBox(height: 8),
                    Text(
                      'Add pin',
                      style: GoogleFonts.cinzel(
                        fontSize: 14,
                        fontWeight: FontWeight.w700,
                        color: p.textPrimary,
                      ),
                    ),
                    const SizedBox(height: 6),
                    TextField(
                      key: const Key('map-pin-name-field'),
                      controller: _pinName,
                      decoration: const InputDecoration(
                        isDense: true,
                        labelText: 'Pin name',
                      ),
                    ),
                    const SizedBox(height: 8),
                    Row(
                      children: [
                        Expanded(
                          child: TextField(
                            key: const Key('map-pin-type-field'),
                            controller: _pinType,
                            decoration: const InputDecoration(
                              isDense: true,
                              labelText: 'Type',
                            ),
                          ),
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: TextField(
                            key: const Key('map-pin-icon-field'),
                            controller: _pinIcon,
                            decoration: const InputDecoration(
                              isDense: true,
                              labelText: 'Icon',
                            ),
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 8),
                    Row(
                      children: [
                        Expanded(
                          child: TextField(
                            key: const Key('map-pin-color-field'),
                            controller: _pinColor,
                            decoration: const InputDecoration(
                              isDense: true,
                              labelText: 'Color',
                            ),
                          ),
                        ),
                        const SizedBox(width: 8),
                        Row(
                          children: [
                            Checkbox(
                              key: const Key('map-pin-hidden-toggle'),
                              value: _pinHidden,
                              onChanged: (v) =>
                                  setState(() => _pinHidden = v ?? false),
                            ),
                            const Text('Hidden'),
                          ],
                        ),
                      ],
                    ),
                    const SizedBox(height: 8),
                    Align(
                      alignment: Alignment.centerRight,
                      child: FilledButton.icon(
                        key: const Key('map-pin-add'),
                        onPressed: _addPin,
                        icon: const Icon(Icons.add, size: 16),
                        label: const Text('Add pin'),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }

  void _handlePreviewTap(Offset local, double w, double h) {
    if (w <= 0 || h <= 0) return;
    final fracX = (local.dx / w).clamp(0.0, 1.0);
    final fracY = (local.dy / h).clamp(0.0, 1.0);
    final mapWidth = widget.map.width > 0 ? widget.map.width : 800;
    final mapHeight = widget.map.height > 0 ? widget.map.height : 600;
    setState(() {
      _pick = Offset(fracX * mapWidth, fracY * mapHeight);
    });
  }
}

String encodeFogGrid(List<List<int>> grid) =>
    '[${grid.map((row) => '[${row.join(',')}]').join(',')}]';

class _MapPreview extends StatelessWidget {
  final CampaignMap map;
  final double width;
  final double height;
  final Offset? pick;
  final List<List<int>> fog;
  const _MapPreview({
    required this.map,
    required this.width,
    required this.height,
    required this.pick,
    required this.fog,
  });

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final rows = fog.length;
    final cols = rows == 0 ? 0 : fog.first.length;
    return Container(
      width: width,
      height: height,
      decoration: BoxDecoration(
        color: const Color(0xFF1B1712),
        border: Border.all(color: p.border),
        borderRadius: BorderRadius.circular(8),
        image: map.imageUrl.isNotEmpty
            ? DecorationImage(
                image: NetworkImage(map.imageUrl),
                fit: BoxFit.cover,
              )
            : null,
      ),
      child: Stack(
        children: [
          if (rows > 0 && cols > 0)
            Positioned.fill(
              child: IgnorePointer(
                child: Column(
                  children: [
                    for (var r = 0; r < rows; r++)
                      Expanded(
                        child: Row(
                          children: [
                            for (var c = 0; c < cols; c++)
                              Expanded(
                                child: Container(
                                  decoration: BoxDecoration(
                                    color: fog[r][c] == 1
                                        ? const Color(0xD9150C08)
                                        : Colors.transparent,
                                    border: Border.all(
                                      color: Colors.white.withValues(
                                        alpha: 0.08,
                                      ),
                                      width: 0.5,
                                    ),
                                  ),
                                ),
                              ),
                          ],
                        ),
                      ),
                  ],
                ),
              ),
            ),
          if (pick != null && map.width > 0 && map.height > 0)
            Positioned(
              left: (pick!.dx / map.width) * width - 6,
              top: (pick!.dy / map.height) * height - 6,
              child: Container(
                width: 12,
                height: 12,
                decoration: BoxDecoration(
                  color: p.gold,
                  shape: BoxShape.circle,
                  border: Border.all(color: Colors.black, width: 2),
                ),
              ),
            ),
        ],
      ),
    );
  }
}

class _LocationCard extends StatelessWidget {
  final CampaignLocation location;
  final bool canManage;
  final VoidCallback onMarkCurrent;
  final VoidCallback onEdit;
  final VoidCallback onDelete;
  const _LocationCard({
    super.key,
    required this.location,
    required this.canManage,
    required this.onMarkCurrent,
    required this.onEdit,
    required this.onDelete,
  });

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final l = location;
    final name = l.locationName.isNotEmpty
        ? l.locationName
        : 'Location #${l.locationId}';
    final isCurrent = l.relationship == 'current';
    return Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 12, 8, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(
                  isCurrent ? Icons.place : Icons.place_outlined,
                  size: 18,
                  color: isCurrent ? p.gold : p.textSecondary,
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    name,
                    style: GoogleFonts.cinzel(
                      fontSize: 15,
                      fontWeight: FontWeight.w700,
                      color: p.textPrimary,
                    ),
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: StatusBadge(
                    label: _relationshipLabel(l.relationship),
                    color: isCurrent ? p.gold : p.textSecondary,
                  ),
                ),
              ],
            ),
            if (l.locationType.isNotEmpty) ...[
              const SizedBox(height: 4),
              Padding(
                padding: const EdgeInsets.only(left: 26),
                child: Text(
                  l.locationType,
                  style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
                ),
              ),
            ],
            if (l.description.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(left: 26, right: 8),
                child: Text(
                  l.description,
                  style: GoogleFonts.lora(
                    fontSize: 13,
                    height: 1.35,
                    color: p.textSecondary,
                  ),
                ),
              ),
            ],
            if (l.notes.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(left: 26, right: 8),
                child: Text(
                  l.notes,
                  style: GoogleFonts.lora(fontSize: 13, color: p.textPrimary),
                ),
              ),
            ],
            if (canManage)
              Wrap(
                alignment: WrapAlignment.end,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  if (!isCurrent)
                    TextButton.icon(
                      key: Key('location-mark-current-${l.id}'),
                      onPressed: onMarkCurrent,
                      icon: const Icon(Icons.my_location, size: 16),
                      label: const Text('Mark current'),
                    ),
                  IconButton(
                    key: Key('location-edit-${l.id}'),
                    tooltip: 'Edit location',
                    icon: const Icon(Icons.edit_outlined, size: 20),
                    onPressed: onEdit,
                  ),
                  IconButton(
                    key: Key('location-delete-${l.id}'),
                    tooltip: 'Delete location',
                    icon: Icon(
                      Icons.delete_outline,
                      size: 20,
                      color: p.hpDying,
                    ),
                    onPressed: onDelete,
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

class _LocationDialog extends StatefulWidget {
  final CampaignLocation? initial;
  const _LocationDialog({this.initial});

  @override
  State<_LocationDialog> createState() => _LocationDialogState();
}

class _LocationDialogState extends State<_LocationDialog> {
  late final TextEditingController _locationId;
  late final TextEditingController _notes;
  late String _relationship;
  String? _locationIdError;

  @override
  void initState() {
    super.initState();
    final i = widget.initial;
    _locationId = TextEditingController(
      text: i == null ? '' : '${i.locationId}',
    );
    _notes = TextEditingController(text: i?.notes ?? '');
    _relationship = i?.relationship.isNotEmpty == true
        ? i!.relationship
        : 'visited';
  }

  @override
  void dispose() {
    _locationId.dispose();
    _notes.dispose();
    super.dispose();
  }

  void _save() {
    final isEdit = widget.initial != null;
    Map<String, dynamic> result;
    if (isEdit) {
      result = {'relationship': _relationship, 'notes': _notes.text.trim()};
    } else {
      final id = int.tryParse(_locationId.text.trim());
      if (id == null || id <= 0) {
        setState(() => _locationIdError = 'Enter a valid location ID');
        return;
      }
      result = {
        'location_id': id,
        'relationship': _relationship,
        'notes': _notes.text.trim(),
      };
    }
    Navigator.of(context).pop(result);
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final isEdit = widget.initial != null;
    return AlertDialog(
      title: Text(isEdit ? 'Edit location' : 'Add location'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (!isEdit) ...[
              TextField(
                key: const Key('location-id-field'),
                controller: _locationId,
                keyboardType: TextInputType.number,
                decoration: InputDecoration(
                  labelText: 'Location ID',
                  helperText: 'Find location IDs in the web app',
                  errorText: _locationIdError,
                ),
              ),
              const SizedBox(height: 12),
            ],
            Text(
              'Relationship',
              style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: [
                for (final relationship in _relationships)
                  ChoiceChip(
                    key: Key('location-relationship-$relationship'),
                    label: Text(_relationshipLabel(relationship)),
                    selected: _relationship == relationship,
                    onSelected: (_) =>
                        setState(() => _relationship = relationship),
                  ),
              ],
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('location-notes-field'),
              controller: _notes,
              maxLines: 3,
              decoration: const InputDecoration(labelText: 'Notes'),
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('location-save'),
          onPressed: _save,
          child: const Text('Save'),
        ),
      ],
    );
  }
}

// ---------------------------------------------------------------------------
// NPCs
// ---------------------------------------------------------------------------

class _NpcsTab extends ConsumerStatefulWidget {
  final int campaignId;
  final CampaignHub hub;
  const _NpcsTab({required this.campaignId, required this.hub});

  @override
  ConsumerState<_NpcsTab> createState() => _NpcsTabState();
}

class _NpcsTabState extends ConsumerState<_NpcsTab> {
  CampaignApi get _api => CampaignApi(ref.read(apiClientProvider));

  List<CampaignNpc> _npcs = const [];
  bool _loading = true;
  String _filter = '';
  final TextEditingController _filterCtrl = TextEditingController();

  bool get _canManage {
    final role = widget.hub.campaign.myRole.trim().toLowerCase();
    return role == 'dm' ||
        role == 'player' ||
        role == 'member' ||
        role == 'co-dm';
  }

  bool get _isDm => widget.hub.campaign.myRole.trim().toLowerCase() == 'dm';

  @override
  void initState() {
    super.initState();
    if (_canManage) _loadNpcs();
  }

  @override
  void dispose() {
    _filterCtrl.dispose();
    super.dispose();
  }

  Future<void> _loadNpcs() async {
    try {
      final list = await _api.npcs(widget.campaignId);
      if (!mounted) return;
      setState(() {
        _npcs = list;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() => _loading = false);
      _snackError(context, e);
    }
  }

  Future<void> _mutate(Future<void> Function() action) async {
    try {
      await action();
      if (!mounted) return;
      await _loadNpcs();
      if (!mounted) return;
      await ref.read(campaignHubProvider(widget.campaignId).notifier).refresh();
    } catch (e) {
      if (mounted) _snackError(context, e);
    }
  }

  Future<void> _createNpc() async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => const _NpcCreateDialog(),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.createAndLinkNpc(widget.campaignId, body);
    });
  }

  Future<void> _linkNpc() async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => const _NpcLinkDialog(),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.linkNpc(
        widget.campaignId,
        npcId: body['npc_id'] as int,
        role: body['role'] as String? ?? '',
        notes: body['notes'] as String? ?? '',
      );
    });
  }

  Future<void> _editNpc(CampaignNpc npc) async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => _NpcEditDialog(initial: npc),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.updateCampaignNpc(
        npc.id,
        role: body['role'] as String? ?? '',
        notes: body['notes'] as String? ?? '',
      );
    });
  }

  Future<void> _unlinkNpc(CampaignNpc npc) async {
    final ok = await showVillumConfirmDialog(
      context,
      title: 'Unlink NPC?',
      message: 'Unlink "${npc.displayName}" from this campaign?',
      confirmLabel: 'Unlink',
      confirmKey: const Key('confirm-delete'),
    );
    if (!ok) return;
    await _mutate(() async {
      await _api.unlinkCampaignNpc(npc.id);
    });
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final canManage = _canManage;
    final isDm = _isDm;
    if (!canManage) {
      return const EmptyState(
        icon: Icons.person_outline,
        title: 'NPCs unavailable',
        subtitle: 'NPC management is available to campaign members.',
      );
    }
    final query = _filter.trim().toLowerCase();
    final npcs = query.isEmpty
        ? _npcs
        : _npcs.where((n) {
            final haystack = [
              n.npcName,
              n.npcRace,
              n.npcClass,
              n.role,
              n.notes,
            ].join(' ').toLowerCase();
            return haystack.contains(query);
          }).toList();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
          child: Row(
            children: [
              Expanded(
                child: Text(
                  'Campaign NPCs',
                  style: GoogleFonts.cinzel(
                    fontSize: 15,
                    fontWeight: FontWeight.w700,
                    color: p.textPrimary,
                  ),
                ),
              ),
              if (isDm) ...[
                OutlinedButton.icon(
                  key: const Key('link-npc-button'),
                  onPressed: _linkNpc,
                  icon: const Icon(Icons.link, size: 16),
                  label: const Text('Link'),
                ),
                const SizedBox(width: 6),
                FilledButton.icon(
                  key: const Key('add-npc-button'),
                  onPressed: _createNpc,
                  icon: const Icon(Icons.add, size: 18),
                  label: const Text('Add NPC'),
                  style: FilledButton.styleFrom(
                    minimumSize: const Size(48, 40),
                    padding: const EdgeInsets.symmetric(
                      horizontal: 12,
                      vertical: 8,
                    ),
                  ),
                ),
              ],
            ],
          ),
        ),
        Padding(
          padding: const EdgeInsets.fromLTRB(12, 6, 12, 2),
          child: TextField(
            key: const Key('npc-filter-field'),
            controller: _filterCtrl,
            decoration: const InputDecoration(
              isDense: true,
              hintText: 'Filter NPCs',
              prefixIcon: Icon(Icons.search, size: 18),
            ),
            onChanged: (v) => setState(() => _filter = v),
          ),
        ),
        Expanded(
          child: _loading
              ? const LoadingState(message: 'Loading NPCs…')
              : npcs.isEmpty
              ? EmptyState(
                  icon: Icons.person_outline,
                  title: _npcs.isEmpty ? 'No campaign NPCs' : 'No matches',
                  subtitle: _npcs.isEmpty
                      ? 'Link an existing NPC or create a new one.'
                      : 'No campaign NPCs match that filter.',
                )
              : ListView.builder(
                  padding: const EdgeInsets.only(top: 4, bottom: 28),
                  itemCount: npcs.length,
                  itemBuilder: (context, i) {
                    final npc = npcs[i];
                    return _NpcCard(
                      key: Key('npc-card-${npc.id}'),
                      npc: npc,
                      canManage: isDm,
                      onEdit: () => _editNpc(npc),
                      onUnlink: () => _unlinkNpc(npc),
                    );
                  },
                ),
        ),
      ],
    );
  }
}

class _NpcCard extends StatelessWidget {
  final CampaignNpc npc;
  final bool canManage;
  final VoidCallback onEdit;
  final VoidCallback onUnlink;
  const _NpcCard({
    super.key,
    required this.npc,
    required this.canManage,
    required this.onEdit,
    required this.onUnlink,
  });

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final raceClass = [
      npc.npcRace,
      npc.npcClass,
    ].where((e) => e.trim().isNotEmpty).join(' · ');
    return Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 12, 8, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Text(
                    npc.displayName,
                    style: GoogleFonts.cinzel(
                      fontSize: 15,
                      fontWeight: FontWeight.w700,
                      color: p.textPrimary,
                    ),
                  ),
                ),
                if (npc.role.isNotEmpty)
                  Padding(
                    padding: const EdgeInsets.only(right: 8),
                    child: StatusBadge(label: npc.role, color: p.goldLight),
                  ),
              ],
            ),
            if (raceClass.isNotEmpty) ...[
              const SizedBox(height: 4),
              Text(
                raceClass,
                style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
              ),
            ],
            if (npc.notes.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(right: 8),
                child: Text(
                  npc.notes,
                  style: GoogleFonts.lora(fontSize: 13, color: p.textPrimary),
                ),
              ),
            ],
            if (canManage)
              Row(
                mainAxisAlignment: MainAxisAlignment.end,
                children: [
                  IconButton(
                    key: Key('npc-edit-${npc.id}'),
                    tooltip: 'Edit NPC',
                    icon: const Icon(Icons.edit_outlined, size: 20),
                    onPressed: onEdit,
                  ),
                  IconButton(
                    key: Key('npc-unlink-${npc.id}'),
                    tooltip: 'Unlink NPC',
                    icon: Icon(Icons.link_off, size: 20, color: p.hpDying),
                    onPressed: onUnlink,
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

class _NpcCreateDialog extends StatefulWidget {
  const _NpcCreateDialog();

  @override
  State<_NpcCreateDialog> createState() => _NpcCreateDialogState();
}

class _NpcCreateDialogState extends State<_NpcCreateDialog> {
  final _name = TextEditingController();
  final _race = TextEditingController();
  final _npcClass = TextEditingController();
  final _description = TextEditingController();
  final _role = TextEditingController();
  final _notes = TextEditingController();
  String? _nameError;

  @override
  void dispose() {
    _name.dispose();
    _race.dispose();
    _npcClass.dispose();
    _description.dispose();
    _role.dispose();
    _notes.dispose();
    super.dispose();
  }

  void _save() {
    final name = _name.text.trim();
    if (name.isEmpty) {
      setState(() => _nameError = 'Name is required');
      return;
    }
    Navigator.of(context).pop(<String, dynamic>{
      'name': name,
      'race': _race.text.trim(),
      'class': _npcClass.text.trim(),
      'description': _description.text.trim(),
      'role': _role.text.trim(),
      'notes': _notes.text.trim(),
    });
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Add NPC'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TextField(
              key: const Key('npc-name-field'),
              controller: _name,
              decoration: InputDecoration(
                labelText: 'Name',
                errorText: _nameError,
              ),
            ),
            const SizedBox(height: 10),
            Row(
              children: [
                Expanded(
                  child: TextField(
                    key: const Key('npc-race-field'),
                    controller: _race,
                    decoration: const InputDecoration(labelText: 'Race'),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: TextField(
                    key: const Key('npc-class-field'),
                    controller: _npcClass,
                    decoration: const InputDecoration(labelText: 'Class'),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('npc-role-field'),
              controller: _role,
              decoration: const InputDecoration(labelText: 'Role'),
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('npc-description-field'),
              controller: _description,
              maxLines: 2,
              decoration: const InputDecoration(labelText: 'Description'),
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('npc-notes-field'),
              controller: _notes,
              maxLines: 2,
              decoration: const InputDecoration(labelText: 'Notes'),
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('npc-save'),
          onPressed: _save,
          child: const Text('Save'),
        ),
      ],
    );
  }
}

class _NpcLinkDialog extends StatefulWidget {
  const _NpcLinkDialog();

  @override
  State<_NpcLinkDialog> createState() => _NpcLinkDialogState();
}

class _NpcLinkDialogState extends State<_NpcLinkDialog> {
  final _npcId = TextEditingController();
  final _role = TextEditingController();
  final _notes = TextEditingController();
  String? _npcIdError;

  @override
  void dispose() {
    _npcId.dispose();
    _role.dispose();
    _notes.dispose();
    super.dispose();
  }

  void _save() {
    final id = int.tryParse(_npcId.text.trim());
    if (id == null || id <= 0) {
      setState(() => _npcIdError = 'Enter a valid NPC ID');
      return;
    }
    Navigator.of(context).pop(<String, dynamic>{
      'npc_id': id,
      'role': _role.text.trim(),
      'notes': _notes.text.trim(),
    });
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Link NPC'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TextField(
              key: const Key('npc-link-id-field'),
              controller: _npcId,
              keyboardType: TextInputType.number,
              decoration: InputDecoration(
                labelText: 'NPC ID',
                helperText: 'Find NPC IDs in the web app',
                errorText: _npcIdError,
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('npc-link-role-field'),
              controller: _role,
              decoration: const InputDecoration(labelText: 'Role'),
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('npc-link-notes-field'),
              controller: _notes,
              maxLines: 2,
              decoration: const InputDecoration(labelText: 'Notes'),
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('npc-link-save'),
          onPressed: _save,
          child: const Text('Link'),
        ),
      ],
    );
  }
}

class _NpcEditDialog extends StatefulWidget {
  final CampaignNpc initial;
  const _NpcEditDialog({required this.initial});

  @override
  State<_NpcEditDialog> createState() => _NpcEditDialogState();
}

class _NpcEditDialogState extends State<_NpcEditDialog> {
  late final TextEditingController _role;
  late final TextEditingController _notes;

  @override
  void initState() {
    super.initState();
    _role = TextEditingController(text: widget.initial.role);
    _notes = TextEditingController(text: widget.initial.notes);
  }

  @override
  void dispose() {
    _role.dispose();
    _notes.dispose();
    super.dispose();
  }

  void _save() {
    Navigator.of(context).pop(<String, dynamic>{
      'role': _role.text.trim(),
      'notes': _notes.text.trim(),
    });
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text('Edit ${widget.initial.displayName}'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TextField(
              key: const Key('npc-edit-role-field'),
              controller: _role,
              decoration: const InputDecoration(labelText: 'Role'),
            ),
            const SizedBox(height: 10),
            TextField(
              key: const Key('npc-edit-notes-field'),
              controller: _notes,
              maxLines: 2,
              decoration: const InputDecoration(labelText: 'Notes'),
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('npc-edit-save'),
          onPressed: _save,
          child: const Text('Save'),
        ),
      ],
    );
  }
}

// ---------------------------------------------------------------------------
// Notes
// ---------------------------------------------------------------------------

class _NotesTab extends ConsumerStatefulWidget {
  final int campaignId;
  final CampaignHub hub;
  const _NotesTab({required this.campaignId, required this.hub});

  @override
  ConsumerState<_NotesTab> createState() => _NotesTabState();
}

class _NotesTabState extends ConsumerState<_NotesTab> {
  CampaignApi get _api => CampaignApi(ref.read(apiClientProvider));

  bool get _isDm => widget.hub.campaign.myRole.trim().toLowerCase() == 'dm';

  Future<void> _mutate(Future<void> Function() action) async {
    try {
      await action();
      if (!mounted) return;
      await ref.read(campaignHubProvider(widget.campaignId).notifier).refresh();
    } catch (e) {
      if (mounted) _snackError(context, e);
    }
  }

  Future<void> _addNote() async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => _NoteDialog(isDm: _isDm),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.createNote(widget.campaignId, body);
    });
  }

  Future<void> _editNote(CampaignNote note) async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => _NoteDialog(isDm: _isDm, initial: note),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.updateNote(note.id, body);
    });
  }

  Future<void> _toggleStatus(CampaignNote note) async {
    final next = note.status == 'resolved' ? 'open' : 'resolved';
    await _mutate(() async {
      await _api.updateNote(note.id, {'status': next});
    });
  }

  Future<void> _deleteNote(CampaignNote note) async {
    final ok = await showVillumConfirmDialog(
      context,
      title: 'Delete note?',
      message: 'Delete "${note.title}"? This cannot be undone.',
      confirmLabel: 'Delete',
      confirmKey: const Key('confirm-delete'),
    );
    if (!ok) return;
    await _mutate(() async {
      await _api.deleteNote(note.id);
    });
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final hub = widget.hub;
    final isDm = _isDm;
    // Defense in depth: never render a DM-only note to a player even if a
    // misbehaving server includes it.
    final notes = hub.notes.where((n) => isDm || n.visibility != 'dm').toList();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
          child: Row(
            children: [
              Expanded(
                child: Text(
                  'Shared notes',
                  style: GoogleFonts.cinzel(
                    fontSize: 15,
                    fontWeight: FontWeight.w700,
                    color: p.textPrimary,
                  ),
                ),
              ),
              FilledButton.icon(
                key: const Key('add-note-button'),
                onPressed: _addNote,
                icon: const Icon(Icons.add, size: 18),
                label: const Text('Add note'),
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
          child: notes.isEmpty
              ? const EmptyState(
                  icon: Icons.sticky_note_2_outlined,
                  title: 'No shared notes',
                  subtitle:
                      'Keep the table on the same page with shared notes.',
                )
              : ListView.builder(
                  padding: const EdgeInsets.only(top: 4, bottom: 28),
                  itemCount: notes.length,
                  itemBuilder: (context, i) {
                    final note = notes[i];
                    return _NoteCard(
                      key: Key('note-card-${note.id}'),
                      note: note,
                      onToggleStatus: () => _toggleStatus(note),
                      onEdit: () => _editNote(note),
                      onDelete: () => _deleteNote(note),
                    );
                  },
                ),
        ),
      ],
    );
  }
}

class _NoteCard extends StatelessWidget {
  final CampaignNote note;
  final VoidCallback onToggleStatus;
  final VoidCallback onEdit;
  final VoidCallback onDelete;
  const _NoteCard({
    super.key,
    required this.note,
    required this.onToggleStatus,
    required this.onEdit,
    required this.onDelete,
  });

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final isDm = note.visibility == 'dm';
    final resolved = note.status == 'resolved';
    return Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 12, 8, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Text(
                    note.title,
                    style: GoogleFonts.cinzel(
                      fontSize: 15,
                      fontWeight: FontWeight.w700,
                      color: p.textPrimary,
                    ),
                  ),
                ),
                const SizedBox(width: 6),
                StatusBadge(
                  label: isDm ? 'DM only' : 'Party',
                  color: isDm ? p.hpBloodied : p.goldLight,
                ),
                const SizedBox(width: 4),
                Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: StatusBadge(
                    label: _noteStatusLabel(note.status),
                    color: resolved ? p.hpHealthy : p.textSecondary,
                  ),
                ),
              ],
            ),
            if (note.content.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(right: 8),
                child: Text(
                  note.content,
                  style: GoogleFonts.lora(
                    fontSize: 13,
                    height: 1.35,
                    color: p.textSecondary,
                  ),
                ),
              ),
            ],
            if (note.linkedType.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(right: 8),
                child: Text(
                  'Linked ${note.linkedType}'
                  '${note.linkedId != null ? ' #${note.linkedId}' : ''}',
                  style: GoogleFonts.lora(fontSize: 11, color: p.textSecondary),
                ),
              ),
            ],
            Wrap(
              alignment: WrapAlignment.end,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                TextButton.icon(
                  key: Key('note-toggle-${note.id}'),
                  onPressed: onToggleStatus,
                  icon: Icon(
                    resolved ? Icons.replay : Icons.check_circle_outline,
                    size: 16,
                  ),
                  label: Text(resolved ? 'Reopen' : 'Mark resolved'),
                ),
                IconButton(
                  key: Key('note-edit-${note.id}'),
                  tooltip: 'Edit note',
                  icon: const Icon(Icons.edit_outlined, size: 20),
                  onPressed: onEdit,
                ),
                IconButton(
                  key: Key('note-delete-${note.id}'),
                  tooltip: 'Delete note',
                  icon: Icon(Icons.delete_outline, size: 20, color: p.hpDying),
                  onPressed: onDelete,
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _NoteDialog extends StatefulWidget {
  final bool isDm;
  final CampaignNote? initial;
  const _NoteDialog({required this.isDm, this.initial});

  @override
  State<_NoteDialog> createState() => _NoteDialogState();
}

class _NoteDialogState extends State<_NoteDialog> {
  late final TextEditingController _title;
  late final TextEditingController _content;
  late String _visibility;
  late String _status;
  String? _titleError;

  @override
  void initState() {
    super.initState();
    final i = widget.initial;
    _title = TextEditingController(text: i?.title ?? '');
    _content = TextEditingController(text: i?.content ?? '');
    _visibility = i?.visibility == 'dm' && widget.isDm ? 'dm' : 'party';
    _status = i?.status == 'resolved' ? 'resolved' : 'open';
  }

  @override
  void dispose() {
    _title.dispose();
    _content.dispose();
    super.dispose();
  }

  void _save() {
    final title = _title.text.trim();
    if (title.isEmpty) {
      setState(() => _titleError = 'Title is required');
      return;
    }
    Navigator.of(context).pop(<String, dynamic>{
      'title': title,
      'content': _content.text.trim(),
      'visibility': widget.isDm ? _visibility : 'party',
      'status': _status,
    });
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final isEdit = widget.initial != null;
    return AlertDialog(
      title: Text(isEdit ? 'Edit note' : 'Add note'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TextField(
              key: const Key('note-title-field'),
              controller: _title,
              textInputAction: TextInputAction.next,
              decoration: InputDecoration(
                labelText: 'Title',
                errorText: _titleError,
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              key: const Key('note-content-field'),
              controller: _content,
              maxLines: 4,
              decoration: const InputDecoration(labelText: 'Content'),
            ),
            const SizedBox(height: 12),
            Text(
              'Visibility',
              style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: [
                ChoiceChip(
                  key: const Key('note-visibility-party'),
                  label: const Text('Party'),
                  selected: _visibility == 'party',
                  onSelected: (_) => setState(() => _visibility = 'party'),
                ),
                if (widget.isDm)
                  ChoiceChip(
                    key: const Key('note-visibility-dm'),
                    label: const Text('DM only'),
                    selected: _visibility == 'dm',
                    onSelected: (_) => setState(() => _visibility = 'dm'),
                  ),
              ],
            ),
            const SizedBox(height: 12),
            Text(
              'Status',
              style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
            ),
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: [
                ChoiceChip(
                  key: const Key('note-status-open'),
                  label: const Text('Open'),
                  selected: _status == 'open',
                  onSelected: (_) => setState(() => _status = 'open'),
                ),
                ChoiceChip(
                  key: const Key('note-status-resolved'),
                  label: const Text('Resolved'),
                  selected: _status == 'resolved',
                  onSelected: (_) => setState(() => _status = 'resolved'),
                ),
              ],
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('note-save'),
          onPressed: _save,
          child: const Text('Save'),
        ),
      ],
    );
  }
}
