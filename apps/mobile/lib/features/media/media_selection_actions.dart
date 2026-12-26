import 'package:material_ui/material_ui.dart';

import 'gallery_picker.dart';
import 'media_selection.dart';

class MediaSelectionActions {
  Future<MediaSelection?> recover(
    BuildContext context,
    String workspace,
  ) async {
    final selection = await GalleryPicker().recover(workspace);
    if (!context.mounted || selection == null) return null;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Resume selected media?'),
        content: Text(selection.name),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Dismiss'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            child: const Text('Upload'),
          ),
        ],
      ),
    );
    return confirmed == true ? selection : null;
  }

  Future<String?> chooseSource(BuildContext context) {
    return showModalBottomSheet<String>(
      context: context,
      builder: (context) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              title: const Text('Photo library'),
              onTap: () => Navigator.pop(context, 'photo'),
            ),
            ListTile(
              title: const Text('Video library'),
              onTap: () => Navigator.pop(context, 'video'),
            ),
            ListTile(
              title: const Text('Files'),
              onTap: () => Navigator.pop(context, 'files'),
            ),
          ],
        ),
      ),
    );
  }
}
