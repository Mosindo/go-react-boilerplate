import { apiRequest } from "./client";
import type { ConversationSummary, Message, MessagesPage, Page } from "./types";

export async function fetchConversations(
  cursor?: string | null,
  limit = 20
): Promise<Page<ConversationSummary>> {
  const response = await apiRequest<{ conversations: ConversationSummary[]; nextCursor: string | null }>(
    "/conversations",
    { query: { limit, cursor } }
  );
  return { items: response.conversations, nextCursor: response.nextCursor };
}

export function fetchMessages(conversationId: string, cursor?: string | null, limit = 30): Promise<MessagesPage> {
  return apiRequest<MessagesPage>(`/conversations/${encodeURIComponent(conversationId)}/messages`, {
    query: { limit, cursor }
  });
}

export function sendMessage(conversationId: string, body: string): Promise<Message> {
  return apiRequest<Message>(`/conversations/${encodeURIComponent(conversationId)}/messages`, {
    method: "POST",
    body: { body }
  });
}

export function markConversationRead(conversationId: string): Promise<void> {
  return apiRequest(`/conversations/${encodeURIComponent(conversationId)}/read`, { method: "POST" });
}

export function hideConversation(conversationId: string): Promise<void> {
  return apiRequest(`/conversations/${encodeURIComponent(conversationId)}`, { method: "DELETE" });
}

export function unmatch(matchId: string): Promise<void> {
  return apiRequest(`/matches/${encodeURIComponent(matchId)}`, { method: "DELETE" });
}
