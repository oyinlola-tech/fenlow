import 'dart:convert';

import 'package:crypto/crypto.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../features/messages/conversation_types.dart';

class OfflineMessageStore {
  static const _storage = FlutterSecureStorage();
  Future<void> _writes = Future.value();
  final _revoked = <String>{};

  String _prefix(String token) =>
      'fenlow-outbox-${sha256.convert(utf8.encode(token))}-';

  Future<void> _serial(Future<void> Function() action) {
    final result = _writes.then((_) => action());
    _writes = result.catchError((Object _) {});
    return result;
  }

  Future<List<QueuedMessage>> load(String token, String conversation) async {
    final prefix = _prefix(token);
    await _writes;
    if (_revoked.contains(prefix)) return [];
    final raw = await _storage.read(key: '$prefix$conversation');
    if (raw == null) return [];
    final items = jsonDecode(raw) as List<dynamic>;
    return items.map((item) {
      final row = item as Map<String, dynamic>;
      return QueuedMessage(
        row['id'] as String,
        row['body'] as String,
        row['failed'] == true ? ChatSendState.failed : ChatSendState.sending,
      );
    }).toList();
  }

  Future<void> save(
    String token,
    String conversation,
    Iterable<QueuedMessage> messages,
  ) {
    final prefix = _prefix(token);
    final raw = jsonEncode(
      messages
          .map(
            (item) => {
              'id': item.id,
              'body': item.body,
              'failed': item.state == ChatSendState.failed,
            },
          )
          .toList(),
    );
    return _serial(() async {
      if (_revoked.contains(prefix)) return;
      final key = '$prefix$conversation';
      if (raw == '[]') {
        await _storage.delete(key: key);
      } else {
        await _storage.write(key: key, value: raw);
      }
    });
  }

  Future<void> clear(String token) {
    final prefix = _prefix(token);
    _revoked.add(prefix);
    return _serial(() async {
      final values = await _storage.readAll();
      for (final key in values.keys.where((key) => key.startsWith(prefix))) {
        await _storage.delete(key: key);
      }
    });
  }
}
