import { useInfiniteQuery, useMutation, useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { chatApi } from "../api/chat";
import { matchingApi } from "../api/matching";
import { notificationsApi } from "../api/notifications";
import { profileApi } from "../api/profile";
import { safetyApi } from "../api/safety";
import type { MatchesPage, MessagesPage, MyProfile, NotificationsPage, Photo } from "../api/types";
import { queryKeys } from "./queryClient";

export function useMyProfile(enabled = true) {
  return useQuery({ queryKey: queryKeys.me, queryFn: profileApi.me, enabled, staleTime: 60_000 });
}

/** Writes an updated profile returned by a mutation into the cache. */
export function useSetMyProfile() {
  const client = useQueryClient();
  return (profile: MyProfile) => client.setQueryData(queryKeys.me, profile);
}

/** Merges a photo list returned by photo endpoints into the cached profile. */
export function useSetMyPhotos() {
  const client = useQueryClient();
  return (photos: Photo[]) => {
    client.setQueryData<MyProfile>(queryKeys.me, (old) => (old ? { ...old, photos } : old));
    void client.invalidateQueries({ queryKey: queryKeys.me });
  };
}

export function useInterests() {
  return useQuery({
    queryKey: queryKeys.interests,
    queryFn: async () => (await profileApi.interests()).interests,
    staleTime: 60 * 60_000
  });
}

export function usePublicProfile(userId: string) {
  return useQuery({ queryKey: queryKeys.profile(userId), queryFn: () => matchingApi.profile(userId) });
}

export function useMatches() {
  return useInfiniteQuery({
    queryKey: queryKeys.matches,
    queryFn: ({ pageParam }) => matchingApi.matches(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last: MatchesPage) => last.nextCursor
  });
}

export function useMessages(conversationId: string, pollWhenOffline: boolean) {
  return useInfiniteQuery({
    queryKey: queryKeys.messages(conversationId),
    queryFn: ({ pageParam }) => chatApi.messages(conversationId, pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last: MessagesPage) => last.nextCursor,
    refetchInterval: pollWhenOffline ? 10_000 : false,
    staleTime: 10_000
  });
}

export function useNotifications() {
  return useInfiniteQuery({
    queryKey: queryKeys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last: NotificationsPage) => last.nextCursor
  });
}

export function useUnreadNotifications(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.unread,
    queryFn: async () => (await notificationsApi.unreadCount()).unreadCount,
    enabled,
    refetchInterval: 60_000
  });
}

/** Total unread chat messages, derived from the first page of matches. */
export function totalUnreadMessages(data: InfiniteData<MatchesPage> | undefined): number {
  if (!data) return 0;
  return data.pages.reduce((sum, page) => sum + page.matches.reduce((s, m) => s + m.unreadCount, 0), 0);
}

export function useBlocks() {
  return useQuery({ queryKey: queryKeys.blocks, queryFn: async () => (await safetyApi.blocks()).blocks });
}

export function useUnblock() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: safetyApi.unblock,
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryKeys.blocks });
      void client.invalidateQueries({ queryKey: queryKeys.discovery });
    }
  });
}
