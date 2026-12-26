import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/fenlow_session.dart';
import '../../core/native_registration.dart';
import '../../shared/fenlow_brand.dart';

class NativeRegistrationScreen extends ConsumerStatefulWidget {
  const NativeRegistrationScreen({super.key});

  @override
  ConsumerState<NativeRegistrationScreen> createState() =>
      _NativeRegistrationScreenState();
}

class _NativeRegistrationScreenState
    extends ConsumerState<NativeRegistrationScreen> {
  final form = GlobalKey<FormState>();
  final name = TextEditingController();
  final email = TextEditingController();
  final password = TextEditingController();
  final confirmation = TextEditingController();
  final code = TextEditingController();
  bool verifying = false;
  bool busy = false;
  bool visible = false;
  String? message;

  String get passwordStrength {
    final value = password.text;
    if (value.length < 12) return 'Use at least 12 characters';
    final variety = [
      RegExp(r'[a-z]'),
      RegExp(r'[A-Z]'),
      RegExp(r'[0-9]'),
      RegExp(r'[^a-zA-Z0-9]'),
    ].where((pattern) => pattern.hasMatch(value)).length;
    return value.length >= 16 || variety >= 3
        ? 'Password strength: strong'
        : 'Password strength: acceptable';
  }

  @override
  void dispose() {
    name.dispose();
    email.dispose();
    password.dispose();
    confirmation.dispose();
    code.dispose();
    super.dispose();
  }

  Future<void> submit({bool resend = false}) async {
    if (busy || (!resend && !(form.currentState?.validate() ?? false))) return;
    setState(() {
      busy = true;
      message = null;
    });
    try {
      final session = ref.read(sessionProvider);
      if (resend) {
        await session.resendAccountVerification(email.text.trim());
        if (mounted) {
          setState(
            () => message = 'If needed, a new code was requested. Check your inbox and spam folder.',
          );
        }
      } else if (verifying) {
        await session.verifyAccountEmail(email.text.trim(), code.text.trim());
        if (mounted) context.go('/');
      } else {
        await session.registerAccount(
          name.text.trim(),
          email.text.trim(),
          password.text,
        );
        password.clear();
        confirmation.clear();
        if (mounted) {
          setState(() {
            verifying = true;
            message = 'Check your inbox and spam or junk folder for your verification code.';
          });
        }
      }
    } on DioException catch (error) {
      if (mounted) {
        setState(
          () => message = error.response?.statusCode == 429
              ? 'Too many attempts. Please try again later.'
              : 'Could not complete the request. Check your details and device verification.',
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
                    verifying
                        ? 'Verify your email'
                        : 'Create your Fenlow account',
                    style: Theme.of(context).textTheme.headlineMedium,
                  ),
                  const SizedBox(height: 16),
                  if (!verifying) ...[
                    TextFormField(
                      controller: name,
                      decoration: const InputDecoration(labelText: 'Name'),
                      validator: (value) => (value ?? '').trim().length < 2
                          ? 'Enter your name'
                          : null,
                    ),
                    const SizedBox(height: 16),
                    TextFormField(
                      controller: email,
                      keyboardType: TextInputType.emailAddress,
                      autofillHints: const [AutofillHints.email],
                      decoration: const InputDecoration(labelText: 'Email'),
                      validator: (value) => !(value ?? '').contains('@')
                          ? 'Enter an email address'
                          : null,
                    ),
                    const SizedBox(height: 16),
                    TextFormField(
                      controller: password,
                      obscureText: !visible,
                      autofillHints: const [AutofillHints.newPassword],
                      onChanged: (_) => setState(() {}),
                      decoration: InputDecoration(
                        labelText: 'Password',
                        helperText: passwordStrength,
                        suffixIcon: IconButton(
                          tooltip: visible ? 'Hide password' : 'Show password',
                          onPressed: () => setState(() => visible = !visible),
                          icon: Icon(
                            visible ? Icons.visibility_off : Icons.visibility,
                          ),
                        ),
                      ),
                      validator: (value) => (value ?? '').length < 12
                          ? 'Use at least 12 characters'
                          : null,
                    ),
                    const SizedBox(height: 16),
                    TextFormField(
                      controller: confirmation,
                      obscureText: !visible,
                      decoration: const InputDecoration(
                        labelText: 'Confirm password',
                      ),
                      validator: (value) => value != password.text
                          ? 'Passwords do not match'
                          : null,
                    ),
                  ] else
                    TextFormField(
                      controller: code,
                      keyboardType: TextInputType.number,
                      autofillHints: const [AutofillHints.oneTimeCode],
                      maxLength: 6,
                      decoration: const InputDecoration(
                        labelText: 'Verification code',
                      ),
                      validator: (value) =>
                          !RegExp(r'^\d{6}$').hasMatch(value ?? '')
                          ? 'Enter the six-digit code'
                          : null,
                    ),
                  const SizedBox(height: 16),
                  if (message != null) ...[
                    Text(message!),
                    const SizedBox(height: 16),
                  ],
                  FilledButton(
                    onPressed: busy ? null : () => submit(),
                    child: Text(
                      busy
                          ? 'Please wait…'
                          : verifying
                          ? 'Verify email'
                          : 'Create account',
                    ),
                  ),
                  if (verifying)
                    TextButton(
                      onPressed: busy ? null : () => submit(resend: true),
                      child: const Text('Request a new code'),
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
