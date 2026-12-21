import 'package:material_ui/material_ui.dart';

import 'fenlow_colors.dart';

class FenlowTheme {
  static const sans = 'Inter Tight';
  static const serif = 'Newsreader';
  static const mono = 'Geist Mono';

  static ThemeData build(Brightness brightness) {
    final dark = brightness == Brightness.dark;
    final surface = dark ? FenlowColors.darkSurface : FenlowColors.lightSurface;
    final secondary = dark
        ? FenlowColors.darkSecondary
        : FenlowColors.lightSecondary;
    final tertiary = dark
        ? FenlowColors.darkTertiary
        : FenlowColors.lightTertiary;
    final content = dark ? FenlowColors.darkContent : FenlowColors.lightContent;
    final muted = dark ? FenlowColors.darkMuted : FenlowColors.lightMuted;
    final stroke = dark ? FenlowColors.darkStroke : FenlowColors.lightStroke;
    final accent = dark ? FenlowColors.darkAccent : FenlowColors.lightAccent;
    final foreground = dark
        ? FenlowColors.darkForeground
        : FenlowColors.lightForeground;
    final scheme =
        ColorScheme.fromSeed(
          seedColor: accent,
          brightness: brightness,
        ).copyWith(
          primary: accent,
          onPrimary: foreground,
          secondary: accent,
          onSecondary: foreground,
          tertiary: accent,
          onTertiary: foreground,
          primaryContainer: secondary,
          onPrimaryContainer: content,
          secondaryContainer: tertiary,
          onSecondaryContainer: content,
          tertiaryContainer: secondary,
          onTertiaryContainer: content,
          surface: surface,
          onSurface: content,
          onSurfaceVariant: muted,
          outline: stroke,
          error: dark ? FenlowColors.darkDanger : FenlowColors.lightDanger,
        );
    final base = ThemeData(
      brightness: brightness,
      colorScheme: scheme,
      fontFamily: sans,
      scaffoldBackgroundColor: surface,
      useMaterial3: true,
    );
    final text = base.textTheme;
    final radius = BorderRadius.circular(8);
    final border = OutlineInputBorder(
      borderRadius: radius,
      borderSide: BorderSide(color: stroke),
    );
    return base.copyWith(
      textTheme: text.copyWith(
        headlineLarge: text.headlineLarge?.copyWith(
          fontFamily: serif,
          fontWeight: FontWeight.w400,
          fontSize: 44,
          height: 1.1,
        ),
        headlineMedium: text.headlineMedium?.copyWith(
          fontFamily: serif,
          fontWeight: FontWeight.w400,
          fontSize: 36,
          height: 1.15,
        ),
        headlineSmall: text.headlineSmall?.copyWith(
          fontFamily: serif,
          fontWeight: FontWeight.w400,
          fontSize: 24,
          height: 1.3,
        ),
        bodyLarge: text.bodyLarge?.copyWith(fontSize: 18, height: 1.4),
        labelSmall: text.labelSmall?.copyWith(fontFamily: mono),
      ),
      inputDecorationTheme: InputDecorationThemeData(
        border: border,
        enabledBorder: border,
        focusedBorder: OutlineInputBorder(
          borderRadius: radius,
          borderSide: BorderSide(color: accent),
        ),
        filled: true,
        fillColor: surface,
      ),
      filledButtonTheme: FilledButtonThemeData(
        style: FilledButton.styleFrom(
          minimumSize: const Size(0, 40),
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 9),
          shape: RoundedRectangleBorder(borderRadius: radius),
          textStyle: const TextStyle(
            fontFamily: sans,
            fontSize: 14,
            fontWeight: FontWeight.w600,
          ),
        ),
      ),
      cardTheme: CardThemeData(
        color: secondary,
        elevation: 0,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(16),
          side: BorderSide(
            color: dark ? FenlowColors.darkBorder : FenlowColors.lightBorder,
          ),
        ),
      ),
      appBarTheme: AppBarThemeData(
        backgroundColor: surface,
        foregroundColor: content,
        elevation: 0,
      ),
      dialogTheme: DialogThemeData(backgroundColor: surface),
      dividerColor: stroke,
      canvasColor: tertiary,
    );
  }
}
