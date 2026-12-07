import { useInfiniteQuery, useQuery, type InfiniteData } from "@tanstack/react-query";
import { ApiError } from "../api/client";
import { chatApi, notificationsApi, profileApi, safetyApi } from "../api/endpoints";
import type { MessagePage, MyProfile } from "../api/types";

export const keys = {
  profile: ["profile"] as const,
  interests: ["interests"] as const,
  preferences: ["preferences"] as const,
  conversations: ["conversations"] as const,
  messages: (conversationId: string) => ["messages", conversationId] as const,
  card: (userId: string) => ["card", userId] as const,
  notifications: ["notifications"] as const,
  unread: ["notifications", "unread"] as const,
  blocks: ["blocks"] as const
};

/** The member's profile, or null when onboarding has not created it yet. */
export function useMyProfile() {
  return useQuery<MyProfile | null>({
    queryKey: keys.profile,
    queryFn: async () => {
      try {
        return await profileApi.get();
      } catch (error) {
        if (error instanceof ApiError && error.code === "profile_not_found") return null;
        throw error;
      }
    },
    staleTime: 60_000
  });
}

export function useInterests() {
  return useQuery({ queryKey: keys.interests, queryFn: profileApi.interests, staleTime: Infinity });
}

export function usePreferences() {
  return useQuery({ queryKey: keys.preferences, queryFn: profileApi.preferences });
}

export function useProfileCard(userId: string) {
  return useQuery({ queryKey: keys.card(userId), queryFn: () => profileApi.card(userId) });
}

export function useConversations(realtimeOnline: boolean) {
  return useQuery({
    queryKey: keys.conversations,
    queryFn: () => chatApi.conversations(),
    // Polling is only a fallback when the realtime socket is down.
    refetchInterval: realtimeOnline ? false : 20_000
  });
}

export type MessagesData = InfiniteData<MessagePage, string | undefined>;

export function useMessages(conversationId: string, realtimeOnline: boolean) {
  return useInfiniteQuery({
    queryKey: keys.messages(conversationId),
    queryFn: ({ pageParam }) => chatApi.messages(conversationId, pageParam),
    initialPageParam: undefined as string | undefined,
    // Pages go backwards in time: the cursor is the oldest message loaded.
    getNextPageParam: (last) => (last.hasMore && last.messages.length > 0 ? last.messages[0].id : undefined),
    refetchInterval: realtimeOnline ? false : 10_000,
    staleTime: 0
  });
}

export function useNotifications() {
  return useQuery({ queryKey: keys.notifications, queryFn: () => notificationsApi.list() });
}

export function useUnreadNotifications(realtimeOnline: boolean) {
  return useQuery({
    queryKey: keys.unread,
    queryFn: notificationsApi.unreadCount,
    refetchInterval: realtimeOnline ? false : 30_000
  });
}

export function useBlocks() {
  return useQuery({ queryKey: keys.blocks, queryFn: safetyApi.blocks });
}
