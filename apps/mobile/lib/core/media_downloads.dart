import 'dart:io';

import 'package:background_downloader/background_downloader.dart';

class MediaDownloads {
  static const group = 'fenlow-media-downloads';

  Future<Transfer> start({
    required String url,
    required String workspace,
    required String media,
    required String filename,
  }) async {
    final identity = '$workspace/$media';
    final safeName = filename.replaceAll(RegExp(r'[/\\]'), '_');
    final task = DownloadTask(
      url: url,
      filename: safeName.isEmpty || safeName == '.' || safeName == '..'
          ? 'media'
          : safeName,
      directory: 'Fenlow/$workspace/$media',
      baseDirectory: BaseDirectory.applicationDocuments,
      group: group,
      metaData: identity,
      allowPause: true,
      retries: 2,
      updates: Updates.statusAndProgress,
    );
    final transfers = FileDownloader().transfers;
    final transfer = await transfers.getOrStart(
      task,
      matchBy: (existing) =>
          existing.group == group && existing.metaData == identity,
    );
    if (transfer.status == TaskStatus.complete &&
        !await File(await transfer.task.filePath()).exists()) {
      return transfers.start(task);
    }
    return transfer;
  }

  Future<void> cancelActive() async {
    final active = FileDownloader().transfers.active(group: group);
    await Future.wait(active.map((transfer) => transfer.cancel()));
  }
}
