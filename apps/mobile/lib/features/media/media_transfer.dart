import 'dart:io';

import 'package:background_downloader/background_downloader.dart';
import 'package:crypto/crypto.dart';
import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:file_picker/file_picker.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../../core/fenlow_session.dart';

class MediaTransfer {
  MediaTransfer(this.session);
  final FenlowSession session;
  final storage = const FlutterSecureStorage();

  String contentType(String name) {
    switch (name.toLowerCase().split('.').last) {
      case 'jpg':
      case 'jpeg':
        return 'image/jpeg';
      case 'png':
        return 'image/png';
      case 'gif':
        return 'image/gif';
      case 'webp':
        return 'image/webp';
      case 'mp4':
        return 'video/mp4';
      default:
        throw const FormatException('Unsupported media type');
    }
  }

  Future<void> upload(String workspace, void Function(double) progress) async {
    final picked = await FilePicker.pickFile(
      type: FileType.custom,
      allowedExtensions: ['jpg', 'jpeg', 'png', 'gif', 'webp', 'mp4'],
    );
    if (picked == null) return;
    final path = picked.path;
    if (path == null)
      throw const FileSystemException('Selected file is unavailable');
    final file = File(path);
    final size = await file.length();
    final checksum = (await sha256.bind(file.openRead()).first).toString();
    final key = 'fenlow-upload-$workspace-$checksum';
    final api = session.client.getDefaultApi();
    final saved = await storage.read(key: key);
    if (saved != null && saved.startsWith('complete:')) {
      await api.completeUpload(id: workspace, file: saved.substring(9));
      await storage.delete(key: key);
      progress(1);
      return;
    }
    final response = saved == null
        ? await api.startUpload(
            id: workspace,
            uploadRequest: UploadRequest(
              (b) => b
                ..filename = picked.name
                ..contentType = contentType(picked.name)
                ..sizeBytes = size
                ..checksum = checksum,
            ),
          )
        : await api.resumeUpload(id: workspace, file: saved);
    final plan = response.data!;
    await storage.write(key: key, value: plan.id);
    final location = await Task.split(filePath: path);
    var sent = 0;
    for (final part in plan.parts) {
      if (!part.uploaded) {
        final start = (part.number - 1) * plan.partBytes;
        final end = start + part.sizeBytes - 1;
        final task = UploadTask(
          url: part.url,
          filename: location.$3,
          directory: location.$2,
          baseDirectory: location.$1,
          httpRequestMethod: 'PUT',
          post: 'binary',
          headers: {'Range': 'bytes=$start-$end'},
          retries: 2,
        );
        final result = await FileDownloader().upload(
          task,
          onProgress: (value) {
            if (value >= 0) progress((sent + value * part.sizeBytes) / size);
          },
        );
        if (result.status != TaskStatus.complete) {
          throw const FileSystemException('Upload interrupted');
        }
      }
      sent += part.sizeBytes;
      progress(sent / size);
    }
    await storage.write(key: key, value: 'complete:${plan.id}');
    await api.completeUpload(id: workspace, file: plan.id);
    await storage.delete(key: key);
  }

  Future<void> download(
    String workspace,
    MediaFile media,
    void Function(double) progress,
  ) async {
    final response = await session.client.getDefaultApi().downloadMedia(
      id: workspace,
      file: media.id,
    );
    final task = DownloadTask(
      url: response.data!.url,
      filename: media.id,
      directory: 'Fenlow',
      baseDirectory: BaseDirectory.applicationDocuments,
      retries: 2,
    );
    final result = await FileDownloader().download(task, onProgress: progress);
    if (result.status != TaskStatus.complete) {
      throw const FileSystemException('Download interrupted');
    }
  }
}
