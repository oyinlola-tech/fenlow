import 'package:flutter/foundation.dart';

Map<String, String> fenlowClientMetadata() => {
  'X-Fenlow-Client': 'mobile',
  'X-Fenlow-App-Version': const String.fromEnvironment(
    'FENLOW_APP_VERSION',
    defaultValue: '0.1.0',
  ),
  'X-Fenlow-Platform': defaultTargetPlatform.name,
};
