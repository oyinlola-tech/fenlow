import { fenlowFetch } from "./fenlow-fetch";
export type MessageNotification = {
  id: string;
  conversationId: string;
  conversationName: string;
  messageId: string;
  createdAt: string;
  read: boolean;
};

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const base = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
  const response = await fenlowFetch(new URL(path, base), { ...options, credentials: "include" });
  if (!response.ok) throw new Error("Notification request failed");
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}

export function notificationInbox(workspace: string, before?: string) {
  const query = before ? "?before=" + encodeURIComponent(before) : "";
  return request<MessageNotification[]>(`/v1/workspaces/${workspace}/notifications${query}`);
}

export function readNotification(workspace: string, id: string) {
  return request<void>(`/v1/workspaces/${workspace}/notifications/${id}/read`, { method: "POST" });
}

export function conversationMuted(workspace: string, conversation: string) {
  return request<{ muted: boolean }>(
    `/v1/workspaces/${workspace}/conversations/${conversation}/mute`,
  );
}

export function setConversationMuted(workspace: string, conversation: string, muted: boolean) {
  return request<void>(`/v1/workspaces/${workspace}/conversations/${conversation}/mute`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ muted }),
  });
}
