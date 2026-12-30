import 'dart:io';
import 'dart:ui' as ui;

import 'package:fenlow_mobile/features/workspaces/native_password_recovery.dart';
import 'package:fenlow_mobile/features/workspaces/native_registration_screen.dart';
import 'package:fenlow_mobile/shared/fenlow_theme.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  testWidgets('native account screens follow shared themes and sizes', (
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
    for (final (themeName, mode, brightness) in [
      ('light', ThemeMode.light, Brightness.light),
      ('dark', ThemeMode.dark, Brightness.dark),
      ('system-light', ThemeMode.system, Brightness.light),
      ('system-dark', ThemeMode.system, Brightness.dark),
    ]) {
      for (final width in [390.0, 900.0]) {
        for (final (screenName, screen) in [
          ('register', const NativeRegistrationScreen()),
          ('recovery', const NativePasswordRecovery()),
        ]) {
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
                  home: screen,
                ),
              ),
            ),
          );
          await tester.pumpAndSettle();
          expect(
            Theme.of(tester.element(find.byType(screen.runtimeType)))
                .brightness,
            brightness,
          );
          expect(tester.takeException(), isNull);
          await tester.runAsync(() async {
            final boundary =
                boundaryKey.currentContext!.findRenderObject()!
                    as RenderRepaintBoundary;
            final image = await boundary.toImage();
            final bytes = await image.toByteData(
              format: ui.ImageByteFormat.png,
            );
            image.dispose();
            final file = File(
              'visual-artifacts/$screenName-$themeName-${width.toInt()}.png',
            );
            await file.create(recursive: true);
            await file.writeAsBytes(bytes!.buffer.asUint8List());
          });
        }
      }
    }
  });
}
