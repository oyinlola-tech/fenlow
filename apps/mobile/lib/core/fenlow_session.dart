import 'client_metadata.dart';
import 'android_integrity.dart';
import 'ios_integrity.dart';
import 'native_push.dart';
import 'offline_message_store.dart';
import 'media_downloads.dart';

import 'package:dio/dio.dart';
import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

final sessionProvider = Provider<FenlowSession>((ref) => FenlowSession());

class FenlowSession {
  static const _storage = FlutterSecureStorage();
  static const _tokenKey = 'fenlow-session';
  static const apiUrl = String.fromEnvironment(
    'FENLOW_API_URL',
    defaultValue: 'http://localhost:8080',
  );
  Future<String?> sessionToken() => _storage.read(key: _tokenKey);

  late final FenlowApiClient client = _createClient();
  late final NativePush nativePush = NativePush(client.dio);
  final offlineMessages = OfflineMessageStore();

  FenlowApiClient _createClient() {
    final client = FenlowApiClient(
      basePathOverride: const String.fromEnvironment(
        'FENLOW_API_URL',
        defaultValue: 'http://localhost:8080',
      ),
    );
    final iosIntegrity = IOSIntegrity(client.dio);
    client.dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) async {
          options.headers.addAll(fenlowClientMetadata());
          try {
            await addAndroidIntegrity(options);
            await iosIntegrity.attach(options);
          } on Exception catch (error) {
            handler.reject(DioException(requestOptions: options, error: error));
            return;
          }
          handler.next(options);
        },
      ),
    );
    return client;
  }

  Future<String?> readTheme() => _storage.read(key: 'fenlow-theme');

  Future<void> saveTheme(String theme) async {
    try {
      await _storage.write(key: 'fenlow-theme', value: theme);
    } on Exception {
      return;
    }
  }

  Future<void> restore() async {
    final token = await _storage.read(key: _tokenKey);
    if (token != null) {
      client.setBearerAuth('bearer', token);
      await _restorePush();
    }
  }

  Future<void> signIn(String email, String password, [String? code]) async {
    final response = await client.getDefaultApi().login(
      xFenlowClient: 'mobile',
      loginRequest: LoginRequest(
        (builder) => builder
          ..email = email
          ..password = password
          ..code = code,
      ),
    );
    final token = response.data!.token;
    await _storage.write(key: _tokenKey, value: token);
    client.setBearerAuth('bearer', token);
    await _restorePush();
  }

  Future<void> _restorePush() async {
    try {
      await nativePush.restore();
    } on Exception {
      return;
    }
  }

  Future<void> signOut() async {
    final token = await sessionToken();
    try {
      await MediaDownloads().cancelActive();
      if (nativePush.available) {
        try {
          await nativePush.disable();
        } on Exception {
          await nativePush.stopListening();
        }
      }
      await client.getDefaultApi().logout();
    } finally {
      client.setBearerAuth('bearer', '');
      await _storage.delete(key: _tokenKey);
      if (token != null) await offlineMessages.clear(token);
    }
  }
}
