import '../../core/client_metadata.dart';

import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:flutter/foundation.dart';

import '../../core/fenlow_session.dart';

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

class ConversationConnection extends ChangeNotifier {
  ConversationConnection(
    this.session,
    this.workspace,
    this.conversation,
    this.token,
  );

  final FenlowSession session;
  final String workspace;
  final String conversation;
  final String token;
  final messages = <int, WorkspaceMessage>{};
  final pending = <String, QueuedMessage>{};
  final receipts = <String, int>{};
  final online = <String, int>{};
  ChatConnection state = ChatConnection.connecting;
  String ownId = '';
  bool typing = false;
  bool visible = true;
  bool _disposed = false;
  int _cursor = 0;
  int _attempts = 0;
  WebSocket? _socket;
  Timer? _retry;
  Timer? _typingExpiry;
  Timer? _typingStop;
  bool _typingSent = false;

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  void _send(Map<String, Object> frame) {
    if (_socket?.readyState == WebSocket.open) _socket!.add(jsonEncode(frame));
  }

  Future<void> connect() async {
    if (_disposed) return;
    state = _attempts == 0
        ? ChatConnection.connecting
        : ChatConnection.reconnecting;
    _notify();
    final base = Uri.parse(FenlowSession.apiUrl);
    final uri = base.replace(
      scheme: base.scheme == 'https' ? 'wss' : 'ws',
      path: '/v1/workspaces/$workspace/conversations/$conversation/socket',
    );
    try {
      final socket = await WebSocket.connect(
        uri.toString(),
        headers: {'Authorization': 'Bearer $token', ...fenlowClientMetadata()},
      );
      if (_disposed) {
        await socket.close();
        return;
      }
      _socket = socket;
      socket.pingInterval = const Duration(seconds: 15);
      socket.listen(
        _frame,
        onError: (_) => _reconnect(),
        onDone: _reconnect,
        cancelOnError: true,
      );
    } on Exception {
      _reconnect();
    }
  }

  void _reconnect() {
    if (_disposed || _retry?.isActive == true) return;
    _socket = null;
    typing = false;
    state = ChatConnection.reconnecting;
    _notify();
    final seconds = min(30, 1 << min(_attempts++, 5));
    _retry = Timer(
      Duration(milliseconds: seconds * 500 + Random().nextInt(seconds * 500)),
      connect,
    );
  }

  void _merge(WorkspaceMessage message) {
    messages[message.sequence] = message;
    while (messages.containsKey(_cursor + 1)) {
      _cursor++;
    }
  }

  void _cursorUpdate() {
    if (_cursor > 0)
      _send({
        'type': 'cursor.update',
        'deliveredSequence': _cursor,
        'readSequence': visible ? _cursor : 0,
      });
  }

  Future<void> _sync() async {
    var after = _cursor;
    try {
      while (!_disposed) {
        final response = await session.client
            .getDefaultApi()
            .listConversationMessages(
              id: workspace,
              conversation: conversation,
              after: after,
            );
        final rows = response.data!.toList();
        for (final row in rows) {
          _merge(row);
        }
        if (rows.length < 100) break;
        final next = rows.last.sequence;
        if (next <= after) throw StateError('History did not advance');
        after = next;
      }
      if (_disposed) return;
      _cursorUpdate();
      for (final item in pending.values.where(
        (e) => e.state == ChatSendState.sending,
      )) {
        _send({'type': 'message.send', 'clientId': item.id, 'body': item.body});
      }
      _notify();
    } on Exception {
      await _socket?.close();
    }
  }

  void _frame(dynamic raw) {
    if (_disposed || raw is! String) return;
    final frame = jsonDecode(raw) as Map<String, dynamic>;
    final type = frame['type'] as String?;
    final event = frame['event'] as Map<String, dynamic>?;
    if (type == 'connected') {
      _attempts = 0;
      state = ChatConnection.connected;
      unawaited(_sync());
    } else if ((type == 'message.created' || type == 'message.sent') &&
        frame['message'] != null) {
      final message = standardSerializers.deserializeWith(
        WorkspaceMessage.serializer,
        frame['message'],
      )!;
      final gap = message.sequence > _cursor + 1;
      _merge(message);
      if (type == 'message.sent') {
        ownId = message.senderId;
        pending.remove(frame['clientId']);
      }
      if (gap) {
        unawaited(_sync());
      } else {
        _cursorUpdate();
      }
    } else if (type == 'message.failed') {
      final item = pending[frame['clientId']];
      if (item != null) item.state = ChatSendState.failed;
    } else if (type == 'typing.start' && event?['userId'] != ownId) {
      typing = true;
      _typingExpiry?.cancel();
      _typingExpiry = Timer(const Duration(seconds: 5), () {
        typing = false;
        _notify();
      });
    } else if (type == 'typing.stop') {
      typing = false;
    } else if (type == 'cursor.updated' && event?['userId'] != null) {
      final id = event!['userId'] as String;
      receipts[id] = max(
        receipts[id] ?? 0,
        (event['readSequence'] as int?) ?? 0,
      );
    } else if (type == 'presence.online' && event?['userId'] != null) {
      online[event!['userId'] as String] = event['expiresAt'] as int;
    } else if (type == 'presence.offline') {
      online.remove(event?['userId']);
    }
    _notify();
  }

  void send(String body) {
    final id = messageId();
    pending[id] = QueuedMessage(id, body, ChatSendState.sending);
    setTyping(false);
    _send({'type': 'message.send', 'clientId': id, 'body': body});
    _notify();
  }

  void retry(String id) {
    final item = pending[id];
    if (item == null) return;
    item.state = ChatSendState.sending;
    _send({'type': 'message.send', 'clientId': id, 'body': item.body});
    _notify();
  }

  void setTyping(bool value) {
    _typingStop?.cancel();
    if (value && !_typingSent && _socket?.readyState == WebSocket.open) {
      _send({'type': 'typing.start'});
      _typingSent = true;
    }
    if (value) {
      _typingStop = Timer(
        const Duration(milliseconds: 1500),
        () => setTyping(false),
      );
    } else if (_typingSent) {
      _send({'type': 'typing.stop'});
      _typingSent = false;
    }
  }

  void setVisible(bool value) {
    visible = value;
    if (value) _cursorUpdate();
  }

  @override
  void dispose() {
    _disposed = true;
    _retry?.cancel();
    _typingExpiry?.cancel();
    _typingStop?.cancel();
    _send({'type': 'typing.stop'});
    unawaited(_socket?.close().then((_) {}));
    super.dispose();
  }
}
