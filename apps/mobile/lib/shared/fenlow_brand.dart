import 'package:material_ui/material_ui.dart';

import 'fenlow_colors.dart';

class FenlowBrand extends StatelessWidget {
  const FenlowBrand({super.key});

  @override
  Widget build(BuildContext context) {
    final dark = Theme.of(context).brightness == Brightness.dark;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        CustomPaint(
          size: const Size.square(28),
          painter: _FenlowMark(
            dark ? FenlowColors.darkAccent : FenlowColors.lightAccent,
            dark ? FenlowColors.darkAccentSoft : FenlowColors.lightAccentSoft,
          ),
        ),
        const SizedBox(width: 7),
        Text(
          'fenlow',
          style: Theme.of(context).textTheme.titleLarge?.copyWith(
            fontSize: 24,
            fontWeight: FontWeight.w700,
            letterSpacing: -1.4,
          ),
        ),
      ],
    );
  }
}

class _FenlowMark extends CustomPainter {
  const _FenlowMark(this.primary, this.secondary);
  final Color primary;
  final Color secondary;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.save();
    canvas.scale(size.width / 32, size.height / 32);
    final first = Path()
      ..moveTo(4, 10)
      ..lineTo(12, 3)
      ..lineTo(29, 3)
      ..lineTo(24, 10)
      ..lineTo(13, 10)
      ..lineTo(11, 12)
      ..lineTo(11, 27)
      ..lineTo(4, 31)
      ..close();
    final second = Path()
      ..moveTo(14, 15)
      ..lineTo(17, 12)
      ..lineTo(27, 12)
      ..lineTo(22, 19)
      ..lineTo(17, 19)
      ..lineTo(14, 24)
      ..close();
    canvas.drawPath(first, Paint()..color = primary);
    canvas.drawPath(second, Paint()..color = secondary);
    canvas.restore();
  }

  @override
  bool shouldRepaint(covariant _FenlowMark oldDelegate) =>
      primary != oldDelegate.primary || secondary != oldDelegate.secondary;
}
