import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../app/theme_mode.dart';
import '../../core/auth_repository.dart';
import '../../core/providers.dart';
import '../../src/notifications/push_config.dart';
import '../shared/app_version_label.dart';
import '../shared/section_header.dart';

/// App-wide preferences and account controls, pushed above the five-tab shell
/// so the bottom navigation stays where it is and the AppBar gives the way
/// back.
///
/// Every colour here comes from [VillumPalette] rather than the dark-only
/// `VillumTheme` constants, so the screen is correct in both modes — and,
/// because the palette is ambient, it repaints the instant the choice changes.
class SettingsScreen extends ConsumerWidget {
  const SettingsScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = VillumPalette.of(context);
    final choice = ref.watch(themeModeProvider);
    final auth = ref.watch(authControllerProvider);
    // The mode that is actually on screen right now, which is what a "system"
    // choice resolves to.
    final isDarkNow = Theme.of(context).brightness == Brightness.dark;

    return Scaffold(
      appBar: AppBar(
        title: Text(
          'Settings',
          style: GoogleFonts.cinzel(fontWeight: FontWeight.w700),
        ),
      ),
      body: ListView(
        padding: const EdgeInsets.only(top: 2, bottom: 28),
        children: [
          const SectionHeader(
            icon: Icons.person_outline,
            title: 'Account',
            subtitle: 'Server and signed-in identity',
          ),
          _AccountCard(auth: auth),
          const SectionHeader(
            icon: Icons.palette_outlined,
            title: 'Appearance',
            subtitle: 'Parchment or leather',
          ),
          Card(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(16, 14, 16, 16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          'Theme',
                          style: GoogleFonts.cinzel(
                            fontSize: 16,
                            fontWeight: FontWeight.w700,
                            color: p.textPrimary,
                          ),
                        ),
                      ),
                      _ModePill(
                        palette: p,
                        label: isDarkNow ? 'Dark' : 'Light',
                        icon: isDarkNow
                            ? Icons.dark_mode_outlined
                            : Icons.light_mode_outlined,
                      ),
                    ],
                  ),
                  const SizedBox(height: 14),
                  // A brass three-way switch: the same "selected = gold fill,
                  // ink glyph" vocabulary as the active-turn chip, so it needs
                  // no dark-only fill to read.
                  SegmentedButton<VillumThemeChoice>(
                    key: const Key('settings-theme-choice'),
                    segments: const [
                      ButtonSegment(
                        value: VillumThemeChoice.light,
                        label: Text('Light'),
                      ),
                      ButtonSegment(
                        value: VillumThemeChoice.dark,
                        label: Text('Dark'),
                      ),
                      ButtonSegment(
                        value: VillumThemeChoice.system,
                        label: Text('System'),
                      ),
                    ],
                    selected: {choice},
                    showSelectedIcon: false,
                    expandedInsets: EdgeInsets.zero,
                    onSelectionChanged: (selection) {
                      final picked = selection.first;
                      if (picked == choice) return;
                      unawaited(
                        ref.read(themeModeProvider.notifier).set(picked),
                      );
                    },
                    style: ButtonStyle(
                      backgroundColor: WidgetStateProperty.resolveWith(
                        (states) => states.contains(WidgetState.selected)
                            ? p.goldFill
                            : Colors.transparent,
                      ),
                      foregroundColor: WidgetStateProperty.resolveWith(
                        (states) => states.contains(WidgetState.selected)
                            ? p.onGold
                            : p.textSecondary,
                      ),
                      side: WidgetStateProperty.resolveWith(
                        (states) => BorderSide(
                          color: states.contains(WidgetState.selected)
                              ? p.goldFill
                              : p.borderStrong,
                          width: 1,
                        ),
                      ),
                      textStyle: WidgetStatePropertyAll(
                        GoogleFonts.lora(
                          fontSize: 13,
                          fontWeight: FontWeight.w700,
                          letterSpacing: 0.2,
                        ),
                      ),
                      padding: const WidgetStatePropertyAll(
                        EdgeInsets.symmetric(horizontal: 4, vertical: 12),
                      ),
                      shape: WidgetStatePropertyAll(
                        RoundedRectangleBorder(
                          borderRadius: BorderRadius.circular(10),
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(height: 10),
                  Text(
                    switch (choice) {
                      VillumThemeChoice.system =>
                        'Follows this device'
                            ' (${isDarkNow ? 'dark' : 'light'} right now).',
                      VillumThemeChoice.light =>
                        'Parchment, whatever the device does.',
                      VillumThemeChoice.dark =>
                        'Leather, whatever the device does.',
                    },
                    style: GoogleFonts.lora(
                      fontSize: 12,
                      height: 1.35,
                      color: p.textSecondary,
                    ),
                  ),
                  const SizedBox(height: 14),
                  const Divider(height: 1, thickness: 0.8),
                  const SizedBox(height: 12),
                  Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(
                        child: _PaletteSheet(
                          // Both palettes are shown at once, so this is the one
                          // place that reads them by name instead of from the
                          // ambient theme.
                          palette: VillumPalette.light,
                          name: 'Parchment',
                          active: !isDarkNow,
                          accent: p.gold,
                          inactiveLabel: p.textSecondary,
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: _PaletteSheet(
                          palette: VillumPalette.dark,
                          name: 'Leather',
                          active: isDarkNow,
                          accent: p.gold,
                          inactiveLabel: p.textSecondary,
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ),
          const SectionHeader(
            icon: Icons.table_restaurant_outlined,
            title: 'Tools & Reference',
            subtitle: 'Rules and dice at the table',
          ),
          Card(
            child: Column(
              children: [
                ListTile(
                  key: const Key('settings-rules-tile'),
                  leading: Icon(Icons.auto_stories_outlined, color: p.gold),
                  title: const Text('Rules & Quick Reference'),
                  subtitle: const Text('Conditions, actions, skills and more'),
                  trailing: Icon(Icons.chevron_right, color: p.textSecondary),
                  onTap: () => context.push('/rules'),
                ),
                const Divider(height: 1, indent: 16, endIndent: 16),
                ListTile(
                  key: const Key('settings-dice-tile'),
                  leading: Icon(Icons.casino_outlined, color: p.gold),
                  title: const Text('Dice Roller'),
                  subtitle: const Text('Roll standard dice and expressions'),
                  trailing: Icon(Icons.chevron_right, color: p.textSecondary),
                  onTap: () => context.push('/dice'),
                ),
              ],
            ),
          ),
          const SectionHeader(
            icon: Icons.notifications_outlined,
            title: 'Notifications',
            subtitle: 'Android push status',
          ),
          const _NotificationsCard(),
          const SectionHeader(
            icon: Icons.info_outline,
            title: 'About',
            subtitle: 'Villum pocket companion',
          ),
          const Card(
            child: Padding(
              padding: EdgeInsets.symmetric(horizontal: 16, vertical: 16),
              child: Center(child: AppVersionLabel()),
            ),
          ),
        ],
      ),
    );
  }
}

/// Signed-in identity and server, with the sign-out action (and its
/// confirmation) that used to be unreachable from the app.
class _AccountCard extends ConsumerWidget {
  const _AccountCard({required this.auth});

  final AuthState auth;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final p = VillumPalette.of(context);
    final user = auth is AuthAuthenticated
        ? (auth as AuthAuthenticated).user
        : null;
    final offline =
        auth is AuthAuthenticated && (auth as AuthAuthenticated).offline;
    final serverUrl = switch (auth) {
      AuthAuthenticated(:final serverUrl) => serverUrl,
      AuthNeedsSetup(:final serverUrl) => serverUrl,
      AuthUnauthenticated() => '',
    };
    final role = user == null
        ? ''
        : user.isDm
        ? 'DM'
        : user.role.isEmpty
        ? 'Player'
        : user.role[0].toUpperCase() + user.role.substring(1);

    return Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 14, 16, 14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (user != null)
              Row(
                children: [
                  Container(
                    width: 44,
                    height: 44,
                    decoration: BoxDecoration(
                      color: p.gold.withValues(alpha: 0.14),
                      shape: BoxShape.circle,
                      border: Border.all(color: p.gold.withValues(alpha: 0.35)),
                    ),
                    alignment: Alignment.center,
                    child: Text(
                      user.username.isNotEmpty
                          ? user.username[0].toUpperCase()
                          : '?',
                      style: GoogleFonts.cinzel(
                        fontSize: 18,
                        fontWeight: FontWeight.w800,
                        color: p.gold,
                      ),
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          user.username,
                          key: const Key('settings-username'),
                          style: GoogleFonts.cinzel(
                            fontSize: 16,
                            fontWeight: FontWeight.w700,
                            color: p.textPrimary,
                          ),
                        ),
                        const SizedBox(height: 4),
                        Wrap(
                          spacing: 6,
                          runSpacing: 4,
                          children: [
                            _Badge(
                              label: role,
                              color: p.gold,
                              background: p.gold.withValues(alpha: 0.14),
                            ),
                            if (offline)
                              _Badge(
                                label: 'Offline',
                                color: p.hpBloodied,
                                background: p.hpBloodied.withValues(
                                  alpha: 0.14,
                                ),
                              ),
                          ],
                        ),
                      ],
                    ),
                  ),
                ],
              )
            else
              Row(
                children: [
                  Container(
                    width: 44,
                    height: 44,
                    decoration: BoxDecoration(
                      color: p.elevated,
                      shape: BoxShape.circle,
                      border: Border.all(color: p.border),
                    ),
                    child: Icon(
                      Icons.person_off_outlined,
                      color: p.textSecondary,
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          auth is AuthNeedsSetup
                              ? 'Setup required'
                              : 'Not signed in',
                          style: GoogleFonts.cinzel(
                            fontSize: 15,
                            fontWeight: FontWeight.w700,
                            color: p.textPrimary,
                          ),
                        ),
                        const SizedBox(height: 2),
                        Text(
                          auth is AuthNeedsSetup
                              ? 'Create the first admin account on this server.'
                              : 'Sign in to connect to a Villum server.',
                          style: GoogleFonts.lora(
                            fontSize: 12,
                            color: p.textSecondary,
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            const SizedBox(height: 14),
            const Divider(height: 1, thickness: 0.8),
            const SizedBox(height: 12),
            Semantics(
              label:
                  'Server ${serverUrl.isEmpty ? 'not configured' : serverUrl}',
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Icon(Icons.dns_outlined, size: 18, color: p.gold),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          'SERVER',
                          style: GoogleFonts.cinzel(
                            fontSize: 9,
                            fontWeight: FontWeight.w800,
                            letterSpacing: 0.8,
                            color: p.gold,
                          ),
                        ),
                        const SizedBox(height: 2),
                        Text(
                          serverUrl.isEmpty ? 'Not configured' : serverUrl,
                          key: const Key('settings-server-url'),
                          style: GoogleFonts.lora(
                            fontSize: 13,
                            color: p.textPrimary,
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
            if (user != null) ...[
              const SizedBox(height: 14),
              SizedBox(
                width: double.infinity,
                child: OutlinedButton.icon(
                  key: const Key('settings-sign-out'),
                  onPressed: () => _confirmSignOut(context, ref),
                  icon: const Icon(Icons.logout, size: 18),
                  label: const Text('Sign out'),
                  style: OutlinedButton.styleFrom(
                    foregroundColor: p.hpDying,
                    side: BorderSide(color: p.hpDying.withValues(alpha: 0.55)),
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Future<void> _confirmSignOut(BuildContext context, WidgetRef ref) async {
    final controller = ref.read(authControllerProvider.notifier);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Sign out?'),
        content: const Text(
          'You will be returned to the sign-in screen and this device will '
          'stop receiving notifications for this account.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            key: const Key('settings-sign-out-confirm'),
            onPressed: () => Navigator.of(ctx).pop(true),
            child: const Text('Sign out'),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    try {
      // AuthController clears the session and the router's redirect listener
      // moves the app to /onboarding.
      await controller.logout();
    } catch (e) {
      if (!context.mounted) return;
      final message = e.toString().replaceFirst(
        RegExp(r'^ApiException\(\d+\):\s*'),
        '',
      );
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('Could not sign out: $message')));
    }
  }
}

class _Badge extends StatelessWidget {
  const _Badge({
    required this.label,
    required this.color,
    required this.background,
  });

  final String label;
  final Color color;
  final Color background;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Text(
        label,
        style: GoogleFonts.lora(
          fontSize: 10,
          fontWeight: FontWeight.w700,
          color: color,
        ),
      ),
    );
  }
}

/// Read-only push status. There is no in-app notification preference in the
/// backend, so this only reports what the server offers rather than faking a
/// toggle.
class _NotificationsCard extends ConsumerStatefulWidget {
  const _NotificationsCard();

  @override
  ConsumerState<_NotificationsCard> createState() => _NotificationsCardState();
}

class _NotificationsCardState extends ConsumerState<_NotificationsCard> {
  late final Future<PushConfig?> _configFuture;

  @override
  void initState() {
    super.initState();
    _configFuture = ref.read(pushServiceProvider).fetchConfig();
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Card(
      child: FutureBuilder<PushConfig?>(
        future: _configFuture,
        builder: (context, snapshot) {
          final waiting = snapshot.connectionState == ConnectionState.waiting;
          final config = snapshot.data;
          final bool enabled = config?.usable ?? false;
          final String status;
          final String detail;
          if (waiting) {
            status = 'Checking…';
            detail = 'Contacting the server for push notification support.';
          } else if (config == null) {
            status = 'Unavailable';
            detail = 'This server does not offer Android push, or it could not be reached.';
          } else if (config.usable) {
            status = 'Enabled';
            detail = 'Android push is enabled on this server. This device registers automatically after sign-in; manage alerts in Android system settings.';
          } else if (!config.enabled) {
            status = 'Off';
            detail = 'The server has push notifications turned off.';
          } else {
            status = 'Incomplete';
            detail = 'The server has an incomplete push configuration.';
          }
          return Padding(
            padding: const EdgeInsets.fromLTRB(16, 14, 16, 14),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(
                  Icons.notifications_outlined,
                  color: enabled ? p.gold : p.textSecondary,
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Expanded(
                            child: Text(
                              'Push notifications',
                              style: GoogleFonts.lora(
                                fontSize: 15,
                                fontWeight: FontWeight.w600,
                                color: p.textPrimary,
                              ),
                            ),
                          ),
                          _Badge(
                            label: status,
                            color: enabled ? p.gold : p.textSecondary,
                            background: enabled
                                ? p.gold.withValues(alpha: 0.14)
                                : p.elevated,
                          ),
                        ],
                      ),
                      const SizedBox(height: 4),
                      Text(
                        detail,
                        style: GoogleFonts.lora(
                          fontSize: 12,
                          height: 1.35,
                          color: p.textSecondary,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          );
        },
      ),
    );
  }
}

/// Small gilt pill naming the mode currently in force.
class _ModePill extends StatelessWidget {
  const _ModePill({
    required this.palette,
    required this.label,
    required this.icon,
  });

  final VillumPalette palette;
  final String label;
  final IconData icon;

  @override
  Widget build(BuildContext context) {
    final p = palette;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
      decoration: BoxDecoration(
        color: p.gold.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: p.gold.withValues(alpha: 0.3)),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: 12, color: p.gold),
          const SizedBox(width: 5),
          Text(
            label,
            key: const Key('settings-effective-mode'),
            style: GoogleFonts.lora(
              fontSize: 11,
              fontWeight: FontWeight.w700,
              letterSpacing: 0.2,
              color: p.gold,
            ),
          ),
        ],
      ),
    );
  }
}

/// A miniature of one look: page, sheet, two lines of type, a line of gilt
/// text and the brass accent. Drawn from the palette it represents, not from
/// the ambient theme, so both can be compared side by side.
class _PaletteSheet extends StatelessWidget {
  const _PaletteSheet({
    required this.palette,
    required this.name,
    required this.active,
    required this.accent,
    required this.inactiveLabel,
  });

  final VillumPalette palette;
  final String name;
  final bool active;
  final Color accent;
  final Color inactiveLabel;

  @override
  Widget build(BuildContext context) {
    final s = palette;
    // The picture is decorative: the selection is carried by the segmented
    // control above, so the swatch only needs to name what it shows.
    return Semantics(
      container: true,
      label: active ? '$name palette, in use' : '$name palette',
      child: ExcludeSemantics(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Container(
              height: 66,
              decoration: BoxDecoration(
                color: s.background,
                borderRadius: BorderRadius.circular(10),
                border: Border.all(
                  color: active ? accent : s.outline,
                  width: active ? 1.6 : 1,
                ),
              ),
              child: Stack(
                children: [
                  Positioned(
                    left: 7,
                    top: 7,
                    right: 7,
                    bottom: 22,
                    child: Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 6,
                        vertical: 6,
                      ),
                      decoration: BoxDecoration(
                        color: s.card,
                        borderRadius: BorderRadius.circular(6),
                        border: Border.all(color: s.border, width: 0.8),
                      ),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          _bar(s.textPrimary, 24),
                          const SizedBox(height: 5),
                          _bar(s.textSecondary, 36),
                        ],
                      ),
                    ),
                  ),
                  Positioned(left: 9, bottom: 9, child: _bar(s.gold, 20)),
                  Positioned(
                    right: 9,
                    bottom: 9,
                    child: Container(
                      width: 10,
                      height: 10,
                      decoration: BoxDecoration(
                        color: s.goldFill,
                        shape: BoxShape.circle,
                      ),
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 6),
            Text(
              name.toUpperCase(),
              style: GoogleFonts.cinzel(
                fontSize: 10,
                fontWeight: FontWeight.w800,
                letterSpacing: 1,
                color: active ? accent : inactiveLabel,
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _bar(Color color, double width) => Container(
    width: width,
    height: 3,
    decoration: BoxDecoration(
      color: color,
      borderRadius: BorderRadius.circular(2),
    ),
  );
}
