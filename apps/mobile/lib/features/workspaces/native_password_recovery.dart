import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/fenlow_session.dart';
import '../../core/native_registration.dart';
import '../../shared/fenlow_brand.dart';

class NativePasswordRecovery extends ConsumerStatefulWidget {
  const NativePasswordRecovery({super.key});

  @override
  ConsumerState<NativePasswordRecovery> createState() =>
      _NativePasswordRecoveryState();
}

class _NativePasswordRecoveryState
    extends ConsumerState<NativePasswordRecovery> {
  final form = GlobalKey<FormState>();
  final email = TextEditingController();
  bool busy = false;
  String? message;

  @override
  void dispose() {
    email.dispose();
    super.dispose();
  }

  Future<void> submit() async {
    if (busy || !(form.currentState?.validate() ?? false)) return;
    setState(() {
      busy = true;
      message = null;
    });
    try {
      await ref.read(sessionProvider).requestAccountRecovery(email.text.trim());
      if (mounted) {
        setState(
          () => message = 'If an account exists, a reset link was requested. Check your inbox and spam or junk folder.',
        );
      }
    } on DioException catch (error) {
      if (mounted) {
        setState(
          () => message = error.response?.statusCode == 429
              ? 'Too many requests. Please try again later.'
              : 'Could not request a reset link. Check your connection and device verification.',
        );
      }
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: const FenlowBrand()),
    body: SafeArea(
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(24),
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 480),
            child: Form(
              key: form,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text(
                    'Reset your password',
                    style: Theme.of(context).textTheme.headlineMedium,
                  ),
                  const SizedBox(height: 16),
                  TextFormField(
                    controller: email,
                    keyboardType: TextInputType.emailAddress,
                    autofillHints: const [AutofillHints.email],
                    decoration: const InputDecoration(
                      labelText: 'Email address',
                    ),
                    validator: (value) => !(value ?? '').contains('@')
                        ? 'Enter an email address'
                        : null,
                  ),
                  const SizedBox(height: 16),
                  if (message != null) ...[
                    Text(message!),
                    const SizedBox(height: 16),
                  ],
                  FilledButton(
                    onPressed: busy ? null : submit,
                    child: Text(busy ? 'Please wait…' : 'Send reset link'),
                  ),
                  TextButton(
                    onPressed: busy ? null : () => context.go('/'),
                    child: const Text('Back to sign in'),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    ),
  );
}
