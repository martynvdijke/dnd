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
    final r = await client.post(
      '/api/campaigns/$campaignId/quests',
      data: body,
    );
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

  Future<CampaignNote> updateNote(int noteId, Map<String, dynamic> body) async {
    final r = await client.put('/api/campaign-notes/$noteId', data: body);
    return CampaignNote.fromJson(_asMap(r.data));
  }

  Future<void> deleteNote(int id) async {
    await client.delete('/api/campaign-notes/$id');
  }

  // ── Campaign NPCs ───────────────────────────────────────────────────────

  Future<List<CampaignNpc>> npcs(int campaignId) async {
    final r = await client.get('/api/campaigns/$campaignId/npcs');
    return _asList(r.data, 'npcs', CampaignNpc.fromJson);
  }

  Future<int> linkNpc(
    int campaignId, {
    required int npcId,
    String role = '',
    String notes = '',
  }) async {
    final r = await client.post(
      '/api/campaigns/$campaignId/npcs',
      data: {'npc_id': npcId, 'role': role, 'notes': notes},
    );
    final d = _asMap(r.data);
    final id = d['id'];
    return id is num ? id.toInt() : int.tryParse('${id ?? ''}') ?? 0;
  }

  Future<Map<String, dynamic>> createAndLinkNpc(
    int campaignId,
    Map<String, dynamic> body,
  ) async {
    final r = await client.post(
      '/api/campaigns/$campaignId/npcs/create-and-link',
      data: body,
    );
    return _asMap(r.data);
  }

  Future<void> updateCampaignNpc(
    int id, {
    required String role,
    required String notes,
  }) async {
    await client.put(
      '/api/campaign-npcs/$id',
      data: {'role': role, 'notes': notes},
    );
  }

  Future<void> unlinkCampaignNpc(int id) async {
    await client.delete('/api/campaign-npcs/$id');
  }

  // ── Campaign maps, pins and fog ────────────────────────────────────────

  Future<List<CampaignMap>> maps(int campaignId) async {
    final r = await client.get('/api/campaigns/$campaignId/maps');
    return _asList(r.data, 'maps', CampaignMap.fromJson);
  }

  Future<int> createMap(int campaignId, Map<String, dynamic> body) async {
    final r = await client.post('/api/campaigns/$campaignId/maps', data: body);
    final d = _asMap(r.data);
    final id = d['id'];
    return id is num ? id.toInt() : int.tryParse('${id ?? ''}') ?? 0;
  }

  Future<void> updateMap(int mapId, Map<String, dynamic> body) async {
    await client.put('/api/maps/$mapId', data: body);
  }

  Future<void> deleteMap(int mapId) async {
    await client.delete('/api/maps/$mapId');
  }

  Future<void> activateMap(int campaignId, int mapId) async {
    await client.post('/api/campaigns/$campaignId/maps/$mapId/activate');
  }

  Future<void> updateFog(int mapId, String fogJson) async {
    await client.put('/api/maps/$mapId/fog', data: {'fog_of_war': fogJson});
  }

  Future<List<MapPin>> mapPins(int mapId) async {
    final r = await client.get('/api/maps/$mapId/pins');
    return _asList(r.data, 'pins', MapPin.fromJson);
  }

  Future<int> createMapPin(int mapId, Map<String, dynamic> body) async {
    final r = await client.post('/api/maps/$mapId/pins', data: body);
    final d = _asMap(r.data);
    final id = d['id'];
    return id is num ? id.toInt() : int.tryParse('${id ?? ''}') ?? 0;
  }

  Future<void> updateMapPin(int pinId, Map<String, dynamic> body) async {
    await client.put('/api/map-pins/$pinId', data: body);
  }

  Future<void> deleteMapPin(int pinId) async {
    await client.delete('/api/map-pins/$pinId');
  }

  Future<ActiveCampaignMap?> activeMap(int campaignId) async {
    final r = await client.get('/api/campaigns/$campaignId/maps/active');
    final d = _asMap(r.data);
    if (d.isEmpty || d['map'] is! Map) return null;
    return ActiveCampaignMap.fromJson(d);
  }

  // ── Campaign todos ─────────────────────────────────────────────────────

  Future<List<CampaignTodo>> todos(int campaignId) async {
    final r = await client.get('/api/campaigns/$campaignId/todos');
    return _asList(r.data, 'todos', CampaignTodo.fromJson);
  }

  Future<CampaignTodo> createTodo(
    int campaignId,
    Map<String, dynamic> body,
  ) async {
    final r = await client.post('/api/campaigns/$campaignId/todos', data: body);
    return CampaignTodo.fromJson(_asMap(r.data));
  }

  Future<CampaignTodo> updateTodo(int todoId, Map<String, dynamic> body) async {
    final r = await client.put('/api/campaign-todos/$todoId', data: body);
    return CampaignTodo.fromJson(_asMap(r.data));
  }

  Future<void> deleteTodo(int id) async {
    await client.delete('/api/campaign-todos/$id');
  }

  // ── Campaign wiki ──────────────────────────────────────────────────────

  Future<List<WikiPage>> wikiPages(int campaignId) async {
    final r = await client.get('/api/campaigns/$campaignId/wiki');
    return _asList(r.data, 'wiki', WikiPage.fromJson);
  }

  Future<WikiPage> wikiPage(int id) async {
    final r = await client.get('/api/wiki/$id');
    return WikiPage.fromJson(_asMap(r.data));
  }

  Future<int> createWikiPage(int campaignId, Map<String, dynamic> body) async {
    final r = await client.post('/api/campaigns/$campaignId/wiki', data: body);
    final d = _asMap(r.data);
    final id = d['id'];
    return id is num ? id.toInt() : int.tryParse('${id ?? ''}') ?? 0;
  }

  Future<void> updateWikiPage(int id, Map<String, dynamic> body) async {
    await client.put('/api/wiki/$id', data: body);
  }

  Future<void> deleteWikiPage(int id) async {
    await client.delete('/api/wiki/$id');
  }
}
