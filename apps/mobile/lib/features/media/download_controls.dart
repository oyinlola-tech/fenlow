import 'package:background_downloader/background_downloader.dart';
import 'package:material_ui/material_ui.dart';

class DownloadControls extends StatelessWidget {
  const DownloadControls({super.key, required this.transfer});

  final Transfer transfer;

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<TaskStatus>(
      valueListenable: transfer.statusNotifier,
      builder: (context, status, _) {
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ValueListenableBuilder<double?>(
              valueListenable: transfer.progressNotifier,
              builder: (context, progress, _) =>
                  LinearProgressIndicator(value: progress),
            ),
            Text(
              status == TaskStatus.paused ? 'Download paused' : 'Downloading',
            ),
            Wrap(
              children: [
                TextButton(
                  onPressed: status == TaskStatus.paused
                      ? () => transfer.resume()
                      : status == TaskStatus.running
                      ? () => transfer.pause()
                      : null,
                  child: Text(status == TaskStatus.paused ? 'Resume' : 'Pause'),
                ),
                TextButton(
                  onPressed: () => transfer.cancel(),
                  child: const Text('Cancel'),
                ),
              ],
            ),
          ],
        );
      },
    );
  }
}
