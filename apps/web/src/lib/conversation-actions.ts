import { sendFrame, type SendState } from "./conversation-socket";

export type PendingMessage = {
  clientId: string;
  body: string;
  replyTo?: string;
  files?: string[];
  state: SendState;
};

export function conversationActions({
  getSocket,
  getQueue,
  getTyping,
  setTyping,
  setVisible,
  updateQueue,
  updateCursor,
  setMutationError,
}: {
  getSocket: () => WebSocket | null;
  getQueue: () => Map<string, PendingMessage>;
  getTyping: () => boolean;
  setTyping: (value: boolean) => void;
  setVisible: (value: boolean) => void;
  updateQueue: () => void;
  updateCursor: () => void;
  setMutationError: (value: string) => void;
}) {
  function send(body: string, replyTo?: string, files?: string[]) {
    const clientId = crypto.randomUUID();
    getQueue().set(clientId, { clientId, body, replyTo, files, state: "sending" });
    updateQueue();
    sendFrame(getSocket(), { type: "typing.stop" });
    setTyping(false);
    sendFrame(getSocket(), { type: "message.send", clientId, body, replyTo, files });
  }

  function retry(clientId: string) {
    const item = getQueue().get(clientId);
    if (!item) return;
    getQueue().set(clientId, { ...item, state: "sending" });
    updateQueue();
    sendFrame(getSocket(), {
      type: "message.send",
      clientId,
      body: item.body,
      replyTo: item.replyTo,
      files: item.files,
    });
  }

  function react(messageId: string, reaction: string, add: boolean) {
    setMutationError("");
    if (!sendFrame(getSocket(), { type: "reaction.set", messageId, reaction, add })) {
      setMutationError("Reconnect before reacting.");
    }
  }

  function mutate(messageId: string, body: string | null) {
    setMutationError("");
    if (
      !sendFrame(getSocket(), {
        type: body === null ? "message.delete" : "message.edit",
        messageId,
        body: body ?? "",
      })
    ) {
      setMutationError("Reconnect before updating a message.");
    }
  }

  function setComposerTyping(value: boolean) {
    if (value && !getTyping())
      setTyping(sendFrame(getSocket(), { type: "typing.start" }));
    if (!value && getTyping()) {
      sendFrame(getSocket(), { type: "typing.stop" });
      setTyping(false);
    }
  }

  function setAtBottom(value: boolean) {
    setVisible(value);
    if (value) updateCursor();
  }

  return { send, retry, react, mutate, setComposerTyping, setAtBottom };
}
