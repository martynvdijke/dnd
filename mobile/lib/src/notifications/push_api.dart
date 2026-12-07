import '../../core/api_client.dart';
import 'push_config.dart';

/// The push endpoints used by the app. It reuses [ApiClient] so the session
/// cookie, CSRF token and API bearer token behave exactly like every other
/// authenticated call.
class PushApi {
  PushApi(this._client);

  final ApiClient _client;

  Future<PushConfig> config() async {
    final response = await _client.get('/api/push/config');
    final data = response.data;
    if (data is! Map) {
      throw ApiException(response.statusCode ?? 0, 'Invalid push config');
    }
    return PushConfig.fromJson(Map<String, dynamic>.from(data));
  }

  Future<void> registerDevice({
    required String token,
    required String platform,
    required String deviceName,
    required String appVersion,
  }) async {
    await _client.post(
      '/api/push/devices',
      data: {
        'token': token,
        'platform': platform,
        'device_name': deviceName,
        'app_version': appVersion,
      },
    );
  }

  Future<void> unregisterDevice(String token) async {
    await _client.delete('/api/push/devices', data: {'token': token});
  }
}
