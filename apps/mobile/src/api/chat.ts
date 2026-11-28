import { api } from "./client";
import type { Message, MessagesPage } from "./types";

export const chatApi = {
  messages: (conversationId: string, cursor?: string | null) =>
    api<MessagesPage>(`/conversations/${conversationId}/messages?limit=30${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}`),
  send: (conversationId: string, body: string, clientId: string) =>
    api<Message>(`/conversations/${conversationId}/messages`, { method: "POST", body: { body, clientId } }),
  markRead: (conversationId: string) => api<{ lastReadAt: string }>(`/conversations/${conversationId}/read`, { method: "POST" }),
  hide: (conversationId: string) => api<void>(`/conversations/${conversationId}`, { method: "DELETE" })
};
