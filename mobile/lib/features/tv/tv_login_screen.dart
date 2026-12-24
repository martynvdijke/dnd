import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:google_fonts/google_fonts.dart';

import '../../app/theme.dart';
import '../../core/api_client.dart';
import '../../core/config.dart';
import '../../core/providers.dart';
import '../../core/server_url.dart';

/// Android TV sign-in gate. Reuses the existing username/password login and
/// API-token minting (persisted by the same SecureAuthStore); browser SSO is
/// intentionally not offered on TV.
class TvLoginScreen extends ConsumerStatefulWidget {
  const TvLoginScreen({super.key});

  @override
  ConsumerState<TvLoginScreen> createState() => _TvLoginScreenState();
}

class _TvLoginScreenState extends ConsumerState<TvLoginScreen> {
  final _urlCtrl = TextEditingController(text: defaultServerUrl);
  final _userCtrl = TextEditingController();
  final _passCtrl = TextEditingController();
  final _userFocus = FocusNode(debugLabel: 'tv-username');
  final _passFocus = FocusNode(debugLabel: 'tv-password');

  bool _obscure = true;
  bool _loggingIn = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _loadSavedServer());
  }

  Future<void> _loadSavedServer() async {
    try {
      final stored = await ref.read(authStoreProvider).read();
      if (!mounted || stored == null) return;
      final saved = normalizeServerUrl(stored.serverUrl);
      if (saved.isEmpty) return;
      if (_urlCtrl.text.trim().isEmpty ||
          normalizeServerUrl(_urlCtrl.text) == defaultServerUrl) {
        _urlCtrl.text = saved;
      }
    } catch (_) {
      // A storage read failure leaves the hosted default in place.
    }
  }

  @override
  void dispose() {
    _urlCtrl.dispose();
    _userCtrl.dispose();
    _passCtrl.dispose();
    _userFocus.dispose();
    _passFocus.dispose();
    super.dispose();
  }

  String _friendlyError(Object e) {
    if (e is ApiException && e.message.isNotEmpty) return e.message;
    return e
        .toString()
        .replaceFirst(RegExp(r'^ApiException\(\d+\):\s*'), '')
        .replaceFirst('Exception: ', '')
        .trim();
  }

  Future<void> _login() async {
    if (_loggingIn) return;
    final urlError = serverUrlError(_urlCtrl.text);
    if (urlError != null) {
      setState(() => _error = urlError);
      return;
    }
    final username = _userCtrl.text.trim();
    if (username.isEmpty) {
      setState(() => _error = 'Username is required.');
      return;
    }
    final password = _passCtrl.text;
    if (password.isEmpty) {
      setState(() => _error = 'Password is required.');
      return;
    }
    final url = normalizeServerUrl(_urlCtrl.text);
    setState(() {
      _loggingIn = true;
      _error = null;
    });
    try {
      // Same controller path as the phone app: login + bearer token mint are
      // persisted together in SecureAuthStore, then the gate swaps to the TV
      // campaign list.
      await ref
          .read(authControllerProvider.notifier)
          .login(serverUrl: url, username: username, password: password);
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = _friendlyError(e));
    } finally {
      if (mounted) setState(() => _loggingIn = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    return Scaffold(
      backgroundColor: p.background,
      body: SafeArea(
        child: FocusTraversalGroup(
          child: Center(
            child: SingleChildScrollView(
              padding: const EdgeInsets.all(32),
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 620),
                child: Container(
                  key: const Key('tv-login-screen'),
                  padding: const EdgeInsets.fromLTRB(28, 26, 28, 24),
                  decoration: BoxDecoration(
                    color: p.card,
                    borderRadius: BorderRadius.circular(18),
                    border: Border.all(color: p.gold.withValues(alpha: 0.4)),
                  ),
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Icon(Icons.tv, size: 44, color: p.gold),
                      const SizedBox(height: 10),
                      Text(
                        'Villum Table',
                        textAlign: TextAlign.center,
                        style: GoogleFonts.cinzel(
                          fontSize: 28,
                          fontWeight: FontWeight.w800,
                          color: p.textPrimary,
                        ),
                      ),
                      const SizedBox(height: 6),
                      Text(
                        'Sign in to view the live table on Android TV.',
                        textAlign: TextAlign.center,
                        style: GoogleFonts.lora(
                          fontSize: 13,
                          color: p.textSecondary,
                        ),
                      ),
                      const SizedBox(height: 22),
                      TextField(
                        key: const Key('tv-server-url'),
                        controller: _urlCtrl,
                        enabled: !_loggingIn,
                        keyboardType: TextInputType.url,
                        textInputAction: TextInputAction.next,
                        onSubmitted: (_) => _userFocus.requestFocus(),
                        decoration: const InputDecoration(
                          labelText: 'Server',
                          prefixIcon: Icon(Icons.dns_outlined),
                        ),
                      ),
                      const SizedBox(height: 14),
                      TextField(
                        key: const Key('tv-username'),
                        controller: _userCtrl,
                        focusNode: _userFocus,
                        enabled: !_loggingIn,
                        autofocus: true,
                        textInputAction: TextInputAction.next,
                        onSubmitted: (_) => _passFocus.requestFocus(),
                        decoration: const InputDecoration(
                          labelText: 'Username',
                          prefixIcon: Icon(Icons.person_outline),
                        ),
                      ),
                      const SizedBox(height: 14),
                      TextField(
                        key: const Key('tv-password'),
                        controller: _passCtrl,
                        focusNode: _passFocus,
                        enabled: !_loggingIn,
                        obscureText: _obscure,
                        textInputAction: TextInputAction.done,
                        onSubmitted: (_) => _login(),
                        decoration: InputDecoration(
                          labelText: 'Password',
                          prefixIcon: const Icon(Icons.lock_outline),
                          suffixIcon: IconButton(
                            icon: Icon(
                              _obscure
                                  ? Icons.visibility_outlined
                                  : Icons.visibility_off_outlined,
                            ),
                            tooltip: _obscure
                                ? 'Show password'
                                : 'Hide password',
                            onPressed: () =>
                                setState(() => _obscure = !_obscure),
                          ),
                        ),
                      ),
                      if (_error != null) ...[
                        const SizedBox(height: 14),
                        Container(
                          key: const Key('tv-login-error'),
                          padding: const EdgeInsets.symmetric(
                            horizontal: 12,
                            vertical: 10,
                          ),
                          decoration: BoxDecoration(
                            color: p.hpDying.withValues(alpha: 0.12),
                            borderRadius: BorderRadius.circular(10),
                            border: Border.all(
                              color: p.hpDying.withValues(alpha: 0.4),
                            ),
                          ),
                          child: Row(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Icon(
                                Icons.error_outline,
                                size: 18,
                                color: p.hpDying,
                              ),
                              const SizedBox(width: 8),
                              Expanded(
                                child: Text(
                                  _error!,
                                  style: GoogleFonts.lora(
                                    fontSize: 12,
                                    color: p.textPrimary,
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ),
                      ],
                      const SizedBox(height: 18),
                      FilledButton.icon(
                        key: const Key('tv-login-button'),
                        onPressed: _loggingIn ? null : _login,
                        icon: const Icon(Icons.login),
                        label: Text(_loggingIn ? 'Signing in…' : 'Log in'),
                      ),
                      const SizedBox(height: 10),
                      Text(
                        'Use your Villum username and password.',
                        textAlign: TextAlign.center,
                        style: GoogleFonts.lora(
                          fontSize: 11,
                          color: p.textSecondary,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
