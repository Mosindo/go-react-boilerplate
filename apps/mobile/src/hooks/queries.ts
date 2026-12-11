import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { chatApi, notificationsApi, profileApi, safetyApi } from "../api/dating";
import { queryKeys } from "../lib/queryClient";

export function useMyProfile() {
  return useQuery({ queryKey: queryKeys.myProfile, queryFn: profileApi.mine });
}

export function useInterests() {
  return useQuery({
    queryKey: queryKeys.interests,
    queryFn: async () => (await profileApi.interests()).interests,
    staleTime: 60 * 60_000
  });
}

export function usePublicProfile(userId: string) {
  return useQuery({ queryKey: queryKeys.publicProfile(userId), queryFn: () => profileApi.publicProfile(userId) });
}

export function useConversations() {
  return useInfiniteQuery({
    queryKey: queryKeys.conversations,
    queryFn: ({ pageParam }) => chatApi.conversations(pageParam),
    initialPageParam: 0,
    getNextPageParam: (last) => last.nextOffset ?? undefined
  });
}

export function useMessages(matchId: string) {
  return useInfiniteQuery({
    queryKey: queryKeys.messages(matchId),
    queryFn: ({ pageParam }) => chatApi.messages(matchId, pageParam),
    initialPageParam: undefined as string | undefined,
    // Pages are fetched backwards in time: the cursor is the oldest message of the last page.
    getNextPageParam: (last) => (last.hasMore && last.messages.length > 0 ? last.messages[0].id : undefined),
    staleTime: 0
  });
}

export function useNotifications() {
  return useInfiniteQuery({
    queryKey: queryKeys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam),
    initialPageParam: 0,
    getNextPageParam: (last) => last.nextOffset ?? undefined
  });
}

export function useBlocks() {
  return useQuery({ queryKey: queryKeys.blocks, queryFn: async () => (await safetyApi.blocks()).blocks });
}
