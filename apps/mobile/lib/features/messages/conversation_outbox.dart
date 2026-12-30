import 'dart:async';

import '../../core/offline_message_store.dart';
import 'conversation_types.dart';

class ConversationOutbox {
  ConversationOutbox(this.store, this.token, this.conversation, this.sendFrame);

  final OfflineMessageStore store;
  final String token;
  final String conversation;
  final void Function(Map<String, Object>) sendFrame;
  final pending = <String, QueuedMessage>{};
  bool restored = false;

  Future<void> restore() async {
    if (restored) return;
    final saved = await store.load(token, conversation);
    if (restored) return;
    for (final item in saved) {
      pending[item.id] = item;
    }
    restored = true;
  }

  Future<void> _save() async {
    try {
      await store.save(token, conversation, pending.values);
    } on Exception {
      return;
    }
  }

  void _send(QueuedMessage item) {
    sendFrame({'type': 'message.send', 'clientId': item.id, 'body': item.body});
  }

  Future<bool> add(String body) async {
    if (!restored || pending.length >= 100) return false;
    final item = QueuedMessage(messageId(), body, ChatSendState.sending);
    pending[item.id] = item;
    try {
      await store.save(token, conversation, pending.values);
    } on Exception {
      pending.remove(item.id);
      return false;
    }
    _send(item);
    return true;
  }

  void flush() {
    for (final item in pending.values.where(
      (e) => e.state == ChatSendState.sending,
    )) {
      _send(item);
    }
  }

  void acknowledge(String id) {
    pending.remove(id);
    unawaited(_save());
  }

  void fail(String id) {
    final item = pending[id];
    if (item == null) return;
    item.state = ChatSendState.failed;
    unawaited(_save());
  }

  void retry(String id) {
    final item = pending[id];
    if (item == null) return;
    item.state = ChatSendState.sending;
    unawaited(_save());
    _send(item);
  }
}
