import 'dart:async';

import 'package:fenlow_api_client/fenlow_api_client.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/fenlow_session.dart';
import 'conversation_connection.dart';

class ConversationScreen extends ConsumerStatefulWidget {
  const ConversationScreen({
    super.key,
    required this.workspace,
    required this.conversation,
  });
  final String workspace;
  final ConversationSummary conversation;

  @override
  ConsumerState<ConversationScreen> createState() => _ConversationScreenState();
}

class _ConversationScreenState extends ConsumerState<ConversationScreen> {
  final input = TextEditingController();
  ConversationConnection? connection;
  AppLifecycleListener? lifecycle;
  String? error;

  @override
  void initState() {
    super.initState();
    lifecycle = AppLifecycleListener(
      onStateChange: (state) {
        connection?.setVisible(state == AppLifecycleState.resumed);
      },
    );
    open();
  }

  Future<void> open() async {
    final session = ref.read(sessionProvider);
    final token = await session.sessionToken();
    if (!mounted) return;
    if (token == null) {
      setState(() => error = 'Sign in again to open this conversation.');
      return;
    }
    final chat = ConversationConnection(
      session,
      widget.workspace,
      widget.conversation.id,
      token,
    );
    chat.addListener(refresh);
    setState(() => connection = chat);
    await chat.connect();
  }

  void refresh() {
    if (mounted) setState(() {});
  }

  Future<void> send() async {
    final body = input.text.trim();
    if (body.isEmpty || connection == null) return;
    final saved = await connection!.send(body);
    if (!mounted) return;
    if (saved) {
      if (input.text.trim() == body) input.clear();
    } else {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Could not save this message. Please retry.'),
        ),
      );
    }
  }

  @override
  void dispose() {
    lifecycle?.dispose();
    connection?.removeListener(refresh);
    connection?.dispose();
    input.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final chat = connection;
    final messages = chat?.messages.values.toList() ?? <WorkspaceMessage>[];
    messages.sort((a, b) => b.sequence.compareTo(a.sequence));
    final pending =
        chat?.pending.values.toList().reversed.toList() ?? <QueuedMessage>[];
    return Scaffold(
      appBar: AppBar(title: Text(widget.conversation.name)),
      body: Column(
        children: [
          if (error != null) Text(error!),
          if (chat != null)
            Padding(
              padding: const EdgeInsets.all(8),
              child: Text('${chat.state.name} · Server-encrypted'),
            ),
          if (chat == null && error == null) const LinearProgressIndicator(),
          Expanded(
            child: ListView.builder(
              reverse: true,
              padding: const EdgeInsets.all(12),
              itemCount: messages.length + pending.length,
              itemBuilder: (context, index) {
                if (index < pending.length) {
                  final item = pending[index];
                  return Card(
                    child: ListTile(
                      title: Text(item.body),
                      subtitle: Text(item.state.name),
                      trailing: item.state == ChatSendState.failed
                          ? TextButton(
                              onPressed: () => chat?.retry(item.id),
                              child: const Text('Retry'),
                            )
                          : null,
                    ),
                  );
                }
                final message = messages[index - pending.length];
                final own = message.senderId == chat?.ownId;
                return Align(
                  alignment: own ? Alignment.centerRight : Alignment.centerLeft,
                  child: Card(
                    child: Padding(
                      padding: const EdgeInsets.all(12),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            own ? 'You' : message.senderId,
                            style: Theme.of(context).textTheme.labelSmall,
                          ),
                          Text(message.body),
                          Text(
                            message.createdAt.toLocal().toString(),
                            style: Theme.of(context).textTheme.labelSmall,
                          ),
                        ],
                      ),
                    ),
                  ),
                );
              },
            ),
          ),
          if (chat?.typing == true) const Text('Someone is typing…'),
          SafeArea(
            child: Padding(
              padding: const EdgeInsets.all(12),
              child: Row(
                children: [
                  Expanded(
                    child: TextField(
                      controller: input,
                      maxLength: 4000,
                      decoration: const InputDecoration(
                        labelText: 'Message',
                        counterText: '',
                      ),
                      onChanged: (value) =>
                          chat?.setTyping(value.trim().isNotEmpty),
                    ),
                  ),
                  IconButton(
                    onPressed: chat == null ? null : send,
                    icon: const Icon(Icons.send),
                    tooltip: 'Send',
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
