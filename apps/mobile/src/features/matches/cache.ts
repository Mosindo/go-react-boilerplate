import type { InfiniteData } from "@tanstack/react-query";
import type { MatchSummary, Message, MessagesPage, ReadReceipt } from "../../api/types";
import { queryClient, queryKeys } from "../../state/queryClient";

type MessagesData = InfiniteData<MessagesPage, string | undefined>;

/** Inserts (or reconciles an optimistic copy of) a message at the newest end. */
export function upsertMessage(message: Message) {
  queryClient.setQueryData<MessagesData>(queryKeys.messages(message.matchId), (data) => {
    if (!data || data.pages.length === 0) {
      return data;
    }
    let replaced = false;
    const pages = data.pages.map((page) => ({
      ...page,
      messages: page.messages.map((m) => {
        if (m.id === message.id || (message.clientId && m.clientId === message.clientId)) {
          replaced = true;
          return { ...message, pending: false, failed: false };
        }
        return m;
      })
    }));
    if (!replaced) {
      pages[0] = { ...pages[0], messages: [message, ...pages[0].messages] };
    }
    return { ...data, pages };
  });
}

export function markMessageFailed(matchId: string, clientId: string) {
  queryClient.setQueryData<MessagesData>(queryKeys.messages(matchId), (data) =>
    data
      ? {
          ...data,
          pages: data.pages.map((page) => ({
            ...page,
            messages: page.messages.map((m) => (m.clientId === clientId && m.pending ? { ...m, pending: false, failed: true } : m))
          }))
        }
      : data
  );
}

export function removeMessage(matchId: string, clientId: string) {
  queryClient.setQueryData<MessagesData>(queryKeys.messages(matchId), (data) =>
    data
      ? { ...data, pages: data.pages.map((page) => ({ ...page, messages: page.messages.filter((m) => m.clientId !== clientId) })) }
      : data
  );
}

/** Applies a read receipt: messages sent to the reader become read. */
export function applyReadReceipt(receipt: ReadReceipt) {
  queryClient.setQueryData<MessagesData>(queryKeys.messages(receipt.matchId), (data) =>
    data
      ? {
          ...data,
          pages: data.pages.map((page) => ({
            ...page,
            messages: page.messages.map((m) => (m.recipientId === receipt.readerId && !m.readAt ? { ...m, readAt: receipt.readAt } : m))
          }))
        }
      : data
  );
}

/** Keeps the conversation list in sync without refetching it. */
export function touchMatchList(message: Message, currentUserId: string) {
  let found = false;
  queryClient.setQueryData<InfiniteData<MatchSummary[], number>>(queryKeys.matches, (data) => {
    if (!data) {
      return data;
    }
    const pages = data.pages.map((page) =>
      page.map((match) => {
        if (match.id !== message.matchId) {
          return match;
        }
        found = true;
        return {
          ...match,
          lastActivityAt: message.createdAt,
          lastMessage: { id: message.id, body: message.body, senderId: message.senderId, createdAt: message.createdAt, readAt: message.readAt },
          unreadCount: message.senderId === currentUserId ? match.unreadCount : match.unreadCount + 1
        };
      })
    );
    return { ...data, pages };
  });
  if (!found) {
    void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
  }
}

export function clearUnread(matchId: string) {
  queryClient.setQueryData<InfiniteData<MatchSummary[], number>>(queryKeys.matches, (data) =>
    data ? { ...data, pages: data.pages.map((page) => page.map((m) => (m.id === matchId ? { ...m, unreadCount: 0 } : m))) } : data
  );
}
