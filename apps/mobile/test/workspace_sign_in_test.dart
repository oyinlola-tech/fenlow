import 'package:fenlow_mobile/features/workspaces/workspace_sign_in.dart';
import 'package:fenlow_mobile/shared/fenlow_theme.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  testWidgets('sign-in uses the shared theme and toggles password visibility', (
    tester,
  ) async {
    await tester.pumpWidget(
      ProviderScope(
        child: MaterialApp(
          theme: FenlowTheme.build(Brightness.light),
          darkTheme: FenlowTheme.build(Brightness.dark),
          home: Scaffold(body: WorkspaceSignIn(onSignedIn: () async {})),
        ),
      ),
    );
    expect(find.text('Sign in'), findsWidgets);
    expect(find.byTooltip('Show password'), findsOneWidget);
    await tester.tap(find.byTooltip('Show password'));
    await tester.pump();
    expect(find.byTooltip('Hide password'), findsOneWidget);
    final password = tester
        .widgetList<TextField>(find.byType(TextField))
        .elementAt(1);
    expect(password.obscureText, isFalse);
  });
}
