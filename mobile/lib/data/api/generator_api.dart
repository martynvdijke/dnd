import '../../core/api_client.dart';

class GeneratorApi {
  final ApiClient client;
  GeneratorApi(this.client);
  Future<Map<String, dynamic>> generate(
    String kind, {
    Map<String, dynamic>? params,
  }) async {
    final r = await client.get('/api/generate/$kind', queryParameters: params);
    final data = r.data;
    if (data is Map) return Map<String, dynamic>.from(data);
    if (data is String) return {'result': data};
    return {'result': data.toString()};
  }
}
