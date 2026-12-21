import { api } from "./api-client";

export const listConversations = (id: string) => api.listConversations({ id });
