import '../../core/api_client.dart';
import '../models/dice.dart';

/// Typed access to the server dice roller (`POST /api/roll`).
///
/// Rolling on the server keeps the dice engine, saved history and the
/// campaign WebSocket broadcast in one place. Errors (bad expression, engine
/// unavailable) arrive as normal [ApiException]s from [ApiClient].
class DiceApi {
  DiceApi(this.client);

  final ApiClient client;

  Future<DiceRollResult> roll({
    required String expression,
    String? advantage,
    int? characterId,
  }) async {
    final adv = (advantage ?? '').trim();
    final r = await client.post(
      '/api/roll',
      data: {
        'expression': expression,
        if (adv.isNotEmpty) 'advantage': adv,
        'character_id': ?characterId,
      },
    );
    final data = r.data;
    if (data is Map) {
      return DiceRollResult.fromJson(Map<String, dynamic>.from(data));
    }
    throw ApiException(
      r.statusCode ?? 0,
      'The server returned an unreadable roll.',
    );
  }
}
