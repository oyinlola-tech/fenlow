import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/fenlow_session.dart';

class WorkspaceSignIn extends ConsumerStatefulWidget {
  const WorkspaceSignIn({super.key, required this.onSignedIn, this.error});
  final Future<void> Function() onSignedIn;
  final String? error;

  @override
  ConsumerState<WorkspaceSignIn> createState() => _WorkspaceSignInState();
}

class _WorkspaceSignInState extends ConsumerState<WorkspaceSignIn> {
  final email = TextEditingController();
  final password = TextEditingController();
  final code = TextEditingController();
  bool busy = false;
  String? message;

  @override
  void dispose() {
    email.dispose();
    password.dispose();
    code.dispose();
    super.dispose();
  }

  Future<void> submit() async {
    setState(() {
      busy = true;
      message = null;
    });
    try {
      final session = ref.read(sessionProvider);
      await session.signIn(
        email.text.trim(),
        password.text,
        code.text.trim().isEmpty ? null : code.text.trim(),
      );
      await widget.onSignedIn();
    } on DioException catch (error) {
      if (mounted)
        setState(
          () => message = error.response?.statusCode == 403
              ? 'Sign in on the Fenlow website to complete verification, or try again later.'
              : 'Request failed. Check your details and try again.',
        );
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => ListView(
    padding: const EdgeInsets.all(24),
    children: [
      Text('Sign in', style: Theme.of(context).textTheme.headlineMedium),
      if (widget.error != null) Text(widget.error!),
      TextField(
        controller: email,
        keyboardType: TextInputType.emailAddress,
        decoration: const InputDecoration(labelText: 'Email'),
      ),
      TextField(
        controller: password,
        obscureText: true,
        decoration: const InputDecoration(labelText: 'Password'),
      ),
      TextField(
        controller: code,
        keyboardType: TextInputType.number,
        decoration: const InputDecoration(
          labelText: 'Authenticator code (if enabled)',
        ),
      ),
      const SizedBox(height: 16),
      if (message != null) Text(message!),
      FilledButton(
        onPressed: busy ? null : submit,
        child: const Text('Sign in'),
      ),
      const Text(
        'Create an account on the Fenlow website to complete signup verification.',
      ),
    ],
  );
}
