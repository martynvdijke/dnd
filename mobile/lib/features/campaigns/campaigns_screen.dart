import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/api_client.dart';
import '../../core/providers.dart';
import '../../data/models/campaign.dart';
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

String _activityLabel(String? raw) {
  if (raw == null || raw.isEmpty) return '';
  // Keep the human-readable date prefix of an ISO timestamp.
  final t = raw.indexOf('T');
  if (t > 0) return raw.substring(0, t);
  return raw;
}

class CampaignsScreen extends ConsumerWidget {
  const CampaignsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = VillumPalette.of(context);
    final async = ref.watch(campaignsListProvider);

    return Scaffold(
      appBar: AppBar(
        title: Text(
          'Campaigns',
          style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh),
            tooltip: 'Refresh',
            onPressed: () => ref.invalidate(campaignsListProvider),
          ),
        ],
      ),
      body: async.when(
        loading: () => const LoadingState(message: 'Loading campaigns…'),
        error: (e, _) => ErrorState(
          message: _errorMessage(e),
          onRetry: () => ref.invalidate(campaignsListProvider),
        ),
        data: (campaigns) {
          if (campaigns.isEmpty) {
            return RefreshIndicator(
              onRefresh: () async => ref.invalidate(campaignsListProvider),
              child: ListView(
                physics: const AlwaysScrollableScrollPhysics(),
                children: const [
                  SizedBox(height: 80),
                  EmptyState(
                    icon: Icons.flag_outlined,
                    title: 'No campaigns',
                    subtitle:
                        'Join or create a campaign in the Villum web app to see it here.',
                  ),
                ],
              ),
            );
          }
          return RefreshIndicator(
            onRefresh: () async => ref.invalidate(campaignsListProvider),
            child: ListView.builder(
              physics: const AlwaysScrollableScrollPhysics(),
              padding: const EdgeInsets.only(top: 8, bottom: 24),
              itemCount: campaigns.length,
              itemBuilder: (context, i) => _CampaignCard(campaign: campaigns[i]),
            ),
          );
        },
      ),
      backgroundColor: p.background,
    );
  }
}

class _CampaignCard extends StatelessWidget {
  final Campaign campaign;
  const _CampaignCard({required this.campaign});

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final c = campaign;
    final activity = _activityLabel(c.lastActivityAt);
    return Card(
      key: Key('campaign-card-${c.id}'),
      child: InkWell(
        borderRadius: BorderRadius.circular(14),
        onTap: () => context.push('/campaigns/${c.id}'),
        child: Padding(
          padding: const EdgeInsets.fromLTRB(16, 14, 16, 14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Text(
                      c.name,
                      style: GoogleFonts.cinzel(
                        fontSize: 17,
                        fontWeight: FontWeight.w700,
                        color: p.textPrimary,
                      ),
                    ),
                  ),
                  const SizedBox(width: 8),
                  Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 8,
                      vertical: 3,
                    ),
                    decoration: BoxDecoration(
                      color: p.gold.withValues(alpha: 0.14),
                      borderRadius: BorderRadius.circular(20),
                      border: Border.all(color: p.gold.withValues(alpha: 0.35)),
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
                const SizedBox(height: 8),
                Text(
                  c.description,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: GoogleFonts.lora(
                    fontSize: 13,
                    height: 1.35,
                    color: p.textSecondary,
                  ),
                ),
              ],
              const SizedBox(height: 10),
              Wrap(
                spacing: 12,
                runSpacing: 6,
                children: [
                  _MetaChip(
                    icon: Icons.groups_outlined,
                    label: '${c.memberCount} members',
                  ),
                  _MetaChip(
                    icon: Icons.person_outline,
                    label: '${c.characterCount} characters',
                  ),
                  _MetaChip(
                    icon: Icons.auto_stories_outlined,
                    label: '${c.activeQuestCount} active quests',
                  ),
                ],
              ),
              if (c.currentLocation != null &&
                  c.currentLocation!.isNotEmpty) ...[
                const SizedBox(height: 10),
                Row(
                  children: [
                    Icon(
                      Icons.place_outlined,
                      size: 16,
                      color: p.gold,
                    ),
                    const SizedBox(width: 6),
                    Expanded(
                      child: Text(
                        'Current location: ${c.currentLocation}',
                        style: GoogleFonts.lora(
                          fontSize: 13,
                          color: p.textPrimary,
                        ),
                      ),
                    ),
                  ],
                ),
              ],
              if (activity.isNotEmpty) ...[
                const SizedBox(height: 8),
                Row(
                  children: [
                    Icon(
                      Icons.history,
                      size: 15,
                      color: p.textSecondary,
                    ),
                    const SizedBox(width: 6),
                    Text(
                      'Last activity: $activity',
                      style: GoogleFonts.lora(
                        fontSize: 12,
                        color: p.textSecondary,
                      ),
                    ),
                  ],
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

class _MetaChip extends StatelessWidget {
  final IconData icon;
  final String label;
  const _MetaChip({required this.icon, required this.label});

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 15, color: p.textSecondary),
        const SizedBox(width: 4),
        Text(
          label,
          style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
        ),
      ],
    );
  }
}
