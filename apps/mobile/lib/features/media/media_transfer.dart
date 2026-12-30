import 'dart:io';

import 'package:background_downloader/background_downloader.dart';
import 'package:crypto/crypto.dart';
import 'package:dio/dio.dart';
import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:file_picker/file_picker.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../../core/fenlow_session.dart';
import '../../core/media_downloads.dart';
import 'upload_part_file.dart';
import 'media_selection.dart';

class UploadPaused implements Exception {}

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
      case 'heic':
        return 'image/heic';
      case 'mov':
        return 'video/quicktime';
      case 'mp4':
        return 'video/mp4';
      default:
        throw const FormatException('Unsupported media type');
    }
  }

  Future<bool> upload(
    String workspace,
    void Function(double) progress, [
    MediaSelection? selection,
    bool Function()? shouldPause,
  ]) async {
    var picked = selection;
    if (picked == null) {
      final file = await FilePicker.pickFile(
        type: FileType.custom,
        allowedExtensions: [
          'jpg',
          'jpeg',
          'png',
          'gif',
          'webp',
          'heic',
          'mov',
          'mp4',
        ],
      );
      if (file == null) return false;
      final path = file.path;
      if (path == null) {
        throw const FileSystemException('Selected file is unavailable');
      }
      picked = (name: file.name, path: path);
    }
    final selected = picked;
    final path = selected.path;
    final file = File(path);
    final size = await file.length();
    final checksum = (await sha256.bind(file.openRead()).first).toString();
    final key = 'fenlow-upload-$workspace-$checksum';
    final api = session.client.getDefaultApi();
    var saved = await storage.read(key: key);
    if (saved != null && saved.startsWith('complete:')) {
      try {
        await api.completeUpload(id: workspace, file: saved.substring(9));
        await storage.delete(key: key);
        progress(1);
        return true;
      } on DioException catch (error) {
        final status = error.response?.statusCode;
        if (status != 404 && status != 409 && status != 410) rethrow;
        saved = saved.substring(9);
      }
    }
    UploadPlan? plan;
    if (saved != null) {
      try {
        plan = (await api.resumeUpload(id: workspace, file: saved)).data;
      } on DioException catch (error) {
        final status = error.response?.statusCode;
        if (status != 404 && status != 409 && status != 410) rethrow;
        await storage.delete(key: key);
      }
    }
    plan ??= (await api.startUpload(
      id: workspace,
      uploadRequest: UploadRequest(
        (b) => b
          ..filename = selected.name
          ..contentType = contentType(selected.name)
          ..sizeBytes = size
          ..checksum = checksum,
      ),
    )).data!;
    await storage.write(key: key, value: plan.id);
    var sent = 0;
    for (final part in plan.parts) {
      if (shouldPause?.call() ?? false) {
        throw UploadPaused();
      }
      if (!part.uploaded) {
        final start = (part.number - 1) * plan.partBytes;
        final result = await withUploadPart(file, start, part.sizeBytes, size, (
          partFile,
        ) async {
          final location = await Task.split(filePath: partFile.path);
          final task = UploadTask(
            url: part.url,
            filename: location.$3,
            directory: location.$2,
            baseDirectory: location.$1,
            httpRequestMethod: 'PUT',
            post: 'binary',
            retries: 2,
          );
          return FileDownloader().upload(
            task,
            onProgress: (value) {
              if (value >= 0) progress((sent + value * part.sizeBytes) / size);
            },
          );
        });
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
    return true;
  }

  Future<Transfer> download(String workspace, MediaFile media) async {
    final response = await session.client.getDefaultApi().downloadMedia(
      id: workspace,
      file: media.id,
    );
    return MediaDownloads().start(
      url: response.data!.url,
      workspace: workspace,
      media: media.id,
      filename: media.filename,
    );
  }
}
