import 'package:material_ui/material_ui.dart';

class FenlowTheme {
  static const accent = Color(0xfff25533);
  static const lightSurface = Color(0xffffffff);
  static const lightBackground = Color(0xfff8f5f0);
  static const lightContent = Color(0xff161618);
  static const darkSurface = Color(0xff19191d);
  static const darkBackground = Color(0xff212126);
  static const darkContent = Color(0xfff7f7f8);
  static const darkAccent = Color(0xffff795c);

  static ThemeData build(Brightness brightness) {
    final dark = brightness == Brightness.dark;
    final scheme =
        ColorScheme.fromSeed(
          seedColor: accent,
          brightness: brightness,
        ).copyWith(
          primary: dark ? darkAccent : accent,
          onPrimary: dark ? darkSurface : Colors.white,
          surface: dark ? darkSurface : lightSurface,
          onSurface: dark ? darkContent : lightContent,
        );
    return ThemeData(
      brightness: brightness,
      colorScheme: scheme,
      scaffoldBackgroundColor: dark ? darkBackground : lightBackground,
      useMaterial3: true,
    );
  }
}
