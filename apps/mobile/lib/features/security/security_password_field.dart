import 'package:material_ui/material_ui.dart';

class SecurityPasswordField extends StatefulWidget {
  const SecurityPasswordField({
    super.key,
    required this.controller,
    required this.label,
    this.isNew = false,
  });

  final TextEditingController controller;
  final String label;
  final bool isNew;

  @override
  State<SecurityPasswordField> createState() => _SecurityPasswordFieldState();
}

class _SecurityPasswordFieldState extends State<SecurityPasswordField> {
  bool visible = false;

  @override
  Widget build(BuildContext context) => TextFormField(
    controller: widget.controller,
    obscureText: !visible,
    onChanged: (_) => setState(() {}),
    autofillHints: [
      widget.isNew ? AutofillHints.newPassword : AutofillHints.password,
    ],
    decoration: InputDecoration(
      labelText: widget.label,
      helperText: widget.isNew
          ? widget.controller.text.length < 12
                ? 'Use at least 12 characters'
                : widget.controller.text.length >= 16
                ? 'Password strength: strong'
                : 'Password strength: acceptable'
          : null,
      suffixIcon: IconButton(
        tooltip: visible ? 'Hide password' : 'Show password',
        onPressed: () => setState(() => visible = !visible),
        icon: Icon(visible ? Icons.visibility_off : Icons.visibility),
      ),
    ),
    validator: (value) => value == null || value.isEmpty
        ? 'Enter a password'
        : widget.isNew && value.length < 12
        ? 'Use at least 12 characters'
        : null,
  );
}
