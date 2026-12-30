import 'dart:async';
import 'dart:io';

import 'package:dio/dio.dart';
import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

class NativePush {
  NativePush(this.dio);

  final Dio dio;
  StreamSubscription<String>? _refresh;
  static const _storage = FlutterSecureStorage();
  static const _enabledKey = 'fenlow-native-push-enabled';
  static const _tokenKey = 'fenlow-native-push-token';
  static const _apiKey = String.fromEnvironment('FENLOW_FIREBASE_API_KEY');
  static const _project = String.fromEnvironment('FENLOW_FIREBASE_PROJECT_ID');
  static const _sender = String.fromEnvironment('FENLOW_FIREBASE_SENDER_ID');
  static const _android = String.fromEnvironment(
    'FENLOW_FIREBASE_ANDROID_APP_ID',
  );
  static const _ios = String.fromEnvironment('FENLOW_FIREBASE_IOS_APP_ID');

  bool get available =>
      _apiKey.isNotEmpty &&
      _project.isNotEmpty &&
      _sender.isNotEmpty &&
      ((Platform.isAndroid && _android.isNotEmpty) ||
          (Platform.isIOS && _ios.isNotEmpty));

  Future<bool> enabled() async =>
      await _storage.read(key: _enabledKey) == 'true';

  Future<FirebaseMessaging> _messaging() async {
    if (Firebase.apps.isEmpty) {
      await Firebase.initializeApp(
        options: FirebaseOptions(
          apiKey: _apiKey,
          appId: Platform.isAndroid ? _android : _ios,
          messagingSenderId: _sender,
          projectId: _project,
          iosBundleId: Platform.isIOS ? 'io.fenlow.fenlowMobile' : null,
        ),
      );
    }
    return FirebaseMessaging.instance;
  }

  Future<void> _register(String token) async {
    await dio.post(
      '/v1/native-push/register',
      data: {
        'token': token,
        'platform': Platform.isAndroid ? 'android' : 'ios',
      },
    );
    final previous = await _storage.read(key: _tokenKey);
    await _storage.write(key: _tokenKey, value: token);
    if (previous != null && previous != token) {
      try {
        await dio.post('/v1/native-push/remove', data: {'token': previous});
      } on DioException {
        return;
      }
    }
  }

  void _listen(FirebaseMessaging messaging) {
    _refresh ??= messaging.onTokenRefresh.listen((token) async {
      try {
        await _register(token);
      } on DioException {
        return;
      }
    });
  }

  Future<void> enable() async {
    if (!available) throw StateError('Notifications are not configured.');
    final messaging = await _messaging();
    final permission = await messaging.requestPermission();
    if (permission.authorizationStatus == AuthorizationStatus.denied) {
      throw StateError('Notification permission was denied.');
    }
    if (Platform.isIOS && await messaging.getAPNSToken() == null) {
      throw StateError('Notification registration is pending. Please retry.');
    }
    final token = await messaging.getToken();
    if (token == null) throw StateError('Unable to register notifications.');
    await _register(token);
    await _storage.write(key: _enabledKey, value: 'true');
    _listen(messaging);
  }

  Future<void> restore() async {
    if (!available || !await enabled()) return;
    final messaging = await _messaging();
    if (Platform.isIOS && await messaging.getAPNSToken() == null) return;
    final token = await messaging.getToken();
    if (token != null) await _register(token);
    _listen(messaging);
  }

  Future<void> stopListening() async {
    await _refresh?.cancel();
    _refresh = null;
  }

  Future<void> disable() async {
    await stopListening();
    final token = await _storage.read(key: _tokenKey);
    if (token != null) {
      await dio.post('/v1/native-push/remove', data: {'token': token});
    }
    await _storage.delete(key: _enabledKey);
    await _storage.delete(key: _tokenKey);
  }
}
