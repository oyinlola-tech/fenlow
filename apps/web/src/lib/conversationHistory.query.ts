import { api } from "./api-client";
import type { ChatMessage } from "./conversation-socket";

export function conversationHistory(
  workspace: string,
  conversation: string,
  after: number,
): Promise<ChatMessage[]> {
  return api.listConversationMessages({ id: workspace, conversation, after });
}
