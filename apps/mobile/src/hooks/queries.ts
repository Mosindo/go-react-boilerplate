import { useInfiniteQuery, useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { useCallback } from "react";
import { chatApi, notificationsApi, profileApi, safetyApi } from "../api/endpoints";
import type { ConversationsPage, Me, Message, MessagesPage, NotificationsPage } from "../api/types";

export const keys = {
  me: ["me"] as const,
  interests: ["interests"] as const,
  conversations: ["conversations"] as const,
  conversation: (id: string) => ["conversation", id] as const,
  messages: (id: string) => ["messages", id] as const,
  notifications: ["notifications"] as const,
  profile: (id: string) => ["profile", id] as const,
  blocks: ["blocks"] as const
};

export function useMe() {
  return useQuery({ queryKey: keys.me, queryFn: profileApi.me, staleTime: 60_000 });
}

/** Writes a fresh Me payload (returned by every profile mutation) into the cache. */
export function useSetMe() {
  const queryClient = useQueryClient();
  return useCallback((me: Me) => queryClient.setQueryData(keys.me, me), [queryClient]);
}

export function useInterests() {
  return useQuery({ queryKey: keys.interests, queryFn: async () => (await profileApi.interests()).interests, staleTime: Infinity });
}

export function useProfile(userId: string) {
  return useQuery({ queryKey: keys.profile(userId), queryFn: () => profileApi.view(userId), staleTime: 60_000 });
}

export function useConversations(pollWhenOffline: boolean) {
  return useInfiniteQuery<ConversationsPage, Error, InfiniteData<ConversationsPage>, typeof keys.conversations, string | null>({
    queryKey: keys.conversations,
    queryFn: ({ pageParam }) => chatApi.list(pageParam),
    initialPageParam: null,
    getNextPageParam: (last) => last.nextCursor,
    refetchInterval: pollWhenOffline ? 20_000 : false
  });
}

export function useConversation(conversationId: string) {
  return useQuery({ queryKey: keys.conversation(conversationId), queryFn: () => chatApi.get(conversationId) });
}

export function useMessages(conversationId: string, pollWhenOffline: boolean) {
  return useInfiniteQuery<MessagesPage, Error, InfiniteData<MessagesPage>, ReturnType<typeof keys.messages>, string | null>({
    queryKey: keys.messages(conversationId),
    queryFn: ({ pageParam }) => chatApi.messages(conversationId, pageParam),
    initialPageParam: null,
    getNextPageParam: (last) => last.nextCursor,
    refetchInterval: pollWhenOffline ? 10_000 : false
  });
}

export function useNotifications(pollWhenOffline: boolean) {
  return useInfiniteQuery<NotificationsPage, Error, InfiniteData<NotificationsPage>, typeof keys.notifications, string | null>({
    queryKey: keys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam),
    initialPageParam: null,
    getNextPageParam: (last) => last.nextCursor,
    refetchInterval: pollWhenOffline ? 30_000 : false
  });
}

export function useBlocks() {
  return useQuery({ queryKey: keys.blocks, queryFn: async () => (await safetyApi.blocks()).blocks });
}

/** Inserts or replaces a message (matched by id or clientId) in the cached first page. */
export function upsertMessage(data: InfiniteData<MessagesPage> | undefined, message: Message): InfiniteData<MessagesPage> | undefined {
  if (!data || data.pages.length === 0) {
    return data;
  }
  const exists = data.pages.some((p) => p.messages.some((m) => m.id === message.id || (message.clientId && m.clientId === message.clientId)));
  const pages = data.pages.map((page, index) => {
    if (exists) {
      return {
        ...page,
        messages: page.messages.map((m) =>
          m.id === message.id || (message.clientId && m.clientId === message.clientId) ? { ...m, ...message, status: undefined } : m
        )
      };
    }
    return index === 0 ? { ...page, messages: [message, ...page.messages] } : page;
  });
  return { ...data, pages };
}
