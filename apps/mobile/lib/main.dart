import 'package:material_ui/material_ui.dart';
import 'package:background_downloader/background_downloader.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'app/fenlow_app.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await FileDownloader().start(autoCleanDatabase: true);
  runApp(const ProviderScope(child: FenlowApp()));
}
