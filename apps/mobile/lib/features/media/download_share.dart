import 'package:cross_file/cross_file.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/rendering.dart' show RenderBox;
import 'package:share_plus/share_plus.dart';

class DownloadShare extends StatelessWidget {
  const DownloadShare({super.key, required this.path});

  final String path;

  @override
  Widget build(BuildContext context) {
    return Builder(
      builder: (context) => TextButton(
        onPressed: () async {
          final box = context.findRenderObject() as RenderBox?;
          final origin = box == null
              ? null
              : box.localToGlobal(Offset.zero) & box.size;
          try {
            await SharePlus.instance.share(
              ShareParams(files: [XFile(path)], sharePositionOrigin: origin),
            );
          } on Exception {
            if (context.mounted) {
              ScaffoldMessenger.of(context).showSnackBar(
                const SnackBar(
                  content: Text('Could not share the downloaded file.'),
                ),
              );
            }
          }
        },
        child: const Text('Share or save downloaded file'),
      ),
    );
  }
}
