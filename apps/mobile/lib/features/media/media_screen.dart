import 'package:background_downloader/background_downloader.dart';
import 'package:dio/dio.dart';
import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/fenlow_session.dart';
import 'download_controls.dart';
import 'gallery_picker.dart';
import 'media_transfer.dart';
import 'media_selection.dart';
import 'download_share.dart';

class MediaScreen extends ConsumerStatefulWidget {
  const MediaScreen({
    super.key,
    required this.workspaceId,
    required this.canUpload,
  });
  final String workspaceId;
  final bool canUpload;

  @override
  ConsumerState<MediaScreen> createState() => _MediaScreenState();
}

class _MediaScreenState extends ConsumerState<MediaScreen> {
  List<MediaFile> files = [];
  bool loading = true;
  bool transferring = false;
  bool pauseRequested = false;
  bool uploading = false;
  double progress = 0;
  Transfer? activeDownload;
  String? downloadedPath;
  String? message;

  @override
  void initState() {
    super.initState();
    load();
    if (widget.canUpload) {
      WidgetsBinding.instance.addPostFrameCallback((_) => recoverSelection());
    }
  }

  Future<void> recoverSelection() async {
    try {
      final selection = await GalleryPicker().recover(widget.workspaceId);
      if (!mounted || selection == null) return;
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
      if (mounted && confirmed == true) await transfer(null, selection);
    } on Exception {
      if (mounted) {
        setState(() => message = 'Could not recover the selected media.');
      }
    }
  }

  Future<void> chooseUpload() async {
    final source = await showModalBottomSheet<String>(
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
    if (!mounted || source == null) return;
    try {
      if (source == 'files') {
        await transfer();
      } else {
        final selection = await GalleryPicker().pick(
          widget.workspaceId,
          video: source == 'video',
        );
        if (mounted && selection != null) await transfer(null, selection);
      }
    } on Exception {
      if (mounted) {
        setState(() => message = 'Could not open the media library.');
      }
    }
  }

  Future<void> load() async {
    setState(() {
      loading = true;
      message = null;
    });
    try {
      final response = await ref
          .read(sessionProvider)
          .client
          .getDefaultApi()
          .listMedia(id: widget.workspaceId);
      if (mounted) setState(() => files = response.data!.toList());
    } on DioException {
      if (mounted) setState(() => message = 'Could not load media.');
    } finally {
      if (mounted) setState(() => loading = false);
    }
  }

  Future<void> transfer([MediaFile? file, MediaSelection? selection]) async {
    setState(() {
      transferring = true;
      uploading = file == null;
      pauseRequested = false;
      progress = 0;
      message = null;
      downloadedPath = null;
    });
    final service = MediaTransfer(ref.read(sessionProvider));
    void update(double value) {
      if (mounted) setState(() => progress = value.clamp(0.0, 1.0).toDouble());
    }

    try {
      if (file == null) {
        final completed = await service.upload(
          widget.workspaceId,
          update,
          selection,
          () => pauseRequested,
        );
        if (!completed) {
          return;
        }
      } else {
        final download = await service.download(widget.workspaceId, file);
        if (mounted) setState(() => activeDownload = download);
        final result = await download.result;
        if (result.status != TaskStatus.complete) {
          throw const FormatException('Download interrupted');
        }
        final saved = await download.file;
        if (mounted) setState(() => downloadedPath = saved.path);
      }
      if (mounted) {
        setState(
          () => message = file == null
              ? 'Upload submitted. Refresh after verification.'
              : 'Download saved in Fenlow documents.',
        );
      }
    } on UploadPaused {
      if (mounted) {
        setState(
          () => message = 'Upload paused. Select the same file to resume.',
        );
      }
    } on Exception {
      if (mounted) {
        setState(
          () => message = file == null
              ? 'Upload interrupted. Select the same file to retry.'
              : 'Download interrupted. Select download to retry.',
        );
      }
    } finally {
      if (mounted) {
        setState(() {
          transferring = false;
          uploading = false;
          activeDownload = null;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: const Text('Media library'),
      actions: [
        IconButton(
          onPressed: loading ? null : load,
          icon: const Icon(Icons.refresh),
          tooltip: 'Refresh',
        ),
      ],
    ),
    body: ListView(
      padding: const EdgeInsets.all(16),
      children: [
        if (loading) const LinearProgressIndicator(),
        if (transferring && activeDownload == null)
          LinearProgressIndicator(value: progress),
        if (activeDownload != null) DownloadControls(transfer: activeDownload!),
        if (uploading)
          TextButton(
            onPressed: pauseRequested
                ? null
                : () => setState(() => pauseRequested = true),
            child: Text(
              pauseRequested ? 'Pausing after current part' : 'Pause upload',
            ),
          ),
        if (message != null) Text(message!),
        if (downloadedPath != null) DownloadShare(path: downloadedPath!),
        if (widget.canUpload)
          FilledButton(
            onPressed: transferring ? null : chooseUpload,
            child: const Text('Upload or resume'),
          ),
        if (files.isEmpty && !loading) const Text('No verified files yet.'),
        for (final file in files)
          Card(
            child: ListTile(
              title: Text(file.filename),
              subtitle: Text('${file.contentType} · ${file.sizeBytes} bytes'),
              trailing: IconButton(
                onPressed: transferring ? null : () => transfer(file),
                icon: const Icon(Icons.download),
                tooltip: 'Download',
              ),
            ),
          ),
      ],
    ),
  );
}
