import 'dart:io';
import 'dart:ui' as ui;

import 'package:fenlow_mobile/features/workspaces/workspace_sign_in.dart';
import 'package:fenlow_mobile/shared/fenlow_brand.dart';
import 'package:fenlow_mobile/shared/fenlow_colors.dart';
import 'package:fenlow_mobile/shared/fenlow_theme.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  testWidgets('auth visual reference in light, dark and system themes', (
    tester,
  ) async {
    await tester.runAsync(() async {
      for (final font in [
        ('Inter Tight', 'InterTight.ttf'),
        ('Newsreader', 'Newsreader.ttf'),
        ('Geist Mono', 'GeistMono.ttf'),
      ]) {
        final loader = FontLoader(font.$1)
          ..addFont(rootBundle.load('assets/fonts/${font.$2}'));
        await loader.load();
      }
    });
    final boundaryKey = GlobalKey();
    addTearDown(() {
      tester.view.resetPhysicalSize();
      tester.view.resetDevicePixelRatio();
      tester.platformDispatcher.clearPlatformBrightnessTestValue();
    });
    for (final (name, mode, brightness) in [
      ('light', ThemeMode.light, Brightness.light),
      ('dark', ThemeMode.dark, Brightness.dark),
      ('system-light', ThemeMode.system, Brightness.light),
      ('system-dark', ThemeMode.system, Brightness.dark),
    ]) {
      for (final width in [390.0, 900.0]) {
        tester.view.devicePixelRatio = 1;
        tester.view.physicalSize = Size(width, 844);
        tester.platformDispatcher.platformBrightnessTestValue = brightness;
        await tester.pumpWidget(
          RepaintBoundary(
            key: boundaryKey,
            child: ProviderScope(
              child: MaterialApp(
                theme: FenlowTheme.build(Brightness.light),
                darkTheme: FenlowTheme.build(Brightness.dark),
                themeMode: mode,
                home: Scaffold(
                  appBar: AppBar(title: const FenlowBrand()),
                  body: WorkspaceSignIn(onSignedIn: () async {}),
                ),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
        final context = tester.element(find.byType(WorkspaceSignIn));
        final theme = Theme.of(context);
        expect(theme.brightness, brightness);
        expect(
          theme.colorScheme.surface,
          brightness == Brightness.dark
              ? FenlowColors.darkSurface
              : FenlowColors.lightSurface,
        );
        expect(tester.takeException(), isNull);
        await tester.runAsync(() async {
          final boundary =
              boundaryKey.currentContext!.findRenderObject()!
                  as RenderRepaintBoundary;
          final image = await boundary.toImage();
          final bytes = await image.toByteData(format: ui.ImageByteFormat.png);
          image.dispose();
          final file = File('visual-artifacts/auth-$name-${width.toInt()}.png');
          await file.create(recursive: true);
          await file.writeAsBytes(bytes!.buffer.asUint8List());
        });
      }
    }
  });
}
