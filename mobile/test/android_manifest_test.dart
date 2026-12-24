import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

void main() {
  final manifest = File('android/app/src/main/AndroidManifest.xml')
      .readAsStringSync();
  final debugManifest = File('android/app/src/debug/AndroidManifest.xml')
      .readAsStringSync();
  final gradle = File('android/app/build.gradle.kts').readAsStringSync();

  test('manifest grants INTERNET', () {
    expect(manifest, contains('android.permission.INTERNET'));
  });

  test('manifest accepts shared page images from the Boox notes app', () {
    expect(manifest, contains('android.intent.action.SEND'));
    expect(manifest, contains('android.intent.action.SEND_MULTIPLE'));
    expect(manifest, contains('android:mimeType="image/*"'));
  });

  test('release manifest denies cleartext HTTP', () {
    expect(manifest, contains('android:usesCleartextTraffic="false"'));
    expect(manifest, isNot(contains('android:usesCleartextTraffic="true"')));
  });

  test(
    'manifest requests notification permission and names a default channel',
    () {
      expect(manifest, contains('android.permission.POST_NOTIFICATIONS'));
      expect(
        manifest,
        contains(
          'com.google.firebase.messaging.default_notification_channel_id',
        ),
      );
      expect(manifest, contains('villum_default'));
    },
  );

  test('manifest routes dnd://auth OIDC callbacks to flutter_web_auth_2', () {
    expect(
      manifest,
      contains('com.linusu.flutter_web_auth_2.CallbackActivity'),
    );
    expect(manifest, contains('android:scheme="dnd"'));
    expect(manifest, contains('android:host="auth"'));
    expect(manifest, contains('android:taskAffinity=""'));
  });

  test('debug manifest permits cleartext HTTP for self-hosted backends', () {
    expect(debugManifest, contains('android:usesCleartextTraffic="true"'));
  });

  test('release build wires key.properties signing with a debug fallback', () {
    expect(gradle, contains('key.properties'));
    expect(gradle, contains('releaseSigningConfig'));
    expect(gradle, contains('signingConfigs.getByName("debug")'));
  });

  test('manifest declares optional leanback and touchscreen features', () {
    final leanback = RegExp(
      r'<uses-feature[^>]*android:name="android\.software\.leanback"[^>]*/>',
      dotAll: true,
    ).firstMatch(manifest)?.group(0);
    expect(leanback, isNotNull);
    expect(leanback, contains('android:required="false"'));
    final touch = RegExp(
      r'<uses-feature[^>]*android:name="android\.hardware\.touchscreen"[^>]*/>',
      dotAll: true,
    ).firstMatch(manifest)?.group(0);
    expect(touch, isNotNull);
    expect(touch, contains('android:required="false"'));
  });

  test('manifest exports TvActivity as a leanback launcher with banner', () {
    final tvBlock = RegExp(
      r'<activity[^>]*android:name="\.TvActivity"[\s\S]*?</activity>',
    ).firstMatch(manifest)?.group(0);
    expect(tvBlock, isNotNull);
    expect(tvBlock, contains('android:exported="true"'));
    expect(tvBlock, contains('android:theme="@style/LaunchTheme"'));
    expect(tvBlock, contains('android:banner="@drawable/tv_banner"'));
    expect(tvBlock, contains('android.intent.category.LEANBACK_LAUNCHER'));
    expect(tvBlock, isNot(contains('android.intent.category.LAUNCHER')));
    expect(tvBlock, contains('android.intent.action.MAIN'));
  });

  test('TvActivity boots /tv and keeps the screen awake', () {
    final kt = File(
      'android/app/src/main/kotlin/xyz/vandijke/dnd/TvActivity.kt',
    ).readAsStringSync();
    expect(kt, contains('class TvActivity : FlutterActivity()'));
    expect(kt, contains('getInitialRoute(): String = "/tv"'));
    expect(kt, contains('FLAG_KEEP_SCREEN_ON'));
  });

  test('tv_banner.png exists at 320x180 for xhdpi', () {
    final file = File('android/app/src/main/res/drawable-xhdpi/tv_banner.png');
    expect(file.existsSync(), isTrue);
    final bytes = file.readAsBytesSync();
    expect(bytes.length, greaterThan(24));
    expect(bytes.sublist(0, 8), [137, 80, 78, 71, 13, 10, 26, 10]);
    int be32(int offset) =>
        (bytes[offset] << 24) |
        (bytes[offset + 1] << 16) |
        (bytes[offset + 2] << 8) |
        bytes[offset + 3];
    expect(be32(16), 320);
    expect(be32(20), 180);
  });
}
