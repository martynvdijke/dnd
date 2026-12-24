import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/auth_repository.dart';
import '../../core/providers.dart';
import 'tv_campaign_list.dart';
import 'tv_login_screen.dart';
import 'tv_table_screen.dart';

/// Entry gate for the `/tv` route: sign-in when unauthenticated, read-only
/// campaign list/table when authenticated. Outside the phone shell.
class TvGate extends ConsumerWidget {
  const TvGate({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final auth = ref.watch(authControllerProvider);
    if (auth is AuthAuthenticated) return const TvRoot();
    return const TvLoginScreen();
  }
}

class TvRoot extends StatefulWidget {
  const TvRoot({super.key});

  @override
  State<TvRoot> createState() => _TvRootState();
}

class _TvRootState extends State<TvRoot> {
  int? _selectedCampaignId;

  @override
  Widget build(BuildContext context) {
    final selected = _selectedCampaignId;
    if (selected == null) {
      return TvCampaignList(
        onSelect: (id) => setState(() => _selectedCampaignId = id),
      );
    }
    return TvTableScreen(
      key: ValueKey('tv-table-$selected'),
      campaignId: selected,
      onChangeCampaign: () => setState(() => _selectedCampaignId = null),
    );
  }
}
