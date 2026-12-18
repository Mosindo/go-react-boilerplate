import { apiRequest } from "./client";
import type { ConversationsResponse, Message, MessagesResponse } from "./types";

export function listConversations(): Promise<ConversationsResponse> {
  return apiRequest<ConversationsResponse>("/chats?limit=100");
}

export function listMessages(userId: string, before?: string): Promise<MessagesResponse> {
  const query = before ? `?limit=50&before=${encodeURIComponent(before)}` : "?limit=50";
  return apiRequest<MessagesResponse>(`/chats/${userId}/messages${query}`);
}

export function sendMessage(userId: string, content: string): Promise<Message> {
  return apiRequest<Message>(`/chats/${userId}/messages`, { method: "POST", body: { content } });
}

export function markConversationRead(userId: string): Promise<{ readAt: string }> {
  return apiRequest<{ readAt: string }>(`/chats/${userId}/read`, { method: "POST" });
}

export function clearConversation(userId: string): Promise<void> {
  return apiRequest<void>(`/chats/${userId}/messages`, { method: "DELETE" });
}
