/// The server's answer to `GET /api/push/config`.
///
/// The Firebase client options are handed over at runtime instead of being
/// baked into the build, so the app ships without a google-services.json.
class PushConfig {
  const PushConfig({
    required this.enabled,
    this.android = true,
    this.apiKey = '',
    this.appId = '',
    this.messagingSenderId = '',
    this.projectId = '',
  });

  /// The server's master switch for Android push.
  final bool enabled;

  /// Whether this server offers the Android channel. Kept for parity with the
  /// backend response; only Android clients read it.
  final bool android;

  final String apiKey;
  final String appId;
  final String messagingSenderId;
  final String projectId;

  /// Push can only start when the server has it switched on and supplied every
  /// field Firebase needs; a half-filled answer is treated as absent.
  bool get usable =>
      enabled &&
      android &&
      apiKey.isNotEmpty &&
      appId.isNotEmpty &&
      messagingSenderId.isNotEmpty &&
      projectId.isNotEmpty;

  factory PushConfig.fromJson(Map<String, dynamic> json) {
    final firebase = json['firebase'];
    final options = firebase is Map ? firebase : const <String, dynamic>{};
    String value(String key) => (options[key] ?? '').toString().trim();
    return PushConfig(
      enabled: json['enabled'] == true,
      // Older servers predate the channel flag; a missing flag means Android
      // was not switched off.
      android: json['android'] != false,
      apiKey: value('api_key'),
      appId: value('app_id'),
      messagingSenderId: value('messaging_sender_id'),
      projectId: value('project_id'),
    );
  }
}
