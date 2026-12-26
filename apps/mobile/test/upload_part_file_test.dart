import 'dart:io';

import 'package:fenlow_mobile/features/media/upload_part_file.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('multipart uploads receive only the requested bytes', () async {
    final directory = await Directory.systemTemp.createTemp('fenlow-test-');
    addTearDown(() => directory.delete(recursive: true));
    final source = File('${directory.path}/original');
    await source.writeAsBytes([0, 1, 2, 3, 4, 5]);
    late File temporary;
    final bytes = await withUploadPart(source, 2, 3, 6, (part) async {
      temporary = part;
      return part.readAsBytes();
    });
    expect(bytes, [2, 3, 4]);
    expect(await temporary.exists(), isFalse);
    expect(await source.readAsBytes(), [0, 1, 2, 3, 4, 5]);
  });

  test('single part uploads reuse the original', () async {
    final source = File('original');
    final result = await withUploadPart(source, 0, 6, 6, (part) async => part);
    expect(result.path, source.path);
  });

  test('rejects invalid ranges', () async {
    await expectLater(
      withUploadPart(File('original'), 5, 2, 6, (part) async => part),
      throwsA(isA<FileSystemException>()),
    );
  });
}
