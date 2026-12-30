import 'package:dio/dio.dart';
import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/fenlow_session.dart';
import '../security/security_password_field.dart';

class NativeUploadLimits extends ConsumerStatefulWidget {
  const NativeUploadLimits({super.key, required this.workspaceId});

  final String workspaceId;

  @override
  ConsumerState<NativeUploadLimits> createState() => _NativeUploadLimitsState();
}

class _NativeUploadLimitsState extends ConsumerState<NativeUploadLimits> {
  final form = GlobalKey<FormState>();
  final files = TextEditingController();
  final bytes = TextEditingController();
  final password = TextEditingController();
  final code = TextEditingController();
  bool busy = true;
  bool passkey = false;
  String? message;

  DefaultApi get api => ref.read(sessionProvider).client.getDefaultApi();

  @override
  void initState() {
    super.initState();
    load();
  }

  Future<void> load() async {
    try {
      final client = api;
      final workspace = widget.workspaceId;
      final security = (await client.getV1AuthSecurity()).data!;
      final limits = (await client.getUploadLimits(id: workspace)).data!;
      if (!mounted) return;
      setState(() {
        passkey = security.passkeyEnabled;
        files.text = limits.monthlyMaxFiles?.toString() ?? '';
        bytes.text = limits.monthlyMaxBytes?.toString() ?? '';
      });
    } on DioException {
      if (mounted) setState(() => message = 'Could not load upload limits.');
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  int? parse(String value) => value.trim().isEmpty ? null : int.tryParse(value);

  Future<void> save() async {
    if (busy || !(form.currentState?.validate() ?? false)) return;
    setState(() {
      busy = true;
      message = null;
    });
    try {
      final client = api;
      final workspace = widget.workspaceId;
      await client.postV1AuthSecurityVerifySensitive(
        postV1AuthSecurityPasskeyBeginRequest:
            PostV1AuthSecurityPasskeyBeginRequest(
              (b) => b
                ..password = password.text
                ..code = code.text,
            ),
      );
      if (!mounted) return;
      await client.setUploadLimits(
        id: workspace,
        getUploadLimits200Response: GetUploadLimits200Response(
          (b) => b
            ..monthlyMaxFiles = parse(files.text)
            ..monthlyMaxBytes = parse(bytes.text),
        ),
      );
      if (mounted) Navigator.of(context).pop();
    } on DioException {
      if (mounted) {
        setState(
          () => message =
              'Could not verify or save. Check your details and try again.',
        );
      }
    } finally {
      if (mounted) {
        password.clear();
        code.clear();
        setState(() => busy = false);
      }
    }
  }

  @override
  void dispose() {
    files.dispose();
    bytes.dispose();
    password.dispose();
    code.dispose();
    super.dispose();
  }

  String? validateLimit(String? value) {
    if (value == null || value.trim().isEmpty) return null;
    final parsed = int.tryParse(value);
    return parsed == null || parsed <= 0
        ? 'Enter a positive whole number'
        : null;
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Monthly upload limits'),
    content: SingleChildScrollView(
      child: busy
          ? const Center(child: CircularProgressIndicator())
          : Form(
              key: form,
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const Text(
                    'Blank means no limit. Canceled reservations also count.',
                  ),
                  if (message != null) Text(message!),
                  if (passkey)
                    const Text(
                      'Use Fenlow web to verify your passkey and change limits.',
                    )
                  else ...[
                    TextFormField(
                      controller: files,
                      keyboardType: TextInputType.number,
                      decoration: const InputDecoration(
                        labelText: 'Maximum files',
                      ),
                      validator: validateLimit,
                    ),
                    TextFormField(
                      controller: bytes,
                      keyboardType: TextInputType.number,
                      decoration: const InputDecoration(
                        labelText: 'Maximum bytes',
                      ),
                      validator: validateLimit,
                    ),
                    SecurityPasswordField(
                      controller: password,
                      label: 'Current password',
                    ),
                    TextFormField(
                      controller: code,
                      keyboardType: TextInputType.number,
                      decoration: const InputDecoration(
                        labelText: 'Authenticator code if enabled',
                      ),
                    ),
                  ],
                ],
              ),
            ),
    ),
    actions: [
      TextButton(
        onPressed: busy ? null : () => Navigator.of(context).pop(),
        child: const Text('Cancel'),
      ),
      if (!passkey && message != 'Could not load upload limits.')
        FilledButton(
          onPressed: busy ? null : save,
          child: const Text('Save limits'),
        ),
      if (message == 'Could not load upload limits.')
        TextButton(
          onPressed: () {
            setState(() {
              busy = true;
              message = null;
            });
            load();
          },
          child: const Text('Retry'),
        ),
    ],
  );
}
