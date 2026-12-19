import { useInfiniteQuery, useMutation, useQuery, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { profileApi } from "../api/profile";
import { matchesApi, notificationsApi, safetyApi } from "../api/social";
import type { Message, MessagesPage, OwnProfile } from "../api/types";

export const keys = {
  profile: ["profile", "me"] as const,
  interests: ["interests"] as const,
  discovery: ["discovery"] as const,
  matches: ["matches"] as const,
  match: (id: string) => ["match", id] as const,
  messages: (id: string) => ["messages", id] as const,
  publicProfile: (id: string) => ["profiles", id] as const,
  notifications: ["notifications"] as const,
  badges: ["badges"] as const,
  blocks: ["blocks"] as const
};

export function useMyProfile() {
  return useQuery({ queryKey: keys.profile, queryFn: profileApi.me });
}

/** Wraps a profile-returning mutation so the cached profile stays in sync. */
export function useProfileMutation<TVars>(fn: (vars: TVars) => Promise<OwnProfile>) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: fn,
    onSuccess: (profile) => {
      client.setQueryData(keys.profile, profile);
      void client.invalidateQueries({ queryKey: keys.discovery });
    }
  });
}

export function useInterests() {
  return useQuery({ queryKey: keys.interests, queryFn: profileApi.interests, staleTime: 60 * 60_000 });
}

export function usePublicProfile(userId: string) {
  return useQuery({ queryKey: keys.publicProfile(userId), queryFn: () => profileApi.publicProfile(userId) });
}

export function useMatches(pollMs: number | false = false) {
  return useInfiniteQuery({
    queryKey: keys.matches,
    queryFn: ({ pageParam }) => matchesApi.list(pageParam),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => (last.hasMore ? pages.reduce((n, p) => n + p.matches.length, 0) : undefined),
    refetchInterval: pollMs
  });
}

export function useMatch(matchId: string) {
  return useQuery({ queryKey: keys.match(matchId), queryFn: () => matchesApi.get(matchId) });
}

export function useMessages(matchId: string, pollMs: number | false = false) {
  return useInfiniteQuery({
    queryKey: keys.messages(matchId),
    queryFn: ({ pageParam }) => matchesApi.messages(matchId, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => (last.hasMore ? last.messages[last.messages.length - 1]?.createdAt : undefined),
    refetchInterval: pollMs,
    staleTime: 0
  });
}

export type MessagesCache = InfiniteData<MessagesPage, string | undefined>;

/** Inserts a message at the top of the newest page if it is not already there. */
export function insertMessage(cache: MessagesCache | undefined, message: Message): MessagesCache | undefined {
  if (!cache || cache.pages.length === 0) {
    return cache;
  }
  if (cache.pages.some((p) => p.messages.some((m) => m.id === message.id))) {
    return cache;
  }
  const [first, ...rest] = cache.pages;
  return { ...cache, pages: [{ ...first, messages: [message, ...first.messages] }, ...rest] };
}

/** Marks own messages as read up to readAt after a read receipt. */
export function applyReadReceipt(cache: MessagesCache | undefined, selfId: string, readAt: string) {
  if (!cache) {
    return cache;
  }
  const limit = new Date(readAt).getTime();
  return {
    ...cache,
    pages: cache.pages.map((p) => ({
      ...p,
      peerLastReadAt: readAt,
      messages: p.messages.map((m) =>
        m.senderId === selfId && new Date(m.createdAt).getTime() <= limit ? { ...m, read: true } : m
      )
    }))
  };
}

export function useBadges(pollMs: number | false = false) {
  return useQuery({
    queryKey: keys.badges,
    queryFn: notificationsApi.badges,
    refetchInterval: pollMs,
    staleTime: 5_000
  });
}

export function useNotifications() {
  return useInfiniteQuery({
    queryKey: keys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam),
    initialPageParam: 0,
    getNextPageParam: (last, pages) =>
      last.hasMore ? pages.reduce((n, p) => n + p.notifications.length, 0) : undefined
  });
}

export function useBlocks() {
  return useQuery({ queryKey: keys.blocks, queryFn: safetyApi.blocks });
}
