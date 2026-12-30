import 'dart:io';

Future<T> withUploadPart<T>(
  File original,
  int offset,
  int length,
  int total,
  Future<T> Function(File file) upload,
) async {
  if (offset < 0 || length <= 0 || offset + length > total) {
    throw const FileSystemException('Invalid upload part');
  }
  if (offset == 0 && length == total) {
    return upload(original);
  }
  final directory = await Directory.systemTemp.createTemp('fenlow-part-');
  try {
    final part = File('${directory.path}/part');
    final sink = part.openWrite();
    try {
      await sink.addStream(original.openRead(offset, offset + length));
    } finally {
      await sink.close();
    }
    if (await part.length() != length) {
      throw const FileSystemException('Source file changed during upload');
    }
    return await upload(part);
  } finally {
    await directory.delete(recursive: true);
  }
}
