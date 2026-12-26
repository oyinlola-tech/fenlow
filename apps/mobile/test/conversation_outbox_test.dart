import 'package:flutter_test/flutter_test.dart';
import 'package:fenlow_mobile/core/offline_message_store.dart';
import 'package:fenlow_mobile/features/messages/conversation_outbox.dart';
import 'package:fenlow_mobile/features/messages/conversation_types.dart';

class MemoryOutbox extends OfflineMessageStore {
  List<QueuedMessage> saved = [];
  bool failWrites = false;

  @override
  Future<List<QueuedMessage>> load(String token, String conversation) async =>
      saved
          .map((item) => QueuedMessage(item.id, item.body, item.state))
          .toList();

  @override
  Future<void> save(
    String token,
    String conversation,
    Iterable<QueuedMessage> messages,
  ) async {
    if (failWrites) throw Exception('storage unavailable');
    saved = messages
        .map((item) => QueuedMessage(item.id, item.body, item.state))
        .toList();
  }
}

void main() {
  test(
    'restores pending messages with the same id and removes acknowledgements',
    () async {
      final store = MemoryOutbox();
      final frames = <Map<String, Object>>[];
      final first = ConversationOutbox(
        store,
        'session',
        'conversation',
        frames.add,
      );
      await first.restore();
      expect(await first.add('Hello'), isTrue);
      final id = first.pending.keys.single;
      final second = ConversationOutbox(
        store,
        'session',
        'conversation',
        frames.add,
      );
      await second.restore();
      second.flush();
      expect(frames.last['clientId'], id);
      second.acknowledge(id);
      await Future<void>.delayed(Duration.zero);
      expect(store.saved, isEmpty);
    },
  );

  test('does not send when secure persistence fails', () async {
    final store = MemoryOutbox()..failWrites = true;
    final frames = <Map<String, Object>>[];
    final outbox = ConversationOutbox(
      store,
      'session',
      'conversation',
      frames.add,
    );
    await outbox.restore();
    expect(await outbox.add('Private'), isFalse);
    expect(outbox.pending, isEmpty);
    expect(frames, isEmpty);
  });
}
