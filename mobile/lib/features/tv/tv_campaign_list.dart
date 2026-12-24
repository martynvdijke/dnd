import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/providers.dart';
import '../../data/models/campaign.dart';
import '../shared/states.dart';

/// Fullscreen, D-pad focusable campaign picker for the TV viewer.
class TvCampaignList extends ConsumerWidget {
  final ValueChanged<int> onSelect;
  const TvCampaignList({super.key, required this.onSelect});

  Future<void> _signOut(BuildContext context, WidgetRef ref) async {
    try {
      await ref.read(authControllerProvider.notifier).logout();
    } catch (e) {
      if (!context.mounted) return;
      ScaffoldMessenger.maybeOf(context)
          ?.showSnackBar(SnackBar(content: Text('Could not sign out: $e')));
    }
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = VillumPalette.of(context);
    final async = ref.watch(campaignsListProvider);
    return Scaffold(
      backgroundColor: p.background,
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(28, 20, 28, 16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Icon(Icons.tv, size: 30, color: p.gold),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          'Villum Table',
                          style: GoogleFonts.cinzel(
                            fontSize: 24,
                            fontWeight: FontWeight.w800,
                            color: p.textPrimary,
                          ),
                        ),
                        const SizedBox(height: 2),
                        Text(
                          'Choose a campaign to watch',
                          style: GoogleFonts.lora(
                            fontSize: 13,
                            color: p.textSecondary,
                          ),
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(width: 12),
                  OutlinedButton.icon(
                    key: const Key('tv-campaign-refresh'),
                    onPressed: () => ref.invalidate(campaignsListProvider),
                    icon: const Icon(Icons.refresh, size: 18),
                    label: const Text('Refresh'),
                  ),
                  const SizedBox(width: 8),
                  OutlinedButton.icon(
                    key: const Key('tv-sign-out'),
                    onPressed: () => _signOut(context, ref),
                    icon: const Icon(Icons.logout, size: 18),
                    label: const Text('Sign out'),
                  ),
                ],
              ),
              const SizedBox(height: 18),
              Expanded(
                child: async.when(
                  loading: () =>
                      const LoadingState(message: 'Loading campaigns…'),
                  error: (e, _) => ErrorState(
                    message: e
                        .toString()
                        .replaceFirst(RegExp(r'^ApiException\(\d+\):\s*'), '')
                        .trim(),
                    onRetry: () => ref.invalidate(campaignsListProvider),
                  ),
                  data: (campaigns) {
                    if (campaigns.isEmpty) {
                      return const EmptyState(
                        icon: Icons.tv_off,
                        title: 'No campaigns',
                        subtitle:
                            'Join a campaign in Villum to see its table here.',
                      );
                    }
                    return FocusTraversalGroup(
                      child: ListView.separated(
                        key: const Key('tv-campaign-list'),
                        padding: const EdgeInsets.only(bottom: 16),
                        itemCount: campaigns.length,
                        separatorBuilder: (_, _) => const SizedBox(height: 10),
                        itemBuilder: (context, index) {
                          final campaign = campaigns[index];
                          return _TvCampaignTile(
                            campaign: campaign,
                            autofocus: index == 0,
                            onSelect: () => onSelect(campaign.id),
                          );
                        },
                      ),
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

class _TvCampaignTile extends StatefulWidget {
  final Campaign campaign;
  final bool autofocus;
  final VoidCallback onSelect;

  const _TvCampaignTile({
    required this.campaign,
    required this.autofocus,
    required this.onSelect,
  });

  @override
  State<_TvCampaignTile> createState() => _TvCampaignTileState();
}

class _TvCampaignTileState extends State<_TvCampaignTile> {
  bool _focused = false;

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final c = widget.campaign;
    final role = c.myRole.trim().isEmpty
        ? 'Member'
        : c.myRole.trim().toLowerCase() == 'dm'
        ? 'DM'
        : c.myRole[0].toUpperCase() + c.myRole.substring(1);
    return Material(
      color: _focused ? p.gold.withValues(alpha: 0.16) : p.card,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(16),
        side: BorderSide(
          color: _focused ? p.gold : p.border,
          width: _focused ? 2 : 1,
        ),
      ),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        key: Key('tv-campaign-${c.id}'),
        autofocus: widget.autofocus,
        onFocusChange: (focused) {
          if (_focused != focused) setState(() => _focused = focused);
        },
        onTap: widget.onSelect,
        focusColor: p.gold.withValues(alpha: 0.12),
        child: Padding(
          padding: const EdgeInsets.fromLTRB(20, 16, 20, 16),
          child: Row(
            children: [
              Container(
                width: 46,
                height: 46,
                alignment: Alignment.center,
                decoration: BoxDecoration(
                  color: p.elevated,
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(color: _focused ? p.gold : p.border),
                ),
                child: Icon(
                  Icons.map_outlined,
                  color: _focused ? p.gold : p.goldLight,
                ),
              ),
              const SizedBox(width: 16),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Flexible(
                          child: Text(
                            c.name,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: GoogleFonts.cinzel(
                              fontSize: 18,
                              fontWeight: FontWeight.w700,
                              color: p.textPrimary,
                            ),
                          ),
                        ),
                        const SizedBox(width: 10),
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
                            role,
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
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: GoogleFonts.lora(
                          fontSize: 13,
                          color: p.textSecondary,
                        ),
                      ),
                    ],
                    if (c.description.isNotEmpty) ...[
                      const SizedBox(height: 5),
                      Text(
                        c.description,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: GoogleFonts.lora(
                          fontSize: 12,
                          height: 1.3,
                          color: p.textSecondary,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              const SizedBox(width: 12),
              Icon(
                Icons.chevron_right,
                color: _focused ? p.gold : p.textSecondary,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
