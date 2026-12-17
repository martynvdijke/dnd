import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/api_client.dart';
import '../../core/providers.dart';
import '../../data/api/campaign_api.dart';
import '../../data/models/campaign_hub.dart';
import '../shared/section_header.dart';
import '../shared/states.dart';

String _errorMessage(Object e) {
  if (e is ApiException && e.message.isNotEmpty) return e.message;
  return e
      .toString()
      .replaceFirst(RegExp(r'^ApiException\(\d+\):\s*'), '')
      .trim();
}

void _snackError(BuildContext context, Object e) {
  ScaffoldMessenger.of(context).showSnackBar(
    SnackBar(content: Text(_errorMessage(e))),
  );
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

Future<bool?> _confirm(
  BuildContext context, {
  required String title,
  required String message,
  required String confirmLabel,
}) {
  return showDialog<bool>(
    context: context,
    builder: (ctx) => AlertDialog(
      title: Text(title),
      content: Text(message),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(ctx).pop(false),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('confirm-delete'),
          onPressed: () => Navigator.of(ctx).pop(true),
          child: Text(confirmLabel),
        ),
      ],
    ),
  );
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
    _tab = TabController(length: 4, vsync: this);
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
            Tab(text: 'NOTES'),
          ],
        ),
      ),
      body: async.when(
        loading: () => const LoadingState(message: 'Loading campaign hub…'),
        error: (e, _) => ErrorState(
          message: _errorMessage(e),
          onRetry: _refresh,
        ),
        data: (hub) => TabBarView(
          controller: _tab,
          children: [
            _OverviewTab(hub: hub),
            _QuestsTab(campaignId: widget.campaignId, hub: hub),
            _LocationsTab(campaignId: widget.campaignId, hub: hub),
            _NotesTab(campaignId: widget.campaignId, hub: hub),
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
                _StatTile(
                  label: 'Members',
                  value: '${hub.stats.members}',
                  icon: Icons.groups_outlined,
                ),
                _StatTile(
                  label: 'Characters',
                  value: '${hub.stats.characters}',
                  icon: Icons.person_outline,
                ),
                _StatTile(
                  label: 'Open quests',
                  value: '${hub.stats.openQuests}',
                  icon: Icons.auto_stories_outlined,
                ),
                _StatTile(
                  label: 'Visited locations',
                  value: '${hub.stats.visitedLocations}',
                  icon: Icons.place_outlined,
                ),
                _StatTile(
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
                style: GoogleFonts.lora(
                  fontSize: 13,
                  color: p.textSecondary,
                ),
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
                        _Badge(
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
                style: GoogleFonts.lora(
                  fontSize: 13,
                  color: p.textSecondary,
                ),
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
                          _Badge(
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

class _StatTile extends StatelessWidget {
  final String label;
  final String value;
  final IconData icon;
  const _StatTile({
    required this.label,
    required this.value,
    required this.icon,
  });

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Container(
      constraints: const BoxConstraints(minWidth: 96),
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: p.card,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: p.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            children: [
              Icon(icon, size: 15, color: p.gold),
              const SizedBox(width: 6),
              Text(
                value,
                style: GoogleFonts.cinzel(
                  fontSize: 18,
                  fontWeight: FontWeight.w700,
                  color: p.textPrimary,
                ),
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            label,
            style: GoogleFonts.lora(
              fontSize: 11,
              color: p.textSecondary,
            ),
          ),
        ],
      ),
    );
  }
}

class _Badge extends StatelessWidget {
  final String label;
  final Color color;
  const _Badge({required this.label, required this.color});

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(20),
        border: Border.all(color: color.withValues(alpha: 0.35)),
      ),
      child: Text(
        label,
        style: GoogleFonts.lora(
          fontSize: 11,
          fontWeight: FontWeight.w700,
          color: color,
        ),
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

  CampaignApi get _api => CampaignApi(ref.read(apiClientProvider));

  Future<void> _mutate(Future<void> Function() action) async {
    try {
      await action();
      if (!mounted) return;
      await ref.read(campaignHubProvider(widget.campaignId).notifier).refresh();
    } catch (e) {
      if (mounted) _snackError(context, e);
    }
  }

  Future<void> _addQuest() async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => const _QuestDialog(),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.createQuest(widget.campaignId, body);
    });
  }

  Future<void> _editQuest(CampaignQuest quest) async {
    final body = await showDialog<Map<String, dynamic>>(
      context: context,
      builder: (_) => _QuestDialog(initial: quest),
    );
    if (body == null) return;
    await _mutate(() async {
      await _api.updateQuest(quest.id, body);
    });
  }

  Future<void> _deleteQuest(CampaignQuest quest) async {
    final ok = await _confirm(
      context,
      title: 'Delete quest?',
      message: 'Delete "${quest.name}"? This cannot be undone.',
      confirmLabel: 'Delete',
    );
    if (ok != true) return;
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
        role == 'dm' ||
        role == 'player' ||
        role == 'member' ||
        role == 'co-dm';

    final quests = _filter == null
        ? hub.sharedQuests
        : hub.sharedQuests.where((q) => q.status == _filter).toList();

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
          onEdit: () => _editQuest(quest),
          onDelete: () => _deleteQuest(quest),
        ),
    ];
  }
}

class _QuestCard extends StatelessWidget {
  final CampaignQuest quest;
  final bool canManage;
  final VoidCallback onEdit;
  final VoidCallback onDelete;
  const _QuestCard({
    super.key,
    required this.quest,
    required this.canManage,
    required this.onEdit,
    required this.onDelete,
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
                  child: _Badge(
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
                  style: GoogleFonts.lora(
                    fontSize: 13,
                    color: p.textPrimary,
                  ),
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

Color _questStatusColor(VillumPalette p, String status) => switch (status) {
  'open' => p.goldLight,
  'in_progress' => p.hpTemp,
  'done' => p.hpHealthy,
  'failed' => p.hpDying,
  _ => p.textSecondary,
};

class _QuestDialog extends StatefulWidget {
  final CampaignQuest? initial;
  const _QuestDialog({this.initial});

  @override
  State<_QuestDialog> createState() => _QuestDialogState();
}

class _QuestDialogState extends State<_QuestDialog> {
  late final TextEditingController _name;
  late final TextEditingController _description;
  late final TextEditingController _notes;
  late String _status;
  String? _nameError;

  @override
  void initState() {
    super.initState();
    final i = widget.initial;
    _name = TextEditingController(text: i?.name ?? '');
    _description = TextEditingController(text: i?.description ?? '');
    _notes = TextEditingController(text: i?.notes ?? '');
    _status = i?.status.isNotEmpty == true ? i!.status : 'open';
  }

  @override
  void dispose() {
    _name.dispose();
    _description.dispose();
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
      'description': _description.text.trim(),
      'status': _status,
      'notes': _notes.text.trim(),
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
              style: GoogleFonts.lora(
                fontSize: 12,
                color: p.textSecondary,
              ),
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

  Future<void> _mutate(Future<void> Function() action) async {
    try {
      await action();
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
    final ok = await _confirm(
      context,
      title: 'Remove location?',
      message: 'Remove "$name" from this campaign? This cannot be undone.',
      confirmLabel: 'Remove',
    );
    if (ok != true) return;
    await _mutate(() async {
      await _api.deleteLocation(location.id);
    });
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final hub = widget.hub;
    final role = hub.campaign.myRole.trim().toLowerCase();
    final canManage =
        role == 'dm' ||
        role == 'player' ||
        role == 'member' ||
        role == 'co-dm';

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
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
                  icon: const Icon(Icons.add_location_alt_outlined, size: 18),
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
        Expanded(
          child: hub.locations.isEmpty
              ? const EmptyState(
                  icon: Icons.map_outlined,
                  title: 'No travel locations',
                  subtitle:
                      'Track where the party is and places they have visited.',
                )
              : ListView.builder(
                  padding: const EdgeInsets.only(top: 4, bottom: 28),
                  itemCount: hub.locations.length,
                  itemBuilder: (context, i) {
                    final loc = hub.locations[i];
                    return _LocationCard(
                      key: Key('location-card-${loc.id}'),
                      location: loc,
                      canManage: canManage,
                      onMarkCurrent: () => _markCurrent(loc),
                      onEdit: () => _editLocation(loc),
                      onDelete: () => _deleteLocation(loc),
                    );
                  },
                ),
        ),
      ],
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
                  child: _Badge(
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
                  style: GoogleFonts.lora(
                    fontSize: 12,
                    color: p.textSecondary,
                  ),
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
                  style: GoogleFonts.lora(
                    fontSize: 13,
                    color: p.textPrimary,
                  ),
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

  bool get _isDm =>
      widget.hub.campaign.myRole.trim().toLowerCase() == 'dm';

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
    final ok = await _confirm(
      context,
      title: 'Delete note?',
      message: 'Delete "${note.title}"? This cannot be undone.',
      confirmLabel: 'Delete',
    );
    if (ok != true) return;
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
    final notes = hub.notes
        .where((n) => isDm || n.visibility != 'dm')
        .toList();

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
                  subtitle: 'Keep the table on the same page with shared notes.',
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
                _Badge(
                  label: isDm ? 'DM only' : 'Party',
                  color: isDm ? p.hpBloodied : p.goldLight,
                ),
                const SizedBox(width: 4),
                Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: _Badge(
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
                  style: GoogleFonts.lora(
                    fontSize: 11,
                    color: p.textSecondary,
                  ),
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
    _visibility =
        i?.visibility == 'dm' && widget.isDm ? 'dm' : 'party';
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
