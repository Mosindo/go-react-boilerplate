import type { InfiniteData, QueryClient } from "@tanstack/react-query";
import { queryKeys } from "../api/queryKeys";
import type { MatchSummary, Message, MessagesPage } from "../api/types";

/** Inserts a message into the cached conversation (newest page first), ignoring duplicates. */
export function addMessageToCache(queryClient: QueryClient, message: Message) {
  queryClient.setQueryData<InfiniteData<MessagesPage, string | undefined>>(queryKeys.messages(message.matchId), (data) => {
    if (!data || data.pages.length === 0) {
      return data;
    }
    const exists = data.pages.some((page) => page.messages.some((item) => item.id === message.id));
    if (exists) {
      return data;
    }
    const [first, ...rest] = data.pages;
    return { ...data, pages: [{ ...first, messages: [...first.messages, message] }, ...rest] };
  });
}

/** Marks every message sent by `senderUserId` up to `readAt` as read. */
export function markMessagesReadInCache(queryClient: QueryClient, matchId: string, readerUserId: string, readAt: string) {
  const cutoff = new Date(readAt).getTime();
  queryClient.setQueryData<InfiniteData<MessagesPage, string | undefined>>(queryKeys.messages(matchId), (data) => {
    if (!data) {
      return data;
    }
    return {
      ...data,
      pages: data.pages.map((page) => ({
        ...page,
        messages: page.messages.map((message) =>
          message.senderUserId !== readerUserId && !message.read && new Date(message.createdAt).getTime() <= cutoff
            ? { ...message, read: true }
            : message
        )
      }))
    };
  });
}

export function updateMatchInCache(queryClient: QueryClient, matchId: string, update: (match: MatchSummary) => MatchSummary) {
  queryClient.setQueryData<MatchSummary[]>(queryKeys.matches, (matches) =>
    matches?.map((match) => (match.id === matchId ? update(match) : match))
  );
}

export function removeMatchFromCache(queryClient: QueryClient, matchId: string) {
  queryClient.setQueryData<MatchSummary[]>(queryKeys.matches, (matches) => matches?.filter((match) => match.id !== matchId));
  queryClient.removeQueries({ queryKey: queryKeys.messages(matchId) });
  queryClient.removeQueries({ queryKey: queryKeys.match(matchId) });
}
