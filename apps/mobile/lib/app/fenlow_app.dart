import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../core/fenlow_session.dart';
import '../features/workspaces/workspace_screen.dart';
import '../features/workspaces/native_registration_screen.dart';
import '../features/workspaces/native_password_recovery.dart';
import '../features/messages/workspace_messages.dart';
import '../features/media/media_screen.dart';
import '../features/billing/workspace_billing_screen.dart';
import '../features/security/customer_security_screen.dart';
import '../shared/fenlow_theme.dart';

class FenlowApp extends ConsumerStatefulWidget {
  const FenlowApp({super.key});

  @override
  ConsumerState<FenlowApp> createState() => _FenlowAppState();
}

class _FenlowAppState extends ConsumerState<FenlowApp> {
  ThemeMode themeMode = ThemeMode.system;
  late final GoRouter router = GoRouter(
    routes: [
      GoRoute(
        path: '/',
        builder: (context, state) => WorkspaceScreen(
          key: ValueKey(state.uri.toString()),
          themeMode: themeMode,
          onThemeChanged: changeTheme,
        ),
      ),
      GoRoute(
        path: '/account-security',
        builder: (context, state) => const CustomerSecurityScreen(),
      ),
      GoRoute(
        path: '/register',
        builder: (context, state) => const NativeRegistrationScreen(),
      ),
      GoRoute(
        path: '/forgot-password',
        builder: (context, state) => const NativePasswordRecovery(),
      ),
      GoRoute(
        path: '/workspaces/:id/media',
        builder: (context, state) => MediaScreen(
          workspaceId: state.pathParameters['id']!,
          canUpload: state.uri.queryParameters['role'] != 'viewer',
        ),
      ),
      GoRoute(
        path: '/workspaces/:id/billing',
        builder: (context, state) =>
            WorkspaceBillingScreen(workspaceId: state.pathParameters['id']!),
      ),
      GoRoute(
        path: '/workspaces/:id/messages',
        builder: (context, state) =>
            WorkspaceMessages(workspaceId: state.pathParameters['id']!),
      ),
    ],
  );
  late final Future<void> restored = restoreApp();

  Future<void> restoreApp() async {
    final session = ref.read(sessionProvider);
    await session.restore();
    final saved = await session.readTheme();
    themeMode = ThemeMode.values.firstWhere(
      (mode) => mode.name == saved,
      orElse: () => ThemeMode.system,
    );
  }

  void changeTheme(ThemeMode mode) {
    setState(() => themeMode = mode);
    unawaited(ref.read(sessionProvider).saveTheme(mode.name));
  }

  @override
  void dispose() {
    router.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<void>(
    future: restored,
    builder: (context, snapshot) {
      if (snapshot.connectionState != ConnectionState.done) {
        return const MaterialApp(
          home: Scaffold(body: Center(child: CircularProgressIndicator())),
        );
      }
      return MaterialApp.router(
        title: 'Fenlow',
        theme: FenlowTheme.build(Brightness.light),
        darkTheme: FenlowTheme.build(Brightness.dark),
        themeMode: themeMode,
        routerConfig: router,
      );
    },
  );
}
