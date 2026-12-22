part of 'conversation_connection.dart';

extension ConversationTransport on ConversationConnection {
  Future<void> connect() async {
    if (_disposed) return;
    try {
      await outbox.restore();
    } on Exception {
      _reconnect();
      return;
    }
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

}
