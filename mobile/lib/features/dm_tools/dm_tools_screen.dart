import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/api_client.dart';
import '../../core/auth_repository.dart';
import '../../core/providers.dart';
import '../../data/api/ai_api.dart';
import '../../data/api/generator_api.dart';
import '../campaigns/campaigns_screen.dart';
import '../ink/ink_screen.dart';
import '../shared/states.dart';
import '../shared/section_header.dart';

String _userMessage(Object e) {
  if (e is ApiException && e.message.isNotEmpty) return e.message;
  return e
      .toString()
      .replaceFirst(RegExp(r'^ApiException\(\d+\):\s*'), '')
      .replaceFirst(RegExp(r'^DioException \[[^\]]*\]:\s*'), '')
      .trim();
}

class DmToolsScreen extends ConsumerStatefulWidget {
  final int? campaignId;
  const DmToolsScreen({super.key, this.campaignId});

  @override
  ConsumerState<DmToolsScreen> createState() => _DmToolsScreenState();
}

class _DmToolsScreenState extends ConsumerState<DmToolsScreen>
    with SingleTickerProviderStateMixin {
  late TabController _tab;
  int? _campaignId;

  @override
  void initState() {
    super.initState();
    _tab = TabController(length: 3, vsync: this);
    _campaignId = widget.campaignId;
  }

  @override
  void dispose() {
    _tab.dispose();
    super.dispose();
  }

  bool _isDm(AuthState authState) =>
      authState is AuthAuthenticated && authState.user.isDm;

  @override
  Widget build(BuildContext context) {
    final auth = ref.watch(authControllerProvider);
    final isDm = _isDm(auth);
    final p = VillumPalette.of(context);

    if (!isDm) {
      return Scaffold(
        appBar: AppBar(
          title: Text(
            'DM Tools',
            style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
          ),
        ),
        body: const PermissionState(
          title: 'Dungeon Master only',
          message: 'The DM Screen, generators and AI Draft Assistant are only available to DMs and admins. If you are the DM, log in with a DM account.',
          icon: Icons.shield_outlined,
        ),
      );
    }

    final campaigns = ref.watch(campaignsListProvider).value;
    final persistedCampaignId = ref.watch(selectionProvider).campaignId;
    final activeCampaignId = resolveCampaignId(
      chosen: _campaignId,
      campaigns: campaigns,
      persisted: persistedCampaignId,
      fallbackToFirst: false,
    );

    return Scaffold(
      appBar: AppBar(
        title: Text(
          'DM Tools',
          style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
        ),
        bottom: TabBar(
          controller: _tab,
          labelColor: p.gold,
          unselectedLabelColor: p.textSecondary,
          indicatorColor: p.gold,
          labelStyle: GoogleFonts.cinzel(
            fontSize: 11,
            fontWeight: FontWeight.w800,
            letterSpacing: 0.6,
          ),
          tabs: const [
            Tab(text: 'SCREEN'),
            Tab(text: 'GENERATORS'),
            Tab(text: 'AI DRAFT'),
          ],
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.flag_outlined),
            tooltip: 'Campaigns',
            onPressed: () => Navigator.of(
              context,
            ).push(MaterialPageRoute(builder: (_) => const CampaignsScreen())),
          ),
          IconButton(
            icon: const Icon(Icons.gesture),
            tooltip: 'Ink notes',
            onPressed: () => Navigator.of(context).push(
              MaterialPageRoute(
                builder: (_) => InkScreen(initialCampaignId: activeCampaignId),
              ),
            ),
          ),
        ],
      ),
      body: Column(
        children: [
          _campaignPicker(context, activeCampaignId),
          Expanded(
            child: TabBarView(
              controller: _tab,
              children: [
                _DmScreenTab(campaignId: activeCampaignId),
                _GeneratorsTab(campaignId: activeCampaignId),
                _AiDraftTab(campaignId: activeCampaignId),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _campaignPicker(BuildContext context, int? activeCampaignId) {
    final p = VillumPalette.of(context);
    final async = ref.watch(campaignsListProvider);
    return async.when(
      loading: () => const LinearProgressIndicator(minHeight: 2),
      error: (e, _) => Padding(
        padding: const EdgeInsets.all(12),
        child: Row(
          children: [
            Icon(Icons.error_outline, size: 18, color: p.hpDying),
            const SizedBox(width: 8),
            Expanded(
              child: Text(e.toString(), style: GoogleFonts.lora(fontSize: 12)),
            ),
            TextButton(
              onPressed: () => ref.invalidate(campaignsListProvider),
              child: const Text('Retry'),
            ),
          ],
        ),
      ),
      data: (list) {
        if (list.isEmpty) {
          return Padding(
            padding: const EdgeInsets.all(12),
            child: Text(
              'No campaigns.',
              style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
            ),
          );
        }
        return Container(
          color: p.surface,
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
          child: DropdownButtonFormField<int>(
            key: ValueKey(activeCampaignId),
            initialValue:
                activeCampaignId != null &&
                    list.any((c) => c.id == activeCampaignId)
                ? activeCampaignId
                : null,
            hint: const Text('Select campaign'),
            decoration: const InputDecoration(
              labelText: 'Campaign',
              prefixIcon: Icon(Icons.flag),
            ),
            items: list
                .map(
                  (c) =>
                      DropdownMenuItem<int>(value: c.id, child: Text(c.name)),
                )
                .toList(),
            onChanged: (v) {
              if (v == null) return;
              setState(() => _campaignId = v);
              ref.read(selectionProvider.notifier).selectCampaign(v);
            },
          ),
        );
      },
    );
  }
}

// ------------------------------------------------------------------
// DM Screen tab
// ------------------------------------------------------------------
class _DmScreenTab extends ConsumerWidget {
  final int? campaignId;
  const _DmScreenTab({this.campaignId});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = VillumPalette.of(context);
    if (campaignId == null) {
      return const EmptyState(
        icon: Icons.dashboard_outlined,
        title: 'Select a campaign',
        subtitle: 'Choose a campaign above to load the DM screen.',
      );
    }
    final async = ref.watch(dmScreenProvider(campaignId!));
    return async.when(
      loading: () => const LoadingState(message: 'Loading DM screen…'),
      error: (e, _) => ErrorState(
        message: e.toString(),
        onRetry: () => ref.invalidate(dmScreenProvider(campaignId!)),
      ),
      data: (dm) {
        return SingleChildScrollView(
          padding: const EdgeInsets.only(bottom: 24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // Combat state
              Card(
                margin: const EdgeInsets.fromLTRB(12, 12, 12, 6),
                child: Padding(
                  padding: const EdgeInsets.all(14),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Container(
                            padding: const EdgeInsets.symmetric(
                              horizontal: 8,
                              vertical: 3,
                            ),
                            decoration: BoxDecoration(
                              color: dm.combat.active
                                  ? p.hpHealthy.withValues(alpha: 0.18)
                                  : p.elevated,
                              borderRadius: BorderRadius.circular(8),
                            ),
                            child: Text(
                              dm.combat.active
                                  ? 'COMBAT · TURN ${dm.combat.currentTurn}'
                                  : 'NO COMBAT',
                              style: GoogleFonts.cinzel(
                                fontSize: 10,
                                fontWeight: FontWeight.w800,
                                color: dm.combat.active
                                    ? p.hpHealthy
                                    : p.textSecondary,
                              ),
                            ),
                          ),
                          const Spacer(),
                          if (dm.ambience.track.isNotEmpty)
                            Row(
                              children: [
                                Icon(Icons.music_note, size: 14, color: p.gold),
                                const SizedBox(width: 4),
                                Text(
                                  dm.ambience.track,
                                  style: GoogleFonts.lora(
                                    fontSize: 11,
                                    color: p.textSecondary,
                                  ),
                                ),
                              ],
                            ),
                        ],
                      ),
                      const SizedBox(height: 10),
                      if (dm.combat.entries.isEmpty)
                        Text(
                          'No active combat.',
                          style: GoogleFonts.lora(
                            fontSize: 12,
                            color: p.textSecondary,
                          ),
                        )
                      else
                        ...dm.combat.entries.map((e) {
                          final isActive =
                              e['is_active'] == true || e['isActive'] == true;
                          final init =
                              e['initiative_roll'] ??
                              e['initiativeRoll'] ??
                              '-';
                          final name = e['name'] ?? '';
                          final hpC = e['hp_current'] ?? e['hpCurrent'] ?? '?';
                          final hpM = e['hp_max'] ?? e['hpMax'] ?? '?';
                          return Padding(
                            padding: const EdgeInsets.only(bottom: 6),
                            child: Row(
                              children: [
                                Container(
                                  width: 28,
                                  height: 28,
                                  decoration: BoxDecoration(
                                    color: isActive ? p.gold : p.elevated,
                                    borderRadius: BorderRadius.circular(8),
                                  ),
                                  child: Center(
                                    child: Text(
                                      '$init',
                                      style: GoogleFonts.cinzel(
                                        fontSize: 11,
                                        fontWeight: FontWeight.w800,
                                        color: isActive
                                            ? p.onGold
                                            : p.textPrimary,
                                      ),
                                    ),
                                  ),
                                ),
                                const SizedBox(width: 8),
                                Expanded(
                                  child: Text(
                                    '$name',
                                    style: GoogleFonts.lora(
                                      fontSize: 13,
                                      fontWeight: FontWeight.w600,
                                    ),
                                  ),
                                ),
                                Text(
                                  'HP $hpC/$hpM',
                                  style: GoogleFonts.lora(
                                    fontSize: 11,
                                    color: p.textSecondary,
                                  ),
                                ),
                                if (isActive) ...[
                                  const SizedBox(width: 6),
                                  Icon(
                                    Icons.play_arrow,
                                    size: 16,
                                    color: p.gold,
                                  ),
                                ],
                              ],
                            ),
                          );
                        }),
                    ],
                  ),
                ),
              ),
              const SectionHeader(title: 'Party', icon: Icons.group_outlined),
              if (dm.party.isEmpty)
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 12),
                  child: Text(
                    'No party members in this campaign.',
                    style: GoogleFonts.lora(
                      fontSize: 12,
                      color: p.textSecondary,
                    ),
                  ),
                )
              else
                ...dm.party.map((member) {
                  final ratio = member.hpMax > 0
                      ? member.hpCurrent / member.hpMax
                      : 1.0;
                  final c = p.hpFor(ratio);
                  return Card(
                    margin: const EdgeInsets.symmetric(
                      horizontal: 12,
                      vertical: 4,
                    ),
                    child: Padding(
                      padding: const EdgeInsets.all(12),
                      child: Row(
                        children: [
                          Container(
                            width: 36,
                            height: 36,
                            decoration: BoxDecoration(
                              color: c.withValues(alpha: 0.18),
                              shape: BoxShape.circle,
                              border: Border.all(
                                color: c.withValues(alpha: 0.4),
                              ),
                            ),
                            child: Center(
                              child: Text(
                                member.name.isNotEmpty ? member.name[0] : '?',
                                style: GoogleFonts.cinzel(
                                  fontWeight: FontWeight.w700,
                                  color: c,
                                ),
                              ),
                            ),
                          ),
                          const SizedBox(width: 10),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  member.name,
                                  style: GoogleFonts.lora(
                                    fontWeight: FontWeight.w700,
                                  ),
                                ),
                                Text(
                                  'HP ${member.hpCurrent}/${member.hpMax} · AC ${member.ac}',
                                  style: GoogleFonts.lora(
                                    fontSize: 11,
                                    color: p.textSecondary,
                                  ),
                                ),
                                if (member.conditions.isNotEmpty)
                                  Padding(
                                    padding: const EdgeInsets.only(top: 4),
                                    child: Wrap(
                                      spacing: 6,
                                      children: member.conditions
                                          .map(
                                            (cond) => Container(
                                              padding:
                                                  const EdgeInsets.symmetric(
                                                    horizontal: 6,
                                                    vertical: 2,
                                                  ),
                                              decoration: BoxDecoration(
                                                color: p.hpDying.withValues(
                                                  alpha: 0.14,
                                                ),
                                                borderRadius:
                                                    BorderRadius.circular(8),
                                              ),
                                              child: Text(
                                                cond,
                                                style: GoogleFonts.lora(
                                                  fontSize: 10,
                                                  color: p.hpDying,
                                                ),
                                              ),
                                            ),
                                          )
                                          .toList(),
                                    ),
                                  ),
                              ],
                            ),
                          ),
                          Container(
                            width: 44,
                            height: 6,
                            decoration: BoxDecoration(
                              color: p.inset,
                              borderRadius: BorderRadius.circular(6),
                            ),
                            child: FractionallySizedBox(
                              alignment: Alignment.centerLeft,
                              widthFactor: ratio.clamp(0.0, 1.0),
                              child: Container(
                                decoration: BoxDecoration(
                                  color: c,
                                  borderRadius: BorderRadius.circular(6),
                                ),
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  );
                }),
              const SectionHeader(
                title: 'Ambience',
                icon: Icons.surround_sound_outlined,
              ),
              Card(
                margin: const EdgeInsets.symmetric(horizontal: 12),
                child: Padding(
                  padding: const EdgeInsets.all(14),
                  child: Row(
                    children: [
                      Icon(Icons.music_note, color: p.gold),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              dm.ambience.track.isNotEmpty
                                  ? dm.ambience.track
                                  : 'No track',
                              style: GoogleFonts.lora(
                                fontWeight: FontWeight.w600,
                              ),
                            ),
                            Text(
                              dm.ambience.action.isNotEmpty
                                  ? dm.ambience.action
                                  : 'Idle',
                              style: GoogleFonts.lora(
                                fontSize: 11,
                                color: p.textSecondary,
                              ),
                            ),
                          ],
                        ),
                      ),
                      IconButton(
                        icon: const Icon(Icons.play_arrow),
                        tooltip: 'Play',
                        onPressed: () => ScaffoldMessenger.of(context)
                            .showSnackBar(
                              const SnackBar(
                                content: Text(
                                  'Ambience controls live in the Villum web app.',
                                ),
                              ),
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
}

// ------------------------------------------------------------------
// Generators tab
// ------------------------------------------------------------------
class _GeneratorsTab extends ConsumerStatefulWidget {
  final int? campaignId;
  const _GeneratorsTab({this.campaignId});
  @override
  ConsumerState<_GeneratorsTab> createState() => _GeneratorsTabState();
}

class _GeneratorsTabState extends ConsumerState<_GeneratorsTab> {
  String _selected = 'npc';
  String? _result;
  String? _error;
  bool _loading = false;

  static const _kinds = [
    'npc',
    'name',
    'encounter',
    'loot',
    'treasure',
    'tavern',
    'weather',
    'adventure-hook',
    'dungeon-dressing',
    'urban-encounter',
    'road-encounter',
  ];

  Future<void> _roll() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final data = await GeneratorApi(ref.read(apiClientProvider))
          .generate(_selected);
      final raw = data['result'] ?? data['text'] ?? data;
      final text = raw is String ? raw : raw.toString();
      if (!mounted) return;
      setState(() {
        _result = text.trim().isEmpty ? 'No result returned.' : text;
      });
      HapticFeedback.lightImpact();
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = _userMessage(e);
        _result = null;
      });
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return SingleChildScrollView(
      padding: const EdgeInsets.only(bottom: 24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const SectionHeader(
            title: 'Random Generators',
            subtitle: 'One-tap roll & show',
            icon: Icons.casino_outlined,
          ),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 12),
            child: Wrap(
              spacing: 8,
              runSpacing: 8,
              children: _kinds.map((k) {
                final sel = _selected == k;
                return ChoiceChip(
                  label: Text(k),
                  selected: sel,
                  onSelected: (_) => setState(() => _selected = k),
                  selectedColor: p.gold.withValues(alpha: 0.22),
                );
              }).toList(),
            ),
          ),
          Padding(
            padding: const EdgeInsets.all(12),
            child: SizedBox(
              height: 48,
              child: FilledButton.icon(
                onPressed: _loading ? null : _roll,
                icon: _loading
                    ? SizedBox(
                        width: 16,
                        height: 16,
                        child: CircularProgressIndicator(
                          strokeWidth: 2,
                          color: p.onGold,
                        ),
                      )
                    : const Icon(Icons.casino),
                label: Text(_loading ? 'Rolling…' : 'Roll $_selected'),
              ),
            ),
          ),
          if (_error != null)
            Container(
              margin: const EdgeInsets.symmetric(horizontal: 12),
              padding: const EdgeInsets.all(12),
              decoration: BoxDecoration(
                color: p.hpDying.withValues(alpha: 0.12),
                borderRadius: BorderRadius.circular(12),
                border: Border.all(color: p.hpDying.withValues(alpha: 0.32)),
              ),
              child: Row(
                children: [
                  Icon(Icons.error_outline, size: 18, color: p.hpDying),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      _error!,
                      style: GoogleFonts.lora(
                        fontSize: 13,
                        color: p.textPrimary,
                      ),
                    ),
                  ),
                  TextButton(
                    onPressed: _loading ? null : _roll,
                    child: const Text('Retry'),
                  ),
                ],
              ),
            )
          else if (_result != null)
            Card(
              margin: const EdgeInsets.symmetric(horizontal: 12),
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Icon(Icons.auto_awesome, size: 16, color: p.gold),
                        const SizedBox(width: 8),
                        Text(
                          _selected.toUpperCase(),
                          style: GoogleFonts.cinzel(
                            fontSize: 11,
                            fontWeight: FontWeight.w800,
                            color: p.gold,
                          ),
                        ),
                        const Spacer(),
                        IconButton(
                          icon: const Icon(Icons.copy, size: 18),
                          tooltip: 'Copy',
                          onPressed: () {
                            Clipboard.setData(ClipboardData(text: _result!));
                            ScaffoldMessenger.of(context).showSnackBar(
                              const SnackBar(content: Text('Copied')),
                            );
                          },
                        ),
                      ],
                    ),
                    const SizedBox(height: 8),
                    SelectableText(
                      _result!,
                      style: GoogleFonts.lora(
                        fontSize: 14,
                        height: 1.45,
                        color: p.textPrimary,
                      ),
                    ),
                  ],
                ),
              ),
            )
          else
            Padding(
              padding: const EdgeInsets.all(24),
              child: Text(
                'Pick a generator and roll.',
                style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
                textAlign: TextAlign.center,
              ),
            ),
        ],
      ),
    );
  }
}

// ------------------------------------------------------------------
// AI Draft Assistant tab
// ------------------------------------------------------------------
class _AiDraftTab extends ConsumerStatefulWidget {
  final int? campaignId;
  const _AiDraftTab({this.campaignId});
  @override
  ConsumerState<_AiDraftTab> createState() => _AiDraftTabState();
}

class _AiDraftTabState extends ConsumerState<_AiDraftTab> {
  DraftSession? _session;
  final _input = TextEditingController();
  bool _busy = false;
  String _status = 'ready'; // drafting | chatting | ready
  String _entityType = 'npc';

  static const _entityTypes = <(String, String)>[
    ('npc', 'NPC'),
    ('location', 'Location'),
    ('encounter', 'Encounter'),
    ('quest', 'Quest'),
    ('faction', 'Faction'),
    ('item', 'Item'),
    ('oneshot', 'One-shot'),
    ('campaign', 'Campaign'),
  ];

  AiApi get _api => AiApi(ref.read(apiClientProvider));

  Future<void> _startDraft() async {
    final prompt = _input.text.trim();
    if (prompt.isEmpty) return;
    setState(() => _busy = true);
    try {
      final s = await _api.createDraft({
        'entity_type': _entityType,
        'message': prompt,
        if (widget.campaignId != null) 'campaign_id': widget.campaignId,
      });
      if (!mounted) return;
      setState(() {
        _session = s;
        _status = s.status;
        _input.clear();
      });
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Draft failed: ${_userMessage(e)}')),
        );
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _turn(String msg) async {
    if (_session == null || msg.trim().isEmpty) return;
    setState(() => _busy = true);
    try {
      final s = await _api.turn(_session!.id, {'message': msg.trim()});
      if (!mounted) return;
      setState(() {
        _session = s;
        _status = s.status;
        _input.clear();
      });
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Turn failed: ${_userMessage(e)}')),
        );
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _commit() async {
    if (_session == null) return;
    setState(() => _busy = true);
    try {
      await _api.commit(_session!.id);
      if (!mounted) return;
      ScaffoldMessenger.of(context)
          .showSnackBar(const SnackBar(content: Text('Draft committed')));
      setState(() {
        _session = null;
        _status = 'ready';
      });
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Commit failed: ${_userMessage(e)}')),
        );
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  void dispose() {
    _input.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(12, 12, 12, 8),
          child: Row(
            children: [
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
                decoration: BoxDecoration(
                  color: _status == 'drafting'
                      ? p.gold.withValues(alpha: 0.18)
                      : _status == 'chatting'
                      ? p.hpTemp.withValues(alpha: 0.18)
                      : p.elevated,
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(color: p.border),
                ),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Container(
                      width: 8,
                      height: 8,
                      decoration: BoxDecoration(
                        shape: BoxShape.circle,
                        color: _status == 'drafting'
                            ? p.gold
                            : _status == 'chatting'
                            ? p.hpTemp
                            : p.hpHealthy,
                      ),
                    ),
                    const SizedBox(width: 6),
                    Text(
                      _status.toUpperCase(),
                      style: GoogleFonts.cinzel(
                        fontSize: 10,
                        fontWeight: FontWeight.w800,
                        color: p.textPrimary,
                      ),
                    ),
                  ],
                ),
              ),
              const Spacer(),
              if (_session != null)
                OutlinedButton.icon(
                  onPressed: _busy ? null : _commit,
                  icon: const Icon(Icons.check, size: 16),
                  label: const Text('Commit'),
                ),
            ],
          ),
        ),
        Expanded(
          child: _session == null
              ? Padding(
                  padding: const EdgeInsets.all(24),
                  child: Column(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      Icon(Icons.smart_toy_outlined, size: 40, color: p.gold),
                      const SizedBox(height: 12),
                      Text(
                        'AI Draft Assistant',
                        style: GoogleFonts.cinzel(
                          fontSize: 15,
                          fontWeight: FontWeight.w700,
                          color: p.textPrimary,
                        ),
                      ),
                      const SizedBox(height: 6),
                      Text(
                        'Describe what you want to draft — an NPC, encounter, location, or lore note. The assistant will iterate with you, then commit it to your campaign.',
                        style: GoogleFonts.lora(
                          fontSize: 12,
                          color: p.textSecondary,
                        ),
                        textAlign: TextAlign.center,
                      ),
                      const SizedBox(height: 14),
                      Wrap(
                        spacing: 8,
                        runSpacing: 8,
                        alignment: WrapAlignment.center,
                        children: _entityTypes
                            .map(
                              (option) => ChoiceChip(
                                label: Text(option.$2),
                                selected: _entityType == option.$1,
                                onSelected: _busy
                                    ? null
                                    : (_) => setState(
                                        () => _entityType = option.$1,
                                      ),
                                selectedColor: p.gold.withValues(alpha: 0.22),
                              ),
                            )
                            .toList(),
                      ),
                    ],
                  ),
                )
              : _buildMessages(p),
        ),
        const Divider(height: 1),
        Padding(
          padding: const EdgeInsets.fromLTRB(12, 8, 12, 12),
          child: Row(
            children: [
              Expanded(
                child: TextField(
                  controller: _input,
                  minLines: 1,
                  maxLines: 3,
                  decoration: InputDecoration(
                    hintText: _session == null
                        ? 'Describe what to draft…'
                        : 'Reply to the assistant…',
                    contentPadding: const EdgeInsets.symmetric(
                      horizontal: 14,
                      vertical: 12,
                    ),
                  ),
                  onSubmitted: (v) =>
                      _session == null ? _startDraft() : _turn(v),
                ),
              ),
              const SizedBox(width: 8),
              SizedBox(
                height: 48,
                width: 48,
                child: FilledButton(
                  onPressed: _busy
                      ? null
                      : () {
                          if (_session == null) {
                            _startDraft();
                          } else {
                            _turn(_input.text);
                          }
                        },
                  style: FilledButton.styleFrom(
                    padding: EdgeInsets.zero,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                    ),
                  ),
                  child: _busy
                      ? SizedBox(
                          width: 18,
                          height: 18,
                          child: CircularProgressIndicator(
                            strokeWidth: 2,
                            color: p.onGold,
                          ),
                        )
                      : const Icon(Icons.send, size: 18),
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _buildMessages(VillumPalette p) {
    final visible = _session!.messages
        .where((m) => m.role != 'system')
        .toList(growable: false);
    return ListView.builder(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      itemCount: visible.length + (_session!.draft != null ? 1 : 0),
      itemBuilder: (ctx, i) {
        if (_session!.draft != null && i == visible.length) {
          return Card(
            color: p.gold.withValues(alpha: 0.08),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(12),
              side: BorderSide(color: p.gold.withValues(alpha: 0.3)),
            ),
            child: Padding(
              padding: const EdgeInsets.all(14),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'DRAFT PREVIEW',
                    style: GoogleFonts.cinzel(
                      fontSize: 10,
                      fontWeight: FontWeight.w800,
                      color: p.gold,
                    ),
                  ),
                  const SizedBox(height: 6),
                  SelectableText(
                    _session!.draft.toString(),
                    style: GoogleFonts.lora(fontSize: 13, color: p.textPrimary),
                  ),
                ],
              ),
            ),
          );
        }
        final m = visible[i];
        final isUser = m.role == 'user';
        return Align(
          alignment: isUser ? Alignment.centerRight : Alignment.centerLeft,
          child: Container(
            margin: const EdgeInsets.symmetric(vertical: 4),
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
            constraints: BoxConstraints(
              maxWidth: MediaQuery.of(context).size.width * 0.78,
            ),
            decoration: BoxDecoration(
              color: isUser ? p.gold.withValues(alpha: 0.18) : p.card,
              borderRadius: BorderRadius.circular(14),
              border: Border.all(
                color: isUser ? p.gold.withValues(alpha: 0.3) : p.border,
              ),
            ),
            child: SelectableText(
              m.content,
              style: GoogleFonts.lora(fontSize: 13, color: p.textPrimary),
            ),
          ),
        );
      },
    );
  }
}
