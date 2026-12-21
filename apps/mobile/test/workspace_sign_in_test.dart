import 'package:fenlow_mobile/features/workspaces/workspace_sign_in.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  testWidgets('sign-in form switches to registration', (tester) async {
    await tester.pumpWidget(
      ProviderScope(
        child: MaterialApp(
          home: Scaffold(
            body: WorkspaceSignIn(onSignedIn: () async {}),
          ),
        ),
      ),
    );
    expect(find.text('Sign in'), findsWidgets);
    await tester.tap(find.text('Create an account'));
    await tester.pumpAndSettle();
    expect(find.text('Create an account'), findsOneWidget);
    expect(find.text('Name'), findsOneWidget);
  });
}
