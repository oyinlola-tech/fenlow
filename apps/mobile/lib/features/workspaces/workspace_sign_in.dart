import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter/services.dart';
import 'package:go_router/go_router.dart';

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
  bool passwordVisible = false;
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
      if (mounted) {
        setState(
          () => message = error.error is PlatformException
              ? 'Device verification is unavailable. Check your device and try again.'
              : error.response?.statusCode == 403
              ? 'Sign in on the Fenlow website to complete verification, or try again later.'
              : 'Request failed. Check your details and try again.',
        );
      }
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, _) => SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 480),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                'Sign in',
                style: Theme.of(context).textTheme.headlineMedium,
              ),
              const SizedBox(height: 16),
              if (widget.error != null) Text(widget.error!),
              TextField(
                controller: email,
                keyboardType: TextInputType.emailAddress,
                autofillHints: const [AutofillHints.email],
                decoration: const InputDecoration(labelText: 'Email'),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: password,
                obscureText: !passwordVisible,
                autofillHints: const [AutofillHints.password],
                decoration: InputDecoration(
                  labelText: 'Password',
                  suffixIcon: IconButton(
                    tooltip: passwordVisible
                        ? 'Hide password'
                        : 'Show password',
                    onPressed: () =>
                        setState(() => passwordVisible = !passwordVisible),
                    icon: Icon(
                      passwordVisible ? Icons.visibility_off : Icons.visibility,
                    ),
                  ),
                ),
              ),
              const SizedBox(height: 16),
              TextField(
                controller: code,
                keyboardType: TextInputType.number,
                autofillHints: const [AutofillHints.oneTimeCode],
                decoration: const InputDecoration(
                  labelText: 'Authenticator code (if enabled)',
                ),
              ),
              const SizedBox(height: 16),
              if (message != null)
                Padding(
                  padding: const EdgeInsets.only(bottom: 16),
                  child: Text(
                    message!,
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.error,
                    ),
                  ),
                ),
              FilledButton(
                onPressed: busy ? null : submit,
                child: Text(busy ? 'Signing in…' : 'Sign in'),
              ),
              const SizedBox(height: 16),
              TextButton(
                onPressed: busy ? null : () => context.go('/forgot-password'),
                child: const Text('Forgot password?'),
              ),
              TextButton(
                onPressed: busy ? null : () => context.go('/register'),
                child: const Text('Create an account'),
              ),
            ],
          ),
        ),
      ),
    ),
  );
}
