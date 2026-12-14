import '../../core/api_client.dart';
import '../models/quickref.dart';

/// Typed access to `GET /api/quickref`.
class QuickRefApi {
  QuickRefApi(this.client);

  final ApiClient client;

  /// Fetches every rules section, or one section / filtered entries when
  /// [section] or [q] is supplied. The mobile screen filters client-side, so
  /// it normally calls this with no arguments once and caches the result.
  Future<List<QuickRefSection>> fetch({String? section, String? q}) async {
    final r = await client.get(
      '/api/quickref',
      queryParameters: {
        if (section != null && section.trim().isNotEmpty)
          'section': section.trim(),
        if (q != null && q.trim().isNotEmpty) 'q': q.trim(),
      },
    );
    final data = r.data;
    final List<dynamic> raw;
    if (data is List) {
      raw = data;
    } else if (data is Map && data['sections'] is List) {
      raw = data['sections'] as List;
    } else if (data is Map && data['entries'] is List) {
      raw = [data];
    } else {
      raw = const [];
    }
    return raw
        .whereType<Map>()
        .map((e) => QuickRefSection.fromJson(Map<String, dynamic>.from(e)))
        .where((s) => s.title.isNotEmpty && s.entries.isNotEmpty)
        .toList(growable: false);
  }
}
