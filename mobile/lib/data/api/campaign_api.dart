import '../../core/api_client.dart';
import '../models/campaign.dart';
import '../models/campaign_hub.dart';
import '../models/dm_screen.dart';

class CampaignApi {
  final ApiClient client;
  CampaignApi(this.client);

  static Map<String, dynamic> _asMap(dynamic d) =>
      d is Map ? Map<String, dynamic>.from(d) : <String, dynamic>{};

  static List<T> _asList<T>(
    dynamic d,
    String key,
    T Function(Map<String, dynamic>) parse,
  ) {
    final raw = d is Map ? d[key] : d;
    if (raw is! List) return <T>[];
    return raw
        .whereType<Map>()
        .map((e) => parse(Map<String, dynamic>.from(e)))
        .toList();
  }

  Future<List<Campaign>> list() async {
    final r = await client.get('/api/campaigns');
    final d = r.data;
    if (d is List) {
      return d
          .whereType<Map>()
          .map((e) => Campaign.fromJson(Map<String, dynamic>.from(e)))
          .toList();
    }
    if (d is Map && d['campaigns'] is List) {
      return _asList(d['campaigns'], 'campaigns', Campaign.fromJson);
    }
    return [];
  }

  Future<Campaign> get(int id) async {
    final r = await client.get('/api/campaigns/$id');
    return Campaign.fromJson(_asMap(r.data));
  }

  Future<DmScreen> dmScreen(int id) async {
    final r = await client.get('/api/campaigns/$id/dm-screen');
    return DmScreen.fromJson(_asMap(r.data));
  }

  // ── Campaign hub ────────────────────────────────────────────────────────

  Future<CampaignHub> hub(int id) async {
    final r = await client.get('/api/campaigns/$id/hub');
    return CampaignHub.fromJson(_asMap(r.data));
  }

  // ── Shared quests ───────────────────────────────────────────────────────

  Future<List<CampaignQuest>> quests(int campaignId) async {
    final r = await client.get('/api/campaigns/$campaignId/quests');
    return _asList(r.data, 'quests', CampaignQuest.fromJson);
  }

  Future<CampaignQuest> createQuest(
    int campaignId,
    Map<String, dynamic> body,
  ) async {
    final r = await client.post('/api/campaigns/$campaignId/quests', data: body);
    return CampaignQuest.fromJson(_asMap(r.data));
  }

  Future<CampaignQuest> updateQuest(
    int questId,
    Map<String, dynamic> body,
  ) async {
    final r = await client.put('/api/campaign-quests/$questId', data: body);
    return CampaignQuest.fromJson(_asMap(r.data));
  }

  Future<void> deleteQuest(int id) async {
    await client.delete('/api/campaign-quests/$id');
  }

  // ── Travel locations ────────────────────────────────────────────────────

  Future<List<CampaignLocation>> locations(int campaignId) async {
    final r = await client.get('/api/campaigns/$campaignId/locations');
    return _asList(r.data, 'locations', CampaignLocation.fromJson);
  }

  Future<CampaignLocation> createLocation(
    int campaignId,
    Map<String, dynamic> body,
  ) async {
    final r = await client.post(
      '/api/campaigns/$campaignId/locations',
      data: body,
    );
    return CampaignLocation.fromJson(_asMap(r.data));
  }

  Future<CampaignLocation> updateLocation(
    int locationId,
    Map<String, dynamic> body,
  ) async {
    final r = await client.put(
      '/api/campaign-locations/$locationId',
      data: body,
    );
    return CampaignLocation.fromJson(_asMap(r.data));
  }

  Future<void> deleteLocation(int id) async {
    await client.delete('/api/campaign-locations/$id');
  }

  // ── Shared notes ────────────────────────────────────────────────────────

  Future<List<CampaignNote>> notes(int campaignId) async {
    final r = await client.get('/api/campaigns/$campaignId/notes');
    return _asList(r.data, 'notes', CampaignNote.fromJson);
  }

  Future<CampaignNote> createNote(
    int campaignId,
    Map<String, dynamic> body,
  ) async {
    final r = await client.post('/api/campaigns/$campaignId/notes', data: body);
    return CampaignNote.fromJson(_asMap(r.data));
  }

  Future<CampaignNote> updateNote(
    int noteId,
    Map<String, dynamic> body,
  ) async {
    final r = await client.put('/api/campaign-notes/$noteId', data: body);
    return CampaignNote.fromJson(_asMap(r.data));
  }

  Future<void> deleteNote(int id) async {
    await client.delete('/api/campaign-notes/$id');
  }
}
