import { useInfiniteQuery, useQuery, type InfiniteData } from "@tanstack/react-query";
import { chatApi, notificationsApi, profileApi, safetyApi } from "../api/endpoints";
import type { Conversation, MessagesPage, NotificationsPage, OwnProfileResponse } from "../api/types";
import { useRealtimeStatus } from "./RealtimeProvider";
import { queryClient, queryKeys } from "./queryClient";

/** Polling fallback used only while the realtime socket is down. */
function useFallbackInterval(ms: number): number | false {
  return useRealtimeStatus() ? false : ms;
}

export function useOwnProfile() {
  return useQuery({ queryKey: queryKeys.ownProfile, queryFn: profileApi.own });
}

export function setOwnProfile(data: OwnProfileResponse) {
  queryClient.setQueryData(queryKeys.ownProfile, data);
}

export function useInterests() {
  return useQuery({ queryKey: queryKeys.interests, queryFn: profileApi.interests, staleTime: 60 * 60_000 });
}

export function usePublicProfile(userId: string) {
  return useQuery({ queryKey: queryKeys.publicProfile(userId), queryFn: () => profileApi.publicProfile(userId) });
}

export function useConversations() {
  return useQuery({
    queryKey: queryKeys.conversations,
    queryFn: chatApi.list,
    refetchInterval: useFallbackInterval(20_000)
  });
}

export function useUnreadMessages(): number {
  const { data } = useConversations();
  return (data ?? []).reduce((sum: number, c: Conversation) => sum + c.unreadCount, 0);
}

export function useMessages(conversationId: string) {
  return useInfiniteQuery<MessagesPage, Error, InfiniteData<MessagesPage>, readonly unknown[], string | null>({
    queryKey: queryKeys.messages(conversationId),
    queryFn: ({ pageParam }) => chatApi.messages(conversationId, pageParam),
    initialPageParam: null,
    getNextPageParam: (last) => last.nextCursor,
    refetchInterval: useFallbackInterval(8_000)
  });
}

export function useNotifications() {
  return useInfiniteQuery<NotificationsPage, Error, InfiniteData<NotificationsPage>, readonly unknown[], string | null>({
    queryKey: queryKeys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam),
    initialPageParam: null,
    getNextPageParam: (last) => last.nextCursor,
    refetchInterval: useFallbackInterval(30_000)
  });
}

export function useUnreadNotifications(): number {
  const { data } = useNotifications();
  return data?.pages[0]?.unreadCount ?? 0;
}

export function useBlocks() {
  return useQuery({ queryKey: queryKeys.blocks, queryFn: safetyApi.blocks });
}
