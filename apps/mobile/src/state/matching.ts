import { useInfiniteQuery, useMutation, useQuery } from "@tanstack/react-query";
import { chatApi, matchingApi, notificationsApi, safetyApi } from "../api/endpoints";
import { queryClient, queryKeys } from "../api/queryClient";
import type { Decision, Match, Message, MessagesPage, ReportReason } from "../api/types";
import { celebrateMatch } from "./celebration";

export function useLikesReceived() {
  return useQuery({ queryKey: queryKeys.likes, queryFn: () => matchingApi.likesReceived(0, 50) });
}

export function useMatches() {
  return useInfiniteQuery({
    queryKey: queryKeys.matches,
    queryFn: ({ pageParam }) => matchingApi.matches(pageParam, 20),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => (last.length < 20 ? undefined : pages.length * 20)
  });
}

export function useMatch(matchId: string) {
  return useQuery({ queryKey: queryKeys.match(matchId), queryFn: () => matchingApi.match(matchId) });
}

export function useProfileView(userId: string) {
  return useQuery({ queryKey: queryKeys.profile(userId), queryFn: () => matchingApi.profile(userId) });
}

export function useDecide() {
  return useMutation({
    mutationFn: ({ userId, action }: { userId: string; action: Decision }) => matchingApi.decide(userId, action),
    onSuccess: (result) => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.likes });
      if (result.matched && result.match) {
        void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
        if (!result.alreadyDecided) celebrateMatch(result.match);
      }
    }
  });
}

export function useUnmatch() {
  return useMutation({
    mutationFn: (match: Match) => matchingApi.unmatch(match.id),
    onSuccess: (_data, match) => {
      queryClient.removeQueries({ queryKey: queryKeys.messages(match.conversationId) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    }
  });
}

/** Messages are paged backwards: page 0 is the newest. */
export function useMessages(conversationId: string) {
  return useInfiniteQuery({
    queryKey: queryKeys.messages(conversationId),
    queryFn: ({ pageParam }) => chatApi.messages(conversationId, pageParam, 30),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => (last.hasMore && last.messages.length > 0 ? last.messages[0].createdAt : undefined),
    staleTime: 10_000
  });
}

type MessagesData = { pages: MessagesPage[]; pageParams: (string | undefined)[] };

/** Inserts a message in the cached thread once (dedupe by id). */
export function appendMessage(message: Message) {
  queryClient.setQueryData<MessagesData>(queryKeys.messages(message.conversationId), (prev) => {
    if (!prev || prev.pages.length === 0) return prev;
    const exists = prev.pages.some((p) => p.messages.some((m) => m.id === message.id));
    if (exists) return prev;
    const [first, ...rest] = prev.pages;
    return { ...prev, pages: [{ ...first, messages: [...first.messages, message] }, ...rest] };
  });
}

export function setPeerReadAt(conversationId: string, readAt: string) {
  queryClient.setQueryData<MessagesData>(queryKeys.messages(conversationId), (prev) => {
    if (!prev || prev.pages.length === 0) return prev;
    const [first, ...rest] = prev.pages;
    return { ...prev, pages: [{ ...first, peerLastReadAt: readAt }, ...rest] };
  });
}

export function useSendMessage(conversationId: string) {
  return useMutation({
    mutationFn: (content: string) => chatApi.send(conversationId, content),
    onSuccess: (message) => {
      appendMessage(message);
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    }
  });
}

export function useBlock() {
  return useMutation({
    mutationFn: (userId: string) => safetyApi.block(userId),
    onSuccess: invalidateSocialGraph
  });
}

export function useReport() {
  return useMutation({
    mutationFn: ({ userId, reason, details }: { userId: string; reason: ReportReason; details: string }) =>
      safetyApi.report(userId, reason, details),
    onSuccess: invalidateSocialGraph
  });
}

export function useBlocks() {
  return useQuery({ queryKey: queryKeys.blocks, queryFn: safetyApi.blocks });
}

export function useUnblock() {
  return useMutation({
    mutationFn: (userId: string) => safetyApi.unblock(userId),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: queryKeys.blocks })
  });
}

function invalidateSocialGraph() {
  for (const key of [queryKeys.matches, queryKeys.likes, queryKeys.discover, queryKeys.blocks]) {
    void queryClient.invalidateQueries({ queryKey: key });
  }
}

export function useNotifications() {
  return useQuery({ queryKey: queryKeys.notifications, queryFn: () => notificationsApi.list(0, 50) });
}

export function useMarkAllNotificationsRead() {
  return useMutation({
    mutationFn: notificationsApi.markAllRead,
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: queryKeys.notifications })
  });
}
