import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

final sessionProvider = Provider<FenlowSession>((ref) => FenlowSession());

class FenlowSession {
  static const _storage = FlutterSecureStorage();
  static const _tokenKey = 'fenlow-session';
  static const apiUrl = String.fromEnvironment('FENLOW_API_URL', defaultValue: 'http://localhost:8080');
  Future<String?> sessionToken() => _storage.read(key: _tokenKey);

  final client = FenlowApiClient(
    basePathOverride: const String.fromEnvironment(
      'FENLOW_API_URL',
      defaultValue: 'http://localhost:8080',
    ),
  );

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
    if (token != null) client.setBearerAuth('bearer', token);
  }

  Future<void> signIn(String email, String password, [String? code]) async {
    final response = await client.getDefaultApi().login(
      xFenlowClient: 'mobile',
      loginRequest: LoginRequest((builder) => builder
        ..email = email
        ..password = password
        ..code = code),
    );
    final token = response.data!.token;
    await _storage.write(key: _tokenKey, value: token);
    client.setBearerAuth('bearer', token);
  }

  Future<void> signOut() async {
    try {
      await client.getDefaultApi().logout();
    } finally {
      client.setBearerAuth('bearer', '');
      await _storage.delete(key: _tokenKey);
    }
  }

}
