import '../../core/api_client.dart';
import 'tv_models.dart';

/// Read-only table snapshot for a campaign, available to any member.
class TableStateApi {
  final ApiClient client;
  TableStateApi(this.client);

  Future<TvTableState> get(int campaignId) async {
    final r = await client.get('/api/campaigns/$campaignId/table-state');
    final data = r.data;
    if (data is! Map) {
      throw ApiException(
        r.statusCode ?? 0,
        'Unexpected table-state response from the server.',
      );
    }
    return TvTableState.fromJson(Map<String, dynamic>.from(data));
  }
}
