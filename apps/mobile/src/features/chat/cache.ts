import { type InfiniteData } from "@tanstack/react-query";
import type { Message, MessagesPage } from "../../api/types";
import { queryClient, queryKeys } from "../../lib/queryClient";

type MessagesCache = InfiniteData<MessagesPage, string | undefined>;

/** Appends a message to the newest page of a conversation cache (idempotent). */
export function appendMessage(message: Message) {
  queryClient.setQueryData<MessagesCache>(queryKeys.messages(message.matchId), (data) => {
    if (!data || data.pages.length === 0) {
      return data;
    }
    if (data.pages.some((page) => page.messages.some((m) => m.id === message.id))) {
      return data;
    }
    const [latest, ...older] = data.pages;
    return { ...data, pages: [{ ...latest, messages: [...latest.messages, message] }, ...older] };
  });
}

/** Marks the member's own messages as read after a read receipt event. */
export function markOwnMessagesRead(matchId: string, currentUserId: string, readAt: string) {
  queryClient.setQueryData<MessagesCache>(queryKeys.messages(matchId), (data) => {
    if (!data) {
      return data;
    }
    return {
      ...data,
      pages: data.pages.map((page) => ({
        ...page,
        messages: page.messages.map((m) => (m.senderId === currentUserId && !m.readAt ? { ...m, readAt } : m))
      }))
    };
  });
}

/** Flattens cached pages into chronological order (oldest first). */
export function chronological(data: { pages: MessagesPage[] } | undefined): Message[] {
  if (!data) {
    return [];
  }
  return [...data.pages].reverse().flatMap((page) => page.messages);
}
