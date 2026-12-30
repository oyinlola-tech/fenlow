import 'package:material_ui/material_ui.dart';

import '../../core/native_push.dart';

class NativePushSettings extends StatefulWidget {
  const NativePushSettings({super.key, required this.push});

  final NativePush push;

  @override
  State<NativePushSettings> createState() => _NativePushSettingsState();
}

class _NativePushSettingsState extends State<NativePushSettings> {
  bool? enabled;
  bool busy = false;

  @override
  void initState() {
    super.initState();
    load();
  }

  Future<void> load() async {
    final value = await widget.push.enabled();
    if (mounted) setState(() => enabled = value);
  }

  Future<void> toggle() async {
    setState(() => busy = true);
    try {
      if (enabled == true) {
        await widget.push.disable();
      } else {
        await widget.push.enable();
      }
      if (mounted) setState(() => enabled = !enabled!);
    } on Object {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text(
              'Could not update notifications. Check permissions and try again.',
            ),
          ),
        );
      }
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => ListTile(
    title: const Text('Push notifications'),
    subtitle: const Text('Get notified about workspace messages.'),
    trailing: TextButton(
      onPressed: enabled == null || busy ? null : toggle,
      child: Text(enabled == true ? 'Disable' : 'Enable'),
    ),
  );
}
