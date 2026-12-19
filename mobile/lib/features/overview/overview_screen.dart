import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/api_client.dart';
import '../../core/auth_repository.dart';
import '../../core/providers.dart';
import '../../data/models/campaign.dart';
import '../../data/models/campaign_hub.dart';
import '../../data/models/character_summary.dart';
import '../shared/badge.dart';
import '../shared/hp_bar.dart';
import '../shared/metric_tile.dart';
import '../shared/section_header.dart';
import '../shared/states.dart';

String _errorMessage(Object e) {
  if (e is ApiException && e.message.isNotEmpty) return e.message;
  return e
      .toString()
      .replaceFirst(RegExp(r'^ApiException\(\d+\):\s*'), '')
      .trim();
}

String _roleLabel(String role) {
  final r = role.trim();
  if (r.isEmpty) return 'Member';
  final lower = r.toLowerCase();
  if (lower == 'dm') return 'DM';
  if (lower == 'player') return 'Player';
  return r[0].toUpperCase() + r.substring(1);
}

String _relationshipLabel(String relationship) => switch (relationship) {
  'current' => 'Current',
  'visited' => 'Visited',
  'plan' => 'Planned',
  'quest' => 'Quest',
  'other' => 'Other',
  _ => relationship,
};

String _shortDate(String? raw) {
  if (raw == null || raw.isEmpty) return '';
  final t = raw.indexOf('T');
  return t > 0 ? raw.substring(0, t) : raw;
}

String _identityLine(CharacterSummary c) => [
  c.race.trim(),
  c.class_.trim(),
  'Lv ${c.level}',
].where((s) => s.isNotEmpty).join(' · ');

/// Campaign names from the server's `{id, name}` membership refs. Tolerant of
/// a plain string entry so an older payload still reads sensibly.
List<String> _campaignNames(List<dynamic> raw) {
  final names = <String>[];
  for (final entry in raw) {
    if (entry is Map) {
      final name = entry['name'];
      if (name is String && name.trim().isNotEmpty) names.add(name.trim());
    } else if (entry is String && entry.trim().isNotEmpty) {
      names.add(entry.trim());
    }
  }
  return names;
}

String _initialOf(String name) {
  final trimmed = name.trim();
  return trimmed.isEmpty ? '?' : trimmed.substring(0, 1).toUpperCase();
}

class OverviewScreen extends ConsumerWidget {
  const OverviewScreen({super.key});

  Future<void> _refresh(WidgetRef ref) async {
    final campaignId = ref.read(selectedCampaignIdProvider).value;
    final characterId = ref.read(selectedCharacterIdProvider).value;
    ref.invalidate(campaignsListProvider);
    ref.invalidate(charactersListProvider);
    if (campaignId != null) ref.invalidate(campaignHubProvider(campaignId));
    if (characterId != null) ref.invalidate(characterProvider(characterId));
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = VillumPalette.of(context);
    final auth = ref.watch(authControllerProvider);
    final isDm = auth is AuthAuthenticated && auth.user.isDm;

    return Scaffold(
      backgroundColor: p.background,
      appBar: AppBar(
        title: Text(
          'Overview',
          style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
        ),
        actions: [
          IconButton(
            key: const Key('overview-refresh'),
            icon: const Icon(Icons.refresh),
            tooltip: 'Refresh',
            onPressed: () => _refresh(ref),
          ),
          if (isDm)
            IconButton(
              key: const Key('overview-dm-tools'),
              icon: const Icon(Icons.shield_outlined),
              tooltip: 'DM tools',
              onPressed: () => context.push('/dm'),
            ),
          IconButton(
            key: const Key('overview-settings'),
            icon: const Icon(Icons.settings_outlined),
            tooltip: 'Settings',
            onPressed: () => context.push('/settings'),
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: () => _refresh(ref),
        child: SingleChildScrollView(
          physics: const AlwaysScrollableScrollPhysics(),
          padding: const EdgeInsets.only(bottom: 28),
          child: const Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [_CampaignSection(), _CharacterSection()],
          ),
        ),
      ),
    );
  }
}

// ---------------------------------------------------------------------------
// Campaign
// ---------------------------------------------------------------------------

class _CampaignSection extends ConsumerWidget {
  const _CampaignSection();

  Future<void> _pickCampaign(BuildContext context, WidgetRef ref) async {
    final campaigns =
        ref.read(campaignsListProvider).value ?? const <Campaign>[];
    if (campaigns.isEmpty) return;
    final selectedId = ref.read(selectedCampaignIdProvider).value;
    final picked = await showModalBottomSheet<int>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      backgroundColor: VillumPalette.of(context).card,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      ),
      builder: (ctx) => _PickerSheet(
        title: 'Switch campaign',
        searchHint: 'Search campaigns',
        keyPrefix: 'campaign',
        selectedId: selectedId,
        entries: [
          for (final c in campaigns)
            _PickerEntry(
              id: c.id,
              title: c.name.isEmpty ? 'Unnamed campaign' : c.name,
              subtitle: [
                c.partyName.trim(),
                _roleLabel(c.myRole),
              ].where((s) => s.isNotEmpty).join(' · '),
              icon: Icons.flag_outlined,
            ),
        ],
      ),
    );
    if (picked == null || !context.mounted) return;
    await ref.read(selectionProvider.notifier).selectCampaign(picked);
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final selected = ref.watch(selectedCampaignIdProvider);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SectionHeader(
          icon: Icons.flag_outlined,
          title: 'Campaign',
          trailing: selected.value != null
              ? _SectionSwitchButton(
                  key: const Key('overview-switch-campaign'),
                  label: 'Switch campaign',
                  onPressed: () => _pickCampaign(context, ref),
                )
              : null,
        ),
        selected.when(
          loading: () => const _SectionLoading(message: 'Loading campaigns…'),
          error: (e, _) => ErrorState(
            message: _errorMessage(e),
            onRetry: () => ref.invalidate(campaignsListProvider),
          ),
          data: (campaignId) {
            if (campaignId == null) {
              return const EmptyState(
                icon: Icons.flag_outlined,
                title: 'No campaigns',
                subtitle: 'Join or create a campaign in the Villum web app to see it here.',
              );
            }
            return _CampaignBody(campaignId: campaignId);
          },
        ),
      ],
    );
  }
}

class _CampaignBody extends ConsumerWidget {
  final int campaignId;
  const _CampaignBody({required this.campaignId});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final async = ref.watch(campaignHubProvider(campaignId));
    return async.when(
      loading: () =>
          const _SectionLoading(message: 'Loading campaign overview…'),
      error: (e, _) => ErrorState(
        message: _errorMessage(e),
        onRetry: () => ref.invalidate(campaignHubProvider(campaignId)),
      ),
      data: (hub) => _CampaignContent(campaignId: campaignId, hub: hub),
    );
  }
}

class _CampaignContent extends StatelessWidget {
  final int campaignId;
  final CampaignHub hub;
  const _CampaignContent({required this.campaignId, required this.hub});

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final c = hub.campaign;
    final current = hub.currentLocation;
    final history = hub.recentHistory.take(3).toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Card(
          key: const Key('overview-campaign-card'),
          child: Padding(
            padding: const EdgeInsets.all(16),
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
                            c.name.isEmpty ? 'Unnamed campaign' : c.name,
                            key: const Key('overview-campaign-name'),
                            style: GoogleFonts.cinzel(
                              fontSize: 19,
                              fontWeight: FontWeight.w700,
                              color: p.textPrimary,
                            ),
                          ),
                          if (c.partyName.isNotEmpty) ...[
                            const SizedBox(height: 3),
                            Text(
                              c.partyName,
                              key: const Key('overview-campaign-party'),
                              style: GoogleFonts.lora(
                                fontSize: 13,
                                color: p.textSecondary,
                              ),
                            ),
                          ],
                        ],
                      ),
                    ),
                    const SizedBox(width: 8),
                    StatusBadge(label: _roleLabel(c.myRole), color: p.gold),
                  ],
                ),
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
                const SizedBox(height: 14),
                OutlinedButton.icon(
                  key: const Key('overview-open-campaign-hub'),
                  onPressed: () => context.push('/campaigns/$campaignId'),
                  icon: const Icon(Icons.arrow_forward_rounded, size: 18),
                  label: const Text('Open campaign hub'),
                  style: OutlinedButton.styleFrom(
                    minimumSize: const Size(48, 44),
                  ),
                ),
              ],
            ),
          ),
        ),
        Padding(
          padding: const EdgeInsets.fromLTRB(12, 4, 12, 2),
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
            padding: const EdgeInsets.fromLTRB(16, 0, 16, 4),
            child: Text(
              'No current location tracked.',
              style: GoogleFonts.lora(fontSize: 13, color: p.textSecondary),
            ),
          )
        else
          _CurrentLocationCard(location: current),
        const SectionHeader(icon: Icons.history, title: 'Recent history'),
        if (history.isEmpty)
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 0, 16, 4),
            child: Text(
              'No recent history yet.',
              style: GoogleFonts.lora(fontSize: 13, color: p.textSecondary),
            ),
          )
        else ...[
          for (final item in history) _HistoryCard(item: item),
          if (hub.recentHistory.length > history.length)
            Padding(
              padding: const EdgeInsets.fromLTRB(8, 0, 12, 4),
              child: Align(
                alignment: Alignment.centerLeft,
                child: TextButton.icon(
                  key: const Key('overview-history-more'),
                  onPressed: () => context.push('/campaigns/$campaignId'),
                  icon: const Icon(Icons.arrow_forward_rounded, size: 16),
                  label: Text(
                    'All ${hub.recentHistory.length} in campaign hub',
                  ),
                  style: TextButton.styleFrom(minimumSize: const Size(48, 44)),
                ),
              ),
            ),
        ],
      ],
    );
  }
}

class _CurrentLocationCard extends StatelessWidget {
  final CampaignLocation location;
  const _CurrentLocationCard({required this.location});

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final name = location.locationName.isNotEmpty
        ? location.locationName
        : 'Location #${location.locationId}';
    return Card(
      key: const Key('overview-current-location-card'),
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
                    name,
                    style: GoogleFonts.cinzel(
                      fontSize: 15,
                      fontWeight: FontWeight.w700,
                      color: p.textPrimary,
                    ),
                  ),
                ),
                StatusBadge(
                  label: _relationshipLabel(location.relationship),
                  color: p.gold,
                ),
              ],
            ),
            if (location.locationType.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(
                location.locationType,
                style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
              ),
            ],
            if (location.description.isNotEmpty) ...[
              const SizedBox(height: 8),
              Text(
                location.description,
                style: GoogleFonts.lora(
                  fontSize: 13,
                  height: 1.35,
                  color: p.textSecondary,
                ),
              ),
            ],
            if (location.notes.isNotEmpty) ...[
              const SizedBox(height: 8),
              Text(
                location.notes,
                style: GoogleFonts.lora(fontSize: 13, color: p.textPrimary),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _HistoryCard extends StatelessWidget {
  final CampaignHistoryItem item;
  const _HistoryCard({required this.item});

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final date = _shortDate(item.date);
    return Card(
      margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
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
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: GoogleFonts.lora(fontSize: 13, color: p.textSecondary),
              ),
            ],
            if (date.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(
                date,
                style: GoogleFonts.lora(fontSize: 11, color: p.textSecondary),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

// ---------------------------------------------------------------------------
// Character
// ---------------------------------------------------------------------------

class _CharacterSection extends ConsumerWidget {
  const _CharacterSection();

  Future<void> _pickCharacter(BuildContext context, WidgetRef ref) async {
    final characters =
        ref.read(charactersListProvider).value ?? const <CharacterSummary>[];
    if (characters.isEmpty) return;
    final selectedId = ref.read(selectedCharacterIdProvider).value;
    final picked = await showModalBottomSheet<int>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      backgroundColor: VillumPalette.of(context).card,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(20)),
      ),
      builder: (ctx) => _PickerSheet(
        title: 'Switch character',
        searchHint: 'Search characters',
        keyPrefix: 'character',
        selectedId: selectedId,
        entries: [
          for (final c in characters)
            _PickerEntry(
              id: c.id,
              title: c.name.isEmpty ? 'Unnamed character' : c.name,
              subtitle: _identityLine(c),
              icon: Icons.person_outline,
              initial: _initialOf(c.name),
            ),
        ],
      ),
    );
    if (picked == null || !context.mounted) return;
    await ref.read(selectionProvider.notifier).selectCharacter(picked);
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final selected = ref.watch(selectedCharacterIdProvider);
    final characters =
        ref.watch(charactersListProvider).value ?? const <CharacterSummary>[];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SectionHeader(
          icon: Icons.person_outline,
          title: 'Character',
          trailing: selected.value != null
              ? _SectionSwitchButton(
                  key: const Key('overview-switch-character'),
                  label: 'Switch character',
                  onPressed: () => _pickCharacter(context, ref),
                )
              : null,
        ),
        selected.when(
          loading: () => const _SectionLoading(message: 'Loading characters…'),
          error: (e, _) => ErrorState(
            message: _errorMessage(e),
            onRetry: () => ref.invalidate(charactersListProvider),
          ),
          data: (characterId) {
            if (characterId == null) {
              return const EmptyState(
                icon: Icons.person_search,
                title: 'No characters',
                subtitle: 'Create a character in the Villum web app first.',
              );
            }
            CharacterSummary? summary;
            for (final c in characters) {
              if (c.id == characterId) {
                summary = c;
                break;
              }
            }
            if (summary == null) {
              // The list changed between resolution and lookup; wait for the
              // next list emission instead of rendering another character.
              return const _SectionLoading(message: 'Loading character…');
            }
            return _CharacterCard(summary: summary, characterId: characterId);
          },
        ),
      ],
    );
  }
}

class _CharacterCard extends ConsumerWidget {
  final CharacterSummary summary;
  final int characterId;
  const _CharacterCard({required this.summary, required this.characterId});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = VillumPalette.of(context);
    final detail = ref.watch(characterProvider(characterId));
    final rawMemberships = summary.campaigns.isNotEmpty
        ? summary.campaigns
        : (detail.value?.campaigns ?? const <dynamic>[]);
    final memberships = _campaignNames(rawMemberships);
    final name = summary.name.isEmpty ? 'Unnamed character' : summary.name;

    return Card(
      key: const Key('overview-character-card'),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _CharacterPortrait(
                  name: summary.name,
                  url: summary.portraitUrl,
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        name,
                        key: const Key('overview-character-name'),
                        style: GoogleFonts.cinzel(
                          fontSize: 18,
                          fontWeight: FontWeight.w700,
                          color: p.textPrimary,
                        ),
                      ),
                      const SizedBox(height: 2),
                      Text(
                        _identityLine(summary),
                        style: GoogleFonts.lora(
                          fontSize: 13,
                          color: p.textSecondary,
                        ),
                      ),
                      if (detail.value != null) ...[
                        const SizedBox(height: 8),
                        Wrap(
                          spacing: 6,
                          runSpacing: 6,
                          children: [
                            InfoChip(
                              key: const Key('overview-character-ac'),
                              icon: Icons.shield_outlined,
                              label: 'AC ${detail.value!.ac}',
                            ),
                            if (detail.value!.exhaustionLevel > 0)
                              InfoChip(
                                key: const Key('overview-character-exhaustion'),
                                icon: Icons.battery_2_bar_outlined,
                                label:
                                    'Exhaustion ${detail.value!.exhaustionLevel}',
                              ),
                          ],
                        ),
                      ],
                    ],
                  ),
                ),
              ],
            ),
            const SizedBox(height: 12),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Padding(
                  padding: const EdgeInsets.only(top: 1),
                  child: Icon(Icons.flag_outlined, size: 15, color: p.gold),
                ),
                const SizedBox(width: 6),
                Expanded(
                  child: Text(
                    memberships.isEmpty
                        ? 'Not enrolled in a campaign'
                        : '${memberships.length == 1 ? 'Campaign' : 'Campaigns'}: '
                              '${memberships.join(', ')}',
                    key: const Key('overview-character-membership'),
                    style: GoogleFonts.lora(
                      fontSize: 12,
                      color: p.textSecondary,
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 12),
            detail.when(
              loading: () => Row(
                children: [
                  const SizedBox(
                    width: 14,
                    height: 14,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
                  const SizedBox(width: 8),
                  Text(
                    'Loading HP & AC…',
                    style: GoogleFonts.lora(
                      fontSize: 12,
                      color: p.textSecondary,
                    ),
                  ),
                ],
              ),
              error: (e, _) => _InlineError(
                message: _errorMessage(e),
                onRetry: () => ref.invalidate(characterProvider(characterId)),
              ),
              data: (c) =>
                  HpBar(current: c.hpCurrent, max: c.hpMax, tempHp: c.tempHp),
            ),
            const SizedBox(height: 14),
            FilledButton.icon(
              key: const Key('overview-open-character-sheet'),
              onPressed: () => context.go('/sheet?id=$characterId'),
              icon: const Icon(Icons.description_outlined, size: 18),
              label: const Text('Open character sheet'),
              style: FilledButton.styleFrom(minimumSize: const Size(48, 46)),
            ),
          ],
        ),
      ),
    );
  }
}

class _CharacterPortrait extends StatelessWidget {
  final String name;
  final String url;
  const _CharacterPortrait({required this.name, required this.url});

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final placeholder = Container(
      width: 60,
      height: 60,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: p.gold.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: p.gold.withValues(alpha: 0.28)),
      ),
      child: Text(
        _initialOf(name),
        key: const Key('overview-character-initial'),
        style: GoogleFonts.cinzel(
          fontSize: 22,
          fontWeight: FontWeight.w800,
          color: p.gold,
        ),
      ),
    );
    if (url.trim().isEmpty) return placeholder;
    return ClipRRect(
      borderRadius: BorderRadius.circular(14),
      child: Image.network(
        url.trim(),
        width: 60,
        height: 60,
        fit: BoxFit.cover,
        errorBuilder: (_, _, _) => placeholder,
        loadingBuilder: (_, child, progress) =>
            progress == null ? child : placeholder,
      ),
    );
  }
}

class _InlineError extends StatelessWidget {
  final String message;
  final VoidCallback onRetry;
  const _InlineError({required this.message, required this.onRetry});

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Container(
      padding: const EdgeInsets.fromLTRB(12, 8, 8, 8),
      decoration: BoxDecoration(
        color: p.hpDying.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: p.hpDying.withValues(alpha: 0.35)),
      ),
      child: Row(
        children: [
          Icon(Icons.error_outline, size: 18, color: p.hpDying),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              message,
              style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
            ),
          ),
          TextButton(
            key: const Key('overview-character-retry'),
            onPressed: onRetry,
            style: TextButton.styleFrom(minimumSize: const Size(44, 44)),
            child: const Text('Retry'),
          ),
        ],
      ),
    );
  }
}

// ---------------------------------------------------------------------------
// Shared bits
// ---------------------------------------------------------------------------

class _SectionLoading extends StatelessWidget {
  final String message;
  const _SectionLoading({required this.message});

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 26, horizontal: 16),
      child: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const SizedBox(
              width: 28,
              height: 28,
              child: CircularProgressIndicator(strokeWidth: 3),
            ),
            const SizedBox(height: 10),
            Text(
              message,
              style: GoogleFonts.lora(fontSize: 13, color: p.textSecondary),
            ),
          ],
        ),
      ),
    );
  }
}

class _SectionSwitchButton extends StatelessWidget {
  final String label;
  final VoidCallback onPressed;
  const _SectionSwitchButton({
    super.key,
    required this.label,
    required this.onPressed,
  });

  @override
  Widget build(BuildContext context) {
    return ConstrainedBox(
      constraints: const BoxConstraints(minHeight: 44, minWidth: 44),
      child: TextButton.icon(
        onPressed: onPressed,
        icon: const Icon(Icons.swap_horiz_rounded, size: 17),
        label: Text(label),
        style: TextButton.styleFrom(
          minimumSize: const Size(44, 44),
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
        ),
      ),
    );
  }
}

// ---------------------------------------------------------------------------
// Picker sheet
// ---------------------------------------------------------------------------

class _PickerEntry {
  final int id;
  final String title;
  final String subtitle;
  final IconData icon;
  final String initial;
  const _PickerEntry({
    required this.id,
    required this.title,
    required this.subtitle,
    required this.icon,
    this.initial = '',
  });
}

class _PickerSheet extends StatefulWidget {
  final String title;
  final String searchHint;
  final String keyPrefix;
  final int? selectedId;
  final List<_PickerEntry> entries;
  const _PickerSheet({
    required this.title,
    required this.searchHint,
    required this.keyPrefix,
    required this.selectedId,
    required this.entries,
  });

  @override
  State<_PickerSheet> createState() => _PickerSheetState();
}

class _PickerSheetState extends State<_PickerSheet> {
  final _query = TextEditingController();
  String _filter = '';

  bool get _showSearch => widget.entries.length > 5;

  @override
  void dispose() {
    _query.dispose();
    super.dispose();
  }

  List<_PickerEntry> get _visible {
    final q = _filter.trim().toLowerCase();
    if (q.isEmpty) return widget.entries;
    return widget.entries
        .where(
          (e) =>
              e.title.toLowerCase().contains(q) ||
              e.subtitle.toLowerCase().contains(q),
        )
        .toList();
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final visible = _visible;
    final maxHeight = MediaQuery.sizeOf(context).height * 0.72;
    return Padding(
      padding: EdgeInsets.only(bottom: MediaQuery.viewInsetsOf(context).bottom),
      child: SafeArea(
        top: false,
        child: ConstrainedBox(
          key: Key('${widget.keyPrefix}-picker-sheet'),
          constraints: BoxConstraints(maxHeight: maxHeight),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const SizedBox(height: 10),
              Center(
                child: Container(
                  width: 38,
                  height: 4,
                  decoration: BoxDecoration(
                    color: p.outline,
                    borderRadius: BorderRadius.circular(2),
                  ),
                ),
              ),
              Padding(
                padding: const EdgeInsets.fromLTRB(20, 10, 8, 6),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(
                        widget.title,
                        style: GoogleFonts.cinzel(
                          fontSize: 17,
                          fontWeight: FontWeight.w700,
                          color: p.textPrimary,
                        ),
                      ),
                    ),
                    IconButton(
                      key: Key('${widget.keyPrefix}-picker-close'),
                      tooltip: 'Close',
                      icon: const Icon(Icons.close),
                      onPressed: () => Navigator.of(context).pop(),
                    ),
                  ],
                ),
              ),
              if (_showSearch)
                Padding(
                  padding: const EdgeInsets.fromLTRB(16, 0, 16, 8),
                  child: TextField(
                    key: Key('${widget.keyPrefix}-picker-search'),
                    controller: _query,
                    textInputAction: TextInputAction.search,
                    decoration: InputDecoration(
                      hintText: widget.searchHint,
                      prefixIcon: const Icon(Icons.search),
                      isDense: true,
                    ),
                    onChanged: (v) => setState(() => _filter = v),
                  ),
                ),
              Flexible(
                child: visible.isEmpty
                    ? Padding(
                        padding: const EdgeInsets.fromLTRB(20, 16, 20, 28),
                        child: Text(
                          'No matches.',
                          style: GoogleFonts.lora(
                            fontSize: 13,
                            color: p.textSecondary,
                          ),
                        ),
                      )
                    : ListView.builder(
                        shrinkWrap: true,
                        padding: const EdgeInsets.only(bottom: 12),
                        itemCount: visible.length,
                        itemBuilder: (context, i) {
                          final entry = visible[i];
                          final selected = entry.id == widget.selectedId;
                          return ListTile(
                            key: Key('${widget.keyPrefix}-option-${entry.id}'),
                            selected: selected,
                            leading: Container(
                              width: 40,
                              height: 40,
                              alignment: Alignment.center,
                              decoration: BoxDecoration(
                                color: entry.initial.isNotEmpty
                                    ? p.gold.withValues(alpha: 0.14)
                                    : p.elevated,
                                borderRadius: BorderRadius.circular(10),
                                border: Border.all(
                                  color: entry.initial.isNotEmpty
                                      ? p.gold.withValues(alpha: 0.28)
                                      : p.border,
                                ),
                              ),
                              child: entry.initial.isNotEmpty
                                  ? Text(
                                      entry.initial,
                                      style: GoogleFonts.cinzel(
                                        fontSize: 16,
                                        fontWeight: FontWeight.w800,
                                        color: p.gold,
                                      ),
                                    )
                                  : Icon(entry.icon, size: 20, color: p.gold),
                            ),
                            title: Text(
                              entry.title,
                              style: GoogleFonts.lora(
                                fontSize: 15,
                                fontWeight: FontWeight.w600,
                                color: p.textPrimary,
                              ),
                            ),
                            subtitle: entry.subtitle.isEmpty
                                ? null
                                : Text(
                                    entry.subtitle,
                                    style: GoogleFonts.lora(
                                      fontSize: 12,
                                      color: p.textSecondary,
                                    ),
                                  ),
                            trailing: selected
                                ? Icon(
                                    Icons.check_circle,
                                    size: 20,
                                    color: p.gold,
                                  )
                                : null,
                            onTap: () => Navigator.of(context).pop(entry.id),
                          );
                        },
                      ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
