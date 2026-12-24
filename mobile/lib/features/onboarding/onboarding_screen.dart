import 'dart:async';

import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_web_auth_2/flutter_web_auth_2.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../app/theme.dart';
import '../../core/api_client.dart';
import '../../core/auth_repository.dart';
import '../../core/config.dart';
import '../../core/device_pairing.dart';
import '../../core/providers.dart';
import '../../core/server_url.dart';
import 'oidc_mobile.dart';

/// Opens the identity provider and resolves to the session cookie value, or
/// `null` when the user backed out. Overridable so widget tests can exercise
/// the completion flow without platform plugins.
typedef SsoSessionLauncher = Future<String?> Function(
  BuildContext context,
  String serverUrl,
);

/// Thin seam over [FlutterWebAuth2.authenticate] so widget tests can simulate
/// the system-browser callback without a real Custom Tab.
typedef OidcBrowserAuthenticator = Future<String> Function({
  required String url,
  required String callbackUrlScheme,
});

Future<String> _defaultOidcBrowserAuth({
  required String url,
  required String callbackUrlScheme,
}) {
  return FlutterWebAuth2.authenticate(
    url: url,
    callbackUrlScheme: callbackUrlScheme,
  );
}

/// Builds the pairing client for a chosen server. Overridable so widget tests
/// can route the public pair endpoints through their fake HTTP adapter.
typedef PairingClientFactory = DevicePairingClient Function(String serverUrl);

class OnboardingScreen extends ConsumerStatefulWidget {
  final bool forceSetup;
  final SsoSessionLauncher? ssoLauncher;
  final OidcBrowserAuthenticator? browserAuthenticator;
  final PairingClientFactory? pairingClientFactory;
  const OnboardingScreen({
    super.key,
    this.forceSetup = false,
    this.ssoLauncher,
    this.browserAuthenticator,
    this.pairingClientFactory,
  });

  @override
  ConsumerState<OnboardingScreen> createState() => _OnboardingScreenState();
}

class _OnboardingScreenState extends ConsumerState<OnboardingScreen> {
  final _urlCtrl = TextEditingController(text: defaultServerUrl);
  final _userCtrl = TextEditingController();
  final _passCtrl = TextEditingController();
  bool _obscure = true;
  bool _loggingIn = false;
  bool _ssoBusy = false;
  bool? _needsSetup; // null = unknown, false = login, true = first admin
  bool _oidcEnabled = false;
  String? _error;

  // Detect Authelia support as soon as a valid server address is typed, so the
  // SSO button appears without a separate connection test.
  Timer? _probeTimer;
  String? _probedUrl;
  int _probeEpoch = 0;

  // 6-character device pairing state.
  bool _pairingOpen = false;
  bool _pairingStarting = false;
  PairingStart? _pairing;
  String? _pairingError;
  Timer? _pairingTimer;
  Duration _pairingInterval = const Duration(seconds: 2);
  DateTime? _pairingDeadline;
  int _pairingGen = 0;

  @override
  void initState() {
    super.initState();
    if (widget.forceSetup) _needsSetup = true;
    _urlCtrl.addListener(_scheduleProbe);
    // First run starts on the hosted instance. A saved server address always
    // wins and is never overwritten by the default.
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      String? saved;
      try {
        saved = (await ref.read(authStoreProvider).read())?.serverUrl;
      } catch (_) {}
      if (!mounted) return;
      final savedUrl = saved == null ? '' : normalizeServerUrl(saved);
      if (savedUrl.isNotEmpty) {
        if (_urlCtrl.text.trim().isEmpty || _urlCtrl.text == defaultServerUrl) {
          setState(() => _urlCtrl.text = savedUrl);
        }
        // A known-good server: show SSO immediately.
        _checkOidc(normalizeServerUrl(_urlCtrl.text));
        return;
      }
      if (normalizeServerUrl(_urlCtrl.text) == defaultServerUrl) {
        // Probe the hosted instance unless the user starts editing first.
        _scheduleProbe();
      }
    });
  }

  @override
  void dispose() {
    _probeTimer?.cancel();
    _pairingTimer?.cancel();
    _pairingGen++;
    _urlCtrl.removeListener(_scheduleProbe);
    _urlCtrl.dispose();
    _userCtrl.dispose();
    _passCtrl.dispose();
    super.dispose();
  }

  void _scheduleProbe() {
    _probeTimer?.cancel();
    if (serverUrlError(_urlCtrl.text) != null) {
      _probedUrl = null;
      if (_oidcEnabled) setState(() => _oidcEnabled = false);
      return;
    }
    if (_loggingIn || _ssoBusy) return;
    final url = normalizeServerUrl(_urlCtrl.text);
    if (url == _probedUrl) return;
    _probeTimer = Timer(const Duration(milliseconds: 600), () => _probe(url));
  }

  Future<void> _probe(String url) async {
    if (url == _probedUrl) return;
    final epoch = ++_probeEpoch;
    final repo = ref.read(authRepositoryProvider);
    final enabledFuture = repo.oidcEnabled(url);
    final setupFuture = _tryCheckSetup(repo, url);
    final enabled = await enabledFuture;
    final setup = await setupFuture;
    if (!mounted || epoch != _probeEpoch) return;
    if (normalizeServerUrl(_urlCtrl.text) != url) return;
    setState(() {
      _probedUrl = url;
      _oidcEnabled = enabled;
      if (setup != null) _needsSetup = !setup;
    });
  }

  Future<bool?> _tryCheckSetup(AuthRepository repo, String url) async {
    try {
      return await repo.checkSetup(url);
    } catch (_) {
      return null;
    }
  }

  Future<void> _checkOidc(String url) async {
    final normalized = normalizeServerUrl(url);
    try {
      final enabled = await ref.read(authRepositoryProvider).oidcEnabled(url);
      if (!mounted || normalizeServerUrl(_urlCtrl.text) != normalized) return;
      setState(() {
        _oidcEnabled = enabled;
        _probedUrl = normalized;
      });
    } catch (_) {
      if (mounted) setState(() => _oidcEnabled = false);
    }
  }

  /// Runs the system-browser OIDC flow and exchanges the one-time callback
  /// code for a normal session id. Returns `null` if the user cancels.
  Future<String?> _startMobileOidc(String serverUrl) async {
    final authenticate = widget.browserAuthenticator ?? _defaultOidcBrowserAuth;
    final String callbackUrl;
    try {
      callbackUrl = await authenticate(
        url: buildMobileOidcLoginUrl(serverUrl),
        callbackUrlScheme: oidcCallbackScheme,
      );
    } on PlatformException catch (e) {
      if (e.code == 'CANCELED' || e.code == 'CANCELLED') return null;
      rethrow;
    }
    final code = parseOidcCallback(callbackUrl);
    return ref
        .read(authRepositoryProvider)
        .exchangeOidcCode(serverUrl: serverUrl, code: code);
  }

  Future<void> _oidcLogin() async {
    _probeTimer?.cancel();
    final invalid = serverUrlError(_urlCtrl.text);
    if (invalid != null) {
      setState(() => _error = invalid);
      return;
    }
    final url = normalizeServerUrl(_urlCtrl.text);
    setState(() {
      _ssoBusy = true;
      _error = null;
    });
    try {
      final session = widget.ssoLauncher != null
          ? await widget.ssoLauncher!(context, url)
          : await _startMobileOidc(url);
      if (session == null || session.isEmpty) return;
      await ref
          .read(authControllerProvider.notifier)
          .loginWithSession(serverUrl: url, sessionId: session);
      if (!mounted) return;
      HapticFeedback.mediumImpact();
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = _friendlyError(e));
    } finally {
      if (mounted) setState(() => _ssoBusy = false);
    }
  }

  DevicePairingClient _pairingClientFor(String url) {
    final factory = widget.pairingClientFactory;
    if (factory != null) return factory(url);
    final dio = Dio(
      BaseOptions(
        baseUrl: url,
        validateStatus: (_) => true,
        connectTimeout: const Duration(seconds: 15),
        receiveTimeout: const Duration(seconds: 15),
      ),
    );
    return DevicePairingClient(dio, url);
  }

  Future<void> _openPairing() async {
    _probeTimer?.cancel();
    final invalid = serverUrlError(_urlCtrl.text);
    if (invalid != null) {
      setState(() => _error = invalid);
      return;
    }
    final url = normalizeServerUrl(_urlCtrl.text);
    _pairingTimer?.cancel();
    final gen = ++_pairingGen;
    setState(() {
      _pairingOpen = true;
      _pairingStarting = true;
      _pairing = null;
      _pairingError = null;
      _error = null;
    });
    final client = _pairingClientFor(url);
    try {
      final start = await client.start(deviceName: 'Villum Android');
      if (!mounted || gen != _pairingGen) return;
      setState(() {
        _pairing = start;
        _pairingStarting = false;
        _pairingInterval = Duration(seconds: start.interval);
        _pairingDeadline = DateTime.now().add(
          Duration(seconds: start.expiresIn),
        );
      });
      _schedulePairingPoll(client, url, start, gen);
    } catch (e) {
      if (!mounted || gen != _pairingGen) return;
      setState(() {
        _pairingStarting = false;
        _pairingError = e is PairingException ? e.message : _friendlyError(e);
      });
    }
  }

  void _schedulePairingPoll(
    DevicePairingClient client,
    String url,
    PairingStart start,
    int gen,
  ) {
    if (!mounted || gen != _pairingGen) return;
    _pairingTimer?.cancel();
    _pairingTimer = Timer(
      _pairingInterval,
      () => _pollPairing(client, url, start, gen),
    );
  }

  Future<void> _pollPairing(
    DevicePairingClient client,
    String url,
    PairingStart start,
    int gen,
  ) async {
    if (!mounted || gen != _pairingGen) return;
    final deadline = _pairingDeadline;
    if (deadline != null && DateTime.now().isAfter(deadline)) {
      _failPairing('The sign-in code expired. Start again to get a new code.');
      return;
    }
    PairingPollResult result;
    try {
      result = await client.poll(start.deviceCode);
    } catch (_) {
      if (!mounted || gen != _pairingGen) return;
      // Transient network failure: back off and retry until the deadline.
      final next = _pairingInterval.inSeconds + 2;
      _pairingInterval = Duration(seconds: next.clamp(2, 10));
      _schedulePairingPoll(client, url, start, gen);
      return;
    }
    if (!mounted || gen != _pairingGen) return;
    if (result is PairingPending) {
      _schedulePairingPoll(client, url, start, gen);
      return;
    }
    if (result is PairingSlowDown) {
      _pairingInterval += const Duration(seconds: 5);
      _schedulePairingPoll(client, url, start, gen);
      return;
    }
    if (result is PairingApproved) {
      _pairingTimer?.cancel();
      try {
        await ref
            .read(authControllerProvider.notifier)
            .loginWithSession(serverUrl: url, sessionId: result.session);
        if (!mounted) return;
        HapticFeedback.mediumImpact();
        setState(() {
          _pairingOpen = false;
          _pairingStarting = false;
          _pairing = null;
          _pairingError = null;
        });
      } catch (e) {
        if (!mounted || gen != _pairingGen) return;
        _failPairing(_friendlyError(e));
      }
      return;
    }
    if (result is PairingFailure) {
      _failPairing(pairingErrorMessage(result.code, result.description));
    }
  }

  void _failPairing(String message) {
    if (!mounted) return;
    _pairingTimer?.cancel();
    _pairingGen++;
    setState(() {
      _pairingStarting = false;
      _pairing = null;
      _pairingError = message;
    });
  }

  void _cancelPairing() {
    _pairingTimer?.cancel();
    _pairingGen++;
    if (!mounted) return;
    setState(() {
      _pairingOpen = false;
      _pairingStarting = false;
      _pairing = null;
      _pairingError = null;
    });
  }

  Future<void> _openPairingBrowser(PairingStart start) async {
    final target = Uri.tryParse(start.verificationUriComplete);
    if (target == null) return;
    try {
      await launchUrl(target, mode: LaunchMode.externalApplication);
    } catch (_) {
      if (!mounted) return;
      setState(
        () => _pairingError =
            'Could not open the browser. Visit ${start.verificationUri} and enter ${start.displayCode}.',
      );
    }
  }

  Future<void> _copyPairingCode(PairingStart start) async {
    await Clipboard.setData(ClipboardData(text: start.userCode));
    if (!mounted) return;
    ScaffoldMessenger.of(context)
        .showSnackBar(const SnackBar(content: Text('Code copied')));
  }

  Future<void> _login() async {
    _probeTimer?.cancel();
    final invalid = serverUrlError(_urlCtrl.text);
    if (invalid != null) {
      setState(() => _error = invalid);
      return;
    }
    final url = normalizeServerUrl(_urlCtrl.text);
    if (url != _urlCtrl.text) setState(() => _urlCtrl.text = url);
    _probeTimer?.cancel();
    final user = _userCtrl.text.trim();
    final pass = _passCtrl.text;
    if (user.isEmpty) {
      setState(() => _error = 'Username is required.');
      return;
    }
    if (_needsSetup == true && pass.length < 8) {
      setState(
        () => _error =
            'Password must be at least 8 characters for the first admin.',
      );
      return;
    }
    if (pass.isEmpty) {
      setState(() => _error = 'Password is required.');
      return;
    }
    setState(() {
      _loggingIn = true;
      _error = null;
    });
    try {
      // Exactly one login call per submission: the controller owns persistence
      // (session + bearer token), so calling the repository first would fire
      // POST /api/login twice for one tap.
      final ctrl = ref.read(authControllerProvider.notifier);
      await ctrl.login(
        serverUrl: url,
        username: user,
        password: pass,
        setup: _needsSetup == true,
      );
      if (!mounted) return;
      HapticFeedback.mediumImpact();
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = _friendlyError(e));
      // Password auth is retired by default: point the user at SSO instead of
      // leaving them stuck on a bare 403.
      if (e is ApiException && e.statusCode == 403) {
        await _checkOidc(url);
      }
    } finally {
      if (mounted) setState(() => _loggingIn = false);
    }
  }

  String _friendlyError(Object e) {
    if (e is ApiException) {
      switch (e.statusCode) {
        case 0:
          return 'No Villum server configured yet. Enter your server address.';
        case 401:
          return 'Wrong username or password. Try again.';
        case 403:
          return 'Password sign-in is turned off on this server. Use Sign in with Authelia.';
        case 404:
          return 'That address does not look like a Villum server.';
      }
    }
    final s = e.toString();
    if (s.contains('SocketException') ||
        s.contains('Failed host lookup') ||
        s.contains('Connection refused')) {
      return 'Cannot reach that server. Check the URL and that the Villum server is running.';
    }
    if (s.contains('HandshakeException') ||
        s.contains('CERTIFICATE_VERIFY_FAILED')) {
      return 'The server certificate could not be verified.';
    }
    // Strip the ApiException / DioException decoration for anything else.
    return s
        .replaceFirst(RegExp(r'^ApiException\(\d+\):\s*'), '')
        .replaceFirst(RegExp(r'^DioException \[[^\]]*\]:\s*'), '')
        .trim();
  }

  @override
  Widget build(BuildContext context) {
    final p = VillumPalette.of(context);
    final isSetup = _needsSetup == true;
    final busy = _loggingIn || _ssoBusy;
    // OIDC cannot create the first admin, so only offer SSO once setup is done.
    final ssoAvailable = _oidcEnabled && !isSetup;
    final authState = ref.watch(authControllerProvider);
    // Show already-authenticated notice
    final alreadyIn = authState is AuthAuthenticated;

    return Scaffold(
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(20, 24, 20, 24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const SizedBox(height: 8),
              // Crest / header
              Center(
                child: Column(
                  children: [
                    Container(
                      width: 72,
                      height: 72,
                      decoration: BoxDecoration(
                        color: p.gold.withValues(alpha: 0.14),
                        borderRadius: BorderRadius.circular(18),
                        border: Border.all(
                          color: p.gold.withValues(alpha: 0.35),
                        ),
                      ),
                      child: Icon(
                        Icons.shield_rounded,
                        size: 36,
                        color: p.gold,
                      ),
                    ),
                    const SizedBox(height: 14),
                    Text(
                      'VILLUM',
                      style: GoogleFonts.cinzel(
                        fontSize: 28,
                        fontWeight: FontWeight.w900,
                        letterSpacing: 3,
                        color: p.textPrimary,
                      ),
                    ),
                    Text(
                      'Pocket companion for the table',
                      style: GoogleFonts.lora(
                        fontSize: 13,
                        color: p.textSecondary,
                      ),
                    ),
                    const SizedBox(height: 6),
                    Container(
                      height: 1,
                      width: 120,
                      color: p.gold.withValues(alpha: 0.35),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 24),
              if (alreadyIn)
                Card(
                  color: p.hpHealthy.withValues(alpha: 0.12),
                  child: Padding(
                    padding: const EdgeInsets.all(14),
                    child: Row(
                      children: [
                        Icon(Icons.check_circle, color: p.hpHealthy),
                        const SizedBox(width: 10),
                        Expanded(
                          child: Text(
                            // ignore: unnecessary_cast
                            'Signed in as ${alreadyIn ? (authState as AuthAuthenticated).user.username : ''}',
                            style: GoogleFonts.lora(color: p.textPrimary),
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              // Server URL
              Text(
                'Server URL',
                style: GoogleFonts.cinzel(
                  fontSize: 11,
                  fontWeight: FontWeight.w700,
                  letterSpacing: 0.8,
                  color: p.gold,
                ),
              ),
              const SizedBox(height: 4),
              Text(
                'Use the default instance below, or enter another '
                'self-hosted DnD server.',
                style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
              ),
              const SizedBox(height: 8),
              TextField(
                controller: _urlCtrl,
                keyboardType: TextInputType.url,
                autocorrect: false,
                decoration: const InputDecoration(
                  hintText: 'http://192.168.1.10:6270',
                  prefixIcon: Icon(Icons.link),
                ),
              ),
              if (_needsSetup != null) ...[
                const SizedBox(height: 10),
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 10,
                  ),
                  decoration: BoxDecoration(
                    color: isSetup ? p.gold.withValues(alpha: 0.12) : p.card,
                    borderRadius: BorderRadius.circular(10),
                    border: Border.all(
                      color: isSetup ? p.gold.withValues(alpha: 0.3) : p.border,
                    ),
                  ),
                  child: Row(
                    children: [
                      Icon(
                        isSetup ? Icons.person_add_alt_1 : Icons.login,
                        size: 18,
                        color: p.gold,
                      ),
                      const SizedBox(width: 8),
                      Expanded(
                        child: Text(
                          isSetup
                              ? 'No admin exists yet — you will create the first admin account.'
                              : 'Server is ready — log in with your Villum account.',
                          style: GoogleFonts.lora(
                            fontSize: 12,
                            color: p.textSecondary,
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ],
              const SizedBox(height: 18),
              const Divider(),
              const SizedBox(height: 14),
              if (ssoAvailable) ...[
                SizedBox(
                  height: 52,
                  child: FilledButton.icon(
                    key: const Key('sso-sign-in'),
                    onPressed: _ssoBusy ? null : _oidcLogin,
                    icon: _ssoBusy
                        ? SizedBox(
                            width: 18,
                            height: 18,
                            child: CircularProgressIndicator(
                              strokeWidth: 2,
                              color: p.onGold,
                            ),
                          )
                        : const Icon(Icons.shield_outlined, size: 20),
                    label: Text(
                      _ssoBusy
                          ? 'Waiting for Authelia…'
                          : 'Sign in with Authelia',
                    ),
                  ),
                ),
                const SizedBox(height: 6),
                Text(
                  'Opens your identity provider in your browser for secure sign-in.',
                  textAlign: TextAlign.center,
                  style: GoogleFonts.lora(fontSize: 11, color: p.textSecondary),
                ),
                const SizedBox(height: 18),
              ],
              Text(
                ssoAvailable
                    ? 'Password sign-in (break-glass)'
                    : (isSetup ? 'Create admin account' : 'Log in'),
                style: GoogleFonts.cinzel(
                  fontSize: 13,
                  fontWeight: FontWeight.w700,
                  color: p.textPrimary,
                ),
              ),
              const SizedBox(height: 4),
              if (isSetup)
                Text(
                  'There is no self-service registration. This creates the server\'s first admin.',
                  style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
                )
              else if (ssoAvailable)
                Text(
                  'Recovery only — most servers have password login turned off.',
                  style: GoogleFonts.lora(fontSize: 12, color: p.textSecondary),
                ),
              const SizedBox(height: 12),
              TextField(
                controller: _userCtrl,
                textInputAction: TextInputAction.next,
                autocorrect: false,
                decoration: const InputDecoration(
                  labelText: 'Username',
                  prefixIcon: Icon(Icons.person_outline),
                ),
              ),
              const SizedBox(height: 12),
              TextField(
                controller: _passCtrl,
                obscureText: _obscure,
                decoration: InputDecoration(
                  labelText: isSetup
                      ? 'Password (min 8 characters)'
                      : 'Password',
                  prefixIcon: const Icon(Icons.lock_outline),
                  suffixIcon: IconButton(
                    icon: Icon(
                      _obscure ? Icons.visibility_off : Icons.visibility,
                    ),
                    onPressed: () => setState(() => _obscure = !_obscure),
                    tooltip: _obscure ? 'Show password' : 'Hide password',
                  ),
                ),
                onSubmitted: (_) => _login(),
              ),
              if (_error != null) ...[
                const SizedBox(height: 12),
                Container(
                  padding: const EdgeInsets.all(12),
                  decoration: BoxDecoration(
                    color: p.hpDying.withValues(alpha: 0.12),
                    borderRadius: BorderRadius.circular(10),
                    border: Border.all(
                      color: p.hpDying.withValues(alpha: 0.35),
                    ),
                  ),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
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
                    ],
                  ),
                ),
              ],
              const SizedBox(height: 18),
              SizedBox(
                height: ssoAvailable ? 48 : 52,
                child: ssoAvailable
                    ? OutlinedButton(
                        onPressed: busy ? null : _login,
                        child: _loggingIn
                            ? SizedBox(
                                width: 20,
                                height: 20,
                                child: CircularProgressIndicator(
                                  strokeWidth: 2,
                                  color: p.gold,
                                ),
                              )
                            : const Text('Log in with password'),
                      )
                    : FilledButton(
                        onPressed: busy ? null : _login,
                        child: _loggingIn
                            ? SizedBox(
                                width: 20,
                                height: 20,
                                child: CircularProgressIndicator(
                                  strokeWidth: 2,
                                  color: p.onGold,
                                ),
                              )
                            : Text(isSetup ? 'Create admin & enter' : 'Log in'),
                      ),
              ),
              if (!ssoAvailable && _oidcEnabled) ...[
                const SizedBox(height: 10),
                SizedBox(
                  height: 48,
                  child: OutlinedButton.icon(
                    onPressed: busy ? null : _oidcLogin,
                    icon: const Icon(Icons.shield_outlined, size: 18),
                    label: const Text('Sign in with Authelia'),
                  ),
                ),
              ],
              const SizedBox(height: 12),
              OutlinedButton.icon(
                key: const Key('device-pairing-toggle'),
                onPressed: busy
                    ? null
                    : (_pairingOpen ? _cancelPairing : _openPairing),
                icon: const Icon(Icons.devices_outlined, size: 18),
                label: Text(
                  _pairingOpen ? 'Hide code sign-in' : 'Sign in with code',
                ),
              ),
              if (_pairingOpen) ...[
                const SizedBox(height: 10),
                Card(
                  margin: EdgeInsets.zero,
                  child: Padding(
                    padding: const EdgeInsets.all(14),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        Text(
                          'Pair this device',
                          style: GoogleFonts.cinzel(
                            fontSize: 15,
                            fontWeight: FontWeight.w700,
                            color: p.textPrimary,
                          ),
                        ),
                        const SizedBox(height: 8),
                        if (_pairingStarting)
                          const Center(
                            child: Padding(
                              padding: EdgeInsets.all(12),
                              child: CircularProgressIndicator(),
                            ),
                          ),
                        if (_pairing != null) ...[
                          Text(
                            'On a signed-in phone or computer, open '
                            '${_pairing!.verificationUri} and enter this code.',
                            style: GoogleFonts.lora(
                              fontSize: 12,
                              color: p.textSecondary,
                            ),
                          ),
                          const SizedBox(height: 10),
                          SelectableText(
                            _pairing!.displayCode,
                            key: const Key('pairing-code'),
                            textAlign: TextAlign.center,
                            style: const TextStyle(
                              fontFamily: 'monospace',
                              fontSize: 32,
                              fontWeight: FontWeight.w700,
                              letterSpacing: 4,
                            ),
                          ),
                          const SizedBox(height: 6),
                          Text(
                            'Waiting for approval…',
                            textAlign: TextAlign.center,
                            style: GoogleFonts.lora(
                              fontSize: 11,
                              color: p.textSecondary,
                            ),
                          ),
                          const SizedBox(height: 10),
                          OutlinedButton.icon(
                            key: const Key('pairing-open-browser'),
                            onPressed: () => _openPairingBrowser(_pairing!),
                            icon: const Icon(Icons.open_in_browser, size: 18),
                            label: const Text('Open browser'),
                          ),
                          const SizedBox(height: 6),
                          OutlinedButton.icon(
                            key: const Key('pairing-copy-code'),
                            onPressed: () => _copyPairingCode(_pairing!),
                            icon: const Icon(Icons.copy, size: 18),
                            label: const Text('Copy code'),
                          ),
                        ],
                        if (_pairingError != null) ...[
                          const SizedBox(height: 10),
                          Text(
                            _pairingError!,
                            style: GoogleFonts.lora(
                              fontSize: 12,
                              color: p.hpDying,
                            ),
                          ),
                        ],
                        const SizedBox(height: 6),
                        TextButton(
                          key: const Key('pairing-cancel'),
                          onPressed: _cancelPairing,
                          child: const Text('Cancel'),
                        ),
                      ],
                    ),
                  ),
                ),
              ],
              const SizedBox(height: 12),
              Text(
                'Use the same address you open Villum with in your browser, '
                'for example https://villum.example.com.',
                style: GoogleFonts.lora(
                  fontSize: 11,
                  color: p.textSecondary.withValues(alpha: 0.8),
                ),
                textAlign: TextAlign.center,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
