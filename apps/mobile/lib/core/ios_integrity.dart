import 'dart:convert';

import 'package:crypto/crypto.dart';
import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'android_integrity.dart';

class IOSIntegrity {
  IOSIntegrity(this.dio);

  final Dio dio;
  static const _channel = MethodChannel('io.fenlow/integrity');
  static const _storage = FlutterSecureStorage();
  static const _key = 'fenlow-ios-attest-key';
  Future<String>? _enrollment;

  Future<String> _challenge(String purpose) async {
    final response = await dio.post(
      '/v1/device/ios/challenge',
      data: {'purpose': purpose},
    );
    return (response.data as Map<String, dynamic>)['challenge'] as String;
  }

  Future<String> _enroll() async {
    final key = await _channel.invokeMethod<String>('ios_key');
    if (key == null) throw const FormatException('App Attest unavailable');
    final challenge = await _challenge('enroll');
    final hash = sha256.convert(utf8.encode(challenge));
    final attestation = await _channel.invokeMethod<String>('ios_attest', {
      'key': key,
      'hash': base64.encode(hash.bytes),
    });
    if (attestation == null) {
      throw const FormatException('App Attest unavailable');
    }
    await dio.post(
      '/v1/device/ios/enroll',
      data: {'challenge': challenge, 'keyId': key, 'attestation': attestation},
    );
    await _storage.write(key: _key, value: key);
    return key;
  }

  Future<String> _deviceKey() async {
    final stored = await _storage.read(key: _key);
    if (stored != null) return stored;
    return _enrollment ??= _enroll().whenComplete(() {
      _enrollment = null;
    });
  }

  Future<void> attach(RequestOptions options) async {
    if (kIsWeb ||
        defaultTargetPlatform != TargetPlatform.iOS ||
        options.method != 'POST' ||
        !protectedAuthPaths.contains(options.uri.path)) {
      return;
    }
    final body = options.data is String
        ? options.data as String
        : jsonEncode(options.data);
    options.data = body;
    var key = await _deviceKey();
    final challenge = await _challenge('assert');
    final digest = integrityNonce(
      challenge,
      options.method,
      options.uri.path,
      body,
    );
    final arguments = {
      'key': key,
      'hash': base64.encode(base64Url.decode(base64Url.normalize(digest))),
    };
    String? assertion;
    try {
      assertion = await _channel.invokeMethod<String>('ios_assert', arguments);
    } on PlatformException {
      await _storage.delete(key: _key);
      rethrow;
    }
    if (assertion == null) {
      throw const FormatException('App Attest unavailable');
    }
    options.headers['X-Fenlow-IOS-Key-ID'] = key;
    options.headers['X-Fenlow-IOS-Challenge'] = challenge;
    options.headers['X-Fenlow-IOS-Assertion'] = assertion;
  }
}
