import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { profileApi } from "./profile";
import { queryKeys } from "./queryKeys";
import { chatApi, discoveryApi, notificationsApi, safetyApi } from "./social";
import type { MyProfile, Photo } from "./types";

export function useMyProfile() {
  return useQuery({ queryKey: queryKeys.profile, queryFn: profileApi.getMine });
}

/** Keeps the cached profile in sync after a photo mutation. */
export function useSetPhotos() {
  const queryClient = useQueryClient();
  return (photos: Photo[]) => {
    queryClient.setQueryData<MyProfile>(queryKeys.profile, (p) => (p ? { ...p, photos } : p));
    void queryClient.invalidateQueries({ queryKey: queryKeys.profile });
  };
}

export function useInterestsCatalog() {
  return useQuery({ queryKey: queryKeys.interests, queryFn: profileApi.interestsCatalog, staleTime: 60 * 60_000 });
}

export function useCandidates(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.candidates,
    queryFn: () => discoveryApi.candidates(10),
    enabled,
    staleTime: 5 * 60_000
  });
}

export function useProfileCard(userId: string) {
  return useQuery({ queryKey: queryKeys.card(userId), queryFn: () => profileApi.card(userId) });
}

export function useMatches() {
  return useInfiniteQuery({
    queryKey: queryKeys.matches,
    queryFn: ({ pageParam }) => chatApi.matches(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useMatch(matchId: string) {
  return useQuery({ queryKey: queryKeys.match(matchId), queryFn: () => chatApi.match(matchId), retry: false });
}

export function useMessages(matchId: string) {
  return useInfiniteQuery({
    queryKey: queryKeys.messages(matchId),
    queryFn: ({ pageParam }) => chatApi.messages(matchId, pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor,
    retry: false
  });
}

export function useNotifications() {
  return useInfiniteQuery({
    queryKey: queryKeys.notifications,
    queryFn: ({ pageParam }) => notificationsApi.list(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor
  });
}

export function useUnreadNotifications() {
  return useQuery({ queryKey: queryKeys.unreadCount, queryFn: notificationsApi.unreadCount, refetchInterval: 60_000 });
}

export function useBlocks() {
  return useQuery({ queryKey: queryKeys.blocks, queryFn: safetyApi.blocks });
}

/** Block / unmatch / report all end a relationship: refresh everything that may show that person. */
export function useSafetyActions() {
  const queryClient = useQueryClient();
  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    void queryClient.invalidateQueries({ queryKey: queryKeys.candidates });
    void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
    void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
  };
  return {
    block: useMutation({ mutationFn: safetyApi.block, onSuccess: refresh }),
    unblock: useMutation({ mutationFn: safetyApi.unblock, onSuccess: refresh }),
    report: useMutation({
      mutationFn: (v: { userId: string; reason: Parameters<typeof safetyApi.report>[1]; details: string }) =>
        safetyApi.report(v.userId, v.reason, v.details),
      onSuccess: refresh
    }),
    unmatch: useMutation({ mutationFn: chatApi.unmatch, onSuccess: refresh })
  };
}
