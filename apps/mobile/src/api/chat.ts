import { apiRequest } from "./client";
import type { Conversation, ConversationsPage, Message, MessagesPage, ReadReceipt } from "./types";

export function fetchConversations(cursor?: string | null): Promise<ConversationsPage> {
  const query = cursor ? `?cursor=${encodeURIComponent(cursor)}` : "";
  return apiRequest<ConversationsPage>(`/conversations${query}`);
}

export function fetchConversation(conversationId: string): Promise<Conversation> {
  return apiRequest<Conversation>(`/conversations/${encodeURIComponent(conversationId)}`);
}

export function fetchMessages(conversationId: string, cursor?: string | null): Promise<MessagesPage> {
  const query = cursor ? `?cursor=${encodeURIComponent(cursor)}` : "";
  return apiRequest<MessagesPage>(`/conversations/${encodeURIComponent(conversationId)}/messages${query}`);
}

export async function sendMessage(conversationId: string, body: string, clientId: string): Promise<Message> {
  const res = await apiRequest<{ message: Message }>(`/conversations/${encodeURIComponent(conversationId)}/messages`, {
    method: "POST",
    body: { body, clientId }
  });
  return res.message;
}

export function markConversationRead(conversationId: string): Promise<ReadReceipt> {
  return apiRequest<ReadReceipt>(`/conversations/${encodeURIComponent(conversationId)}/read`, { method: "POST" });
}

export function clearConversation(conversationId: string): Promise<void> {
  return apiRequest(`/conversations/${encodeURIComponent(conversationId)}`, { method: "DELETE" });
}
