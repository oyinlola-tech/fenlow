import 'package:material_ui/material_ui.dart';

import 'security_password_field.dart';

enum SecurityAction { enable, confirm, disable, password }

class SecurityActionForm extends StatelessWidget {
  const SecurityActionForm({
    super.key,
    required this.formKey,
    required this.action,
    required this.password,
    required this.next,
    required this.confirmation,
    required this.code,
    required this.secret,
    required this.authenticatorEnabled,
    required this.busy,
    required this.onSubmit,
    required this.onCancel,
  });

  final GlobalKey<FormState> formKey;
  final SecurityAction? action;
  final TextEditingController password;
  final TextEditingController next;
  final TextEditingController confirmation;
  final TextEditingController code;
  final String? secret;
  final bool authenticatorEnabled;
  final bool busy;
  final VoidCallback onSubmit;
  final VoidCallback onCancel;

  @override
  Widget build(BuildContext context) => Form(
                            key: formKey,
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
                                        authenticatorEnabled))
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
                                  onPressed: busy ? null : onSubmit,
                                  child: const Text('Continue'),
                                ),
                                TextButton(
                                  onPressed: busy ? null : onCancel,
                                  child: const Text('Cancel'),
                                ),
                              ],
                            ),
                          );
}
