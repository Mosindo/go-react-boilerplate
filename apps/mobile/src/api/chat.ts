import { api } from "./client";
import type { Message, MessagesPage } from "./types";

export function listMessages(conversationId: string, before?: string, limit = 30): Promise<MessagesPage> {
  const query = new URLSearchParams({ limit: String(limit) });
  if (before) {
    query.set("before", before);
  }
  return api<MessagesPage>(`/conversations/${conversationId}/messages?${query.toString()}`);
}

export function sendMessage(conversationId: string, content: string): Promise<Message> {
  return api<Message>(`/conversations/${conversationId}/messages`, { method: "POST", body: { content } });
}

export function markConversationRead(conversationId: string): Promise<void> {
  return api(`/conversations/${conversationId}/read`, { method: "POST" });
}
