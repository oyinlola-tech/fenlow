import 'dart:io';

import 'media_selection.dart';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:image_picker/image_picker.dart';

class GalleryPicker {
  static const _pendingWorkspace = 'fenlow-gallery-workspace';
  final _storage = const FlutterSecureStorage();
  final _picker = ImagePicker();

  Future<MediaSelection?> pick(String workspace, {required bool video}) async {
    await _storage.write(key: _pendingWorkspace, value: workspace);
    try {
      final file = video
          ? await _picker.pickVideo(source: ImageSource.gallery)
          : await _picker.pickImage(
              source: ImageSource.gallery,
              requestFullMetadata: false,
            );
      return file == null ? null : await _selection(file);
    } finally {
      await _storage.delete(key: _pendingWorkspace);
    }
  }

  Future<MediaSelection?> recover(String workspace) async {
    if (!Platform.isAndroid ||
        await _storage.read(key: _pendingWorkspace) != workspace) {
      return null;
    }
    final response = await _picker.retrieveLostData();
    await _storage.delete(key: _pendingWorkspace);
    if (response.isEmpty || response.files == null || response.files!.isEmpty) {
      return null;
    }
    return _selection(response.files!.first);
  }

  Future<MediaSelection> _selection(XFile file) async {
    return (name: file.name, path: file.path);
  }
}
