import 'package:dio/dio.dart';
import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/fenlow_session.dart';
import 'customer_security_actions.dart';
import 'security_password_field.dart';

enum SecurityAction { enable, confirm, disable, password }

class CustomerSecurityScreen extends ConsumerStatefulWidget {
  const CustomerSecurityScreen({super.key});

  @override
  ConsumerState<CustomerSecurityScreen> createState() =>
      _CustomerSecurityScreenState();
}

class _CustomerSecurityScreenState
    extends ConsumerState<CustomerSecurityScreen> {
  final form = GlobalKey<FormState>();
  final password = TextEditingController();
  final next = TextEditingController();
  final confirmation = TextEditingController();
  final code = TextEditingController();
  CustomerSecurity? security;
  SecurityAction? action;
  String? secret;
  String? message;
  bool busy = false;
  late final CustomerSecurityActions actions = CustomerSecurityActions(
    ref.read(sessionProvider),
  );

  @override
  void initState() {
    super.initState();
    load();
  }

  Future<void> load() async {
    try {
      final result = await actions.load();
      if (mounted) setState(() => security = result);
    } on DioException {
      if (mounted) setState(() => message = 'Could not load account security.');
    }
  }

  void clear() {
    password.clear();
    next.clear();
    confirmation.clear();
    code.clear();
    secret = null;
  }

  void select(SecurityAction? value) {
    setState(() {
      clear();
      action = value;
      message = null;
    });
  }

  @override
  void dispose() {
    password.dispose();
    next.dispose();
    confirmation.dispose();
    code.dispose();
    super.dispose();
  }

  Future<void> submit() async {
    if (busy || !(form.currentState?.validate() ?? false)) return;
    setState(() {
      busy = true;
      message = null;
    });
    try {
      switch (action) {
        case SecurityAction.enable:
          final uri = await actions.beginAuthenticator(password.text);
          final key = Uri.parse(uri).queryParameters['secret'];
          if (key == null || key.isEmpty) throw const FormatException();
          if (mounted) {
            setState(() {
              clear();
              secret = key;
              action = SecurityAction.confirm;
            });
          }
          return;
        case SecurityAction.confirm:
          await actions.confirmAuthenticator(code.text);
        case SecurityAction.disable:
          await actions.disableAuthenticator(password.text, code.text);
        case SecurityAction.password:
          await actions.changePassword(password.text, next.text, code.text);
        case null:
          return;
      }
      if (mounted) {
        clear();
        try {
          await ref.read(sessionProvider).signOut();
        } on DioException {
          action = null;
        }
        if (context.mounted) context.go('/?signedOut=1');
      }
    } on Exception {
      if (mounted)
        setState(
          () => message =
              'Could not update security. Check your details and try again.',
        );
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final current = security;
    return Scaffold(
      appBar: AppBar(title: const Text('Account security')),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(24),
          child: Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 480),
              child: current == null
                  ? Column(
                      children: [
                        if (message == null) const CircularProgressIndicator(),
                        if (message != null) Text(message!),
                        if (message != null)
                          TextButton(
                            onPressed: load,
                            child: const Text('Retry'),
                          ),
                      ],
                    )
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        if (message != null) Text(message!),
                        Text(
                          'Authenticator app',
                          style: Theme.of(context).textTheme.titleLarge,
                        ),
                        Text(
                          current.authenticatorEnabled
                              ? 'Enabled'
                              : 'Add Google Authenticator or another TOTP app.',
                        ),
                        if (current.passkeyEnabled)
                          const Text(
                            'Use Fenlow web to verify your passkey and manage these settings.',
                          )
                        else if (action == null) ...[
                          FilledButton(
                            onPressed: () => select(
                              current.authenticatorEnabled
                                  ? SecurityAction.disable
                                  : SecurityAction.enable,
                            ),
                            child: Text(
                              current.authenticatorEnabled
                                  ? 'Disable authenticator'
                                  : 'Set up authenticator',
                            ),
                          ),
                          OutlinedButton(
                            onPressed: () => select(SecurityAction.password),
                            child: const Text('Change password'),
                          ),
                        ] else
                          Form(
                            key: form,
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.stretch,
                              children: [
                                if (secret != null) ...[
                                  const Text(
                                    'Enter this setup key in your authenticator app.',
                                  ),
                                  SelectableText(secret!),
                                ],
                                if (action != SecurityAction.confirm)
                                  SecurityPasswordField(
                                    controller: password,
                                    label: 'Current password',
                                  ),
                                if (action == SecurityAction.password) ...[
                                  SecurityPasswordField(
                                    controller: next,
                                    label: 'New password',
                                    isNew: true,
                                  ),
                                  TextFormField(
                                    controller: confirmation,
                                    obscureText: true,
                                    decoration: const InputDecoration(
                                      labelText: 'Confirm password',
                                    ),
                                    validator: (value) => value != next.text
                                        ? 'Passwords do not match'
                                        : null,
                                  ),
                                ],
                                if (action == SecurityAction.confirm ||
                                    action == SecurityAction.disable ||
                                    (action == SecurityAction.password &&
                                        current.authenticatorEnabled))
                                  TextFormField(
                                    controller: code,
                                    keyboardType: TextInputType.number,
                                    autofillHints: const [
                                      AutofillHints.oneTimeCode,
                                    ],
                                    decoration: const InputDecoration(
                                      labelText: 'Authenticator code',
                                    ),
                                    validator: (value) =>
                                        !RegExp(r'^\d{6}$')
                                            .hasMatch(value ?? '')
                                        ? 'Enter a six-digit code'
                                        : null,
                                  ),
                                const SizedBox(height: 16),
                                FilledButton(
                                  onPressed: busy ? null : submit,
                                  child: const Text('Continue'),
                                ),
                                TextButton(
                                  onPressed: busy ? null : () => select(null),
                                  child: const Text('Cancel'),
                                ),
                              ],
                            ),
                          ),
                        const SizedBox(height: 16),
                        Text(
                          'Passkeys',
                          style: Theme.of(context).textTheme.titleLarge,
                        ),
                        Text(
                          current.passkeyEnabled
                              ? 'A passkey is registered.'
                              : 'Manage passkey enrollment in Fenlow web.',
                        ),
                      ],
                    ),
            ),
          ),
        ),
      ),
    );
  }
}
