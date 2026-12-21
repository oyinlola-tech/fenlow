import 'dart:math';

enum ChatConnection { connecting, connected, reconnecting, offline }

enum ChatSendState { sending, sent, delivered, read, failed, deleted }

class QueuedMessage {
  QueuedMessage(this.id, this.body, this.state);
  final String id;
  final String body;
  ChatSendState state;
}

String messageId() {
  final random = Random.secure();
  final bytes = List<int>.generate(16, (_) => random.nextInt(256));
  bytes[6] = (bytes[6] & 15) | 64;
  bytes[8] = (bytes[8] & 63) | 128;
  final hex = bytes.map((v) => v.toRadixString(16).padLeft(2, '0')).join();
  return '${hex.substring(0, 8)}-${hex.substring(8, 12)}-${hex.substring(12, 16)}-${hex.substring(16, 20)}-${hex.substring(20)}';
}

