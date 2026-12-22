import 'package:dio/dio.dart';
import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/fenlow_session.dart';
import 'media_transfer.dart';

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
  double progress = 0;
  String? message;

  @override
  void initState() {
    super.initState();
    load();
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

  Future<void> transfer([MediaFile? file]) async {
    setState(() {
      transferring = true;
      progress = 0;
      message = null;
    });
    final service = MediaTransfer(ref.read(sessionProvider));
    void update(double value) {
      if (mounted) setState(() => progress = value.clamp(0.0, 1.0).toDouble());
    }

    try {
      if (file == null) {
        if (!await service.upload(widget.workspaceId, update)) return;
      } else {
        await service.download(widget.workspaceId, file, update);
      }
      if (mounted) {
        setState(
          () => message = file == null
              ? 'Upload submitted. Refresh after verification.'
              : 'Download saved in Fenlow documents.',
        );
      }
    } on Exception {
      if (mounted) {
        setState(
          () => message =
              'Transfer interrupted. Select the same file to retry an upload.',
        );
      }
    } finally {
      if (mounted) setState(() => transferring = false);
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
        if (transferring) LinearProgressIndicator(value: progress),
        if (message != null) Text(message!),
        if (widget.canUpload)
          FilledButton(
            onPressed: transferring ? null : () => transfer(),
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
