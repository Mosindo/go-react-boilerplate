import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { listConversations, listMessages } from "../api/chat";
import { ApiError } from "../api/client";
import { listNotifications } from "../api/notifications";
import { getMyProfile, getProfileCard, listInterests } from "../api/profile";
import { listBlocks } from "../api/safety";
import type { MyProfile } from "../api/types";
import { queryKeys } from "./queryClient";

/** Resolves to null when the member has not created a profile yet. */
export function useMyProfile() {
  return useQuery<MyProfile | null>({
    queryKey: queryKeys.myProfile,
    queryFn: async () => {
      try {
        return await getMyProfile();
      } catch (err) {
        if (err instanceof ApiError && err.status === 404) {
          return null;
        }
        throw err;
      }
    }
  });
}

export function useInterests() {
  return useQuery({ queryKey: queryKeys.interests, queryFn: listInterests, staleTime: 60 * 60_000 });
}

export function useProfileCard(userId: string) {
  return useQuery({ queryKey: queryKeys.profile(userId), queryFn: () => getProfileCard(userId) });
}

export function useConversations(pollWhileOffline: boolean) {
  return useQuery({
    queryKey: queryKeys.chats,
    queryFn: listConversations,
    refetchInterval: pollWhileOffline ? 20_000 : false
  });
}

export function useMessages(userId: string, pollWhileOffline: boolean) {
  return useInfiniteQuery({
    queryKey: queryKeys.messages(userId),
    queryFn: ({ pageParam }) => listMessages(userId, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (lastPage) => (lastPage.hasMore && lastPage.messages[0] ? lastPage.messages[0].createdAt : undefined),
    refetchInterval: pollWhileOffline ? 8_000 : false,
    staleTime: 0
  });
}

export function useNotifications() {
  return useInfiniteQuery({
    queryKey: queryKeys.notifications,
    queryFn: ({ pageParam }) => listNotifications(pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (lastPage) => lastPage.nextCursor ?? undefined
  });
}

export function useBlocks() {
  return useQuery({ queryKey: queryKeys.blocks, queryFn: listBlocks });
}
