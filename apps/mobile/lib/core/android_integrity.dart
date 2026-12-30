import 'dart:convert';
import 'dart:math';

import 'package:crypto/crypto.dart';
import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

const _channel = MethodChannel('io.fenlow/integrity');
const protectedAuthPaths = {
  '/v1/auth/register',
  '/v1/auth/login',
  '/v1/auth/password/forgot',
  '/v1/auth/password/reset',
  '/v1/auth/verify',
  '/v1/auth/verify-code',
  '/v1/auth/verification/resend',
  '/v1/auth/passkey/login/finish',
};

String integrityNonce(String random, String method, String path, String body) {
  final bodyHash = sha256.convert(utf8.encode(body)).toString();
  final digest = sha256.convert(
    utf8.encode('$random\n$method\n$path\n$bodyHash'),
  );
  return base64Url.encode(digest.bytes).replaceAll('=', '');
}

Future<void> addAndroidIntegrity(RequestOptions options) async {
  if (kIsWeb ||
      defaultTargetPlatform != TargetPlatform.android ||
      options.method != 'POST' ||
      !protectedAuthPaths.contains(options.uri.path)) {
    return;
  }
  final body = options.data is String
      ? options.data as String
      : jsonEncode(options.data);
  options.data = body;
  final secureRandom = Random.secure();
  final random = base64Url
      .encode(List<int>.generate(32, (_) => secureRandom.nextInt(256)))
      .replaceAll('=', '');
  final nonce = integrityNonce(random, options.method, options.uri.path, body);
  final token = await _channel.invokeMethod<String>('token', nonce);
  if (token == null || token.isEmpty) {
    throw const FormatException('Device verification unavailable');
  }
  options.headers['X-Fenlow-Integrity-Nonce'] = random;
  options.headers['X-Fenlow-Play-Integrity'] = token;
}
