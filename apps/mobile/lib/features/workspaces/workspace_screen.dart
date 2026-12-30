import 'package:dio/dio.dart';
import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/fenlow_session.dart';
import '../../shared/fenlow_brand.dart';
import 'workspace_sign_in.dart';
import 'native_push_settings.dart';

class WorkspaceScreen extends ConsumerStatefulWidget {
  const WorkspaceScreen({
    super.key,
    required this.themeMode,
    required this.onThemeChanged,
  });
  final ThemeMode themeMode;
  final ValueChanged<ThemeMode> onThemeChanged;

  @override
  ConsumerState<WorkspaceScreen> createState() => _WorkspaceScreenState();
}

class _WorkspaceScreenState extends ConsumerState<WorkspaceScreen> {
  List<Workspace>? workspaces;
  bool loading = true;
  String? error;

  @override
  void initState() {
    super.initState();
    load();
  }

  Future<void> load() async {
    setState(() {
      loading = true;
      error = null;
    });
    try {
      final response = await ref
          .read(sessionProvider)
          .client
          .getDefaultApi()
          .listWorkspaces();
      if (mounted) setState(() => workspaces = response.data!.toList());
    } on DioException catch (exception) {
      if (!mounted) return;
      setState(() {
        workspaces = null;
        if (exception.response?.statusCode != 401) {
          error = 'Unable to connect. Please retry.';
        }
      });
    } finally {
      if (mounted) setState(() => loading = false);
    }
  }

  Future<void> createWorkspace() async {
    final name = TextEditingController();
    final result = await showDialog<String>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Create workspace'),
        content: TextField(
          controller: name,
          decoration: const InputDecoration(labelText: 'Workspace name'),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(context, name.text.trim()),
            child: const Text('Create'),
          ),
        ],
      ),
    );
    name.dispose();
    if (result == null || result.length < 2 || !mounted) return;
    try {
      await ref
          .read(sessionProvider)
          .client
          .getDefaultApi()
          .createWorkspace(
            workspaceRequest: WorkspaceRequest(
              (builder) => builder..name = result,
            ),
          );
      await load();
    } on DioException {
      if (mounted) setState(() => error = 'Could not create workspace.');
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: const FenlowBrand(),
      actions: [
        PopupMenuButton<ThemeMode>(
          tooltip: 'Theme',
          initialValue: widget.themeMode,
          onSelected: widget.onThemeChanged,
          itemBuilder: (context) => ThemeMode.values
              .map((mode) => PopupMenuItem(value: mode, child: Text(mode.name)))
              .toList(),
        ),
        if (workspaces != null)
          IconButton(
            tooltip: 'Account security',
            icon: const Icon(Icons.security),
            onPressed: () => context.push('/account-security'),
          ),
        if (workspaces != null)
          IconButton(
            tooltip: 'Sign out',
            icon: const Icon(Icons.logout),
            onPressed: () async {
              try {
                await ref.read(sessionProvider).signOut();
              } on DioException {
                if (context.mounted) {
                  ScaffoldMessenger.of(context).showSnackBar(
                    const SnackBar(
                      content: Text('Server sign out could not be confirmed.'),
                    ),
                  );
                }
              }
              if (mounted) await load();
            },
          ),
      ],
    ),
    body: loading
        ? const Center(child: CircularProgressIndicator())
        : workspaces == null
        ? WorkspaceSignIn(onSignedIn: load, error: error)
        : ListView(
            padding: const EdgeInsets.all(24),
            children: [
              Text(
                'Your workspaces',
                style: Theme.of(context).textTheme.headlineMedium,
              ),
              const SizedBox(height: 16),
              if (error != null) Text(error!),
              if (workspaces!.isEmpty)
                const Text('Create a workspace to get started.'),
              if (ref.read(sessionProvider).nativePush.available)
                NativePushSettings(push: ref.read(sessionProvider).nativePush),
              for (final workspace in workspaces!)
                Card(
                  child: ListTile(
                    title: Text(workspace.name),
                    subtitle: Text(workspace.role),
                    trailing: PopupMenuButton<String>(
                      onSelected: (section) => context.push(
                        '/workspaces/${workspace.id}/$section?role=${workspace.role}',
                      ),
                      itemBuilder: (context) => [
                        const PopupMenuItem(
                          value: 'media',
                          child: Text('Media library'),
                        ),
                        const PopupMenuItem(
                          value: 'messages',
                          child: Text('Messages'),
                        ),
                        if (workspace.role == 'owner')
                          const PopupMenuItem(
                            value: 'billing',
                            child: Text('Billing and storage'),
                          ),
                      ],
                    ),
                    onTap: () => context.push(
                      '/workspaces/${workspace.id}/media?role=${workspace.role}',
                    ),
                  ),
                ),
              const SizedBox(height: 16),
              FilledButton(
                onPressed: createWorkspace,
                child: const Text('Create workspace'),
              ),
            ],
          ),
  );
}
