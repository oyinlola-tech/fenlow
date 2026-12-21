import 'package:dio/dio.dart';
import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/fenlow_session.dart';
import 'conversation_screen.dart';

class WorkspaceMessages extends ConsumerStatefulWidget {
  const WorkspaceMessages({super.key, required this.workspaceId});
  final String workspaceId;

  @override
  ConsumerState<WorkspaceMessages> createState() => _WorkspaceMessagesState();
}

class _WorkspaceMessagesState extends ConsumerState<WorkspaceMessages> {
  List<ConversationSummary> conversations = [];
  List<Member> members = [];
  bool loading = true;
  String? error;
  String search = '';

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
      final result = await ref
          .read(sessionProvider)
          .client
          .getDefaultApi()
          .listConversations(id: widget.workspaceId);
      if (mounted) setState(() => conversations = result.data!.toList());
    } on DioException {
      if (mounted) setState(() => error = 'Could not load conversations.');
    } finally {
      if (mounted) setState(() => loading = false);
    }
  }

  Future<void> create() async {
    try {
      final result = await ref
          .read(sessionProvider)
          .client
          .getDefaultApi()
          .listMembers(id: widget.workspaceId);
      if (!mounted) return;
      setState(() => members = result.data!.toList());
      final selected = await showDialog<String>(
        context: context,
        builder: (context) => SimpleDialog(
          title: const Text('New direct conversation'),
          children: [
            for (final member in members)
              SimpleDialogOption(
                onPressed: () => Navigator.pop(context, member.id),
                child: Text(member.name),
              ),
            TextButton(
              onPressed: () => Navigator.pop(context),
              child: const Text('Cancel'),
            ),
          ],
        ),
      );
      if (selected == null || !mounted) return;
      await ref
          .read(sessionProvider)
          .client
          .getDefaultApi()
          .createConversation(
            id: widget.workspaceId,
            createConversationRequest: standardSerializers.deserializeWith(
              CreateConversationRequest.serializer,
              {
                'kind': 'direct',
                'name': '',
                'participants': [selected],
              },
            )!,
          );
      if (mounted) await load();
    } on DioException {
      if (mounted) setState(() => error = 'Could not create conversation.');
    }
  }

  @override
  Widget build(BuildContext context) {
    final visible = conversations.where(
      (item) => item.name.toLowerCase().contains(search.toLowerCase()),
    );
    return Scaffold(
      appBar: AppBar(
        title: const Text('Messages'),
        actions: [
          IconButton(
            onPressed: create,
            icon: const Icon(Icons.edit),
            tooltip: 'New conversation',
          ),
        ],
      ),
      body: Column(
        children: [
          Padding(
            padding: const EdgeInsets.all(16),
            child: TextField(
              decoration: const InputDecoration(
                labelText: 'Search conversations',
              ),
              onChanged: (value) => setState(() => search = value),
            ),
          ),
          if (loading) const LinearProgressIndicator(),
          if (error != null) TextButton(onPressed: load, child: Text(error!)),
          if (!loading && visible.isEmpty) const Text('No conversations yet.'),
          Expanded(
            child: RefreshIndicator(
              onRefresh: load,
              child: ListView(
                children: [
                  for (final item in visible)
                    ListTile(
                      leading: const CircleAvatar(child: Icon(Icons.forum)),
                      title: Text(item.name),
                      subtitle: Text(item.kind.toString()),
                      trailing: item.unread > 0 ? Text('${item.unread}') : null,
                      onTap: () async {
                        await Navigator.of(context).push(
                          MaterialPageRoute<void>(
                            builder: (_) => ConversationScreen(
                              workspace: widget.workspaceId,
                              conversation: item,
                            ),
                          ),
                        );
                        if (mounted) await load();
                      },
                    ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}
