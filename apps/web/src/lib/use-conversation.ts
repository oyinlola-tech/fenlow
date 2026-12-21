"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { conversationHistory } from "./conversation-history.query";
import {
  conversationSocketURL,
  decodeMessage,
  sendFrame,
  type ChatFrame,
  type ChatMessage,
  type ConnectionState,
  type SendState,
} from "./conversation-socket";

export type PendingMessage = {
  clientId: string;
  body: string;
  replyTo?: string;
  files?: string[];
  state: SendState;
};

export function useConversation(workspace: string, conversation: string) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [pending, setPending] = useState<PendingMessage[]>([]);
  const [connection, setConnection] = useState<ConnectionState>("connecting");
  const [typing, setTyping] = useState(false);
  const [mutationError, setMutationError] = useState("");
  const [receipts, setReceipts] = useState<Record<string, number>>({});
  const [delivered, setDelivered] = useState<Record<string, number>>({});
  const socket = useRef<WebSocket | null>(null);
  const entries = useRef(new Map<number, ChatMessage>());
  const queue = useRef(new Map<string, PendingMessage>());
  const cursor = useRef(0);
  const [ownId, setOwnId] = useState("");
  const identity = useRef("");
  const typingTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const typingSent = useRef(false);
  const readVisible = useRef(true);

  const updateQueue = useCallback(() => setPending([...queue.current.values()]), []);
  const merge = useCallback((rows: ChatMessage[]) => {
    for (const row of rows) {
      if (row.sequence > 0) entries.current.set(row.sequence, row);
    }
    while (entries.current.has(cursor.current + 1)) cursor.current++;
    setMessages([...entries.current.values()].sort((a, b) => a.sequence - b.sequence));
  }, []);

  const flush = useCallback(() => {
    for (const item of queue.current.values()) {
      if (item.state === "failed") continue;
      sendFrame(socket.current, {
        type: "message.send",
        clientId: item.clientId,
        body: item.body,
        replyTo: item.replyTo,
        files: item.files,
      });
    }
  }, []);

  const updateCursor = useCallback(() => {
    if (cursor.current > 0)
      sendFrame(socket.current, {
        type: "cursor.update",
        deliveredSequence: cursor.current,
        readSequence:
          document.visibilityState === "visible" && readVisible.current ? cursor.current : 0,
      });
  }, []);

  useEffect(() => {
    let stopped = false;
    let retry: ReturnType<typeof setTimeout> | undefined;
    let attempts = 0;
    let syncing: Promise<void> | null = null;
    entries.current.clear();
    queue.current.clear();
    cursor.current = 0;
    setOwnId("");
    identity.current = "";
    setMessages([]);
    setPending([]);
    setReceipts({});
    setDelivered({});

    async function sync() {
      if (syncing) return syncing;
      syncing = (async () => {
        let after = cursor.current;
        while (!stopped) {
          const rows = await conversationHistory(workspace, conversation, after);
          if (stopped) return;
          merge(rows);
          if (rows.length < 100) break;
          const next = rows[rows.length - 1].sequence;
          if (next <= after) throw new Error("History did not advance");
          after = next;
        }
        updateCursor();
      })().finally(() => {
        syncing = null;
      });
      return syncing;
    }

    function connect() {
      if (stopped) return;
      setConnection(attempts ? "reconnecting" : "connecting");
      const ws = new WebSocket(conversationSocketURL(workspace, conversation));
      socket.current = ws;
      ws.onmessage = (event) => {
        if (stopped) return;
        let frame: ChatFrame;
        try {
          frame = JSON.parse(String(event.data)) as ChatFrame;
        } catch {
          return;
        }
        if (frame.type === "connected") {
          attempts = 0;
          identity.current = frame.userId ?? "";
          setOwnId(identity.current);
          setConnection("connected");
          void sync()
            .then(flush)
            .catch(() => ws.close());
        } else if (frame.type === "message.sent" && frame.message && frame.clientId) {
          const message = decodeMessage(frame.message);
          setOwnId(message.senderId);
          merge([message]);
          queue.current.delete(frame.clientId);
          updateQueue();
          updateCursor();
        } else if (
          ["message.created", "message.edited", "message.deleted", "message.reactions"].includes(
            frame.type,
          ) &&
          frame.message
        ) {
          const message = decodeMessage(frame.message);
          const gap = message.sequence > cursor.current + 1;
          merge([message]);
          if (gap) void sync().catch(() => ws.close());
          else updateCursor();
        } else if (frame.type === "mutation.failed") {
          setMutationError("Message could not be updated. Please try again.");
        } else if (frame.type === "message.failed" && frame.clientId) {
          const item = queue.current.get(frame.clientId);
          if (item) queue.current.set(item.clientId, { ...item, state: "failed" });
          updateQueue();
        } else if (frame.type === "typing.start" && frame.event?.userId !== identity.current) {
          setTyping(true);
          if (typingTimer.current) clearTimeout(typingTimer.current);
          typingTimer.current = setTimeout(() => setTyping(false), 5000);
        } else if (frame.type === "typing.stop") {
          setTyping(false);
        } else if (frame.type === "cursor.updated" && frame.event?.userId) {
          const { userId, readSequence = 0, sequence = 0 } = frame.event;
          setReceipts((old) => ({ ...old, [userId]: Math.max(old[userId] ?? 0, readSequence) }));
          setDelivered((old) => ({ ...old, [userId]: Math.max(old[userId] ?? 0, sequence) }));
        }
      };
      ws.onclose = () => {
        if (stopped) return;
        socket.current = null;
        setTyping(false);
        setConnection(navigator.onLine ? "reconnecting" : "offline");
        const delay = Math.min(30000, 500 * 2 ** Math.min(attempts++, 6));
        retry = setTimeout(connect, delay * (0.5 + Math.random() / 2));
      };
      ws.onerror = () => ws.close();
    }
    const online = () => {
      if (!socket.current || socket.current.readyState === WebSocket.CLOSED) {
        if (retry) clearTimeout(retry);
        connect();
      }
    };
    const visible = () => updateCursor();
    window.addEventListener("online", online);
    document.addEventListener("visibilitychange", visible);
    connect();
    return () => {
      stopped = true;
      if (retry) clearTimeout(retry);
      if (typingTimer.current) clearTimeout(typingTimer.current);
      window.removeEventListener("online", online);
      document.removeEventListener("visibilitychange", visible);
      sendFrame(socket.current, { type: "typing.stop" });
      socket.current?.close();
      socket.current = null;
    };
  }, [workspace, conversation, merge, flush, updateCursor, updateQueue]);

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

  return {
    messages,
    pending,
    connection,
    typing,
    receipts,
    delivered,
    ownId,
    mutationError,
    mutate,
    react,
    send,
    retry,
    setComposerTyping,
    setAtBottom,
  };
}
