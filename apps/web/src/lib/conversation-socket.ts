import type { WorkspaceMessage } from "@fenlow/api-client";

export type ChatMessage = WorkspaceMessage;
export type ConnectionState = "connecting" | "connected" | "reconnecting" | "offline";
export type SendState = "sending" | "sent" | "delivered" | "read" | "failed" | "deleted";

export type ChatEvent = {
  id: string;
  userId?: string;
  sequence?: number;
  readSequence?: number;
};

export type ChatFrame = {
  userId?: string;
  type: string;
  clientId?: string;
  message?: Omit<ChatMessage, "createdAt"> & { createdAt: string };
  event?: ChatEvent;
};

export function conversationSocketURL(workspace: string, conversation: string) {
  const url = new URL(process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080");
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  url.pathname = `/v1/workspaces/${workspace}/conversations/${conversation}/socket`;
  url.searchParams.set("client_version", process.env.NEXT_PUBLIC_APP_VERSION ?? "0.1.0");
  url.searchParams.set("client_platform", "browser");
  return url.toString();
}

export function decodeMessage(raw: NonNullable<ChatFrame["message"]>): ChatMessage {
  return { ...raw, createdAt: new Date(raw.createdAt) };
}

export function sendFrame(socket: WebSocket | null, frame: object) {
  if (socket?.readyState !== WebSocket.OPEN) return false;
  socket.send(JSON.stringify(frame));
  return true;
}
