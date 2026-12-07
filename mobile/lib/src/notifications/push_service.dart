import 'dart:async';

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/foundation.dart';

import 'push_api.dart';
import 'push_config.dart';

/// The app version, passed by the Flutter tool from pubspec.yaml.
const String _appVersion = String.fromEnvironment(
  'FLUTTER_BUILD_NAME',
  defaultValue: 'unknown',
);

/// Registered before `runApp`. Notification messages are drawn by the system
/// tray; this only logs a data message that wakes the background isolate.
@pragma('vm:entry-point')
Future<void> firebaseMessagingBackgroundHandler(RemoteMessage message) async {
  debugPrint('Push message received in the background: ${message.messageId}');
}

/// Starts Firebase Cloud Messaging from configuration fetched at runtime, so
/// no google-services.json (and no Google Services Gradle plugin) is needed.
class PushService {
  PushService(this._api);

  final PushApi _api;

  final _foreground = StreamController<RemoteMessage>.broadcast();
  StreamSubscription<RemoteMessage>? _foregroundSub;
  StreamSubscription<String>? _tokenRefreshSub;
  Future<bool>? _starting;
  String? _registeredToken;

  /// Messages that arrive while the app is in the foreground.
  Stream<RemoteMessage> get foregroundMessages => _foreground.stream;

  String get platform => switch (defaultTargetPlatform) {
    TargetPlatform.android => 'android',
    TargetPlatform.iOS => 'ios',
    _ => defaultTargetPlatform.name.toLowerCase(),
  };

  /// A label the server can show in its device list.
  String get deviceName => switch (defaultTargetPlatform) {
    TargetPlatform.android => 'Android device',
    TargetPlatform.iOS => 'iPhone',
    _ => defaultTargetPlatform.name,
  };

  /// Reads `/api/push/config`; a missing or unreachable endpoint means push is
  /// not offered on this server, which is never an error the UI has to show.
  Future<PushConfig?> fetchConfig() async {
    try {
      return await _api.config();
    } catch (error) {
      debugPrint('Push configuration could not be read: $error');
      return null;
    }
  }

  /// Starts push after sign-in: fetches the runtime Firebase options, asks for
  /// permission, registers this device's token and subscribes to refreshes.
  /// Safe to call repeatedly; failures leave push off without blocking login.
  Future<bool> start() {
    final pending = _starting;
    if (pending != null) return pending;
    final future = _start();
    _starting = future;
    return future.whenComplete(() => _starting = null);
  }

  Future<bool> _start() async {
    if (Firebase.apps.isNotEmpty) {
      _listen();
      final token = await _token();
      if (token == null) return false;
      return _register(token);
    }

    final config = await fetchConfig();
    if (config == null || !config.usable) return false;

    try {
      await Firebase.initializeApp(
        options: FirebaseOptions(
          apiKey: config.apiKey,
          appId: config.appId,
          messagingSenderId: config.messagingSenderId,
          projectId: config.projectId,
        ),
      );
    } on FirebaseException catch (error) {
      // A second call while the first one still runs is harmless.
      if (error.code != 'duplicate-app') {
        debugPrint('Firebase could not start: ${error.message ?? error.code}');
        return false;
      }
    } catch (error) {
      debugPrint('Firebase could not start: $error');
      return false;
    }

    try {
      await FirebaseMessaging.instance.requestPermission();
    } catch (error) {
      debugPrint('Notification permission could not be requested: $error');
    }

    _listen();
    final token = await _token();
    if (token == null) return false;
    return _register(token);
  }

  /// Unregisters the device before the session is cleared, so a signed-out
  /// phone stops receiving that account's notifications.
  Future<void> stop() async {
    final token = _registeredToken ?? await _token();
    if (token != null) {
      try {
        await _api.unregisterDevice(token);
      } catch (error) {
        debugPrint('Push token could not be removed from the server: $error');
      }
    }
    _registeredToken = null;
    await _tokenRefreshSub?.cancel();
    _tokenRefreshSub = null;
    try {
      if (Firebase.apps.isNotEmpty) {
        // The backend registers FCM registration tokens, which the newer
        // FID-based API does not return.
        // ignore: deprecated_member_use
        await FirebaseMessaging.instance.deleteToken();
      }
    } catch (error) {
      debugPrint('Push token could not be deleted: $error');
    }
  }

  void dispose() {
    _foregroundSub?.cancel();
    _tokenRefreshSub?.cancel();
    _foreground.close();
  }

  void _listen() {
    _foregroundSub ??= FirebaseMessaging.onMessage.listen(_foreground.add);
    // ignore: deprecated_member_use
    _tokenRefreshSub ??= FirebaseMessaging.instance.onTokenRefresh.listen(
      (token) => unawaited(_register(token)),
    );
  }

  Future<String?> _token() async {
    if (Firebase.apps.isEmpty) return null;
    try {
      // ignore: deprecated_member_use
      final token = await FirebaseMessaging.instance.getToken();
      final value = token?.trim() ?? '';
      return value.isEmpty ? null : value;
    } catch (error) {
      debugPrint('Push token could not be read: $error');
      return null;
    }
  }

  Future<bool> _register(String token) async {
    try {
      await _api.registerDevice(
        token: token,
        platform: platform,
        deviceName: deviceName,
        appVersion: _appVersion,
      );
      _registeredToken = token;
      return true;
    } catch (error) {
      debugPrint('Push token could not be registered: $error');
      return false;
    }
  }
}
