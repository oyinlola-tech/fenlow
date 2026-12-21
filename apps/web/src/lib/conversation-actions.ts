import { sendFrame, type SendState } from "./conversation-socket";

export type PendingMessage = {
  clientId: string;
  body: string;
  replyTo?: string;
  files?: string[];
  state: SendState;
};

type Ref<T> = { current: T };

export function conversationActions({
  socket,
  queue,
  typingSent,
  readVisible,
  updateQueue,
  updateCursor,
  setMutationError,
}: {
  socket: Ref<WebSocket | null>;
  queue: Ref<Map<string, PendingMessage>>;
  typingSent: Ref<boolean>;
  readVisible: Ref<boolean>;
  updateQueue: () => void;
  updateCursor: () => void;
  setMutationError: (value: string) => void;
}) {
  function send(body: string, replyTo?: string, files?: string[]) {
    const clientId = crypto.randomUUID();
    queue.current.set(clientId, { clientId, body, replyTo, files, state: "sending" });
    updateQueue();
    sendFrame(socket.current, { type: "typing.stop" });
    typingSent.current = false;
    sendFrame(socket.current, { type: "message.send", clientId, body, replyTo, files });
  }

  function retry(clientId: string) {
    const item = queue.current.get(clientId);
    if (!item) return;
    queue.current.set(clientId, { ...item, state: "sending" });
    updateQueue();
    sendFrame(socket.current, {
      type: "message.send",
      clientId,
      body: item.body,
      replyTo: item.replyTo,
      files: item.files,
    });
  }

  function react(messageId: string, reaction: string, add: boolean) {
    setMutationError("");
    if (!sendFrame(socket.current, { type: "reaction.set", messageId, reaction, add })) {
      setMutationError("Reconnect before reacting.");
    }
  }

  function mutate(messageId: string, body: string | null) {
    setMutationError("");
    if (
      !sendFrame(socket.current, {
        type: body === null ? "message.delete" : "message.edit",
        messageId,
        body: body ?? "",
      })
    ) {
      setMutationError("Reconnect before updating a message.");
    }
  }

  function setComposerTyping(value: boolean) {
    if (value && !typingSent.current)
      typingSent.current = sendFrame(socket.current, { type: "typing.start" });
    if (!value && typingSent.current) {
      sendFrame(socket.current, { type: "typing.stop" });
      typingSent.current = false;
    }
  }

  function setAtBottom(value: boolean) {
    readVisible.current = value;
    if (value) updateCursor();
  }

  return { send, retry, react, mutate, setComposerTyping, setAtBottom };
}
