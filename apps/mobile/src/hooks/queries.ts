import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { fetchBadges } from "../api/auth";
import { fetchConversations, fetchMessages } from "../api/chat";
import { fetchLikesReceived, fetchPublicProfile } from "../api/discovery";
import { fetchNotifications } from "../api/notifications";
import { fetchInterests, fetchOwnProfile, fetchPreferences } from "../api/profile";
import { fetchBlocks } from "../api/safety";
import { queryKeys } from "./queryClient";

export function useOwnProfile() {
  return useQuery({ queryKey: queryKeys.ownProfile, queryFn: fetchOwnProfile });
}

export function usePreferences() {
  return useQuery({ queryKey: queryKeys.preferences, queryFn: fetchPreferences });
}

export function useInterests() {
  return useQuery({ queryKey: queryKeys.interests, queryFn: fetchInterests, staleTime: 24 * 60 * 60_000 });
}

export function useBadges(enabled = true) {
  return useQuery({ queryKey: queryKeys.badges, queryFn: fetchBadges, enabled, refetchInterval: 60_000 });
}

export function usePublicProfile(userId: string) {
  return useQuery({ queryKey: queryKeys.publicProfile(userId), queryFn: () => fetchPublicProfile(userId) });
}

export function useBlocks() {
  return useQuery({ queryKey: queryKeys.blocks, queryFn: fetchBlocks });
}

export function useConversations() {
  return useInfiniteQuery({
    queryKey: queryKeys.conversations,
    queryFn: ({ pageParam }) => fetchConversations(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useLikesReceived() {
  return useInfiniteQuery({
    queryKey: queryKeys.likes,
    queryFn: ({ pageParam }) => fetchLikesReceived(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useNotifications() {
  return useInfiniteQuery({
    queryKey: queryKeys.notifications,
    queryFn: ({ pageParam }) => fetchNotifications(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useMessages(conversationId: string) {
  return useInfiniteQuery({
    queryKey: queryKeys.messages(conversationId),
    queryFn: ({ pageParam }) => fetchMessages(conversationId, pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor,
    staleTime: 10_000
  });
}
